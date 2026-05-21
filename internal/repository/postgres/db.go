package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/repository"
)

// dbtx is satisfied by both *sqlx.DB and *sqlx.Tx, letting repos work
// inside or outside a transaction without changing their implementation.
type dbtx interface {
	GetContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	SelectContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryRowxContext(ctx context.Context, query string, args ...interface{}) *sqlx.Row
}

type store struct {
	db   *sqlx.DB
	accs *accountRepo
	txns *transactionRepo
}

func Connect(databaseURL string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	return db, nil
}

func NewStore(db *sqlx.DB) repository.Store {
	return &store{
		db:   db,
		accs: &accountRepo{db: db},
		txns: &transactionRepo{db: db},
	}
}

func (s *store) Accounts() repository.AccountRepository {
	return s.accs
}

func (s *store) Transactions() repository.TransactionRepository {
	return s.txns
}

func (s *store) Transact(ctx context.Context, fn func(repository.Store) error) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	txStore := &store{
		db:   s.db,
		accs: &accountRepo{db: tx},
		txns: &transactionRepo{db: tx},
	}

	if err := fn(txStore); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}
