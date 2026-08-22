package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/parser"
	"github.com/shobi/raydar-backend/internal/repository/template"
)

type CreateTemplateInput struct {
	ProviderName       string
	BankEmail          string
	CategoryDefault    *string
	LogoURL            *string
	Regions            []string
	Rules              domain.ParsingRules
	SourceSubmissionID *string // links template to its originating submission
	IsPublished        bool
}

type UpdateTemplateInput struct {
	ProviderName    string
	CategoryDefault *string
	LogoURL         *string
	Regions         []string
	Rules           domain.ParsingRules
}

type TemplateService struct {
	repo   template.Repository
	logger *slog.Logger
}

func NewTemplateService(repo template.Repository, logger *slog.Logger) *TemplateService {
	return &TemplateService{repo: repo, logger: logger}
}

func (s *TemplateService) Get(ctx context.Context, id string) (*domain.ParsingTemplate, *domain.ProviderError) {
	var t *domain.ParsingTemplate
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		t, err = s.repo.FindByID(ctx, id)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("template", "Get", err)
	}
	if t == nil {
		return nil, domain.NewNotFoundError("template", "Get",
			fmt.Errorf("parsing template %s not found", id))
	}
	return t, nil
}

func (s *TemplateService) FindByBankEmail(ctx context.Context, email string) (*domain.ParsingTemplate, *domain.ProviderError) {
	var t *domain.ParsingTemplate
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		t, err = s.repo.FindByBankEmail(ctx, email)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("template", "FindByBankEmail", err)
	}
	if t == nil {
		return nil, domain.NewNotFoundError("template", "FindByBankEmail",
			fmt.Errorf("no current template for bank email %s", email))
	}
	return t, nil
}

// FindCurrentIDsByBankEmails resolves many bank emails (already normalized
// by the caller) to their current template ID in one query. Used by sender
// discovery to flag a batch of candidates as "covered" without an N+1.
func (s *TemplateService) FindCurrentIDsByBankEmails(ctx context.Context, bankEmails []string) (map[string]string, *domain.ProviderError) {
	var ids map[string]string
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		ids, err = s.repo.FindCurrentIDsByBankEmails(ctx, bankEmails)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("template", "FindCurrentIDsByBankEmails", err)
	}
	return ids, nil
}

func (s *TemplateService) List(ctx context.Context, regionCode, cursor string, limit int, publishedOnly bool) ([]domain.ParsingTemplate, bool, *domain.ProviderError) {
	var items []domain.ParsingTemplate
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		items, err = s.repo.List(ctx, regionCode, cursor, limit, publishedOnly)
		return err
	})
	if err != nil {
		return nil, false, domain.NewInternalError("template", "List", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	return items, hasMore, nil
}

func (s *TemplateService) ListRegions(ctx context.Context) ([]domain.Region, *domain.ProviderError) {
	var regions []domain.Region
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		regions, err = s.repo.ListRegions(ctx)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("template", "ListRegions", err)
	}
	return regions, nil
}

func marshalRules(rules domain.ParsingRules) (json.RawMessage, *domain.ProviderError) {
	nilCount := 0
	for _, v := range rules.Variants {
		if v.Discriminator == nil {
			nilCount++
			continue
		}
		if _, err := regexp.Compile(*v.Discriminator); err != nil {
			return nil, domain.NewValidationError("template", "marshalRules", fmt.Sprintf("invalid discriminator regex for type %q: %v", v.Type, err), err)
		}
	}
	if nilCount > 1 {
		return nil, domain.NewValidationError("template", "marshalRules", "at most one nil-discriminator variant is allowed", nil)
	}

	b, err := json.Marshal(rules)
	if err != nil {
		return nil, domain.NewValidationError("template", "marshalRules", "invalid parsing rules", err)
	}
	return b, nil
}

