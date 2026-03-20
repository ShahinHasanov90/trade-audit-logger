package model

import (
	"fmt"
	"time"
)

// EventType represents the type of audit event.
type EventType string

const (
	EventScoringDecision  EventType = "SCORING_DECISION"
	EventInspectionResult EventType = "INSPECTION_RESULT"
	EventClearanceAction  EventType = "CLEARANCE_ACTION"
	EventDeclarationFiled EventType = "DECLARATION_FILED"
	EventAmendment        EventType = "AMENDMENT"
	EventPenaltyIssued    EventType = "PENALTY_ISSUED"
	EventReviewCompleted  EventType = "REVIEW_COMPLETED"
)

// ValidEventTypes contains all valid event types.
var ValidEventTypes = map[EventType]bool{
	EventScoringDecision:  true,
	EventInspectionResult: true,
	EventClearanceAction:  true,
	EventDeclarationFiled: true,
	EventAmendment:        true,
	EventPenaltyIssued:    true,
	EventReviewCompleted:  true,
}

// AuditEvent represents a single immutable audit log entry.
type AuditEvent struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	EventType EventType `json:"event_type"`
	EntityID  string    `json:"entity_id"`
	Action    string    `json:"action"`
	Details   string    `json:"details"`
	Actor     string    `json:"actor"`
	PrevHash  string    `json:"prev_hash"`
	Hash      string    `json:"hash"`
}

// WriteRequest is the payload for creating a new audit event.
type WriteRequest struct {
	EventType EventType `json:"event_type"`
	EntityID  string    `json:"entity_id"`
	Action    string    `json:"action"`
	Details   string    `json:"details"`
	Actor     string    `json:"actor"`
}

// Validate checks that the write request has all required fields.
func (r *WriteRequest) Validate() error {
	if r.EventType == "" {
		return fmt.Errorf("event_type is required")
	}
	if !ValidEventTypes[r.EventType] {
		return fmt.Errorf("invalid event_type: %s", r.EventType)
	}
	if r.EntityID == "" {
		return fmt.Errorf("entity_id is required")
	}
	if r.Action == "" {
		return fmt.Errorf("action is required")
	}
	if r.Actor == "" {
		return fmt.Errorf("actor is required")
	}
	return nil
}

// QueryParams holds the parameters for querying audit events.
type QueryParams struct {
	EntityID  string
	EventType EventType
	Start     *time.Time
	End       *time.Time
}

// VerifyResult represents the result of a chain integrity verification.
type VerifyResult struct {
	Valid        bool   `json:"valid"`
	EntryCount   int    `json:"entry_count"`
	ErrorAt      int    `json:"error_at,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}
