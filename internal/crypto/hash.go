package crypto

import (
	"crypto/sha256"
	"fmt"

	"github.com/trade-audit-logger/internal/model"
)

// GenesisHash is the hash used as prev_hash for the first entry in the chain.
const GenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

// ComputeHash calculates the SHA-256 hash of an audit event.
// The hash is computed over the concatenation of all fields except the hash itself.
func ComputeHash(event *model.AuditEvent) string {
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s",
		event.ID,
		event.Timestamp.UTC().Format("2006-01-02T15:04:05.000000000Z"),
		event.EventType,
		event.EntityID,
		event.Action,
		event.Details,
		event.Actor,
		event.PrevHash,
	)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash)
}

// VerifyEvent checks that the event's hash matches the computed hash.
func VerifyEvent(event *model.AuditEvent) bool {
	return event.Hash == ComputeHash(event)
}

// VerifyChain verifies the integrity of a sequence of audit events.
// It checks that each event's hash is correct and that prev_hash links
// form an unbroken chain.
func VerifyChain(events []model.AuditEvent) model.VerifyResult {
	if len(events) == 0 {
		return model.VerifyResult{Valid: true, EntryCount: 0}
	}

	for i, event := range events {
		// Verify the hash of each entry.
		if !VerifyEvent(&event) {
			return model.VerifyResult{
				Valid:        false,
				EntryCount:   len(events),
				ErrorAt:      i,
				ErrorMessage: fmt.Sprintf("hash mismatch at entry %d (id=%s)", i, event.ID),
			}
		}

		// Verify the chain link.
		if i == 0 {
			if event.PrevHash != GenesisHash {
				return model.VerifyResult{
					Valid:        false,
					EntryCount:   len(events),
					ErrorAt:      i,
					ErrorMessage: fmt.Sprintf("first entry prev_hash is not genesis hash (id=%s)", event.ID),
				}
			}
		} else {
			if event.PrevHash != events[i-1].Hash {
				return model.VerifyResult{
					Valid:        false,
					EntryCount:   len(events),
					ErrorAt:      i,
					ErrorMessage: fmt.Sprintf("chain broken at entry %d: prev_hash does not match previous entry hash (id=%s)", i, event.ID),
				}
			}
		}
	}

	return model.VerifyResult{Valid: true, EntryCount: len(events)}
}

// DetectTampering checks if any entry in the chain has been tampered with.
// Returns the index of the first tampered entry, or -1 if the chain is valid.
func DetectTampering(events []model.AuditEvent) int {
	result := VerifyChain(events)
	if result.Valid {
		return -1
	}
	return result.ErrorAt
}
