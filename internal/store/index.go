package store

import (
	"sort"
	"time"

	"github.com/trade-audit-logger/internal/model"
)

// Index provides fast lookup of log entries by entity_id, event_type,
// and timestamp range.
type Index struct {
	byEntityID  map[string][]int
	byEventType map[model.EventType][]int
	timestamps  []indexedTimestamp
}

type indexedTimestamp struct {
	ts  time.Time
	idx int
}

// NewIndex creates a new empty index.
func NewIndex() *Index {
	return &Index{
		byEntityID:  make(map[string][]int),
		byEventType: make(map[model.EventType][]int),
		timestamps:  make([]indexedTimestamp, 0),
	}
}

// Add indexes a new event at the given position in the log.
func (ix *Index) Add(event model.AuditEvent, idx int) {
	ix.byEntityID[event.EntityID] = append(ix.byEntityID[event.EntityID], idx)
	ix.byEventType[event.EventType] = append(ix.byEventType[event.EventType], idx)
	ix.timestamps = append(ix.timestamps, indexedTimestamp{ts: event.Timestamp, idx: idx})
}

// ByEntityID returns indices of all events for a given entity ID.
func (ix *Index) ByEntityID(entityID string) []int {
	indices, ok := ix.byEntityID[entityID]
	if !ok {
		return nil
	}
	result := make([]int, len(indices))
	copy(result, indices)
	return result
}

// ByEventType returns indices of all events of a given type.
func (ix *Index) ByEventType(eventType model.EventType) []int {
	indices, ok := ix.byEventType[eventType]
	if !ok {
		return nil
	}
	result := make([]int, len(indices))
	copy(result, indices)
	return result
}

// ByTimeRange returns indices of all events within the given time range (inclusive).
func (ix *Index) ByTimeRange(start, end time.Time) []int {
	var results []int

	// Binary search for the start position.
	startIdx := sort.Search(len(ix.timestamps), func(i int) bool {
		return !ix.timestamps[i].ts.Before(start)
	})

	for i := startIdx; i < len(ix.timestamps); i++ {
		if ix.timestamps[i].ts.After(end) {
			break
		}
		results = append(results, ix.timestamps[i].idx)
	}

	return results
}

// EntityIDs returns all unique entity IDs in the index.
func (ix *Index) EntityIDs() []string {
	ids := make([]string, 0, len(ix.byEntityID))
	for id := range ix.byEntityID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// EventTypes returns all unique event types in the index.
func (ix *Index) EventTypes() []model.EventType {
	types := make([]model.EventType, 0, len(ix.byEventType))
	for t := range ix.byEventType {
		types = append(types, t)
	}
	return types
}
