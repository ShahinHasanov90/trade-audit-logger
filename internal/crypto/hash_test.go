package crypto

import (
	"testing"
	"time"

	"github.com/trade-audit-logger/internal/model"
)

func makeTestEvent(id string, prevHash string) model.AuditEvent {
	event := model.AuditEvent{
		ID:        id,
		Timestamp: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		EventType: model.EventScoringDecision,
		EntityID:  "test-entity",
		Action:    "score-computed",
		Details:   "risk score: 75",
		Actor:     "scoring-service",
		PrevHash:  prevHash,
	}
	event.Hash = ComputeHash(&event)
	return event
}

func TestComputeHashDeterministic(t *testing.T) {
	event := model.AuditEvent{
		ID:        "evt-1",
		Timestamp: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		EventType: model.EventScoringDecision,
		EntityID:  "entity-1",
		Action:    "test",
		Details:   "details",
		Actor:     "actor",
		PrevHash:  GenesisHash,
	}

	hash1 := ComputeHash(&event)
	hash2 := ComputeHash(&event)

	if hash1 != hash2 {
		t.Error("hash computation should be deterministic")
	}
	if len(hash1) != 64 {
		t.Errorf("expected 64-char hex hash, got length %d", len(hash1))
	}
}

func TestComputeHashSensitiveToChanges(t *testing.T) {
	event1 := model.AuditEvent{
		ID:        "evt-1",
		Timestamp: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		EventType: model.EventScoringDecision,
		EntityID:  "entity-1",
		Action:    "test",
		Details:   "details",
		Actor:     "actor",
		PrevHash:  GenesisHash,
	}

	event2 := event1
	event2.Details = "different-details"

	hash1 := ComputeHash(&event1)
	hash2 := ComputeHash(&event2)

	if hash1 == hash2 {
		t.Error("different event data should produce different hashes")
	}
}

func TestVerifyEventValid(t *testing.T) {
	event := makeTestEvent("evt-1", GenesisHash)
	if !VerifyEvent(&event) {
		t.Error("expected event to be valid")
	}
}

func TestVerifyEventTampered(t *testing.T) {
	event := makeTestEvent("evt-1", GenesisHash)
	event.Details = "tampered-details"

	if VerifyEvent(&event) {
		t.Error("expected tampered event to be invalid")
	}
}

func TestVerifyChainValid(t *testing.T) {
	event1 := makeTestEvent("evt-1", GenesisHash)

	event2 := model.AuditEvent{
		ID:        "evt-2",
		Timestamp: time.Date(2024, 1, 15, 10, 31, 0, 0, time.UTC),
		EventType: model.EventInspectionResult,
		EntityID:  "test-entity",
		Action:    "inspected",
		Details:   "passed",
		Actor:     "inspector",
		PrevHash:  event1.Hash,
	}
	event2.Hash = ComputeHash(&event2)

	events := []model.AuditEvent{event1, event2}
	result := VerifyChain(events)

	if !result.Valid {
		t.Errorf("expected valid chain, got error: %s", result.ErrorMessage)
	}
	if result.EntryCount != 2 {
		t.Errorf("expected 2 entries, got %d", result.EntryCount)
	}
}

func TestVerifyChainBroken(t *testing.T) {
	event1 := makeTestEvent("evt-1", GenesisHash)

	event2 := model.AuditEvent{
		ID:        "evt-2",
		Timestamp: time.Date(2024, 1, 15, 10, 31, 0, 0, time.UTC),
		EventType: model.EventInspectionResult,
		EntityID:  "test-entity",
		Action:    "inspected",
		Details:   "passed",
		Actor:     "inspector",
		PrevHash:  "wrong-hash-value",
	}
	event2.Hash = ComputeHash(&event2)

	events := []model.AuditEvent{event1, event2}
	result := VerifyChain(events)

	if result.Valid {
		t.Error("expected invalid chain due to broken link")
	}
	if result.ErrorAt != 1 {
		t.Errorf("expected error at index 1, got %d", result.ErrorAt)
	}
}

func TestVerifyEmptyChain(t *testing.T) {
	result := VerifyChain([]model.AuditEvent{})
	if !result.Valid {
		t.Error("empty chain should be valid")
	}
	if result.EntryCount != 0 {
		t.Errorf("expected 0 entries, got %d", result.EntryCount)
	}
}

func TestDetectTamperingNoTampering(t *testing.T) {
	event1 := makeTestEvent("evt-1", GenesisHash)

	event2 := model.AuditEvent{
		ID:        "evt-2",
		Timestamp: time.Date(2024, 1, 15, 10, 31, 0, 0, time.UTC),
		EventType: model.EventClearanceAction,
		EntityID:  "test-entity",
		Action:    "cleared",
		Details:   "approved",
		Actor:     "officer",
		PrevHash:  event1.Hash,
	}
	event2.Hash = ComputeHash(&event2)

	idx := DetectTampering([]model.AuditEvent{event1, event2})
	if idx != -1 {
		t.Errorf("expected -1 (no tampering), got %d", idx)
	}
}
