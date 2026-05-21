package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Timi-Of-Earth/transaction-ledger/internal/handler"
)

func registerRoutes(
	accountH *handler.AccountHandler,
	transactionH *handler.TransactionHandler,
	healthH *handler.HealthHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RealIP)
	r.Use(handler.RequestID)
	r.Use(handler.Logger)
	r.Use(handler.Recoverer)

	r.Get("/health", healthH.Health)

	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", accountH.Create)
		r.Get("/{id}", accountH.GetByID)
		r.Post("/{id}/freeze", accountH.Freeze)
		r.Get("/{id}/entries", accountH.ListEntries)
	})

	r.Route("/transactions", func(r chi.Router) {
		r.Post("/", transactionH.Create)
		r.Get("/{id}", transactionH.GetByID)
	})

	return r
}
