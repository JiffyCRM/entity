package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
	ErrUnknownPermission = errors.New("unknown permission code")
	ErrConflict          = errors.New("concurrent modification conflict")
	ErrInvalidArgument   = errors.New("invalid argument")
)

type EntityDefinition struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Name           string
	DisplayName    string
	Description    string
	IsDefault      bool
	CreatedBy      uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type FieldDefinition struct {
	ID                uuid.UUID
	EntityID          uuid.UUID
	OrganizationID    uuid.UUID
	Name              string
	DisplayName       string
	Description       string
	FieldType         string
	IsRequired        bool
	IsUnique          bool
	IsSensitive       bool
	IsDefault         bool
	EnumOptions       []string
	ReferenceEntityID *uuid.UUID
	SortOrder         int
	CreatedBy         uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CreateEntityInput struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Name           string
	DisplayName    string
	Description    string
	CreatedBy      uuid.UUID
}

type UpdateEntityInput struct {
	OrganizationID uuid.UUID
	ID             uuid.UUID
	DisplayName    *string
	Description    *string
}

type DeleteEntityInput struct {
	OrganizationID uuid.UUID
	ID             uuid.UUID
}

type GetEntityInput struct {
	OrganizationID uuid.UUID
	ID             uuid.UUID
}

type ListEntitiesInput struct {
	OrganizationID uuid.UUID
}

type CreateFieldInput struct {
	ID                uuid.UUID
	EntityID          uuid.UUID
	OrganizationID    uuid.UUID
	Name              string
	DisplayName       string
	Description       string
	FieldType         string
	IsRequired        bool
	IsUnique          bool
	IsSensitive       bool
	IsDefault         bool
	EnumOptions       []string
	ReferenceEntityID *uuid.UUID
	SortOrder         int
	CreatedBy         uuid.UUID
}

type UpdateFieldInput struct {
	OrganizationID    uuid.UUID
	ID                uuid.UUID
	DisplayName       *string
	Description       *string
	IsRequired        *bool
	IsUnique          *bool
	IsSensitive       *bool
	EnumOptions       []string
	ReferenceEntityID *uuid.UUID
	SortOrder         *int
}

type DeleteFieldInput struct {
	OrganizationID uuid.UUID
	ID             uuid.UUID
}

type GetFieldInput struct {
	OrganizationID uuid.UUID
	ID             uuid.UUID
}

type ListFieldsInput struct {
	OrganizationID uuid.UUID
	EntityID       uuid.UUID
}

type SeedEntityInput struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Name           string
	DisplayName    string
	Description    string
	IsDefault      bool
	CreatedBy      uuid.UUID
}

type SeedFieldInput struct {
	ID                uuid.UUID
	EntityID          uuid.UUID
	OrganizationID    uuid.UUID
	Name              string
	DisplayName       string
	Description       string
	FieldType         string
	IsRequired        bool
	IsUnique          bool
	IsSensitive       bool
	IsDefault         bool
	EnumOptions       []string
	ReferenceEntityID *uuid.UUID
	SortOrder         int
	CreatedBy         uuid.UUID
}

type Store interface {
	Ping(ctx context.Context) error

	CreateEntity(ctx context.Context, input CreateEntityInput) (EntityDefinition, error)
	GetEntity(ctx context.Context, input GetEntityInput) (EntityDefinition, error)
	UpdateEntity(ctx context.Context, input UpdateEntityInput) (EntityDefinition, error)
	DeleteEntity(ctx context.Context, input DeleteEntityInput) error
	ListEntities(ctx context.Context, input ListEntitiesInput) ([]EntityDefinition, error)

	CreateField(ctx context.Context, input CreateFieldInput) (FieldDefinition, error)
	GetField(ctx context.Context, input GetFieldInput) (FieldDefinition, error)
	UpdateField(ctx context.Context, input UpdateFieldInput) (FieldDefinition, error)
	DeleteField(ctx context.Context, input DeleteFieldInput) error
	ListFields(ctx context.Context, input ListFieldsInput) ([]FieldDefinition, error)

	SeedEntity(ctx context.Context, input SeedEntityInput) (EntityDefinition, error)
	SeedField(ctx context.Context, input SeedFieldInput) (FieldDefinition, error)
}
