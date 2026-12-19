package service

import (
	"context"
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

type denyPermClient struct {
	denyCodes map[string]bool
}

func (d *denyPermClient) CheckPermission(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
	if d.denyCodes[code] {
		return false, nil
	}
	return true, nil
}

func (d *denyPermClient) Close() error { return nil }

func securityCtx(t *testing.T) context.Context {
	t.Helper()
	userID := uuid.New()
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

func TestSecurityCreateEntityDenied(t *testing.T) {
	orgID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityDefinitionCreate: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.CreateEntity(ctx, &entityv1.CreateEntityRequest{
		OrganizationId: orgID.String(),
		Name:           "account",
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityReadEntityDenied(t *testing.T) {
	orgID := uuid.New()
	entityID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityDefinitionRead: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.GetEntity(ctx, &entityv1.GetEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityUpdateEntityDenied(t *testing.T) {
	orgID := uuid.New()
	entityID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityDefinitionUpdate: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	displayName := "x"
	_, err := svc.UpdateEntity(ctx, &entityv1.UpdateEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
		DisplayName:    &displayName,
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityDeleteEntityDenied(t *testing.T) {
	orgID := uuid.New()
	entityID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityDefinitionDelete: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.DeleteEntity(ctx, &entityv1.DeleteEntityRequest{
		OrganizationId: orgID.String(),
		Id:             entityID.String(),
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityListEntitiesDenied(t *testing.T) {
	orgID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityDefinitionRead: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.ListEntities(ctx, &entityv1.ListEntitiesRequest{
		OrganizationId: orgID.String(),
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityCreateFieldDenied(t *testing.T) {
	orgID := uuid.New()
	entityID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityFieldCreate: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.CreateField(ctx, &entityv1.CreateFieldRequest{
		OrganizationId: orgID.String(),
		EntityId:       entityID.String(),
		Name:           "name",
		FieldType:      entityv1.FieldType_FIELD_TYPE_TEXT,
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityGetFieldDenied(t *testing.T) {
	orgID := uuid.New()
	fieldID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityFieldRead: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.GetField(ctx, &entityv1.GetFieldRequest{
		OrganizationId: orgID.String(),
		Id:             fieldID.String(),
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityUpdateFieldDenied(t *testing.T) {
	orgID := uuid.New()
	fieldID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityFieldUpdate: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	displayName := "x"
	_, err := svc.UpdateField(ctx, &entityv1.UpdateFieldRequest{
		OrganizationId: orgID.String(),
		Id:             fieldID.String(),
		DisplayName:    &displayName,
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityDeleteFieldDenied(t *testing.T) {
	orgID := uuid.New()
	fieldID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityFieldDelete: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.DeleteField(ctx, &entityv1.DeleteFieldRequest{
		OrganizationId: orgID.String(),
		Id:             fieldID.String(),
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityListFieldsDenied(t *testing.T) {
	orgID := uuid.New()
	entityID := uuid.New()
	deny := &denyPermClient{denyCodes: map[string]bool{permission.EntityFieldRead: true}}
	fake := &fakeStore{}
	svc := New(fake, deny, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.ListFields(ctx, &entityv1.ListFieldsRequest{
		OrganizationId: orgID.String(),
		EntityId:       entityID.String(),
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %s, want PermissionDenied", status.Code(err))
	}
}

func TestSecurityInvalidUUIDOrganizationID(t *testing.T) {
	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}
	fake := &fakeStore{}
	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.CreateEntity(ctx, &entityv1.CreateEntityRequest{
		OrganizationId: "not-a-uuid",
		Name:           "account",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status = %s, want InvalidArgument", status.Code(err))
	}
}

func TestSecurityInvalidUUIDEntityID(t *testing.T) {
	orgID := uuid.New()
	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}
	fake := &fakeStore{}
	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.GetEntity(ctx, &entityv1.GetEntityRequest{
		OrganizationId: orgID.String(),
		Id:             "not-a-uuid",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status = %s, want InvalidArgument", status.Code(err))
	}
}

func TestSecurityEmptyOrganizationID(t *testing.T) {
	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			return true, nil
		},
	}
	fake := &fakeStore{}
	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.CreateEntity(ctx, &entityv1.CreateEntityRequest{
		OrganizationId: "",
		Name:           "account",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status = %s, want InvalidArgument", status.Code(err))
	}
}

func TestSecurityMissingXUserID(t *testing.T) {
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

func TestSecurityOrgScopingOnStoreCalls(t *testing.T) {
	otherOrgID := uuid.New()
	userID := uuid.New()

	var capturedOrgID uuid.UUID
	perm := &fakePermClient{
		checkFn: func(ctx context.Context, orgID, internalID uuid.UUID, code string) (bool, error) {
			capturedOrgID = orgID
			if orgID != otherOrgID {
				t.Fatalf("authorize called with wrong orgID: %s, want %s", orgID, otherOrgID)
			}
			return true, nil
		},
	}
	fake := &fakeStore{
		getEntityFn: func(ctx context.Context, input store.GetEntityInput) (store.EntityDefinition, error) {
			if input.OrganizationID != otherOrgID {
				t.Fatalf("store called with wrong orgID: %s, want %s", input.OrganizationID, otherOrgID)
			}
			return store.EntityDefinition{
				ID:             uuid.New(),
				OrganizationID: otherOrgID,
				Name:           "account",
				DisplayName:    "Account",
				IsDefault:      false,
				CreatedBy:      userID,
			}, nil
		},
	}

	svc := New(fake, perm, &fakeAudit{}, testLogger())
	ctx := securityCtx(t)

	_, err := svc.GetEntity(ctx, &entityv1.GetEntityRequest{
		OrganizationId: otherOrgID.String(),
		Id:             uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("GetEntity() error = %v", err)
	}
	if capturedOrgID != otherOrgID {
		t.Fatalf("permission orgID = %s, want %s", capturedOrgID, otherOrgID)
	}
}
