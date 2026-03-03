package custom

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const refreshTokenBytes = 32

type RefreshToken struct {
	ID         string
	UserID     string
	FamilyID   string
	TokenHash  []byte
	ExpiresAt  time.Time
	UsedAt     *time.Time
	ReplacedBy *string
	CreatedAt  time.Time
}

type RefreshStore interface {
	Insert(ctx context.Context, token *RefreshToken) error
	GetByHash(ctx context.Context, hash []byte) (*RefreshToken, error)
	MarkUsed(ctx context.Context, id string, usedAt time.Time, replacedBy string) error
	RevokeFamily(ctx context.Context, familyID string) error
	RevokeAllForUser(ctx context.Context, userID string) error
}

type RefreshManagerConfig struct {
	Expiry  time.Duration
	NowFunc func() time.Time
}

type RefreshManager struct {
	store  RefreshStore
	expiry time.Duration
	now    func() time.Time
}

func NewRefreshManager(cfg RefreshManagerConfig, store RefreshStore) *RefreshManager {
	nowFn := cfg.NowFunc
	if nowFn == nil {
		nowFn = time.Now
	}
	return &RefreshManager{
		store:  store,
		expiry: cfg.Expiry,
		now:    nowFn,
	}
}

type RefreshResult struct {
	RawToken string
	TokenID  string
	FamilyID string
}

// Issue creates a new refresh token for a user, starting a new token family.
func (rm *RefreshManager) Issue(ctx context.Context, userID string) (*RefreshResult, error) {
	return rm.issue(ctx, userID, uuid.New().String())
}

// Rotate validates the presented raw token, revokes it, and issues a replacement
// in the same family. If the token was already used (reuse detection), the entire
// family is revoked and an error is returned.
func (rm *RefreshManager) Rotate(ctx context.Context, rawToken string) (newResult *RefreshResult, userID string, err error) {
	hash := hashToken(rawToken)
	now := rm.now()

	existing, err := rm.store.GetByHash(ctx, hash)
	if err != nil {
		return nil, "", fmt.Errorf("looking up refresh token: %w", err)
	}
	if existing == nil {
		return nil, "", fmt.Errorf("invalid refresh token")
	}

	if existing.UsedAt != nil {
		_ = rm.store.RevokeFamily(ctx, existing.FamilyID)
		return nil, "", fmt.Errorf("refresh token reuse detected, family revoked")
	}

	if now.After(existing.ExpiresAt) {
		return nil, "", fmt.Errorf("refresh token expired")
	}

	result, err := rm.issue(ctx, existing.UserID, existing.FamilyID)
	if err != nil {
		return nil, "", err
	}

	if err := rm.store.MarkUsed(ctx, existing.ID, now, result.TokenID); err != nil {
		return nil, "", fmt.Errorf("marking old token as used: %w", err)
	}

	return result, existing.UserID, nil
}

func (rm *RefreshManager) RevokeAllForUser(ctx context.Context, userID string) error {
	return rm.store.RevokeAllForUser(ctx, userID)
}

func (rm *RefreshManager) issue(ctx context.Context, userID, familyID string) (*RefreshResult, error) {
	raw, err := generateRawToken()
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	now := rm.now()
	token := &RefreshToken{
		ID:        uuid.New().String(),
		UserID:    userID,
		FamilyID:  familyID,
		TokenHash: hashToken(raw),
		ExpiresAt: now.Add(rm.expiry),
		CreatedAt: now,
	}

	if err := rm.store.Insert(ctx, token); err != nil {
		return nil, fmt.Errorf("storing refresh token: %w", err)
	}

	return &RefreshResult{
		RawToken: raw,
		TokenID:  token.ID,
		FamilyID: familyID,
	}, nil
}

func generateRawToken() (string, error) {
	b := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(raw string) []byte {
	h := sha256.Sum256([]byte(raw))
	return h[:]
}
