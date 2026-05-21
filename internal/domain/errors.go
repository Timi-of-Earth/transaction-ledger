package domain

import "errors"

var (
	ErrAccountNotFound     = errors.New("account not found")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrAccountFrozen       = errors.New("account is frozen")
	ErrAccountClosed       = errors.New("account is closed")
	ErrCurrencyMismatch    = errors.New("entry currency does not match account currency")
	ErrDebitCreditMismatch = errors.New("sum of debits must equal sum of credits")
	ErrDuplicateReference  = errors.New("transaction reference already exists")
)
