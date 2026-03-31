package gmail

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/shobi/raydar-backend/internal/domain"
)

// pubsubMessage is the envelope pushed by Google Pub/Sub.
type pubsubMessage struct {
	Message struct {
		Data string `json:"data"`
	} `json:"message"`
}

// gmailNotification is the decoded payload inside the Pub/Sub data field.
type gmailNotification struct {
	EmailAddress string `json:"emailAddress"`
	HistoryID    uint64 `json:"historyId"`
}

func (p *Provider) ParseNotification(data []byte) (*domain.PushNotification, *domain.ProviderError) {
	var envelope pubsubMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, domain.NewValidationError(ProviderName, "ParseNotification", "invalid pub/sub envelope", err)
	}

	decoded, err := base64.StdEncoding.DecodeString(envelope.Message.Data)
	if err != nil {
		return nil, domain.NewValidationError(ProviderName, "ParseNotification", "invalid base64 data", err)
	}

	var notification gmailNotification
	if err := json.Unmarshal(decoded, &notification); err != nil {
		return nil, domain.NewValidationError(ProviderName, "ParseNotification", "invalid notification payload", err)
	}

	if notification.EmailAddress == "" {
		return nil, domain.NewValidationError(ProviderName, "ParseNotification",
			fmt.Sprintf("missing emailAddress in notification: %s", string(decoded)), nil)
	}

	return &domain.PushNotification{
		EmailAddress: notification.EmailAddress,
		HistoryID:    notification.HistoryID,
	}, nil
}
