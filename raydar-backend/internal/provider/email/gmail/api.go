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

func (p *Provider) GetMessage(ctx context.Context, accessToken, messageID string) (*domain.EmailMessage, *domain.ProviderError) {
	path := fmt.Sprintf("/users/me/messages/%s?format=full", url.PathEscape(messageID))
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
			Parts []struct {
				MimeType string `json:"mimeType"`
				Body     struct {
					Data string `json:"data"`
				} `json:"body"`
			} `json:"parts"`
			Body struct {
				Data string `json:"data"`
			} `json:"body"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, domain.NewInternalError(ProviderName, "GetMessage", err)
	}

	msg := &domain.EmailMessage{
		MessageID:  raw.ID,
		InternalID: raw.ID,
	}

	for _, h := range raw.Payload.Headers {
		switch h.Name {
		case "From":
			msg.From = h.Value
		case "Subject":
			msg.Subject = h.Value
		}
	}

	msg.Body = extractBody(raw.Payload.Parts, raw.Payload.Body.Data)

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

func extractBody(parts []struct {
	MimeType string `json:"mimeType"`
	Body     struct {
		Data string `json:"data"`
	} `json:"body"`
}, fallback string) string {
	for _, part := range parts {
		if part.MimeType == "text/plain" && part.Body.Data != "" {
			if decoded, err := base64.URLEncoding.DecodeString(part.Body.Data); err == nil {
				return string(decoded)
			}
		}
	}
	if fallback != "" {
		if decoded, err := base64.URLEncoding.DecodeString(fallback); err == nil {
			return string(decoded)
		}
	}
	return ""
}

func parseInt64(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
