package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (s *Postgres) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Postgres) CreateEntity(ctx context.Context, input CreateEntityInput) (EntityDefinition, error) {
	return scanEntityRow(s.pool.QueryRow(ctx, query("entity_create"),
		input.ID, input.OrganizationID, input.Name, input.DisplayName, input.Description, false, input.CreatedBy))
}

func (s *Postgres) GetEntity(ctx context.Context, input GetEntityInput) (EntityDefinition, error) {
	return scanEntityRow(s.pool.QueryRow(ctx, query("entity_get"), input.ID, input.OrganizationID))
}

func (s *Postgres) UpdateEntity(ctx context.Context, input UpdateEntityInput) (EntityDefinition, error) {
	return scanEntityRow(s.pool.QueryRow(ctx, query("entity_update"),
		input.ID, input.OrganizationID, optionalString(input.DisplayName), optionalString(input.Description)))
}

func (s *Postgres) DeleteEntity(ctx context.Context, input DeleteEntityInput) error {
	tag, err := s.pool.Exec(ctx, query("entity_delete"), input.ID, input.OrganizationID)
	if err != nil {
		return fmt.Errorf("delete entity: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Postgres) ListEntities(ctx context.Context, input ListEntitiesInput) ([]EntityDefinition, error) {
	rows, err := s.pool.Query(ctx, query("entity_list"), input.OrganizationID)
	if err != nil {
		return nil, fmt.Errorf("query entities: %w", err)
	}
	defer rows.Close()

	entities := make([]EntityDefinition, 0)
	for rows.Next() {
		entity, err := scanEntityRow(rows)
		if err != nil {
			return nil, err
		}
		entities = append(entities, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entities: %w", err)
	}
	return entities, nil
}

func (s *Postgres) CreateField(ctx context.Context, input CreateFieldInput) (FieldDefinition, error) {
	return scanFieldRow(s.pool.QueryRow(ctx, query("field_create"),
		input.ID, input.EntityID, input.OrganizationID, input.Name, input.DisplayName, input.Description,
		input.FieldType, input.IsRequired, input.IsUnique, input.IsSensitive, input.IsDefault,
		optionalJSONEnumOptions(input.EnumOptions), optionalUUID(input.ReferenceEntityID), input.SortOrder, input.CreatedBy))
}

func (s *Postgres) GetField(ctx context.Context, input GetFieldInput) (FieldDefinition, error) {
	return scanFieldRow(s.pool.QueryRow(ctx, query("field_get"), input.ID, input.OrganizationID))
}

func (s *Postgres) UpdateField(ctx context.Context, input UpdateFieldInput) (FieldDefinition, error) {
	return scanFieldRow(s.pool.QueryRow(ctx, query("field_update"),
		input.ID, input.OrganizationID,
		optionalString(input.DisplayName),
		optionalString(input.Description),
		optionalBoolPtr(input.IsRequired),
		optionalBoolPtr(input.IsUnique),
		optionalBoolPtr(input.IsSensitive),
		optionalJSONEnumOptions(input.EnumOptions),
		optionalUUID(input.ReferenceEntityID),
		optionalIntPtr(input.SortOrder)))
}

func (s *Postgres) DeleteField(ctx context.Context, input DeleteFieldInput) error {
	tag, err := s.pool.Exec(ctx, query("field_delete"), input.ID, input.OrganizationID)
	if err != nil {
		return fmt.Errorf("delete field: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Postgres) ListFields(ctx context.Context, input ListFieldsInput) ([]FieldDefinition, error) {
	rows, err := s.pool.Query(ctx, query("field_list"), input.OrganizationID, input.EntityID)
	if err != nil {
		return nil, fmt.Errorf("query fields: %w", err)
	}
	defer rows.Close()

	fields := make([]FieldDefinition, 0)
	for rows.Next() {
		field, err := scanFieldRow(rows)
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fields: %w", err)
	}
	return fields, nil
}

func (s *Postgres) SeedEntity(ctx context.Context, input SeedEntityInput) (EntityDefinition, error) {
	return scanEntityRow(s.pool.QueryRow(ctx, query("seed_entity"),
		input.ID, input.OrganizationID, input.Name, input.DisplayName, input.Description, true, input.CreatedBy))
}

func (s *Postgres) SeedField(ctx context.Context, input SeedFieldInput) (FieldDefinition, error) {
	return scanFieldRow(s.pool.QueryRow(ctx, query("seed_field"),
		input.ID, input.EntityID, input.OrganizationID, input.Name, input.DisplayName, input.Description,
		input.FieldType, input.IsRequired, input.IsUnique, input.IsSensitive, true,
		optionalJSONEnumOptions(input.EnumOptions), optionalUUID(input.ReferenceEntityID), input.SortOrder, input.CreatedBy))
}

func optionalString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func optionalBoolPtr(value *bool) any {
	if value == nil {
		return nil
	}
	return *value
}

func optionalIntPtr(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func optionalUUID(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return *value
}

func optionalJSONEnumOptions(options []string) any {
	if options == nil {
		return []string{}
	}
	return options
}