func (s *TemplateService) Create(ctx context.Context, input CreateTemplateInput) (*domain.ParsingTemplate, *domain.ProviderError) {
	rulesJSON, provErr := marshalRules(input.Rules)
	if provErr != nil {
		return nil, provErr
	}
	t := domain.ParsingTemplate{
		ProviderName:       input.ProviderName,
		BankEmail:          domain.NormalizeBankEmail(input.BankEmail),
		CategoryDefault:    input.CategoryDefault,
		LogoURL:            input.LogoURL,
		ParsingRules:       rulesJSON,
		SourceSubmissionID: input.SourceSubmissionID,
		IsPublished:        input.IsPublished,
	}
	var created *domain.ParsingTemplate
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		created, err = s.repo.Create(ctx, t, input.Regions)
		return err
	})
	if err != nil {
		switch err {
		case template.ErrSenderTypeExists:
			return nil, domain.NewConflictError("template", "Create",
				"an active template already exists for this bank and transaction type", err)
		case template.ErrTemplateVersionExists:
			return nil, domain.NewConflictError("template", "Create",
				"a template version already exists for this bank email and transaction type", err)
		default:
			return nil, domain.NewInternalError("template", "Create", err)
		}
	}
	return created, nil
}

func (s *TemplateService) Update(ctx context.Context, id string, input UpdateTemplateInput) (*domain.ParsingTemplate, *domain.ProviderError) {
	rulesJSON, provErr := marshalRules(input.Rules)
	if provErr != nil {
		return nil, provErr
	}
	t := domain.ParsingTemplate{
		ProviderName:    input.ProviderName,
		CategoryDefault: input.CategoryDefault,
		LogoURL:         input.LogoURL,
		ParsingRules:    rulesJSON,
	}
	var updated *domain.ParsingTemplate
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		updated, err = s.repo.UpdateRules(ctx, id, t, input.Regions)
		return err
	})
	if err != nil {
		if err == template.ErrNotFound {
			return nil, domain.NewNotFoundError("template", "Update", err)
		}
		return nil, domain.NewInternalError("template", "Update", err)
	}
	return updated, nil
}

func (s *TemplateService) Delete(ctx context.Context, id string) *domain.ProviderError {
	err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.Delete(ctx, id)
	})
	if err != nil {
		if err == template.ErrNotFound {
			return domain.NewNotFoundError("template", "Delete", err)
		}
		if err == template.ErrInUse {
			return domain.NewConflictError("template", "Delete", "template is in use and cannot be deleted", err)
		}
		return domain.NewInternalError("template", "Delete", err)
	}
	return nil
}

func (s *TemplateService) DeleteByID(ctx context.Context, id string) *domain.ProviderError {
	err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.DeleteByID(ctx, id)
	})
	if err != nil {
		if err == template.ErrNotFound {
			return domain.NewNotFoundError("template", "DeleteByID", err)
		}
		if err == template.ErrInUse {
			return domain.NewConflictError("template", "DeleteByID", "template is in use and cannot be deleted", err)
		}
		return domain.NewInternalError("template", "DeleteByID", err)
	}
	return nil
}

// RevertVersion undoes a prior UpdateRules call: restores oldID as the
// current version and retires newID. Used when a downstream step after the
// version bump (e.g. marking a submission approved) failed, so the new
// version must not be left live for a change that was never actually approved.
func (s *TemplateService) RevertVersion(ctx context.Context, oldID, newID string) *domain.ProviderError {
	if err := rls.Do(ctx, func(ctx context.Context) error {
		return s.repo.RevertVersion(ctx, oldID, newID)
	}); err != nil {
		return domain.NewInternalError("template", "RevertVersion", err)
	}
	return nil
}

func (s *TemplateService) Publish(ctx context.Context, id string) (*domain.ParsingTemplate, bool, *domain.ProviderError) {
	var t *domain.ParsingTemplate
	var justPublished bool
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		t, justPublished, err = s.repo.Publish(ctx, id)
		return err
	})
	if err != nil {
		if err == template.ErrNotFound {
			return nil, false, domain.NewNotFoundError("template", "Publish", err)
		}
		return nil, false, domain.NewInternalError("template", "Publish", err)
	}
	return t, justPublished, nil
}

func (s *TemplateService) Test(ctx context.Context, id string, msg *domain.EmailMessage) (*domain.ExtractedTransaction, *domain.ProviderError) {
	tmpl, provErr := s.Get(ctx, id)
	if provErr != nil {
		return nil, provErr
	}

	if msg.ReceivedAt.IsZero() {
		msg.ReceivedAt = time.Now()
	}

	extracted, err := parser.Parse(msg, tmpl)
	if err != nil {
		return nil, domain.NewValidationError("template", "Test", err.Error(), err)
	}
	return extracted, nil
}
