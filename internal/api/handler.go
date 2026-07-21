// Package api holds HTTP handlers: decode the request, call a usecase, encode
// the response. It contains ZERO business logic.
package api

import (
	"encoding/json"
	"net/http"

	"gestion-client/internal/service"
)

// Handler adapts HTTP requests to the service usecases.
type Handler struct {
	svc *service.Service
}

// NewHandler wires the handler to its usecase dependency.
func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// ListenAndServe registers routes and starts the HTTP server.
func (h *Handler) ListenAndServe(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/clients/search", h.searchClients)
	mux.HandleFunc("/clients", h.listClients)
	return http.ListenAndServe(addr, mux)
}

func (h *Handler) listClients(w http.ResponseWriter, _ *http.Request) {
	clients, err := h.svc.ListClients()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(clients)
}

func (h *Handler) searchClients(w http.ResponseWriter, r *http.Request) {
	clients, err := h.svc.SearchClientsByName(r.URL.Query().Get("q"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(clients)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
