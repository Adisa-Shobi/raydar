package gmail

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

func (p *Provider) Subscribe(ctx context.Context, accessToken string) (*domain.EmailSubscription, *domain.ProviderError) {
	body := fmt.Sprintf(`{"topicName":%q,"labelIds":["INBOX"]}`, p.pubsubTopic)
	resp, provErr := p.doAPI(ctx, http.MethodPost, "/users/me/watch", accessToken, body)
	if provErr != nil {
		return nil, provErr
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		HistoryID  string `json:"historyId"`
		Expiration string `json:"expiration"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, domain.NewInternalError(ProviderName, "Subscribe", err)
	}

	var expiresAt time.Time
	if ms, err := parseInt64(result.Expiration); err == nil {
		expiresAt = time.UnixMilli(ms)
	}

	return &domain.EmailSubscription{
		SubscriptionID: result.HistoryID,
		ExpiresAt:      expiresAt,
	}, nil
}

func (p *Provider) Unsubscribe(ctx context.Context, accessToken string) *domain.ProviderError {
	resp, provErr := p.doAPI(ctx, http.MethodPost, "/users/me/stop", accessToken, "")
	if provErr != nil {
		return provErr
	}
	defer func() { _ = resp.Body.Close() }()
	return nil
}

func (p *Provider) ListMessages(ctx context.Context, accessToken, query string, maxResults int) ([]domain.EmailMessage, *domain.ProviderError) {
	params := url.Values{"q": {query}, "maxResults": {fmt.Sprintf("%d", maxResults)}}
	resp, provErr := p.doAPI(ctx, http.MethodGet, "/users/me/messages?"+params.Encode(), accessToken, "")
	if provErr != nil {
		return nil, provErr
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		Messages []struct {
			ID       string `json:"id"`
			ThreadID string `json:"threadId"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, domain.NewInternalError(ProviderName, "ListMessages", err)
	}

	messages := make([]domain.EmailMessage, len(result.Messages))
	for i, m := range result.Messages {
		messages[i] = domain.EmailMessage{MessageID: m.ID}
	}
	return messages, nil
}

