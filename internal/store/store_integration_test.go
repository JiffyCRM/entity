package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/JiffyCRM/entity/internal/store"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	var dsn string

	if envDSN := os.Getenv("TEST_DATABASE_URL"); envDSN != "" {
		dsn = envDSN
	} else {
		container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
			tcpostgres.WithDatabase("entity"),
			tcpostgres.WithUsername("entity"),
			tcpostgres.WithPassword("entity"),
		)
		if err != nil {
			t.Skipf("Docker is not available for integration tests: %v", err)
		}
		t.Cleanup(func() {
			_ = container.Terminate(context.Background())
		})

		dsn, err = container.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			t.Fatalf("get container connection string: %v", err)
		}
	}

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse database config: %v", err)
	}
	poolConfig.MaxConns = 25

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("create database pool: %v", err)
	}
	t.Cleanup(pool.Close)

	deadline := time.Now().Add(45 * time.Second)
	for {
		pingCtx, pingCancel := context.WithTimeout(ctx, 2*time.Second)
		err = pool.Ping(pingCtx)
		pingCancel()
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("database did not become ready: %v", err)
		}
		time.Sleep(250 * time.Millisecond)
	}

	if err := applyMigrations(ctx, pool); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	return pool
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    BIGINT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`); err != nil {
		return err
	}

	upSQL := `
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE entity_definition (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL,
    name              TEXT NOT NULL,
    display_name      TEXT NOT NULL,
    description       TEXT NOT NULL DEFAULT '',
    is_default        BOOLEAN NOT NULL DEFAULT FALSE,
    created_by        UUID NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT entity_definition_name_org_unique UNIQUE (organization_id, name)
);

