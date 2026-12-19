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

func (s *EntityService) CreateField(ctx context.Context, req *entityv1.CreateFieldRequest) (*entityv1.CreateFieldResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	entityID, err := parseUUIDField("entity_id", req.GetEntityId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityFieldCreate); err != nil {
		return nil, err
	}

	name := normalizeName(req.GetName())
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	fieldType := fieldTypeFromProto(req.GetFieldType())
	if fieldType == "" {
		return nil, status.Error(codes.InvalidArgument, "field_type is required")
	}

	enumOptions := req.GetEnumOptions()
	if enumOptions == nil {
		enumOptions = []string{}
	}

	var refID *uuid.UUID
	if req.GetReferenceEntityId() != "" {
		parsedRefID, err := uuid.Parse(req.GetReferenceEntityId())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid reference_entity_id")
		}
		refID = &parsedRefID
	}

	input := store.CreateFieldInput{
		ID:                newServiceID(),
		EntityID:          entityID,
		OrganizationID:    organizationID,
		Name:              name,
		DisplayName:       req.GetDisplayName(),
		Description:       req.GetDescription(),
		FieldType:         fieldType,
		IsRequired:        req.GetIsRequired(),
		IsUnique:          req.GetIsUnique(),
		IsSensitive:       req.GetIsSensitive(),
		IsDefault:         false,
		EnumOptions:       enumOptions,
		ReferenceEntityID: refID,
		SortOrder:         int(req.GetSortOrder()),
		CreatedBy:         userID,
	}

	field, err := s.store.CreateField(ctx, input)
	if err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, "field already exists")
		}
		return nil, s.mapStoreError("CreateField", err)
	}

	s.auditAppend(ctx, fieldAuditEntry(userID, organizationID, audit.EventCreateField, field.EntityID, field.ID, req.GetIsAgentic()))
	return &entityv1.CreateFieldResponse{Field: fieldToProto(field)}, nil
}

func (s *EntityService) GetField(ctx context.Context, req *entityv1.GetFieldRequest) (*entityv1.GetFieldResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	fieldID, err := parseUUIDField("id", req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityFieldRead); err != nil {
		return nil, err
	}

	field, err := s.store.GetField(ctx, store.GetFieldInput{
		OrganizationID: organizationID,
		ID:             fieldID,
	})
	if err != nil {
		return nil, s.mapStoreError("GetField", err)
	}
	return &entityv1.GetFieldResponse{Field: fieldToProto(field)}, nil
}

func (s *EntityService) UpdateField(ctx context.Context, req *entityv1.UpdateFieldRequest) (*entityv1.UpdateFieldResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	fieldID, err := parseUUIDField("id", req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityFieldUpdate); err != nil {
		return nil, err
	}

	existing, err := s.store.GetField(ctx, store.GetFieldInput{
		OrganizationID: organizationID,
		ID:             fieldID,
	})
	if err != nil {
		return nil, s.mapStoreError("UpdateField", err)
	}

	// MCP description lock: cannot change description of a default field
	if existing.IsDefault && req.Description != nil && *req.Description != existing.Description {
		return nil, status.Error(codes.PermissionDenied, "cannot modify MCP description of a default field")
	}

	input := store.UpdateFieldInput{
		OrganizationID: organizationID,
		ID:             fieldID,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		IsRequired:     req.IsRequired,
		IsUnique:       req.IsUnique,
		IsSensitive:    req.IsSensitive,
		EnumOptions:    req.GetEnumOptions(),
	}

	if req.SortOrder != nil {
		sortOrder := int(req.GetSortOrder())
		input.SortOrder = &sortOrder
	}

	field, err := s.store.UpdateField(ctx, input)
	if err != nil {
		return nil, s.mapStoreError("UpdateField", err)
	}
	s.auditAppend(ctx, fieldAuditEntry(userID, organizationID, audit.EventUpdateField, field.EntityID, field.ID, req.GetIsAgentic()))
	return &entityv1.UpdateFieldResponse{Field: fieldToProto(field)}, nil
}

func (s *EntityService) DeleteField(ctx context.Context, req *entityv1.DeleteFieldRequest) (*entityv1.DeleteFieldResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	fieldID, err := parseUUIDField("id", req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityFieldDelete); err != nil {
		return nil, err
	}

	// Fetch first so the audit entry can carry the parent entity subject.
	existing, err := s.store.GetField(ctx, store.GetFieldInput{
		OrganizationID: organizationID,
		ID:             fieldID,
	})
	if err != nil {
		return nil, s.mapStoreError("DeleteField", err)
	}

	if err := s.store.DeleteField(ctx, store.DeleteFieldInput{
		OrganizationID: organizationID,
		ID:             fieldID,
	}); err != nil {
		return nil, s.mapStoreError("DeleteField", err)
	}
	s.auditAppend(ctx, fieldAuditEntry(userID, organizationID, audit.EventDeleteField, existing.EntityID, fieldID, req.GetIsAgentic()))
	return &entityv1.DeleteFieldResponse{}, nil
}

func (s *EntityService) ListFields(ctx context.Context, req *entityv1.ListFieldsRequest) (*entityv1.ListFieldsResponse, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	organizationID, err := parseUUIDField("organization_id", req.GetOrganizationId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	entityID, err := parseUUIDField("entity_id", req.GetEntityId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.authorize(ctx, organizationID, userID, permission.EntityFieldRead); err != nil {
		return nil, err
	}

	fields, err := s.store.ListFields(ctx, store.ListFieldsInput{
		OrganizationID: organizationID,
		EntityID:       entityID,
	})
	if err != nil {
		return nil, s.mapStoreError("ListFields", err)
	}

	resp := &entityv1.ListFieldsResponse{
		Fields: make([]*entityv1.FieldDefinition, 0, len(fields)),
	}
	for _, f := range fields {
		resp.Fields = append(resp.Fields, fieldToProto(f))
	}
	return resp, nil
}

func normalizeFieldType(raw string) string {
	switch raw {
	case "text", "number", "enum", "boolean", "date", "datetime", "reference", "email", "phone", "url":
		return raw
	default:
		return ""
	}
}

func fieldTypeFromProto(ft entityv1.FieldType) string {
	switch ft {
	case entityv1.FieldType_FIELD_TYPE_TEXT:
		return "text"
	case entityv1.FieldType_FIELD_TYPE_NUMBER:
		return "number"
	case entityv1.FieldType_FIELD_TYPE_ENUM:
		return "enum"
	case entityv1.FieldType_FIELD_TYPE_BOOLEAN:
		return "boolean"
	case entityv1.FieldType_FIELD_TYPE_DATE:
		return "date"
	case entityv1.FieldType_FIELD_TYPE_DATETIME:
		return "datetime"
	case entityv1.FieldType_FIELD_TYPE_REFERENCE:
		return "reference"
	case entityv1.FieldType_FIELD_TYPE_EMAIL:
		return "email"
	case entityv1.FieldType_FIELD_TYPE_PHONE:
		return "phone"
	case entityv1.FieldType_FIELD_TYPE_URL:
		return "url"
	default:
		return ""
	}
}
