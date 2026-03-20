package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/trade-audit-logger/internal/model"
	"github.com/trade-audit-logger/internal/store"
)

// ExportHandler handles HTTP requests to export audit events for compliance reporting.
type ExportHandler struct {
	Store *store.LogStore
}

// NewExportHandler creates a new ExportHandler.
func NewExportHandler(s *store.LogStore) *ExportHandler {
	return &ExportHandler{Store: s}
}

// ServeHTTP handles GET /api/v1/export.
func (h *ExportHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Parse optional filters.
	params := model.QueryParams{}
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
			http.Error(w, `{"error":"invalid start time"}`, http.StatusBadRequest)
			return
		}
		params.Start = &t
	}
	if endStr := q.Get("end"); endStr != "" {
		t, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			http.Error(w, `{"error":"invalid end time"}`, http.StatusBadRequest)
			return
		}
		params.End = &t
	}

	events := h.Store.Query(params)
	if events == nil {
		events = []model.AuditEvent{}
	}

	format := q.Get("format")
	switch format {
	case "csv":
		h.exportCSV(w, events)
	default:
		h.exportJSON(w, events)
	}
}

func (h *ExportHandler) exportJSON(w http.ResponseWriter, events []model.AuditEvent) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=audit_export.json")

	export := map[string]interface{}{
		"exported_at": time.Now().UTC().Format(time.RFC3339),
		"count":       len(events),
		"events":      events,
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(export)
}

func (h *ExportHandler) exportCSV(w http.ResponseWriter, events []model.AuditEvent) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=audit_export.csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Header row.
	header := []string{"id", "timestamp", "event_type", "entity_id", "action", "details", "actor", "prev_hash", "hash"}
	if err := writer.Write(header); err != nil {
		http.Error(w, `{"error":"failed to write CSV header"}`, http.StatusInternalServerError)
		return
	}

	// Data rows.
	for _, event := range events {
		row := []string{
			event.ID,
			event.Timestamp.UTC().Format(time.RFC3339Nano),
			string(event.EventType),
			event.EntityID,
			event.Action,
			event.Details,
			event.Actor,
			event.PrevHash,
			event.Hash,
		}
		if err := writer.Write(row); err != nil {
			fmt.Fprintf(w, "error writing row: %v", err)
			return
		}
	}
}
