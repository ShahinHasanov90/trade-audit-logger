package store

import (
	"fmt"
	"sync"
	"time"

	"github.com/trade-audit-logger/internal/crypto"
	"github.com/trade-audit-logger/internal/model"
)

// LogStore is an append-only, hash-chained audit log store.
// All operations are thread-safe.
type LogStore struct {
	mu      sync.RWMutex
	entries []model.AuditEvent
	index   *Index
	counter uint64
}

// NewLogStore creates a new empty log store.
func NewLogStore() *LogStore {
	return &LogStore{
		entries: make([]model.AuditEvent, 0),
		index:   NewIndex(),
		counter: 0,
	}
}

// Append adds a new audit event to the log. The event's ID, timestamp,
// prev_hash, and hash are set automatically. Returns the completed event.
func (s *LogStore) Append(req model.WriteRequest) (model.AuditEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counter++

	prevHash := crypto.GenesisHash
	if len(s.entries) > 0 {
		prevHash = s.entries[len(s.entries)-1].Hash
	}

	event := model.AuditEvent{
		ID:        fmt.Sprintf("evt-%d-%d", time.Now().UnixNano(), s.counter),
		Timestamp: time.Now().UTC(),
		EventType: req.EventType,
		EntityID:  req.EntityID,
		Action:    req.Action,
		Details:   req.Details,
		Actor:     req.Actor,
		PrevHash:  prevHash,
	}

	event.Hash = crypto.ComputeHash(&event)

	s.entries = append(s.entries, event)
	s.index.Add(event, len(s.entries)-1)

	return event, nil
}

// Get returns the audit event at the given index.
func (s *LogStore) Get(idx int) (model.AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if idx < 0 || idx >= len(s.entries) {
		return model.AuditEvent{}, fmt.Errorf("index out of range: %d", idx)
	}
	return s.entries[idx], nil
}

// Len returns the number of entries in the log.
func (s *LogStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entries)
}

// All returns a copy of all entries in the log.
func (s *LogStore) All() []model.AuditEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]model.AuditEvent, len(s.entries))
	copy(result, s.entries)
	return result
}

// Query returns events matching the given query parameters.
func (s *LogStore) Query(params model.QueryParams) []model.AuditEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var candidates []int

	// Use index for targeted lookups when possible.
	if params.EntityID != "" {
		candidates = s.index.ByEntityID(params.EntityID)
	} else if params.EventType != "" {
		candidates = s.index.ByEventType(params.EventType)
	} else {
		// Full scan.
		candidates = make([]int, len(s.entries))
		for i := range s.entries {
			candidates[i] = i
		}
	}

	var results []model.AuditEvent
	for _, idx := range candidates {
		if idx < 0 || idx >= len(s.entries) {
			continue
		}
		event := s.entries[idx]

		// Apply filters.
		if params.EntityID != "" && event.EntityID != params.EntityID {
			continue
		}
		if params.EventType != "" && event.EventType != params.EventType {
			continue
		}
		if params.Start != nil && event.Timestamp.Before(*params.Start) {
			continue
		}
		if params.End != nil && event.Timestamp.After(*params.End) {
			continue
		}

		results = append(results, event)
	}

	return results
}

// Verify checks the integrity of the entire hash chain.
func (s *LogStore) Verify() model.VerifyResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return crypto.VerifyChain(s.entries)
}
