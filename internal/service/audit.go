package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/JiffyCRM/entity/internal/audit"
)

// AuditLogger abstracts the append-only audit sink used after mutations succeed.
type AuditLogger interface {
	// Append records one entry. Output: error when the sink is unavailable;
	// callers treat appends as best-effort and ignore failures.
	Append(ctx context.Context, entry audit.Entry) error
}

// auditAppend fires a best-effort asynchronous audit append in the background.
// It never blocks or fails the already-completed user action.
// Input: request context (detached so cancellation cannot drop the write,
// bounded by a 5s timeout) and the fully-built entry.
func (s *EntityService) auditAppend(ctx context.Context, entry audit.Entry) {
	if s.audit == nil {
		return
	}
	go func() {
		callCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := s.audit.Append(callCtx, entry); err != nil {
			s.logger.Warn("append audit log failed", "event_type", entry.EventType, "error", err)
		}
	}()
}

// entityAuditEntry builds an entry for an entity event.
// Input: actor, org, event type, entity ID, and the request's is_agentic flag.
// Output: the audit entry.
func entityAuditEntry(actorID, organizationID uuid.UUID, eventType string, entityID uuid.UUID, isAgentic bool) audit.Entry {
	return audit.Entry{
		OrganizationID: organizationID,
		ActorID:        actorID,
		EventType:      eventType,
		EntityIDs:      []uuid.UUID{entityID},
		IsAgentic:      isAgentic,
	}
}

// fieldAuditEntry builds an entry for a field event.
// Input: actor, org, event type, entity and field IDs, and the request's is_agentic flag.
// Output: the audit entry.
func fieldAuditEntry(actorID, organizationID uuid.UUID, eventType string, entityID, fieldID uuid.UUID, isAgentic bool) audit.Entry {
	return audit.Entry{
		OrganizationID: organizationID,
		ActorID:        actorID,
		EventType:      eventType,
		EntityIDs:      []uuid.UUID{entityID},
		FieldIDs:       []uuid.UUID{fieldID},
		IsAgentic:      isAgentic,
	}
}
