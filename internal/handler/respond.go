package handler

import (
	"encoding/json"
	"net/http"
)

type errorResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func respondOK(w http.ResponseWriter, data any) {
	respond(w, http.StatusOK, map[string]any{"status": 200, "data": data})
}

func respondCreated(w http.ResponseWriter, data any) {
	respond(w, http.StatusCreated, map[string]any{"status": 201, "data": data})
}

func respondBadRequest(w http.ResponseWriter, message string) {
	respond(w, http.StatusBadRequest, errorResponse{Status: 400, Message: message})
}

func respondNotFound(w http.ResponseWriter, message string) {
	respond(w, http.StatusNotFound, errorResponse{Status: 404, Message: message})
}

func respondConflict(w http.ResponseWriter, message string) {
	respond(w, http.StatusConflict, errorResponse{Status: 409, Message: message})
}

func respondUnprocessable(w http.ResponseWriter, message string) {
	respond(w, http.StatusUnprocessableEntity, errorResponse{Status: 422, Message: message})
}

func respondInternalError(w http.ResponseWriter) {
	respond(w, http.StatusInternalServerError, errorResponse{Status: 500, Message: "internal server error"})
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
