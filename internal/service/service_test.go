package service

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	entityv1 "github.com/JiffyCRM/entity/api/entity/v1"
	"github.com/JiffyCRM/entity/internal/auth"
	"github.com/JiffyCRM/entity/internal/permission"
	"github.com/JiffyCRM/entity/internal/store"
)

type fakePermClient struct {
	checkFn func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error)
}

func (f *fakePermClient) CheckPermission(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
	if f.checkFn != nil {
		return f.checkFn(ctx, orgID, internalID, code)
	}
	return true, nil
}

func (f *fakePermClient) Close() error { return nil }

type fakeStore struct {
	store.Store

	createEntityFn func(context.Context, store.CreateEntityInput) (store.EntityDefinition, error)
	getEntityFn    func(context.Context, store.GetEntityInput) (store.EntityDefinition, error)
	updateEntityFn func(context.Context, store.UpdateEntityInput) (store.EntityDefinition, error)
	deleteEntityFn func(context.Context, store.DeleteEntityInput) error
	listEntitiesFn func(context.Context, store.ListEntitiesInput) ([]store.EntityDefinition, error)
	createFieldFn  func(context.Context, store.CreateFieldInput) (store.FieldDefinition, error)
	getFieldFn     func(context.Context, store.GetFieldInput) (store.FieldDefinition, error)
	updateFieldFn  func(context.Context, store.UpdateFieldInput) (store.FieldDefinition, error)
	deleteFieldFn  func(context.Context, store.DeleteFieldInput) error
	listFieldsFn   func(context.Context, store.ListFieldsInput) ([]store.FieldDefinition, error)
	seedEntityFn   func(context.Context, store.SeedEntityInput) (store.EntityDefinition, error)
	seedFieldFn    func(context.Context, store.SeedFieldInput) (store.FieldDefinition, error)
}

func (f *fakeStore) CreateEntity(ctx context.Context, input store.CreateEntityInput) (store.EntityDefinition, error) {
	if f.createEntityFn != nil {
		return f.createEntityFn(ctx, input)
	}
	return store.EntityDefinition{}, store.ErrNotFound
}
func (f *fakeStore) GetEntity(ctx context.Context, input store.GetEntityInput) (store.EntityDefinition, error) {
	if f.getEntityFn != nil {
		return f.getEntityFn(ctx, input)
	}
	return store.EntityDefinition{}, store.ErrNotFound
}
func (f *fakeStore) UpdateEntity(ctx context.Context, input store.UpdateEntityInput) (store.EntityDefinition, error) {
	if f.updateEntityFn != nil {
		return f.updateEntityFn(ctx, input)
	}
	return store.EntityDefinition{}, store.ErrNotFound
}
func (f *fakeStore) DeleteEntity(ctx context.Context, input store.DeleteEntityInput) error {
	if f.deleteEntityFn != nil {
		return f.deleteEntityFn(ctx, input)
	}
	return store.ErrNotFound
}
func (f *fakeStore) ListEntities(ctx context.Context, input store.ListEntitiesInput) ([]store.EntityDefinition, error) {
	if f.listEntitiesFn != nil {
		return f.listEntitiesFn(ctx, input)
	}
	return nil, store.ErrNotFound
}
func (f *fakeStore) CreateField(ctx context.Context, input store.CreateFieldInput) (store.FieldDefinition, error) {
	if f.createFieldFn != nil {
		return f.createFieldFn(ctx, input)
	}
	return store.FieldDefinition{}, store.ErrNotFound
}
func (f *fakeStore) GetField(ctx context.Context, input store.GetFieldInput) (store.FieldDefinition, error) {
	if f.getFieldFn != nil {
		return f.getFieldFn(ctx, input)
	}
	return store.FieldDefinition{}, store.ErrNotFound
}
func (f *fakeStore) UpdateField(ctx context.Context, input store.UpdateFieldInput) (store.FieldDefinition, error) {
	if f.updateFieldFn != nil {
		return f.updateFieldFn(ctx, input)
	}
	return store.FieldDefinition{}, store.ErrNotFound
}
func (f *fakeStore) DeleteField(ctx context.Context, input store.DeleteFieldInput) error {
	if f.deleteFieldFn != nil {
		return f.deleteFieldFn(ctx, input)
	}
	return store.ErrNotFound
}
func (f *fakeStore) ListFields(ctx context.Context, input store.ListFieldsInput) ([]store.FieldDefinition, error) {
	if f.listFieldsFn != nil {
		return f.listFieldsFn(ctx, input)
	}
	return nil, store.ErrNotFound
}
func (f *fakeStore) SeedEntity(ctx context.Context, input store.SeedEntityInput) (store.EntityDefinition, error) {
	if f.seedEntityFn != nil {
		return f.seedEntityFn(ctx, input)
	}
	return store.EntityDefinition{}, store.ErrNotFound
}
func (f *fakeStore) SeedField(ctx context.Context, input store.SeedFieldInput) (store.FieldDefinition, error) {
	if f.seedFieldFn != nil {
		return f.seedFieldFn(ctx, input)
	}
	return store.FieldDefinition{}, store.ErrNotFound
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func contextForUser(t *testing.T, userID uuid.UUID) context.Context {
	t.Helper()
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(auth.MetadataKey, userID.String()))
	interceptor := auth.UnaryServerInterceptor()
	var captured context.Context
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: "/entity.v1.EntityService/CreateEntity",
	}, func(ctx context.Context, _ any) (any, error) {
		captured = ctx
		return nil, nil
	})
	if err != nil {
		t.Fatalf("auth interceptor error = %v", err)
	}
	return captured
}

