package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/domain"
	"github.com/Timi-Of-Earth/transaction-ledger/internal/repository"
)

type EntryInput struct {
	AccountID uuid.UUID
	Direction domain.Direction
	Amount    decimal.Decimal
	Currency  string
}

type CreateTransactionParams struct {
	Reference   string
	Description string
	Entries     []EntryInput
}

type TransactionService interface {
	Create(ctx context.Context, params CreateTransactionParams) (*domain.Transaction, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
}

type transactionService struct {
	store repository.Store
}

func NewTransactionService(store repository.Store) TransactionService {
	return &transactionService{store: store}
}

func (s *transactionService) Create(ctx context.Context, params CreateTransactionParams) (*domain.Transaction, error) {
	if err := validateEntries(params.Entries); err != nil {
		return nil, err
	}

	// idempotency: return existing transaction if reference already exists
	existing, err := s.store.Transactions().GetByReference(ctx, params.Reference)
	if err != nil && !errors.Is(err, domain.ErrTransactionNotFound) {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	var result *domain.Transaction

	err = s.store.Transact(ctx, func(tx repository.Store) error {
		// lock all involved accounts in a consistent order to prevent deadlocks
		accountIDs := uniqueAccountIDs(params.Entries)
		accounts := make(map[uuid.UUID]*domain.Account, len(accountIDs))
		for _, id := range accountIDs {
			acc, err := tx.Accounts().GetByIDForUpdate(ctx, id)
			if err != nil {
				return err
			}
			if acc.Status == domain.AccountStatusFrozen {
				return domain.ErrAccountFrozen
			}
			if acc.Status == domain.AccountStatusClosed {
				return domain.ErrAccountClosed
			}
			accounts[id] = acc
		}

		// validate currencies and funds with the lock held
		for _, e := range params.Entries {
			acc := accounts[e.AccountID]
			if acc.Currency != e.Currency {
				return fmt.Errorf("%w: account %s is %s", domain.ErrCurrencyMismatch, e.AccountID, acc.Currency)
			}
			if e.Direction == domain.DirectionDebit && acc.Balance.LessThan(e.Amount) {
				return domain.ErrInsufficientFunds
			}
		}

		txn, err := tx.Transactions().Create(ctx, repository.CreateTransactionParams{
			Reference:   params.Reference,
			Description: params.Description,
		})
		if err != nil {
			return err
		}

		for _, e := range params.Entries {
			_, err := tx.Transactions().CreateEntry(ctx, repository.CreateEntryParams{
				TransactionID: txn.ID,
				AccountID:     e.AccountID,
				Direction:     e.Direction,
				Amount:        e.Amount,
				Currency:      e.Currency,
			})
			if err != nil {
				return err
			}

			acc := accounts[e.AccountID]
			var newBalance decimal.Decimal
			if e.Direction == domain.DirectionDebit {
				newBalance = acc.Balance.Sub(e.Amount)
			} else {
				newBalance = acc.Balance.Add(e.Amount)
			}
			if err := tx.Accounts().UpdateBalance(ctx, e.AccountID, newBalance); err != nil {
				return err
			}
			accounts[e.AccountID].Balance = newBalance
		}

		txn.Entries, err = tx.Transactions().GetEntriesByTransaction(ctx, txn.ID)
		if err != nil {
			return err
		}
		result = txn
		return nil
	})

	return result, err
}

func (s *transactionService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	return s.store.Transactions().GetByID(ctx, id)
}

func validateEntries(entries []EntryInput) error {
	if len(entries) < 2 {
		return fmt.Errorf("transaction must have at least two entries")
	}

	var debits, credits decimal.Decimal
	for _, e := range entries {
		if e.Amount.LessThanOrEqual(decimal.Zero) {
			return fmt.Errorf("entry amount must be positive")
		}
		if e.Direction == domain.DirectionDebit {
			debits = debits.Add(e.Amount)
		} else {
			credits = credits.Add(e.Amount)
		}
	}

	if !debits.Equal(credits) {
		return domain.ErrDebitCreditMismatch
	}
	return nil
}

func uniqueAccountIDs(entries []EntryInput) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{})
	var ids []uuid.UUID
	for _, e := range entries {
		if _, ok := seen[e.AccountID]; !ok {
			seen[e.AccountID] = struct{}{}
			ids = append(ids, e.AccountID)
		}
	}
	return ids
}

var _ TransactionService = (*transactionService)(nil)
