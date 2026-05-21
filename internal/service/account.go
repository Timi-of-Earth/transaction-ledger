package service

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/domain"
	"github.com/Timi-Of-Earth/transaction-ledger/internal/repository"
)

type CreateAccountParams struct {
	Name     string
	Currency string
}

type ListEntriesParams struct {
	AccountID  uuid.UUID
	Limit      int
	CursorTime *time.Time
}

type EntriesPage struct {
	Entries    []domain.JournalEntry
	NextCursor *time.Time
}

type AccountService interface {
	Create(ctx context.Context, params CreateAccountParams) (*domain.Account, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	Freeze(ctx context.Context, id uuid.UUID) error
	ListEntries(ctx context.Context, params ListEntriesParams) (*EntriesPage, error)
}

type accountService struct {
	store repository.Store
}

func NewAccountService(store repository.Store) AccountService {
	return &accountService{store: store}
}

func (s *accountService) Create(ctx context.Context, params CreateAccountParams) (*domain.Account, error) {
	if params.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if !isValidCurrency(params.Currency) {
		return nil, fmt.Errorf("currency must be a 3-letter ISO 4217 code")
	}
	return s.store.Accounts().Create(ctx, repository.CreateAccountParams{
		Name:     params.Name,
		Currency: params.Currency,
	})
}

func (s *accountService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	return s.store.Accounts().GetByID(ctx, id)
}

func (s *accountService) Freeze(ctx context.Context, id uuid.UUID) error {
	acc, err := s.store.Accounts().GetByID(ctx, id)
	if err != nil {
		return err
	}
	if acc.Status == domain.AccountStatusClosed {
		return domain.ErrAccountClosed
	}
	if acc.Status == domain.AccountStatusFrozen {
		return nil
	}
	return s.store.Accounts().UpdateStatus(ctx, id, domain.AccountStatusFrozen)
}

func (s *accountService) ListEntries(ctx context.Context, params ListEntriesParams) (*EntriesPage, error) {
	if params.Limit <= 0 || params.Limit > 100 {
		params.Limit = 20
	}

	// fetch one extra to know if a next page exists
	entries, err := s.store.Accounts().ListEntries(ctx, repository.ListEntriesParams{
		AccountID: params.AccountID,
		Limit:     params.Limit + 1,
		Before:    params.CursorTime,
	})
	if err != nil {
		return nil, err
	}

	var nextCursor *time.Time
	if len(entries) > params.Limit {
		entries = entries[:params.Limit]
		t := entries[len(entries)-1].CreatedAt
		nextCursor = &t
	}

	return &EntriesPage{Entries: entries, NextCursor: nextCursor}, nil
}

func isValidCurrency(c string) bool {
	if len(c) != 3 {
		return false
	}
	for _, r := range c {
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return true
}

func IsNotFound(err error) bool {
	return errors.Is(err, domain.ErrAccountNotFound) || errors.Is(err, domain.ErrTransactionNotFound)
}

var _ AccountService = (*accountService)(nil)
