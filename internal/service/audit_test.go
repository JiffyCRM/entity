package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	entityv1 "github.com/JiffyCRM/entity/api/entity/v1"
	"github.com/JiffyCRM/entity/internal/audit"
	"github.com/JiffyCRM/entity/internal/store"
)

// fakeAudit is a thread-safe stub AuditLogger capturing appended entries.
type fakeAudit struct {
	mu       sync.Mutex
	entries  []audit.Entry
	attempts int
	err      error
}

// Append records the entry (or returns the programmed error).
func (f *fakeAudit) Append(_ context.Context, entry audit.Entry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.attempts++
	if f.err != nil {
		return f.err
	}
	f.entries = append(f.entries, entry)
	return nil
}

// snapshot returns a copy of captured entries and the attempt count.
func (f *fakeAudit) snapshot() ([]audit.Entry, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]audit.Entry, len(f.entries))
	copy(out, f.entries)
	return out, f.attempts
}

// waitForEntries polls until want entries were appended or the deadline hits.
func waitForEntries(t *testing.T, fake *fakeAudit, want int) []audit.Entry {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		entries, _ := fake.snapshot()
		if len(entries) >= want {
			return entries
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d audit entries, got %d", want, len(entries))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestAuditCreateEntityAgentic(t *testing.T) {
	// The agent service sets is_agentic on the RPC request; the UI omits it.
	orgID, userID := uuid.New(), uuid.New()
	fake := &fakeStore{
		createEntityFn: func(_ context.Context, input store.CreateEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{ID: input.ID, OrganizationID: orgID, Name: input.Name}, nil
		},
	}
	auditFake := &fakeAudit{}
	svc := New(fake, &fakePermClient{}, auditFake, testLogger())

	if _, err := svc.CreateEntity(contextForUser(t, userID), &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
		IsAgentic:      true,
	}); err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}
	entries := waitForEntries(t, auditFake, 1)
	if !entries[0].IsAgentic {
		t.Fatal("is_agentic = false, want true for agent-originated call")
	}
}

func TestAuditCreateEntity(t *testing.T) {
	orgID, userID := uuid.New(), uuid.New()
	fake := &fakeStore{
		createEntityFn: func(_ context.Context, input store.CreateEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{ID: input.ID, OrganizationID: orgID, Name: input.Name}, nil
		},
	}
	auditFake := &fakeAudit{}
	svc := New(fake, &fakePermClient{}, auditFake, testLogger())

	resp, err := svc.CreateEntity(contextForUser(t, userID), &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}

	entries := waitForEntries(t, auditFake, 1)
	entry := entries[0]
	if entry.EventType != audit.EventCreateEntity {
		t.Fatalf("event_type = %q, want %q", entry.EventType, audit.EventCreateEntity)
	}
	if entry.ActorID != userID || entry.OrganizationID != orgID {
		t.Fatalf("actor/org = %s/%s, want %s/%s", entry.ActorID, entry.OrganizationID, userID, orgID)
	}
	if len(entry.EntityIDs) != 1 || entry.EntityIDs[0].String() != resp.GetEntity().GetId() {
		t.Fatalf("entity_ids = %v, want created entity %s", entry.EntityIDs, resp.GetEntity().GetId())
	}
	if entry.IsAgentic {
		t.Fatal("is_agentic = true, want false until agent propagation")
	}
}

