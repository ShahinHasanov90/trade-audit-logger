package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/trade-audit-logger/internal/model"
	"github.com/trade-audit-logger/internal/store"
)

func TestWriteHandlerSuccess(t *testing.T) {
	logStore := store.NewLogStore()
	h := NewWriteHandler(logStore)

	body := `{"event_type":"SCORING_DECISION","entity_id":"ent-1","action":"score","details":"risk=80","actor":"svc-scoring"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rr.Code)
	}

	var event model.AuditEvent
	if err := json.NewDecoder(rr.Body).Decode(&event); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if event.EntityID != "ent-1" {
		t.Errorf("expected entity_id ent-1, got %s", event.EntityID)
	}
	if event.Hash == "" {
		t.Error("expected hash to be set")
	}
	if logStore.Len() != 1 {
		t.Errorf("expected 1 entry in store, got %d", logStore.Len())
	}
}

func TestWriteHandlerInvalidJSON(t *testing.T) {
	logStore := store.NewLogStore()
	h := NewWriteHandler(logStore)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString("not-json"))
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestWriteHandlerMissingFields(t *testing.T) {
	logStore := store.NewLogStore()
	h := NewWriteHandler(logStore)

	body := `{"event_type":"SCORING_DECISION"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestWriteHandlerInvalidEventType(t *testing.T) {
	logStore := store.NewLogStore()
	h := NewWriteHandler(logStore)

	body := `{"event_type":"INVALID_TYPE","entity_id":"ent-1","action":"score","details":"x","actor":"a"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestWriteHandlerMethodNotAllowed(t *testing.T) {
	logStore := store.NewLogStore()
	h := NewWriteHandler(logStore)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rr.Code)
	}
}
