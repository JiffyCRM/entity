package service

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	entityv1 "github.com/JiffyCRM/entity/api/entity/v1"
	"github.com/JiffyCRM/entity/internal/store"
)

func entityToProto(e store.EntityDefinition) *entityv1.EntityDefinition {
	return &entityv1.EntityDefinition{
		Id:             e.ID.String(),
		OrganizationId: e.OrganizationID.String(),
		Name:           e.Name,
		DisplayName:    e.DisplayName,
		Description:    e.Description,
		IsDefault:      e.IsDefault,
		CreatedBy:      e.CreatedBy.String(),
		CreatedAt:      timestamppb.New(e.CreatedAt),
		UpdatedAt:      timestamppb.New(e.UpdatedAt),
	}
}

func fieldToProto(f store.FieldDefinition) *entityv1.FieldDefinition {
	proto := &entityv1.FieldDefinition{
		Id:             f.ID.String(),
		EntityId:       f.EntityID.String(),
		OrganizationId: f.OrganizationID.String(),
		Name:           f.Name,
		DisplayName:    f.DisplayName,
		Description:    f.Description,
		FieldType:      fieldTypeToProto(f.FieldType),
		IsRequired:     f.IsRequired,
		IsUnique:       f.IsUnique,
		IsSensitive:    f.IsSensitive,
		IsDefault:      f.IsDefault,
		EnumOptions:    f.EnumOptions,
		SortOrder:      int32(f.SortOrder),
		CreatedBy:      f.CreatedBy.String(),
		CreatedAt:      timestamppb.New(f.CreatedAt),
		UpdatedAt:      timestamppb.New(f.UpdatedAt),
	}
	if f.ReferenceEntityID != nil {
		proto.ReferenceEntityId = f.ReferenceEntityID.String()
	}
	return proto
}

func fieldTypeToProto(raw string) entityv1.FieldType {
	switch raw {
	case "text":
		return entityv1.FieldType_FIELD_TYPE_TEXT
	case "number":
		return entityv1.FieldType_FIELD_TYPE_NUMBER
	case "enum":
		return entityv1.FieldType_FIELD_TYPE_ENUM
	case "boolean":
		return entityv1.FieldType_FIELD_TYPE_BOOLEAN
	case "date":
		return entityv1.FieldType_FIELD_TYPE_DATE
	case "datetime":
		return entityv1.FieldType_FIELD_TYPE_DATETIME
	case "reference":
		return entityv1.FieldType_FIELD_TYPE_REFERENCE
	case "email":
		return entityv1.FieldType_FIELD_TYPE_EMAIL
	case "phone":
		return entityv1.FieldType_FIELD_TYPE_PHONE
	case "url":
		return entityv1.FieldType_FIELD_TYPE_URL
	default:
		return entityv1.FieldType_FIELD_TYPE_UNSPECIFIED
	}
}

var _ = time.Time{}
