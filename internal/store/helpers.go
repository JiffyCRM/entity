package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntityRow(row rowScanner) (EntityDefinition, error) {
	var entity EntityDefinition
	if err := row.Scan(
		&entity.ID,
		&entity.OrganizationID,
		&entity.Name,
		&entity.DisplayName,
		&entity.Description,
		&entity.IsDefault,
		&entity.CreatedBy,
		&entity.CreatedAt,
		&entity.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EntityDefinition{}, ErrNotFound
		}
		return EntityDefinition{}, err
	}
	return entity, nil
}

func scanFieldRow(row rowScanner) (FieldDefinition, error) {
	var field FieldDefinition
	var refID *uuid.UUID
	var enumOptions []byte
	if err := row.Scan(
		&field.ID,
		&field.EntityID,
		&field.OrganizationID,
		&field.Name,
		&field.DisplayName,
		&field.Description,
		&field.FieldType,
		&field.IsRequired,
		&field.IsUnique,
		&field.IsSensitive,
		&field.IsDefault,
		&enumOptions,
		&refID,
		&field.SortOrder,
		&field.CreatedBy,
		&field.CreatedAt,
		&field.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FieldDefinition{}, ErrNotFound
		}
		return FieldDefinition{}, err
	}
	if len(enumOptions) > 0 {
		var options []string
		if err := json.Unmarshal(enumOptions, &options); err != nil {
			return FieldDefinition{}, fmt.Errorf("parse enum options: %w", err)
		}
		field.EnumOptions = options
	}
	field.ReferenceEntityID = refID
	return field, nil
}

func newID() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}
	return id
}

func uniqueConstraint(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return pgErr.ConstraintName, true
	}
	return "", false
}