func TestCreateEntity(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()

	permCalls := 0
	expectedOrgID := orgID
	expectedUserID := userID
	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			permCalls++
			if orgID != expectedOrgID || internalID != expectedUserID {
				t.Fatalf("CheckPermission called with wrong args: %s/%s/%s", orgID, internalID, code)
			}
			if code != permission.EntityDefinitionCreate {
				t.Fatalf("unexpected permission code: %s", code)
			}
			return true, nil
		},
	}

	fake := &fakeStore{
		createEntityFn: func(ctx context.Context, input store.CreateEntityInput) (store.EntityDefinition, error) {
			if input.OrganizationID != orgID {
				t.Fatalf("orgID mismatch: %s vs %s", input.OrganizationID, orgID)
			}
			if input.CreatedBy != userID {
				t.Fatalf("createdBy mismatch: %s vs %s", input.CreatedBy, userID)
			}
			return store.EntityDefinition{
				ID:             uuid.New(),
				OrganizationID: orgID,
				Name:           "account",
				DisplayName:    "Account",
				Description:    "desc",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.CreateEntity(ctx, &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
		DisplayName:    "Account",
		Description:    "desc",
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}
	if permCalls != 1 {
		t.Fatalf("permission calls = %d, want 1", permCalls)
	}
}

func TestCreateEntityMissingPermission(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return false, nil
		},
	}

	fake := &fakeStore{}
	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.CreateEntity(ctx, &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestUpdateEntityDescriptionLock(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getEntityFn: func(ctx context.Context, input store.GetEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{
				ID:             entityID,
				OrganizationID: orgID,
				Name:           "account",
				DisplayName:    "Account",
				Description:    "locked description",
				IsDefault:      true,
				CreatedBy:      userID,
			}, nil
		},
		updateEntityFn: func(ctx context.Context, input store.UpdateEntityInput) (store.EntityDefinition, error) {
			t.Fatal("UpdateEntity should not be called when description is locked")
			return store.EntityDefinition{}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	newDesc := "new description"
	_, err := svc.UpdateEntity(ctx, &entityv1.UpdateEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
		Description:    &newDesc,
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestUpdateEntityDescriptionLockNotDefault(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getEntityFn: func(ctx context.Context, input store.GetEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{
				ID:             entityID,
				OrganizationID: orgID,
				Name:           "account",
				DisplayName:    "Account",
				Description:    "original",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
		updateEntityFn: func(ctx context.Context, input store.UpdateEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{
				ID:             entityID,
				OrganizationID: orgID,
				Name:           "account",
				DisplayName:    "Account",
				Description:    "updated",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	newDesc := "updated"
	_, err := svc.UpdateEntity(ctx, &entityv1.UpdateEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
		Description:    &newDesc,
	})
	if err != nil {
		t.Fatalf("UpdateEntity() error = %v", err)
	}
}

func TestCreateFieldDescriptionLock(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	fieldID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getFieldFn: func(ctx context.Context, input store.GetFieldInput) (store.FieldDefinition, error) {
			return store.FieldDefinition{
				ID:             fieldID,
				EntityID:       uuid.New(),
				OrganizationID: orgID,
				Name:           "name",
				DisplayName:    "Name",
				Description:    "locked description",
				FieldType:      "text",
				IsDefault:      true,
				CreatedBy:      userID,
			}, nil
		},
		updateFieldFn: func(ctx context.Context, input store.UpdateFieldInput) (store.FieldDefinition, error) {
			t.Fatal("UpdateField should not be called when description is locked")
			return store.FieldDefinition{}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	newDesc := "new description"
	_, err := svc.UpdateField(ctx, &entityv1.UpdateFieldRequest{
		OrganizationId: orgID.String(),
		Id:             fieldID.String(),
		Description:    &newDesc,
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSeedDefaultEntities(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	seedEntityCalls := 0
	seedFieldCalls := 0
	fake := &fakeStore{
		seedEntityFn: func(ctx context.Context, input store.SeedEntityInput) (store.EntityDefinition, error) {
			seedEntityCalls++
			if !input.IsDefault {
				t.Fatal("seeded entity should have IsDefault=true")
			}
			if input.OrganizationID != orgID {
				t.Fatal("orgID mismatch")
			}
			return store.EntityDefinition{
				ID:             uuid.New(),
				OrganizationID: orgID,
				Name:           input.Name,
				DisplayName:    input.DisplayName,
				Description:    input.Description,
				IsDefault:      true,
				CreatedBy:      input.CreatedBy,
			}, nil
		},
		seedFieldFn: func(ctx context.Context, input store.SeedFieldInput) (store.FieldDefinition, error) {
			seedFieldCalls++
			if !input.IsDefault {
				t.Fatal("seeded field should have IsDefault=true")
			}
			return store.FieldDefinition{
				ID:             uuid.New(),
				EntityID:       input.EntityID,
				OrganizationID: orgID,
				Name:           input.Name,
				DisplayName:    input.DisplayName,
				Description:    input.Description,
				FieldType:      input.FieldType,
				IsDefault:      true,
				CreatedBy:      input.CreatedBy,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	resp, err := svc.SeedDefaultEntities(ctx, &entityv1.SeedDefaultEntitiesRequest{
		OrganizationId: orgID.String(),
		CreatedBy:      userID.String(),
	})
	if err != nil {
		t.Fatalf("SeedDefaultEntities() error = %v", err)
	}

	expectedEntities := len(DefaultEntities)
	if len(resp.GetEntities()) != expectedEntities {
		t.Fatalf("returned %d entities, want %d", len(resp.GetEntities()), expectedEntities)
	}

	expectedFields := 0
	for _, e := range DefaultEntities {
		expectedFields += len(e.Fields)
	}
	if seedEntityCalls != expectedEntities {
		t.Fatalf("seedEntity calls = %d, want %d", seedEntityCalls, expectedEntities)
	}
	if seedFieldCalls != expectedFields {
		t.Fatalf("seedField calls = %d, want %d", seedFieldCalls, expectedFields)
	}
}

func TestGetEntity(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getEntityFn: func(ctx context.Context, input store.GetEntityInput) (store.EntityDefinition, error) {
			if input.OrganizationID != orgID || input.ID != entityID {
				t.Fatalf("GetEntity called with wrong args: %s/%s", input.OrganizationID, input.ID)
			}
			return store.EntityDefinition{
				ID:             entityID,
				OrganizationID: orgID,
				Name:           "account",
				DisplayName:    "Account",
				Description:    "desc",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	resp, err := svc.GetEntity(ctx, &entityv1.GetEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
	})
	if err != nil {
		t.Fatalf("GetEntity() error = %v", err)
	}
	if resp.GetEntity().GetId() != entityID.String() {
		t.Fatalf("entity id = %s, want %s", resp.GetEntity().GetId(), entityID)
	}
}

func TestGetEntityNotFound(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getEntityFn: func(ctx context.Context, input store.GetEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{}, store.ErrNotFound
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.GetEntity(ctx, &entityv1.GetEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
	})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status = %s, want NotFound", status.Code(err))
	}
}

func TestListEntities(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		listEntitiesFn: func(ctx context.Context, input store.ListEntitiesInput) ([]store.EntityDefinition, error) {
			if input.OrganizationID != orgID {
				t.Fatalf("orgID mismatch: %s vs %s", input.OrganizationID, orgID)
			}
			return []store.EntityDefinition{
				{ID: uuid.New(), OrganizationID: orgID, Name: "account", DisplayName: "Account", IsDefault: true},
				{ID: uuid.New(), OrganizationID: orgID, Name: "contact", DisplayName: "Contact", IsDefault: true},
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	resp, err := svc.ListEntities(ctx, &entityv1.ListEntitiesRequest{
		OrganizationId: orgID.String(),
	})
	if err != nil {
		t.Fatalf("ListEntities() error = %v", err)
	}
	if len(resp.GetEntities()) != 2 {
		t.Fatalf("returned %d entities, want 2", len(resp.GetEntities()))
	}
}

func TestDeleteEntity(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		deleteEntityFn: func(ctx context.Context, input store.DeleteEntityInput) error {
			if input.OrganizationID != orgID || input.ID != entityID {
				t.Fatalf("DeleteEntity called with wrong args: %s/%s", input.OrganizationID, input.ID)
			}
			return nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.DeleteEntity(ctx, &entityv1.DeleteEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
	})
	if err != nil {
		t.Fatalf("DeleteEntity() error = %v", err)
	}
}

func TestDeleteEntityNotFound(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		deleteEntityFn: func(ctx context.Context, input store.DeleteEntityInput) error {
			return store.ErrNotFound
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.DeleteEntity(ctx, &entityv1.DeleteEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
	})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status = %s, want NotFound", status.Code(err))
	}
}

func TestCreateField(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			if code != permission.EntityFieldCreate {
				t.Fatalf("unexpected permission code: %s", code)
			}
			return true, nil
		},
	}

	fake := &fakeStore{
		createFieldFn: func(ctx context.Context, input store.CreateFieldInput) (store.FieldDefinition, error) {
			if input.OrganizationID != orgID || input.EntityID != entityID {
				t.Fatalf("CreateField called with wrong args: %s/%s", input.OrganizationID, input.EntityID)
			}
			if input.CreatedBy != userID {
				t.Fatalf("createdBy mismatch: %s vs %s", input.CreatedBy, userID)
			}
			return store.FieldDefinition{
				ID:             uuid.New(),
				EntityID:       entityID,
				OrganizationID: orgID,
				Name:           "name",
				DisplayName:    "Name",
				FieldType:      "text",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.CreateField(ctx, &entityv1.CreateFieldRequest{
		OrganizationId: orgID.String(),
		EntityId:       entityID.String(),
		Name:           "name",
		DisplayName:    "Name",
		FieldType:      entityv1.FieldType_FIELD_TYPE_TEXT,
	})
	if err != nil {
		t.Fatalf("CreateField() error = %v", err)
	}
}

func TestGetField(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	fieldID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getFieldFn: func(ctx context.Context, input store.GetFieldInput) (store.FieldDefinition, error) {
			if input.OrganizationID != orgID || input.ID != fieldID {
				t.Fatalf("GetField called with wrong args: %s/%s", input.OrganizationID, input.ID)
			}
			return store.FieldDefinition{
				ID:             fieldID,
				OrganizationID: orgID,
				Name:           "name",
				DisplayName:    "Name",
				FieldType:      "text",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	resp, err := svc.GetField(ctx, &entityv1.GetFieldRequest{
		OrganizationId: orgID.String(),
		Id:             fieldID.String(),
	})
	if err != nil {
		t.Fatalf("GetField() error = %v", err)
	}
	if resp.GetField().GetId() != fieldID.String() {
		t.Fatalf("field id = %s, want %s", resp.GetField().GetId(), fieldID)
	}
}

func TestListFields(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		listFieldsFn: func(ctx context.Context, input store.ListFieldsInput) ([]store.FieldDefinition, error) {
			if input.OrganizationID != orgID || input.EntityID != entityID {
				t.Fatalf("ListFields called with wrong args: %s/%s", input.OrganizationID, input.EntityID)
			}
			return []store.FieldDefinition{
				{ID: uuid.New(), EntityID: entityID, OrganizationID: orgID, Name: "name", FieldType: "text", IsDefault: true},
				{ID: uuid.New(), EntityID: entityID, OrganizationID: orgID, Name: "email", FieldType: "email", IsDefault: true},
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	resp, err := svc.ListFields(ctx, &entityv1.ListFieldsRequest{
		OrganizationId: orgID.String(),
		EntityId:       entityID.String(),
	})
	if err != nil {
		t.Fatalf("ListFields() error = %v", err)
	}
	if len(resp.GetFields()) != 2 {
		t.Fatalf("returned %d fields, want 2", len(resp.GetFields()))
	}
}

func TestDeleteField(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	fieldID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getFieldFn: func(ctx context.Context, input store.GetFieldInput) (store.FieldDefinition, error) {
			return store.FieldDefinition{ID: fieldID, EntityID: uuid.New(), OrganizationID: orgID}, nil
		},
		deleteFieldFn: func(ctx context.Context, input store.DeleteFieldInput) error {
			if input.OrganizationID != orgID || input.ID != fieldID {
				t.Fatalf("DeleteField called with wrong args: %s/%s", input.OrganizationID, input.ID)
			}
			return nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.DeleteField(ctx, &entityv1.DeleteFieldRequest{
		OrganizationId: orgID.String(),
		Id:             fieldID.String(),
	})
	if err != nil {
		t.Fatalf("DeleteField() error = %v", err)
	}
}

func TestUpdateEntityHappyPath(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	entityID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getEntityFn: func(ctx context.Context, input store.GetEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{
				ID:             entityID,
				OrganizationID: orgID,
				Name:           "account",
				DisplayName:    "Account",
				Description:    "original",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
		updateEntityFn: func(ctx context.Context, input store.UpdateEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{
				ID:             entityID,
				OrganizationID: orgID,
				Name:           "account",
				DisplayName:    "Updated Account",
				Description:    "original",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	displayName := "Updated Account"
	_, err := svc.UpdateEntity(ctx, &entityv1.UpdateEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
		DisplayName:    &displayName,
	})
	if err != nil {
		t.Fatalf("UpdateEntity() error = %v", err)
	}
}

func TestUpdateFieldHappyPath(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()
	fieldID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		getFieldFn: func(ctx context.Context, input store.GetFieldInput) (store.FieldDefinition, error) {
			return store.FieldDefinition{
				ID:             fieldID,
				OrganizationID: orgID,
				Name:           "name",
				DisplayName:    "Name",
				Description:    "original",
				FieldType:      "text",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
		updateFieldFn: func(ctx context.Context, input store.UpdateFieldInput) (store.FieldDefinition, error) {
			return store.FieldDefinition{
				ID:             fieldID,
				OrganizationID: orgID,
				Name:           "name",
				DisplayName:    "Updated Name",
				Description:    "original",
				FieldType:      "text",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	displayName := "Updated Name"
	_, err := svc.UpdateField(ctx, &entityv1.UpdateFieldRequest{
		OrganizationId: orgID.String(),
		Id:             fieldID.String(),
		DisplayName:    &displayName,
	})
	if err != nil {
		t.Fatalf("UpdateField() error = %v", err)
	}
}

func TestCreateEntityAlreadyExists(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()

	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}

	fake := &fakeStore{
		createEntityFn: func(ctx context.Context, input store.CreateEntityInput) (store.EntityDefinition, error) {
			return store.EntityDefinition{}, store.ErrAlreadyExists
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := contextForUser(t, userID)

	_, err := svc.CreateEntity(ctx, &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
	})
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("status = %s, want AlreadyExists", status.Code(err))
	}
}

func TestCreateEntityMissingXUserID(t *testing.T) {
	orgID := uuid.New()

	perm := &fakePermClient{}
	fake := &fakeStore{}
	svc := New(fake, perm, &fakeAudit{}, testLogger())

	_, err := svc.CreateEntity(context.Background(), &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("status = %s, want Unauthenticated", status.Code(err))
	}
}
