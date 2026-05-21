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

type accountRow struct {
	ID        uuid.UUID       `db:"id"`
	Name      string          `db:"name"`
	Currency  string          `db:"currency"`
	Balance   decimal.Decimal `db:"balance"`
	Status    string          `db:"status"`
	CreatedAt time.Time       `db:"created_at"`
	UpdatedAt time.Time       `db:"updated_at"`
}

func (r accountRow) toDomain() *domain.Account {
	return &domain.Account{
		ID:        r.ID,
		Name:      r.Name,
		Currency:  r.Currency,
		Balance:   r.Balance,
		Status:    domain.AccountStatus(r.Status),
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

type accountRepo struct {
	db dbtx
}

func (r *accountRepo) Create(ctx context.Context, params repository.CreateAccountParams) (*domain.Account, error) {
	var row accountRow
	err := r.db.GetContext(ctx, &row, `
		INSERT INTO accounts (id, name, currency, balance, status, created_at, updated_at)
		VALUES ($1, $2, $3, 0, 'active', NOW(), NOW())
		RETURNING id, name, currency, balance, status, created_at, updated_at`,
		uuid.New(), params.Name, params.Currency,
	)
	if err != nil {
		return nil, err
	}
	return row.toDomain(), nil
}

func (r *accountRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	var row accountRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, name, currency, balance, status, created_at, updated_at
		FROM accounts WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	return row.toDomain(), nil
}

func (r *accountRepo) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	var row accountRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, name, currency, balance, status, created_at, updated_at
		FROM accounts WHERE id = $1 FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	return row.toDomain(), nil
}

func (r *accountRepo) UpdateBalance(ctx context.Context, id uuid.UUID, balance decimal.Decimal) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE accounts SET balance = $1, updated_at = NOW() WHERE id = $2`,
		balance, id,
	)
	return err
}

func (r *accountRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.AccountStatus) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE accounts SET status = $1, updated_at = NOW() WHERE id = $2`,
		string(status), id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrAccountNotFound
	}
	return nil
}

func (r *accountRepo) ListEntries(ctx context.Context, params repository.ListEntriesParams) ([]domain.JournalEntry, error) {
	var rows []entryRow
	var err error

	if params.Before != nil {
		err = r.db.SelectContext(ctx, &rows, `
			SELECT id, transaction_id, account_id, direction, amount, currency, created_at
			FROM journal_entries
			WHERE account_id = $1 AND created_at < $2
			ORDER BY created_at DESC
			LIMIT $3`,
			params.AccountID, params.Before, params.Limit,
		)
	} else {
		err = r.db.SelectContext(ctx, &rows, `
			SELECT id, transaction_id, account_id, direction, amount, currency, created_at
			FROM journal_entries
			WHERE account_id = $1
			ORDER BY created_at DESC
			LIMIT $2`,
			params.AccountID, params.Limit,
		)
	}
	if err != nil {
		return nil, err
	}

	entries := make([]domain.JournalEntry, len(rows))
	for i, row := range rows {
		entries[i] = row.toDomain()
	}
	return entries, nil
}
