// Package emailprov is a test-only fake of email.EmailProvider.
//
// Fields default to "do nothing" — set only what your test exercises.
// Use Fn callbacks for richer behaviour (capture / fail / sequence).
package emailprov

import (
	"context"
	"fmt"
	"sync"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/email/gmail"
)

// realProvider backs the query-building methods below, so tests that
// pattern-match query strings see the real Gmail formatting instead of a
// hand-copied one that can drift from it.
var realProvider = gmail.New(config.GmailConfig{})

type Fake struct {
	NameValue          string // default "gmail"
	OAuthProviderValue string // default "google"

	ParseNotif *domain.PushNotification
	ParseErr   *domain.ProviderError

	Messages []domain.EmailMessage
	ListErr  *domain.ProviderError

	GetMessageFn  func(id string) (*domain.EmailMessage, *domain.ProviderError)
	GetMetadataFn func(id string) (*domain.EmailMessage, *domain.ProviderError)

	SubscribeFn   func(ctx context.Context, token string) (*domain.EmailSubscription, *domain.ProviderError)
	UnsubscribeFn func(ctx context.Context, token string) *domain.ProviderError

	mu              sync.Mutex
	capturedQuery   string
	capturedQueries []string
}

func (f *Fake) Name() string {
	if f.NameValue == "" {
		return "gmail"
	}
	return f.NameValue
}

func (f *Fake) OAuthProvider() string {
	if f.OAuthProviderValue == "" {
		return "google"
	}
	return f.OAuthProviderValue
}

func (f *Fake) Subscribe(ctx context.Context, accessToken string) (*domain.EmailSubscription, *domain.ProviderError) {
	if f.SubscribeFn != nil {
		return f.SubscribeFn(ctx, accessToken)
	}
	return nil, nil
}

func (f *Fake) Unsubscribe(ctx context.Context, accessToken string) *domain.ProviderError {
	if f.UnsubscribeFn != nil {
		return f.UnsubscribeFn(ctx, accessToken)
	}
	return nil
}

func (f *Fake) ListMessages(_ context.Context, _, query string, _ int) ([]domain.EmailMessage, *domain.ProviderError) {
	f.mu.Lock()
	f.capturedQuery = query
	f.capturedQueries = append(f.capturedQueries, query)
	f.mu.Unlock()
	return f.Messages, f.ListErr
}

// CapturedQuery returns the last query passed to ListMessages.
func (f *Fake) CapturedQuery() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.capturedQuery
}

// CapturedQueries returns every query passed to ListMessages, in call order.
// The transaction scan and the submission scan are separate fetches, so a
// single ProcessJob can produce two entries.
func (f *Fake) CapturedQueries() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.capturedQueries...)
}

func (f *Fake) GetMessage(_ context.Context, _, id string) (*domain.EmailMessage, *domain.ProviderError) {
	if f.GetMessageFn == nil {
		return nil, nil
	}
	return f.GetMessageFn(id)
}

func (f *Fake) GetMessageMetadata(_ context.Context, _, id string) (*domain.EmailMessage, *domain.ProviderError) {
	if f.GetMetadataFn == nil {
		return nil, nil
	}
	return f.GetMetadataFn(id)
}

func (f *Fake) ParseNotification(_ []byte) (*domain.PushNotification, *domain.ProviderError) {
	return f.ParseNotif, f.ParseErr
}

func (f *Fake) BuildSenderQueries(addresses, bulkFiltered []string) []string {
	return realProvider.BuildSenderQueries(addresses, bulkFiltered)
}

func (f *Fake) BuildSubjectQuery(prefix string) string {
	return realProvider.BuildSubjectQuery(prefix)
}

func (f *Fake) BuildDiscoveryQuery(afterEpoch int64) string {
	return fmt.Sprintf("-in:chats -in:sent -in:draft after:%d", afterEpoch)
}

var _ email.EmailProvider = (*Fake)(nil)
