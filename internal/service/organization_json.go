package service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"

	entityv1 "github.com/JiffyCRM/entity/api/entity/v1"
	"github.com/JiffyCRM/entity/internal/permission"
	"github.com/JiffyCRM/entity/internal/store"
)

// GetOrganizationEntitiesJson returns every entity definition for an
// organization together with its field definitions, both structured and as
// a single protojson document (the json field of the response).
func (s *EntityService) GetOrganizationEntitiesJson(ctx context.Context, req *entityv1.GetOrganizationEntitiesJsonRequest) (*entityv1.GetOrganizationEntitiesJsonResponse, error) {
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

	withFields := make([]*entityv1.EntityWithFields, 0, len(entities))
	for _, e := range entities {
		fields, err := s.store.ListFields(ctx, store.ListFieldsInput{
			OrganizationID: organizationID,
			EntityID:       e.ID,
		})
		if err != nil {
			return nil, s.mapStoreError("ListFields", err)
		}
		fieldProtos := make([]*entityv1.FieldDefinition, 0, len(fields))
		for _, f := range fields {
			fieldProtos = append(fieldProtos, fieldToProto(f))
		}
		withFields = append(withFields, &entityv1.EntityWithFields{
			Entity: entityToProto(e),
			Fields: fieldProtos,
		})
	}

	resp := &entityv1.GetOrganizationEntitiesJsonResponse{Entities: withFields}
	jsonBytes, err := protojson.Marshal(resp)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode entities json")
	}
	resp.Json = string(jsonBytes)
	return resp, nil
}
