package handler

import (
	"encoding/json"
	"net/http"

	"github.com/trade-audit-logger/internal/model"
	"github.com/trade-audit-logger/internal/store"
)

// WriteHandler handles HTTP requests to append audit events.
type WriteHandler struct {
	Store *store.LogStore
}

// NewWriteHandler creates a new WriteHandler.
func NewWriteHandler(s *store.LogStore) *WriteHandler {
	return &WriteHandler{Store: s}
}

// ServeHTTP handles POST /api/v1/events.
func (h *WriteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req model.WriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	event, err := h.Store.Append(req)
	if err != nil {
		http.Error(w, `{"error":"failed to append event"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(event)
}
