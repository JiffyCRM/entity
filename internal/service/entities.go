package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	entityv1 "github.com/JiffyCRM/entity/api/entity/v1"
	"github.com/JiffyCRM/entity/internal/audit"
	"github.com/JiffyCRM/entity/internal/permission"
	"github.com/JiffyCRM/entity/internal/store"
)

func (s *EntityService) CreateEntity(ctx context.Context, req *entityv1.CreateEntityRequest) (*entityv1.CreateEntityResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityDefinitionCreate); err != nil {
		return nil, err
	}

	name := normalizeName(req.GetName())
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	input := store.CreateEntityInput{
		ID:             newServiceID(),
		OrganizationID: organizationID,
		Name:           name,
		DisplayName:    req.GetDisplayName(),
		Description:    req.GetDescription(),
		CreatedBy:      userID,
	}

	entity, err := s.store.CreateEntity(ctx, input)
	if err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, "entity already exists")
		}
		return nil, s.mapStoreError("CreateEntity", err)
	}

	s.auditAppend(ctx, entityAuditEntry(userID, organizationID, audit.EventCreateEntity, entity.ID, req.GetIsAgentic()))
	return &entityv1.CreateEntityResponse{Entity: entityToProto(entity)}, nil
}

func (s *EntityService) GetEntity(ctx context.Context, req *entityv1.GetEntityRequest) (*entityv1.GetEntityResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	entityID, err := parseUUIDField("id", req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityDefinitionRead); err != nil {
		return nil, err
	}

	entity, err := s.store.GetEntity(ctx, store.GetEntityInput{
		OrganizationID: organizationID,
		ID:             entityID,
	})
	if err != nil {
		return nil, s.mapStoreError("GetEntity", err)
	}
	return &entityv1.GetEntityResponse{Entity: entityToProto(entity)}, nil
}

func (s *EntityService) UpdateEntity(ctx context.Context, req *entityv1.UpdateEntityRequest) (*entityv1.UpdateEntityResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	entityID, err := parseUUIDField("id", req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityDefinitionUpdate); err != nil {
		return nil, err
	}

	existing, err := s.store.GetEntity(ctx, store.GetEntityInput{
		OrganizationID: organizationID,
		ID:             entityID,
	})
	if err != nil {
		return nil, s.mapStoreError("UpdateEntity", err)
	}

	// MCP description lock: cannot change description of a default entity
	if existing.IsDefault && req.Description != nil && *req.Description != existing.Description {
		return nil, status.Error(codes.PermissionDenied, "cannot modify MCP description of a default entity")
	}

	input := store.UpdateEntityInput{
		OrganizationID: organizationID,
		ID:             entityID,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
	}

	entity, err := s.store.UpdateEntity(ctx, input)
	if err != nil {
		return nil, s.mapStoreError("UpdateEntity", err)
	}
	s.auditAppend(ctx, entityAuditEntry(userID, organizationID, audit.EventUpdateEntity, entity.ID, req.GetIsAgentic()))
	return &entityv1.UpdateEntityResponse{Entity: entityToProto(entity)}, nil
}

func (s *EntityService) DeleteEntity(ctx context.Context, req *entityv1.DeleteEntityRequest) (*entityv1.DeleteEntityResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	entityID, err := parseUUIDField("id", req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityDefinitionDelete); err != nil {
		return nil, err
	}

	if err := s.store.DeleteEntity(ctx, store.DeleteEntityInput{
		OrganizationID: organizationID,
		ID:             entityID,
	}); err != nil {
		return nil, s.mapStoreError("DeleteEntity", err)
	}
	s.auditAppend(ctx, entityAuditEntry(userID, organizationID, audit.EventDeleteEntity, entityID, req.GetIsAgentic()))
	return &entityv1.DeleteEntityResponse{}, nil
}

func (s *EntityService) ListEntities(ctx context.Context, req *entityv1.ListEntitiesRequest) (*entityv1.ListEntitiesResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityDefinitionRead); err != nil {
		return nil, err
	}

	entities, err := s.store.ListEntities(ctx, store.ListEntitiesInput{
		OrganizationID: organizationID,
	})
	if err != nil {
		return nil, s.mapStoreError("ListEntities", err)
	}

	resp := &entityv1.ListEntitiesResponse{
		Entities: make([]*entityv1.EntityDefinition, 0, len(entities)),
	}
	for _, e := range entities {
		resp.Entities = append(resp.Entities, entityToProto(e))
	}
	return resp, nil
}

func (s *EntityService) SeedDefaultEntities(ctx context.Context, req *entityv1.SeedDefaultEntitiesRequest) (*entityv1.SeedDefaultEntitiesResponse, error) {
	_, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	createdBy, err := parseUUIDField("created_by", req.GetCreatedBy())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	var createdEntities []*entityv1.EntityDefinition
	for _, defaultEntity := range DefaultEntities {
		entityInput := store.SeedEntityInput{
			ID:             newServiceID(),
			OrganizationID: organizationID,
			Name:           defaultEntity.Name,
			DisplayName:    defaultEntity.DisplayName,
			Description:    defaultEntity.Description,
			IsDefault:      true,
			CreatedBy:      createdBy,
		}
		entity, err := s.store.SeedEntity(ctx, entityInput)
		if err != nil {
			return nil, s.mapStoreError("SeedDefaultEntities", err)
		}

		for _, defaultField := range defaultEntity.Fields {
			fieldInput := store.SeedFieldInput{
				ID:                newServiceID(),
				EntityID:          entity.ID,
				OrganizationID:    organizationID,
				Name:              defaultField.Name,
				DisplayName:       defaultField.DisplayName,
				Description:       defaultField.Description,
				FieldType:         defaultField.FieldType,
				IsRequired:        defaultField.IsRequired,
				IsUnique:          defaultField.IsUnique,
				IsSensitive:       defaultField.IsSensitive,
				IsDefault:         true,
				EnumOptions:       defaultField.EnumOptions,
				ReferenceEntityID: nil,
				SortOrder:         defaultField.SortOrder,
				CreatedBy:         createdBy,
			}
			if _, err := s.store.SeedField(ctx, fieldInput); err != nil {
				return nil, s.mapStoreError("SeedDefaultEntities", err)
			}
		}

		createdEntities = append(createdEntities, entityToProto(entity))
	}

	return &entityv1.SeedDefaultEntitiesResponse{Entities: createdEntities}, nil
}

func normalizeName(raw string) string {
	return raw
}

func parseUUIDField(field, raw string) (uuid.UUID, error) {
	if raw == "" {
		return uuid.Nil, status.Error(codes.InvalidArgument, field+" is required")
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, status.Error(codes.InvalidArgument, "invalid "+field)
	}
	return parsed, nil
}

func newServiceID() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}
	return id
}
