# Security — Entity Service

## Isolation

- Every row carries `organization_id`.
- Every query is filtered by `organization_id`.
- gRPC interceptor requires `x-user-id`.
- Mutating RPCs call `membership.CheckPermission` before any write.

## MCP description lock

When `is_default = true`:

```go
if existing.IsDefault && req.Description != nil && *req.Description != existing.Description {
    return nil, status.Error(codes.PermissionDenied,
        "cannot modify MCP description of a default entity/field")
}
```

This rule is enforced in the service layer. The UI also prevents the edit and shows a rejection message.

## Permission codes (expected)

These will be registered in the membership permission catalogue:

```
entity.definition.create
entity.definition.read
entity.definition.update
entity.definition.delete
entity.field.create
entity.field.read
entity.field.update
entity.field.delete
entity.seed   // usually only for internal bootstrap
```

## Sensitive fields

`is_sensitive` is stored on the field definition.  
Actual filtering of sensitive data happens in the future DML / record services and in the MCP Describe implementation.  
This service only stores the flag.

## Audit

This service does not own the audit log.  
All successful mutations should eventually be recorded by the caller or by a central audit service (actor = the `x-user-id`).

## Threats considered

| Threat | Mitigation |
|--------|------------|
| Cross-tenant read/write | `organization_id` filter + future RLS |
| Unauthorized definition change | Permission check via membership |
| Agent receives bad/unstable descriptions | Description lock on defaults |
| Privilege escalation via field type | Strict `field_type` check constraint + validation |