// GetMessageMetadata fetches only the From header (1 quota unit, no body
// download) for sender discovery, where we tally who emails the user without
// reading content.
func (p *Provider) GetMessageMetadata(ctx context.Context, accessToken, messageID string) (*domain.EmailMessage, *domain.ProviderError) {
	path := fmt.Sprintf("/users/me/messages/%s?format=metadata&metadataHeaders=From", url.PathEscape(messageID))
	resp, provErr := p.doAPI(ctx, http.MethodGet, path, accessToken, "")
	if provErr != nil {
		return nil, provErr
	}
	defer func() { _ = resp.Body.Close() }()

	var raw struct {
		ID           string `json:"id"`
		InternalDate string `json:"internalDate"`
		Payload      struct {
			Headers []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"headers"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, domain.NewInternalError(ProviderName, "GetMessageMetadata", err)
	}

	msg := &domain.EmailMessage{MessageID: raw.ID, InternalID: raw.ID}
	for _, h := range raw.Payload.Headers {
		if strings.EqualFold(h.Name, "From") {
			msg.From = h.Value
		}
	}
	if ms, err := parseInt64(raw.InternalDate); err == nil {
		msg.ReceivedAt = time.UnixMilli(ms)
	}
	return msg, nil
}

func (p *Provider) GetMessage(ctx context.Context, accessToken, messageID string) (*domain.EmailMessage, *domain.ProviderError) {
	path := fmt.Sprintf("/users/me/messages/%s?format=full", url.PathEscape(messageID))
	resp, provErr := p.doAPI(ctx, http.MethodGet, path, accessToken, "")
	if provErr != nil {
		return nil, provErr
	}
	defer func() { _ = resp.Body.Close() }()

	var raw struct {
		ID           string   `json:"id"`
		InternalDate string   `json:"internalDate"`
		LabelIds     []string `json:"labelIds"`
		Payload      struct {
			MimeType string `json:"mimeType"`
			Headers  []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"headers"`
			Parts []gmailPart `json:"parts"`
			Body  struct {
				Data string `json:"data"`
			} `json:"body"`
		} `json:"payload"`
	}
	// Hardening: validate payload size before downloading into memory.
	// If the payload exceeds the limit, the LimitReader stops and NewDecoder fails with an error,
	// effectively dropping the JSON payload mid-stream without allocating massive buffers.
	limitReader := io.LimitReader(resp.Body, domain.MaxEmailPayloadBytes)
	if err := json.NewDecoder(limitReader).Decode(&raw); err != nil {
		return nil, domain.NewInternalError(ProviderName, "GetMessage", fmt.Errorf("decode failed (possibly exceeds size limit): %w", err))
	}

	msg := &domain.EmailMessage{
		MessageID:  raw.ID,
		InternalID: raw.ID,
	}

	for _, h := range raw.Payload.Headers {
		switch {
		case strings.EqualFold(h.Name, "From"):
			msg.From = h.Value
		case strings.EqualFold(h.Name, "Subject"):
			msg.Subject = h.Value
		case strings.EqualFold(h.Name, "List-Id"):
			msg.BulkReason = "list-id"
		}
	}
	// Label wins over a header-derived reason: it's Gmail's own classification,
	// not an inference from a header a real alert could also carry.
	for _, l := range raw.LabelIds {
		if l == "CATEGORY_PROMOTIONS" {
			msg.BulkReason = "category:promotions"
			break
		}
	}

	msg.Body, msg.BodyHTML = extractBody(raw.Payload.Parts, raw.Payload.Body.Data, raw.Payload.MimeType)

	if ms, err := parseInt64(raw.InternalDate); err == nil {
		msg.ReceivedAt = time.UnixMilli(ms)
	}

	return msg, nil
}

// doAPI executes an authenticated Gmail API request and returns the response.
// Non-2xx responses are classified into the appropriate ProviderError.
func (p *Provider) doAPI(ctx context.Context, method, path, accessToken, body string) (*http.Response, *domain.ProviderError) {
	urlStr := p.baseURL + path

	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, urlStr, bodyReader)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, method+" "+path, err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, domain.NewUnavailableError(ProviderName, method+" "+path, err)
	}

	if resp.StatusCode >= 400 {
		defer func() { _ = resp.Body.Close() }()
		return nil, classifyAPIError(resp, method+" "+path)
	}

	return resp, nil
}

type gmailPart struct {
	MimeType string `json:"mimeType"`
	Body     struct {
		Data string `json:"data"`
	} `json:"body"`
	Parts []gmailPart `json:"parts"`
}

// extractBody returns (plaintext, html) from a Gmail payload. Walks the MIME
// tree depth-first to handle nested multipart structures (e.g. multipart/mixed
// containing multipart/alternative). Single-part emails fall back to the
// payload body using topMimeType. When only html is available, plain is
// back-filled so the legacy transaction parser (msg.Body only) keeps working.
func extractBody(parts []gmailPart, fallback, topMimeType string) (plain, html string) {
	var walk func([]gmailPart)
	walk = func(ps []gmailPart) {
		for _, part := range ps {
			if len(part.Parts) > 0 {
				walk(part.Parts)
				continue
			}
			if part.Body.Data == "" {
				continue
			}
			decoded, err := base64.URLEncoding.DecodeString(part.Body.Data)
			if err != nil {
				continue
			}
			switch part.MimeType {
			case "text/plain":
				if plain == "" {
					plain = string(decoded)
				}
			case "text/html":
				if html == "" {
					html = string(decoded)
				}
			}
		}
	}
	walk(parts)
	if plain == "" && html == "" && fallback != "" {
		if decoded, err := base64.URLEncoding.DecodeString(fallback); err == nil {
			if topMimeType == "text/html" {
				html = string(decoded)
			} else {
				plain = string(decoded)
			}
		}
	}
	// Legacy contract: transaction parser only reads msg.Body.
	if plain == "" && html != "" {
		plain = html
	}
	return plain, html
}

func parseInt64(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
