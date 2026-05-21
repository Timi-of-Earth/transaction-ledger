package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/domain"
	"github.com/Timi-Of-Earth/transaction-ledger/internal/service"
)

type AccountHandler struct {
	svc service.AccountService
}

func NewAccountHandler(svc service.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

// --- response types ---

type accountResponse struct {
	ID        uuid.UUID       `json:"id"`
	Name      string          `json:"name"`
	Currency  string          `json:"currency"`
	Balance   decimal.Decimal `json:"balance"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type entryResponse struct {
	ID            uuid.UUID       `json:"id"`
	TransactionID uuid.UUID       `json:"transactionId"`
	AccountID     uuid.UUID       `json:"accountId"`
	Direction     string          `json:"direction"`
	Amount        decimal.Decimal `json:"amount"`
	Currency      string          `json:"currency"`
	CreatedAt     time.Time       `json:"createdAt"`
}

type entriesPageResponse struct {
	Entries    []entryResponse `json:"entries"`
	NextCursor *string         `json:"nextCursor"`
}

// --- handlers ---

func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Currency string `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondBadRequest(w, "invalid request body")
		return
	}

	acc, err := h.svc.Create(r.Context(), service.CreateAccountParams{
		Name:     body.Name,
		Currency: body.Currency,
	})
	if err != nil {
		respondBadRequest(w, err.Error())
		return
	}

	respondCreated(w, toAccountResponse(acc))
}

func (h *AccountHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondBadRequest(w, "invalid account id")
		return
	}

	acc, err := h.svc.GetByID(r.Context(), id)
	if errors.Is(err, domain.ErrAccountNotFound) {
		respondNotFound(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Msg("AccountHandler.GetByID: service error")
		respondInternalError(w)
		return
	}

	respondOK(w, toAccountResponse(acc))
}

func (h *AccountHandler) Freeze(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondBadRequest(w, "invalid account id")
		return
	}

	err = h.svc.Freeze(r.Context(), id)
	if errors.Is(err, domain.ErrAccountNotFound) {
		respondNotFound(w, err.Error())
		return
	}
	if errors.Is(err, domain.ErrAccountClosed) {
		respondUnprocessable(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Msg("AccountHandler.Freeze: service error")
		respondInternalError(w)
		return
	}

	respondOK(w, map[string]string{"message": "account frozen"})
}

func (h *AccountHandler) ListEntries(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondBadRequest(w, "invalid account id")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var cursorTime *time.Time
	if c := r.URL.Query().Get("cursor"); c != "" {
		t, err := time.Parse(time.RFC3339Nano, c)
		if err != nil {
			respondBadRequest(w, "invalid cursor")
			return
		}
		cursorTime = &t
	}

	page, err := h.svc.ListEntries(r.Context(), service.ListEntriesParams{
		AccountID:  id,
		Limit:      limit,
		CursorTime: cursorTime,
	})
	if err != nil {
		log.Error().Err(err).Msg("AccountHandler.ListEntries: service error")
		respondInternalError(w)
		return
	}

	respondOK(w, toEntriesPageResponse(page))
}

// --- mapping ---

func toAccountResponse(a *domain.Account) accountResponse {
	return accountResponse{
		ID:        a.ID,
		Name:      a.Name,
		Currency:  a.Currency,
		Balance:   a.Balance,
		Status:    string(a.Status),
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}

func toEntryResponse(e domain.JournalEntry) entryResponse {
	return entryResponse{
		ID:            e.ID,
		TransactionID: e.TransactionID,
		AccountID:     e.AccountID,
		Direction:     string(e.Direction),
		Amount:        e.Amount,
		Currency:      e.Currency,
		CreatedAt:     e.CreatedAt,
	}
}

func toEntriesPageResponse(p *service.EntriesPage) entriesPageResponse {
	entries := make([]entryResponse, len(p.Entries))
	for i, e := range p.Entries {
		entries[i] = toEntryResponse(e)
	}
	var nextCursor *string
	if p.NextCursor != nil {
		s := p.NextCursor.Format(time.RFC3339Nano)
		nextCursor = &s
	}
	return entriesPageResponse{Entries: entries, NextCursor: nextCursor}
}