CREATE TABLE field_definition (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id            UUID NOT NULL REFERENCES entity_definition(id) ON DELETE CASCADE,
    organization_id      UUID NOT NULL,
    name                 TEXT NOT NULL,
    display_name         TEXT NOT NULL,
    description          TEXT NOT NULL DEFAULT '',
    field_type           TEXT NOT NULL,
    is_required          BOOLEAN NOT NULL DEFAULT FALSE,
    is_unique            BOOLEAN NOT NULL DEFAULT FALSE,
    is_sensitive         BOOLEAN NOT NULL DEFAULT FALSE,
    is_default           BOOLEAN NOT NULL DEFAULT FALSE,
    enum_options         JSONB NOT NULL DEFAULT '[]',
    reference_entity_id  UUID REFERENCES entity_definition(id) ON DELETE SET NULL,
    sort_order           INT NOT NULL DEFAULT 0,
    created_by           UUID NOT NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT field_definition_name_entity_unique UNIQUE (entity_id, name),
    CONSTRAINT field_definition_type_check CHECK (
        field_type IN (
            'text', 'number', 'enum', 'boolean', 'date', 'datetime',
            'reference', 'email', 'phone', 'url'
        )
    )
);
`
	if _, err := pool.Exec(ctx, upSQL); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES (1)"); err != nil {
		return err
	}
	return nil
}

func truncate(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `
		TRUNCATE field_definition, entity_definition CASCADE
	`); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

func TestStoreCreateGetEntity(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	userID := uuid.New()

	entity, err := st.CreateEntity(ctx, store.CreateEntityInput{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Name:           "account",
		DisplayName:    "Account",
		Description:    "A test account",
		CreatedBy:      userID,
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}
	if entity.OrganizationID != orgID {
		t.Fatalf("orgID = %s, want %s", entity.OrganizationID, orgID)
	}
	if entity.Name != "account" {
		t.Fatalf("name = %s, want account", entity.Name)
	}

	got, err := st.GetEntity(ctx, store.GetEntityInput{
		OrganizationID: orgID,
		ID:             entity.ID,
	})
	if err != nil {
		t.Fatalf("GetEntity() error = %v", err)
	}
	if got.ID != entity.ID {
		t.Fatalf("id = %s, want %s", got.ID, entity.ID)
	}
	if got.DisplayName != "Account" {
		t.Fatalf("display_name = %s, want Account", got.DisplayName)
	}
}

func TestStoreGetEntityNotFound(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	_, err := st.GetEntity(ctx, store.GetEntityInput{
		OrganizationID: orgID,
		ID:             uuid.New(),
	})
	if err != store.ErrNotFound {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestStoreListEntities(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	userID := uuid.New()

	for i := 0; i < 3; i++ {
		if _, err := st.CreateEntity(ctx, store.CreateEntityInput{
			ID:             uuid.New(),
			OrganizationID: orgID,
			Name:           "entity-" + string(rune('a'+i)),
			DisplayName:    "Entity " + string(rune('A'+i)),
			Description:    "desc",
			CreatedBy:      userID,
		}); err != nil {
			t.Fatalf("CreateEntity() error = %v", err)
		}
	}

	entities, err := st.ListEntities(ctx, store.ListEntitiesInput{
		OrganizationID: orgID,
	})
	if err != nil {
		t.Fatalf("ListEntities() error = %v", err)
	}
	if len(entities) != 3 {
		t.Fatalf("returned %d entities, want 3", len(entities))
	}
}

func TestStoreUpdateEntity(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	userID := uuid.New()

	entity, err := st.CreateEntity(ctx, store.CreateEntityInput{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Name:           "account",
		DisplayName:    "Account",
		Description:    "original",
		CreatedBy:      userID,
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}

	updated, err := st.UpdateEntity(ctx, store.UpdateEntityInput{
		OrganizationID: orgID,
		ID:             entity.ID,
		DisplayName:    strPtr("Updated Account"),
		Description:    strPtr("original"),
	})
	if err != nil {
		t.Fatalf("UpdateEntity() error = %v", err)
	}
	if updated.DisplayName != "Updated Account" {
		t.Fatalf("display_name = %s, want Updated Account", updated.DisplayName)
	}
}

func TestStoreDeleteEntity(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	userID := uuid.New()

	entity, err := st.CreateEntity(ctx, store.CreateEntityInput{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Name:           "account",
		DisplayName:    "Account",
		Description:    "desc",
		CreatedBy:      userID,
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}

	if err := st.DeleteEntity(ctx, store.DeleteEntityInput{
		OrganizationID: orgID,
		ID:             entity.ID,
	}); err != nil {
		t.Fatalf("DeleteEntity() error = %v", err)
	}

	_, err = st.GetEntity(ctx, store.GetEntityInput{
		OrganizationID: orgID,
		ID:             entity.ID,
	})
	if err != store.ErrNotFound {
		t.Fatalf("error = %v, want ErrNotFound after delete", err)
	}
}

func TestStoreCreateGetField(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	userID := uuid.New()

	entity, err := st.CreateEntity(ctx, store.CreateEntityInput{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Name:           "account",
		DisplayName:    "Account",
		Description:    "desc",
		CreatedBy:      userID,
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}

	field, err := st.CreateField(ctx, store.CreateFieldInput{
		ID:                uuid.New(),
		EntityID:          entity.ID,
		OrganizationID:    orgID,
		Name:              "name",
		DisplayName:       "Name",
		Description:       "Primary name",
		FieldType:         "text",
		IsRequired:        true,
		IsUnique:          false,
		IsSensitive:       false,
		IsDefault:         false,
		EnumOptions:       nil,
		ReferenceEntityID: nil,
		SortOrder:         10,
		CreatedBy:         userID,
	})
	if err != nil {
		t.Fatalf("CreateField() error = %v", err)
	}
	if field.EntityID != entity.ID {
		t.Fatalf("entity_id = %s, want %s", field.EntityID, entity.ID)
	}
	if field.FieldType != "text" {
		t.Fatalf("field_type = %s, want text", field.FieldType)
	}

	got, err := st.GetField(ctx, store.GetFieldInput{
		OrganizationID: orgID,
		ID:             field.ID,
	})
	if err != nil {
		t.Fatalf("GetField() error = %v", err)
	}
	if got.ID != field.ID {
		t.Fatalf("id = %s, want %s", got.ID, field.ID)
	}
	if got.IsRequired != true {
		t.Fatalf("is_required = %v, want true", got.IsRequired)
	}
}

func TestStoreListFields(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	userID := uuid.New()

	entity, err := st.CreateEntity(ctx, store.CreateEntityInput{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Name:           "account",
		DisplayName:    "Account",
		Description:    "desc",
		CreatedBy:      userID,
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}

	for i := 0; i < 3; i++ {
		if _, err := st.CreateField(ctx, store.CreateFieldInput{
			ID:                uuid.New(),
			EntityID:          entity.ID,
			OrganizationID:    orgID,
			Name:              "field-" + string(rune('a'+i)),
			DisplayName:       "Field " + string(rune('A'+i)),
			Description:       "desc",
			FieldType:         "text",
			IsRequired:        false,
			IsUnique:          false,
			IsSensitive:       false,
			IsDefault:         false,
			EnumOptions:       nil,
			ReferenceEntityID: nil,
			SortOrder:         10 * (i + 1),
			CreatedBy:         userID,
		}); err != nil {
			t.Fatalf("CreateField() error = %v", err)
		}
	}

	fields, err := st.ListFields(ctx, store.ListFieldsInput{
		OrganizationID: orgID,
		EntityID:       entity.ID,
	})
	if err != nil {
		t.Fatalf("ListFields() error = %v", err)
	}
	if len(fields) != 3 {
		t.Fatalf("returned %d fields, want 3", len(fields))
	}
}

func TestStoreDeleteField(t *testing.T) {
	pool := setupTestDB(t)
	st := store.NewPostgres(pool)
	ctx := context.Background()

	orgID := uuid.New()
	userID := uuid.New()

	entity, err := st.CreateEntity(ctx, store.CreateEntityInput{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Name:           "account",
		DisplayName:    "Account",
		Description:    "desc",
		CreatedBy:      userID,
	})
	if err != nil {
		t.Fatalf("CreateEntity() error = %v", err)
	}

	field, err := st.CreateField(ctx, store.CreateFieldInput{
		ID:                uuid.New(),
		EntityID:          entity.ID,
		OrganizationID:    orgID,
		Name:              "name",
		DisplayName:       "Name",
		Description:       "desc",
		FieldType:         "text",
		IsRequired:        false,
		IsUnique:          false,
		IsSensitive:       false,
		IsDefault:         false,
		EnumOptions:       nil,
		ReferenceEntityID: nil,
		SortOrder:         10,
		CreatedBy:         userID,
	})
	if err != nil {
		t.Fatalf("CreateField() error = %v", err)
	}

	if err := st.DeleteField(ctx, store.DeleteFieldInput{
		OrganizationID: orgID,
		ID:             field.ID,
	}); err != nil {
		t.Fatalf("DeleteField() error = %v", err)
	}

	_, err = st.GetField(ctx, store.GetFieldInput{
		OrganizationID: orgID,
		ID:             field.ID,
	})
	if err != store.ErrNotFound {
		t.Fatalf("error = %v, want ErrNotFound after delete", err)
	}
}

func strPtr(s string) *string {
	return &s
}