func TestAuditCreateAndDeleteField(t *testing.T) {
	orgID, userID, entityID := uuid.New(), uuid.New(), uuid.New()
	fieldID := uuid.New()

	fake := &fakeStore{
		createFieldFn: func(_ context.Context, input store.CreateFieldInput) (store.FieldDefinition, error) {
			return store.FieldDefinition{ID: input.ID, EntityID: entityID, OrganizationID: orgID, Name: input.Name}, nil
		},
		getFieldFn: func(_ context.Context, input store.GetFieldInput) (store.FieldDefinition, error) {
			return store.FieldDefinition{ID: fieldID, EntityID: entityID, OrganizationID: orgID}, nil
		},
		deleteFieldFn: func(_ context.Context, input store.DeleteFieldInput) error { return nil },
	}
	auditFake := &fakeAudit{}
	svc := New(fake, &fakePermClient{}, auditFake, testLogger())
	ctx := contextForUser(t, userID)

	if _, err := svc.CreateField(ctx, &entityv1.CreateFieldRequest{
		OrganizationId: orgID.String(),
		EntityId:       entityID.String(),
		Name:           "email",
		FieldType:      entityv1.FieldType_FIELD_TYPE_EMAIL,
	}); err != nil {
		t.Fatalf("CreateField() error = %v", err)
	}
	entries := waitForEntries(t, auditFake, 1)
	if entries[0].EventType != audit.EventCreateField {
		t.Fatalf("event_type = %q, want %q", entries[0].EventType, audit.EventCreateField)
	}
	if len(entries[0].EntityIDs) != 1 || entries[0].EntityIDs[0] != entityID {
		t.Fatalf("entity_ids = %v, want [%s]", entries[0].EntityIDs, entityID)
	}
	if len(entries[0].FieldIDs) != 1 {
		t.Fatalf("field_ids = %v, want 1 field subject", entries[0].FieldIDs)
	}
	createdFieldID := entries[0].FieldIDs[0]

	if _, err := svc.DeleteField(ctx, &entityv1.DeleteFieldRequest{
		OrganizationId: orgID.String(),
		Id:             createdFieldID.String(),
	}); err != nil {
		t.Fatalf("DeleteField() error = %v", err)
	}
	entries = waitForEntries(t, auditFake, 2)
	deleted := entries[1]
	if deleted.EventType != audit.EventDeleteField {
		t.Fatalf("event_type = %q, want %q", deleted.EventType, audit.EventDeleteField)
	}
	if len(deleted.EntityIDs) != 1 || deleted.EntityIDs[0] != entityID || len(deleted.FieldIDs) != 1 || deleted.FieldIDs[0] != createdFieldID {
		t.Fatalf("delete entry subjects = %+v, want entity %s + field %s", deleted, entityID, createdFieldID)
	}
	_ = fieldID
}

func TestAuditSkippedOnPermissionDenied(t *testing.T) {
	deny := &fakePermClient{checkFn: func(context.Context, uuid.UUID, uuid.UUID, string) (bool, error) {
		return false, nil
	}}
	fake := &fakeStore{}
	auditFake := &fakeAudit{}
	svc := New(fake, deny, auditFake, testLogger())

	_, err := svc.CreateEntity(contextForUser(t, uuid.New()), &entityv1.CreateEntityRequest{
		OrganizationId: uuid.NewString(),
		Name:           "account",
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("code = %v (err=%v), want PermissionDenied", status.Code(err), err)
	}
	if entries, attempts := auditFake.snapshot(); len(entries) != 0 || attempts != 0 {
		t.Fatalf("audit entries=%d attempts=%d, want none on denial", len(entries), attempts)
	}
}

func TestAuditSkippedOnStoreError(t *testing.T) {
	fake := &fakeStore{
		createEntityFn: func(context.Context, store.CreateEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{}, store.ErrAlreadyExists
		},
	}
	auditFake := &fakeAudit{}
	svc := New(fake, &fakePermClient{}, auditFake, testLogger())

	if _, err := svc.CreateEntity(contextForUser(t, uuid.New()), &entityv1.CreateEntityRequest{
		OrganizationId: uuid.NewString(),
		Name:           "account",
	}); err == nil {
		t.Fatal("expected AlreadyExists error")
	}
	if entries, attempts := auditFake.snapshot(); len(entries) != 0 || attempts != 0 {
		t.Fatalf("audit entries=%d attempts=%d, want none on store error", len(entries), attempts)
	}
}

func TestAuditFailureDoesNotFailAction(t *testing.T) {
	orgID := uuid.New()
	fake := &fakeStore{
		createEntityFn: func(_ context.Context, input store.CreateEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{ID: input.ID, OrganizationID: orgID, Name: input.Name}, nil
		},
	}
	auditFake := &fakeAudit{err: errors.New("log unavailable")}
	svc := New(fake, &fakePermClient{}, auditFake, testLogger())

	resp, err := svc.CreateEntity(contextForUser(t, uuid.New()), &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
	})
	if err != nil {
		t.Fatalf("CreateEntity() with failing audit error = %v, want success", err)
	}
	if resp.GetEntity() == nil {
		t.Fatal("response entity is nil")
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, attempts := auditFake.snapshot(); attempts >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("audit append was never attempted")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
