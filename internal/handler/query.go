package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/trade-audit-logger/internal/model"
	"github.com/trade-audit-logger/internal/store"
)

// QueryHandler handles HTTP requests to query audit events.
type QueryHandler struct {
	Store *store.LogStore
}

// NewQueryHandler creates a new QueryHandler.
func NewQueryHandler(s *store.LogStore) *QueryHandler {
	return &QueryHandler{Store: s}
}

// ServeHTTP handles GET /api/v1/events and GET /api/v1/events/entity/{id}.
func (h *QueryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	params := model.QueryParams{}

	// Check if this is an entity-specific query from the URL path.
	path := r.URL.Path
	if strings.HasPrefix(path, "/api/v1/events/entity/") {
		entityID := strings.TrimPrefix(path, "/api/v1/events/entity/")
		if entityID == "" {
			http.Error(w, `{"error":"entity_id is required"}`, http.StatusBadRequest)
			return
		}
		params.EntityID = entityID
	}

	// Parse query parameters.
	q := r.URL.Query()

	if entityID := q.Get("entity_id"); entityID != "" {
		params.EntityID = entityID
	}
	if eventType := q.Get("event_type"); eventType != "" {
		params.EventType = model.EventType(eventType)
	}
	if startStr := q.Get("start"); startStr != "" {
		t, err := time.Parse(time.RFC3339, startStr)
		if err != nil {
			http.Error(w, `{"error":"invalid start time, use RFC 3339 format"}`, http.StatusBadRequest)
			return
		}
		params.Start = &t
	}
	if endStr := q.Get("end"); endStr != "" {
		t, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			http.Error(w, `{"error":"invalid end time, use RFC 3339 format"}`, http.StatusBadRequest)
			return
		}
		params.End = &t
	}

	events := h.Store.Query(params)
	if events == nil {
		events = []model.AuditEvent{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

// VerifyHandler handles GET /api/v1/verify.
type VerifyHandler struct {
	Store *store.LogStore
}

// NewVerifyHandler creates a new VerifyHandler.
func NewVerifyHandler(s *store.LogStore) *VerifyHandler {
	return &VerifyHandler{Store: s}
}

// ServeHTTP handles GET /api/v1/verify.
func (h *VerifyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	result := h.Store.Verify()

	w.Header().Set("Content-Type", "application/json")
	if !result.Valid {
		w.WriteHeader(http.StatusConflict)
	}
	json.NewEncoder(w).Encode(result)
}
