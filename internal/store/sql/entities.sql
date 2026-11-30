-- name: entity_create
INSERT INTO entity_definition (
    id, organization_id, name, display_name, description, is_default, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, organization_id, name, display_name, description, is_default, created_by, created_at, updated_at;

-- name: entity_get
SELECT id, organization_id, name, display_name, description, is_default, created_by, created_at, updated_at
FROM entity_definition
WHERE id = $1 AND organization_id = $2;

-- name: entity_update
UPDATE entity_definition
SET display_name = COALESCE($3, display_name),
    description = COALESCE($4, description),
    updated_at = now()
WHERE id = $1 AND organization_id = $2
RETURNING id, organization_id, name, display_name, description, is_default, created_by, created_at, updated_at;

-- name: entity_delete
DELETE FROM entity_definition
WHERE id = $1 AND organization_id = $2;

-- name: entity_list
SELECT id, organization_id, name, display_name, description, is_default, created_by, created_at, updated_at
FROM entity_definition
WHERE organization_id = $1
ORDER BY created_at, id;

-- name: seed_entity
INSERT INTO entity_definition (
    id, organization_id, name, display_name, description, is_default, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, organization_id, name, display_name, description, is_default, created_by, created_at, updated_at;
