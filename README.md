# Entity Service

Go + gRPC + PostgreSQL service that owns the **DDL** (entity and field definitions) for JiffyCRM.

This service is responsible for:

- Entity definitions (both default/system and fully custom)
- Field definitions (text, number, enum, boolean, date, reference, …)
- MCP descriptions for agents
- Sensitivity defaults on fields
- The rule that default entities/fields cannot have their MCP description changed

**Out of scope for this service (DML will live elsewhere):**
- Actual record data (Accounts, Contacts, Deals, custom entity instances)
- Ownership, archive/restore of records
- Relations between records

## Key design rules

| Rule | Behavior |
|------|----------|
| `is_default = true` | Seeded core entities/fields. Structure is still fully editable. |
| MCP description lock | When `is_default = true`, the `description` field **cannot** be changed. Backend rejects the update; UI shows a rejection message. |
| Organization scoping | Every definition is owned by an `organization_id`. |
| Permissions | All mutating operations require the appropriate permission from the membership service. |

## Responsibilities

- CRUD for `entity_definition`
- CRUD for `field_definition`
- List entities + fields for an organization (used by UI and by MCP Describe)
- Seed default entities when an organization is created (called by membership or a bootstrap job)
- Enforce the MCP description lock on default items

## Documentation

| Document | Contents |
|----------|----------|
| [Architecture](docs/architecture.md) | Components, flows, decisions |
| [API reference](docs/api.md) | RPCs, validation, status codes |
| [Data model](docs/data-model.md) | Tables, constraints, indexes |
| [Security](docs/security.md) | Isolation, permission checks, description lock |
| [Development](docs/development.md) | Local setup, tests, proto generation |

## Layout

```
api/proto/entity/v1/entity.proto   gRPC contract
cmd/server/                        gRPC server entrypoint
cmd/migrate/                       Migration runner
internal/auth/                     x-user-id interceptor
internal/config/                   Environment configuration
internal/permission/               Permission code constants
internal/server/                   gRPC wiring, health, interceptors
internal/service/                  Handlers, authorization, description lock
internal/store/                    Store interface + pgx implementation
migrations/                        Schema
docs/                              Documentation
```

## Requirements

- Go 1.26.5+
- PostgreSQL 16+
- A reachable membership gRPC service (for permission checks)
- protoc only when regenerating the API

## Configuration

| Variable | Required | Default | Notes |
|----------|----------|---------|-------|
| DATABASE_URL | yes | - | Dedicated entity database |
| MEMBERSHIP_ADDR | no | localhost:50052 | membership gRPC address |
| GRPC_PORT | no | 50054 | gRPC listen port |
| LOG_LEVEL | no | info | debug, info, warn, error |

## Run locally

```bash
# Start dedicated Postgres (host port 5436)
docker compose up -d

# Apply migrations
export DATABASE_URL='postgres://entity:entity@localhost:5436/entity?sslmode=disable'
go run ./cmd/migrate up

# Start server
go run ./cmd/server
```

## API summary

| Group | RPCs |
|-------|------|
| Entities | CreateEntity, GetEntity, UpdateEntity, DeleteEntity, ListEntities |
| Fields | CreateField, GetField, UpdateField, DeleteField, ListFields |
| Bootstrap | SeedDefaultEntities (called on org creation) |

## Related services

- **membership** — organizations, roles, permissions (`CheckPermission`)
- **identity-link** — opaque user IDs
- **mcp-proto** — shared MCP Describe contract (this service will implement it later)
- Future record services — will consume the definitions from this service

## Version

See `VERSION`.
