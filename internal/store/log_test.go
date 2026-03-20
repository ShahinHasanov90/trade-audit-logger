package store

import (
	"sync"
	"testing"
	"time"

	"github.com/trade-audit-logger/internal/crypto"
	"github.com/trade-audit-logger/internal/model"
)

func newTestRequest(entityID string, eventType model.EventType) model.WriteRequest {
	return model.WriteRequest{
		EventType: eventType,
		EntityID:  entityID,
		Action:    "test-action",
		Details:   "test-details",
		Actor:     "test-actor",
	}
}

func TestAppendSingleEvent(t *testing.T) {
	store := NewLogStore()
	req := newTestRequest("entity-1", model.EventScoringDecision)

	event, err := store.Append(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if event.ID == "" {
		t.Error("expected event ID to be set")
	}
	if event.Hash == "" {
		t.Error("expected event hash to be set")
	}
	if event.PrevHash != crypto.GenesisHash {
		t.Errorf("expected genesis hash, got %s", event.PrevHash)
	}
	if event.EntityID != "entity-1" {
		t.Errorf("expected entity-1, got %s", event.EntityID)
	}
	if store.Len() != 1 {
		t.Errorf("expected length 1, got %d", store.Len())
	}
}

func TestAppendChainLinking(t *testing.T) {
	store := NewLogStore()

	event1, _ := store.Append(newTestRequest("entity-1", model.EventScoringDecision))
	event2, _ := store.Append(newTestRequest("entity-2", model.EventInspectionResult))
	event3, _ := store.Append(newTestRequest("entity-3", model.EventClearanceAction))

	if event2.PrevHash != event1.Hash {
		t.Error("event2 prev_hash should equal event1 hash")
	}
	if event3.PrevHash != event2.Hash {
		t.Error("event3 prev_hash should equal event2 hash")
	}
	if store.Len() != 3 {
		t.Errorf("expected length 3, got %d", store.Len())
	}
}

func TestGetEvent(t *testing.T) {
	store := NewLogStore()
	expected, _ := store.Append(newTestRequest("entity-1", model.EventScoringDecision))

	got, err := store.Get(0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != expected.ID {
		t.Errorf("expected ID %s, got %s", expected.ID, got.ID)
	}
}

func TestGetEventOutOfRange(t *testing.T) {
	store := NewLogStore()

	_, err := store.Get(0)
	if err == nil {
		t.Error("expected error for out of range index")
	}

	_, err = store.Get(-1)
	if err == nil {
		t.Error("expected error for negative index")
	}
}

func TestQueryByEntityID(t *testing.T) {
	store := NewLogStore()
	store.Append(newTestRequest("entity-1", model.EventScoringDecision))
	store.Append(newTestRequest("entity-2", model.EventInspectionResult))
	store.Append(newTestRequest("entity-1", model.EventClearanceAction))

	results := store.Query(model.QueryParams{EntityID: "entity-1"})
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
	for _, r := range results {
		if r.EntityID != "entity-1" {
			t.Errorf("expected entity-1, got %s", r.EntityID)
		}
	}
}

func TestQueryByEventType(t *testing.T) {
	store := NewLogStore()
	store.Append(newTestRequest("entity-1", model.EventScoringDecision))
	store.Append(newTestRequest("entity-2", model.EventInspectionResult))
	store.Append(newTestRequest("entity-3", model.EventScoringDecision))

	results := store.Query(model.QueryParams{EventType: model.EventScoringDecision})
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
}

func TestQueryByTimeRange(t *testing.T) {
	store := NewLogStore()
	store.Append(newTestRequest("entity-1", model.EventScoringDecision))
	time.Sleep(10 * time.Millisecond)

	midpoint := time.Now().UTC()
	time.Sleep(10 * time.Millisecond)

	store.Append(newTestRequest("entity-2", model.EventInspectionResult))

	end := time.Now().UTC().Add(time.Second)
	results := store.Query(model.QueryParams{Start: &midpoint, End: &end})
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestQueryAllEvents(t *testing.T) {
	store := NewLogStore()
	store.Append(newTestRequest("entity-1", model.EventScoringDecision))
	store.Append(newTestRequest("entity-2", model.EventInspectionResult))

	results := store.Query(model.QueryParams{})
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
}

func TestVerifyIntactChain(t *testing.T) {
	store := NewLogStore()
	store.Append(newTestRequest("entity-1", model.EventScoringDecision))
	store.Append(newTestRequest("entity-2", model.EventInspectionResult))
	store.Append(newTestRequest("entity-3", model.EventClearanceAction))

	result := store.Verify()
	if !result.Valid {
		t.Errorf("expected valid chain, got error: %s", result.ErrorMessage)
	}
	if result.EntryCount != 3 {
		t.Errorf("expected 3 entries, got %d", result.EntryCount)
	}
}

func TestConcurrentAppends(t *testing.T) {
	store := NewLogStore()
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			store.Append(newTestRequest("entity-concurrent", model.EventScoringDecision))
		}(i)
	}

	wg.Wait()

	if store.Len() != 50 {
		t.Errorf("expected 50 entries, got %d", store.Len())
	}

	result := store.Verify()
	if !result.Valid {
		t.Errorf("chain should be valid after concurrent appends: %s", result.ErrorMessage)
	}
}

func TestAllReturnsCopy(t *testing.T) {
	store := NewLogStore()
	store.Append(newTestRequest("entity-1", model.EventScoringDecision))

	all := store.All()
	if len(all) != 1 {
		t.Fatalf("expected 1 event, got %d", len(all))
	}

	// Modifying the copy should not affect the store.
	all[0].EntityID = "modified"
	original, _ := store.Get(0)
	if original.EntityID == "modified" {
		t.Error("All() should return a copy, not a reference to internal data")
	}
}
