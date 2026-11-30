-- Entity Service schema (DDL only)
-- Version: 0.1.0

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ---------------------------------------------------------------------------
-- entity_definition
-- ---------------------------------------------------------------------------
CREATE TABLE entity_definition (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL,
    name              TEXT NOT NULL,                     -- slug, unique per org
    display_name      TEXT NOT NULL,
    description       TEXT NOT NULL DEFAULT '',          -- MCP description
    is_default        BOOLEAN NOT NULL DEFAULT FALSE,
    created_by        UUID NOT NULL,                     -- internal_id
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT entity_definition_name_org_unique UNIQUE (organization_id, name)
);

CREATE INDEX entity_definition_organization_id_idx ON entity_definition (organization_id);
CREATE INDEX entity_definition_is_default_idx ON entity_definition (organization_id, is_default);

-- ---------------------------------------------------------------------------
-- field_definition
-- ---------------------------------------------------------------------------
CREATE TABLE field_definition (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id            UUID NOT NULL REFERENCES entity_definition(id) ON DELETE CASCADE,
    organization_id      UUID NOT NULL,
    name                 TEXT NOT NULL,                  -- slug, unique per entity
    display_name         TEXT NOT NULL,
    description          TEXT NOT NULL DEFAULT '',       -- MCP description (locked when is_default)
    field_type           TEXT NOT NULL,                  -- text, number, enum, boolean, date, ...
    is_required          BOOLEAN NOT NULL DEFAULT FALSE,
    is_unique            BOOLEAN NOT NULL DEFAULT FALSE,
    is_sensitive         BOOLEAN NOT NULL DEFAULT FALSE,
    is_default           BOOLEAN NOT NULL DEFAULT FALSE,
    enum_options         JSONB NOT NULL DEFAULT '[]',    -- only for enum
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

CREATE INDEX field_definition_entity_id_idx ON field_definition (entity_id);
CREATE INDEX field_definition_organization_id_idx ON field_definition (organization_id);
CREATE INDEX field_definition_is_default_idx ON field_definition (organization_id, is_default);

-- Keep organization_id consistent with parent entity (application must enforce;
-- we also add a composite FK style check via trigger or application logic).
