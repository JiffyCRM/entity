# Architecture — Entity Service

## Purpose

Own the **DDL** (entity + field definitions) for every organization in JiffyCRM.

This service answers:

- What entities exist in this organization?
- What fields does each entity have?
- What is the MCP description of each field?
- Which fields are sensitive by default?

It does **not** store or serve actual record data.

## Components

```
┌─────────────┐     gRPC      ┌──────────────────┐
│     UI      │ ────────────► │  entity-service  │
│  (Next.js)  │               │                  │
└─────────────┘               │  - Entity CRUD   │
                              │  - Field CRUD    │
┌─────────────┐     gRPC      │  - Seed defaults │
│ membership  │ ◄──────────── │  - Description   │
│             │  CheckPerm    │    lock          │
└─────────────┘               └────────┬─────────┘
                                       │
                                       ▼
                              ┌──────────────────┐
                              │ entity Postgres  │
                              │ (dedicated DB)   │
                              └──────────────────┘
```

## Key flows

### 1. Organization created
1. `membership` creates the organization + Owner role.
2. `membership` (or a bootstrap job) calls `entity.SeedDefaultEntities`.
3. Entity service inserts the standard entities (Account, Contact, Lead, Deal, …) and their fields with `is_default = true` and carefully written MCP descriptions.

### 2. User creates a custom entity
1. UI calls `CreateEntity` with `x-user-id`.
2. Service checks permission `entity.definition.create` via membership.
3. Inserts row with `is_default = false`.

### 3. User tries to edit MCP description of a default field
1. UI shows the field as read-only for the description.
2. If the request still reaches the backend, `UpdateField` / `UpdateEntity` detects `is_default = true` and a changed description → returns error.
3. UI displays the rejection message.

### 4. List entities + fields (for UI forms and MCP)
- `ListEntities` + `ListFields` return the full definition set for an organization.
- Future MCP `Describe` implementation will use these definitions to build tool schemas, excluding sensitive fields.

## Design decisions

| Decision | Choice | Reason |
|----------|--------|--------|
| Storage | Dedicated PostgreSQL | Consistency with other JiffyCRM services, strong isolation |
| Default entities | Seeded, fully deletable | Maximum flexibility while still providing good defaults |
| MCP description | Locked on defaults | Agents need stable, high-quality descriptions |
| Sensitivity | Field-level default flag | Simple, enforceable before any DML exists |
| DML | Explicitly out of scope | Keeps this service focused and small |

## Communication rules

- Requires `x-user-id` metadata on every RPC (except health).
- Always calls membership for permission checks on mutating operations.
- Never reads or writes another service’s database.
