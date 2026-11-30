# API Reference — Entity Service

All RPCs (except health) require the gRPC metadata key:

```
x-user-id: <internal_id from identity-link>
```

## Entities

### CreateEntity
Creates a new custom entity (`is_default = false`).

**Permission:** `entity.definition.create`

### GetEntity / ListEntities
**Permission:** `entity.definition.read`

### UpdateEntity
Can change `display_name` and `description`.

If the entity has `is_default = true` and the caller tries to change `description`, the RPC returns:

```
PermissionDenied: cannot modify MCP description of a default entity/field
```

**Permission:** `entity.definition.update`

### DeleteEntity
Deletes the entity and all of its fields (CASCADE).  
Default entities **can** be deleted.

**Permission:** `entity.definition.delete`

## Fields

### CreateField
Adds a field to an existing entity.

**Permission:** `entity.field.create`

### UpdateField
Same description-lock rule as entities.

**Permission:** `entity.field.update`

### DeleteField
**Permission:** `entity.field.delete`

## Bootstrap

### SeedDefaultEntities
Inserts the platform’s standard entities and fields for a newly created organization.  
All created rows have `is_default = true` and carefully written MCP descriptions.

Intended to be called only by membership (or an internal bootstrap job) right after organization creation.

**Permission:** `entity.seed` (or internal only)

## Error codes

| Situation | gRPC code |
|-----------|-----------|
| Missing x-user-id | Unauthenticated |
| No permission | PermissionDenied |
| Trying to change description on default | PermissionDenied |
| Entity/field not found | NotFound |
| Duplicate name in org/entity | AlreadyExists |
| Invalid field_type | InvalidArgument |
