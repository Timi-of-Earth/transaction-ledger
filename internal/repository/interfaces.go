package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/domain"
)

// --- account ---

type CreateAccountParams struct {
	Name     string
	Currency string
}

type ListEntriesParams struct {
	AccountID uuid.UUID
	Limit     int
	Before    *time.Time
}

type AccountRepository interface {
	Create(ctx context.Context, params CreateAccountParams) (*domain.Account, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	UpdateBalance(ctx context.Context, id uuid.UUID, balance decimal.Decimal) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.AccountStatus) error
	ListEntries(ctx context.Context, params ListEntriesParams) ([]domain.JournalEntry, error)
}

// --- transaction ---

type CreateTransactionParams struct {
	Reference   string
	Description string
}

type CreateEntryParams struct {
	TransactionID uuid.UUID
	AccountID     uuid.UUID
	Direction     domain.Direction
	Amount        decimal.Decimal
	Currency      string
}

type TransactionRepository interface {
	Create(ctx context.Context, params CreateTransactionParams) (*domain.Transaction, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetByReference(ctx context.Context, reference string) (*domain.Transaction, error)
	CreateEntry(ctx context.Context, params CreateEntryParams) (*domain.JournalEntry, error)
	GetEntriesByTransaction(ctx context.Context, transactionID uuid.UUID) ([]domain.JournalEntry, error)
}

// --- store ---

type Store interface {
	Accounts() AccountRepository
	Transactions() TransactionRepository
	Transact(ctx context.Context, fn func(Store) error) error
}
