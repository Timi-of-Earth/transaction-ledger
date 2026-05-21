package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

type Direction string

const (
	DirectionDebit  Direction = "debit"
	DirectionCredit Direction = "credit"
)

type Transaction struct {
	ID          uuid.UUID
	Reference   string
	Description string
	Status      TransactionStatus
	Entries     []JournalEntry
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type JournalEntry struct {
	ID            uuid.UUID
	TransactionID uuid.UUID
	AccountID     uuid.UUID
	Direction     Direction
	Amount        decimal.Decimal
	Currency      string
	CreatedAt     time.Time
}
