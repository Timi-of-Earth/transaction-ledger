package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/domain"
	"github.com/Timi-Of-Earth/transaction-ledger/internal/service"
)

type TransactionHandler struct {
	svc service.TransactionService
}

func NewTransactionHandler(svc service.TransactionService) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

// --- response types ---

type transactionResponse struct {
	ID          uuid.UUID       `json:"id"`
	Reference   string          `json:"reference"`
	Description string          `json:"description"`
	Status      string          `json:"status"`
	Entries     []entryResponse `json:"entries"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

// --- handlers ---

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Reference   string `json:"reference"`
		Description string `json:"description"`
		Entries     []struct {
			AccountID uuid.UUID       `json:"account_id"`
			Direction string          `json:"direction"`
			Amount    decimal.Decimal `json:"amount"`
			Currency  string          `json:"currency"`
		} `json:"entries"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondBadRequest(w, "invalid request body")
		return
	}

	if body.Reference == "" {
		respondBadRequest(w, "reference is required")
		return
	}

	entries := make([]service.EntryInput, len(body.Entries))
	for i, e := range body.Entries {
		entries[i] = service.EntryInput{
			AccountID: e.AccountID,
			Direction: domain.Direction(e.Direction),
			Amount:    e.Amount,
			Currency:  e.Currency,
		}
	}

	txn, err := h.svc.Create(r.Context(), service.CreateTransactionParams{
		Reference:   body.Reference,
		Description: body.Description,
		Entries:     entries,
	})
	if errors.Is(err, domain.ErrDebitCreditMismatch) ||
		errors.Is(err, domain.ErrCurrencyMismatch) ||
		errors.Is(err, domain.ErrAccountFrozen) ||
		errors.Is(err, domain.ErrAccountClosed) {
		respondUnprocessable(w, err.Error())
		return
	}
	if errors.Is(err, domain.ErrAccountNotFound) {
		respondNotFound(w, err.Error())
		return
	}
	if errors.Is(err, domain.ErrInsufficientFunds) {
		respondUnprocessable(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Msg("TransactionHandler.Create: service error")
		respondInternalError(w)
		return
	}

	respondCreated(w, toTransactionResponse(txn))
}

func (h *TransactionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondBadRequest(w, "invalid transaction id")
		return
	}

	txn, err := h.svc.GetByID(r.Context(), id)
	if errors.Is(err, domain.ErrTransactionNotFound) {
		respondNotFound(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Msg("TransactionHandler.GetByID: service error")
		respondInternalError(w)
		return
	}

	respondOK(w, toTransactionResponse(txn))
}

// --- mapping ---

func toTransactionResponse(t *domain.Transaction) transactionResponse {
	entries := make([]entryResponse, len(t.Entries))
	for i, e := range t.Entries {
		entries[i] = toEntryResponse(e)
	}
	return transactionResponse{
		ID:          t.ID,
		Reference:   t.Reference,
		Description: t.Description,
		Status:      string(t.Status),
		Entries:     entries,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}
