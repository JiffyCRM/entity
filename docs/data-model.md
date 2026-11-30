# Data Model — Entity Service (DDL)

This service owns only the **definitions** of entities and fields.  
Actual record data (DML) lives in other services.

## Tables

### `entity_definition`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | |
| organization_id | UUID NOT NULL | Tenant isolation |
| name | TEXT NOT NULL | Slug, unique per organization |
| display_name | TEXT NOT NULL | Human-readable name |
| description | TEXT NOT NULL | **MCP description**. Locked when `is_default = true` |
| is_default | BOOLEAN NOT NULL | `true` for seeded core entities |
| created_by | UUID NOT NULL | `internal_id` of the creator |
| created_at | TIMESTAMPTZ | |
| updated_at | TIMESTAMPTZ | |

**Constraints**
- `UNIQUE (organization_id, name)`
- Index on `(organization_id)`
- Index on `(organization_id, is_default)`

### `field_definition`

| Column | Type | Notes |
|--------|------|-------|
| id | UUID PK | |
| entity_id | UUID NOT NULL | FK → entity_definition ON DELETE CASCADE |
| organization_id | UUID NOT NULL | Denormalized for easy scoping |
| name | TEXT NOT NULL | Slug, unique per entity |
| display_name | TEXT NOT NULL | |
| description | TEXT NOT NULL | **MCP description**. Locked when `is_default = true` |
| field_type | TEXT NOT NULL | See allowed values below |
| is_required | BOOLEAN | |
| is_unique | BOOLEAN | |
| is_sensitive | BOOLEAN | Default sensitivity for agents |
| is_default | BOOLEAN | `true` for seeded core fields |
| enum_options | JSONB | Only meaningful for `enum` |
| reference_entity_id | UUID | Only for `reference` type |
| sort_order | INT | Display order |
| created_by | UUID | |
| created_at / updated_at | TIMESTAMPTZ | |

**Allowed `field_type` values**
```
text, number, enum, boolean, date, datetime,
reference, email, phone, url
```

**Constraints**
- `UNIQUE (entity_id, name)`
- FK to `entity_definition`
- Optional FK for `reference_entity_id`

## Important rules enforced in application code

1. **MCP description lock**  
   If `is_default = true`, any attempt to change `description` is rejected with `PermissionDenied` / clear error message.

2. **Organization isolation**  
   Every query and mutation is scoped by `organization_id`.  
   `organization_id` on a field must match its parent entity.

3. **Deletion**  
   Deleting an entity cascades to its fields (via FK).  
   Default entities **can** be deleted (structure is fully editable). Only the MCP description is protected.

4. **No DML here**  
   This schema never stores actual Account/Contact/Deal rows.
