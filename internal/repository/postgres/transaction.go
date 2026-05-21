package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/domain"
	"github.com/Timi-Of-Earth/transaction-ledger/internal/repository"
)

type transactionRow struct {
	ID          uuid.UUID `db:"id"`
	Reference   string    `db:"reference"`
	Description string    `db:"description"`
	Status      string    `db:"status"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (r transactionRow) toDomain() *domain.Transaction {
	return &domain.Transaction{
		ID:          r.ID,
		Reference:   r.Reference,
		Description: r.Description,
		Status:      domain.TransactionStatus(r.Status),
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

type entryRow struct {
	ID            uuid.UUID       `db:"id"`
	TransactionID uuid.UUID       `db:"transaction_id"`
	AccountID     uuid.UUID       `db:"account_id"`
	Direction     string          `db:"direction"`
	Amount        decimal.Decimal `db:"amount"`
	Currency      string          `db:"currency"`
	CreatedAt     time.Time       `db:"created_at"`
}

func (r entryRow) toDomain() domain.JournalEntry {
	return domain.JournalEntry{
		ID:            r.ID,
		TransactionID: r.TransactionID,
		AccountID:     r.AccountID,
		Direction:     domain.Direction(r.Direction),
		Amount:        r.Amount,
		Currency:      r.Currency,
		CreatedAt:     r.CreatedAt,
	}
}

type transactionRepo struct {
	db dbtx
}

func (r *transactionRepo) Create(ctx context.Context, params repository.CreateTransactionParams) (*domain.Transaction, error) {
	var row transactionRow
	err := r.db.GetContext(ctx, &row, `
		INSERT INTO transactions (id, reference, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, 'completed', NOW(), NOW())
		RETURNING id, reference, description, status, created_at, updated_at`,
		uuid.New(), params.Reference, params.Description,
	)
	if err != nil {
		return nil, err
	}
	return row.toDomain(), nil
}

func (r *transactionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	var row transactionRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, reference, description, status, created_at, updated_at
		FROM transactions WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}
	txn := row.toDomain()
	entries, err := r.GetEntriesByTransaction(ctx, txn.ID)
	if err != nil {
		return nil, err
	}
	txn.Entries = entries
	return txn, nil
}

func (r *transactionRepo) GetByReference(ctx context.Context, reference string) (*domain.Transaction, error) {
	var row transactionRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, reference, description, status, created_at, updated_at
		FROM transactions WHERE reference = $1`, reference)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}
	txn := row.toDomain()
	entries, err := r.GetEntriesByTransaction(ctx, txn.ID)
	if err != nil {
		return nil, err
	}
	txn.Entries = entries
	return txn, nil
}

func (r *transactionRepo) CreateEntry(ctx context.Context, params repository.CreateEntryParams) (*domain.JournalEntry, error) {
	var row entryRow
	err := r.db.GetContext(ctx, &row, `
		INSERT INTO journal_entries (id, transaction_id, account_id, direction, amount, currency, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, transaction_id, account_id, direction, amount, currency, created_at`,
		uuid.New(), params.TransactionID, params.AccountID,
		string(params.Direction), params.Amount, params.Currency,
	)
	if err != nil {
		return nil, err
	}
	entry := row.toDomain()
	return &entry, nil
}

func (r *transactionRepo) GetEntriesByTransaction(ctx context.Context, transactionID uuid.UUID) ([]domain.JournalEntry, error) {
	var rows []entryRow
	err := r.db.SelectContext(ctx, &rows, `
		SELECT id, transaction_id, account_id, direction, amount, currency, created_at
		FROM journal_entries WHERE transaction_id = $1
		ORDER BY created_at ASC`, transactionID)
	if err != nil {
		return nil, err
	}
	entries := make([]domain.JournalEntry, len(rows))
	for i, row := range rows {
		entries[i] = row.toDomain()
	}
	return entries, nil
}
