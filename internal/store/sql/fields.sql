-- name: field_create
INSERT INTO field_definition (
    id, entity_id, organization_id, name, display_name, description, field_type,
    is_required, is_unique, is_sensitive, is_default, enum_options, reference_entity_id, sort_order, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING id, entity_id, organization_id, name, display_name, description, field_type,
          is_required, is_unique, is_sensitive, is_default, enum_options, reference_entity_id, sort_order, created_by, created_at, updated_at;

-- name: field_get
SELECT id, entity_id, organization_id, name, display_name, description, field_type,
       is_required, is_unique, is_sensitive, is_default, enum_options, reference_entity_id, sort_order, created_by, created_at, updated_at
FROM field_definition
WHERE id = $1 AND organization_id = $2;

-- name: field_update
UPDATE field_definition
SET display_name = COALESCE($3, display_name),
    description = COALESCE($4, description),
    is_required = COALESCE($5, is_required),
    is_unique = COALESCE($6, is_unique),
    is_sensitive = COALESCE($7, is_sensitive),
    enum_options = $8,
    reference_entity_id = $9,
    sort_order = COALESCE($10, sort_order),
    updated_at = now()
WHERE id = $1 AND organization_id = $2
RETURNING id, entity_id, organization_id, name, display_name, description, field_type,
          is_required, is_unique, is_sensitive, is_default, enum_options, reference_entity_id, sort_order, created_by, created_at, updated_at;

-- name: field_delete
DELETE FROM field_definition
WHERE id = $1 AND organization_id = $2;

-- name: field_list
SELECT id, entity_id, organization_id, name, display_name, description, field_type,
       is_required, is_unique, is_sensitive, is_default, enum_options, reference_entity_id, sort_order, created_by, created_at, updated_at
FROM field_definition
WHERE entity_id = $2 AND organization_id = $1
ORDER BY sort_order, id;

-- name: seed_field
INSERT INTO field_definition (
    id, entity_id, organization_id, name, display_name, description, field_type,
    is_required, is_unique, is_sensitive, is_default, enum_options, reference_entity_id, sort_order, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING id, entity_id, organization_id, name, display_name, description, field_type,
          is_required, is_unique, is_sensitive, is_default, enum_options, reference_entity_id, sort_order, created_by, created_at, updated_at;
