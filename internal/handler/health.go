package handler

import (
	"context"
	"net/http"
)

type HealthHandler struct {
	ping    func(ctx context.Context) error
	version string
}

func NewHealthHandler(ping func(ctx context.Context) error, version string) *HealthHandler {
	return &HealthHandler{ping: ping, version: version}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	if err := h.ping(r.Context()); err != nil {
		dbStatus = "error"
	}

	status := "ok"
	if dbStatus != "ok" {
		status = "degraded"
	}

	respondOK(w, map[string]string{
		"status":  status,
		"db":      dbStatus,
		"version": h.version,
	})
}
