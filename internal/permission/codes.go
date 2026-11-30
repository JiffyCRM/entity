package permission

// Permission codes used by the entity service.
// These must also be registered in the membership permission catalogue.

const (
	EntityDefinitionCreate = "entity.definition.create"
	EntityDefinitionRead   = "entity.definition.read"
	EntityDefinitionUpdate = "entity.definition.update"
	EntityDefinitionDelete = "entity.definition.delete"

	EntityFieldCreate = "entity.field.create"
	EntityFieldRead   = "entity.field.read"
	EntityFieldUpdate = "entity.field.update"
	EntityFieldDelete = "entity.field.delete"

	// Usually only granted to internal bootstrap / Owner
	EntitySeed = "entity.seed"
)
