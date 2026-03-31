package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/shobi/raydar-backend/internal/domain"
)

type sendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	Text    string   `json:"text"`
}

type sendResponse struct {
	ID string `json:"id"`
}

func (p *Provider) Send(ctx context.Context, msg domain.MailMessage) (*domain.MailReceipt, *domain.ProviderError) {
	payload := sendRequest{
		From:    p.fromAddress,
		To:      []string{msg.To},
		Subject: msg.Subject,
		HTML:    msg.HTMLBody,
		Text:    msg.TextBody,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "Send", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/emails", p.baseURL), bytes.NewReader(body))
	if err != nil {
		return nil, domain.NewInternalError(ProviderName, "Send", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, domain.NewUnavailableError(ProviderName, "Send", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, classifyAPIError(resp, "Send")
	}

	var data sendResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, domain.NewInternalError(ProviderName, "Send", err)
	}

	return &domain.MailReceipt{
		ID:       data.ID,
		Provider: ProviderName,
	}, nil
}
