package audit

// Event types appended by entity after successful entity/field mutations.
// These must match the log service catalogue.
const (
	EventCreateEntity = "create-entity"
	EventUpdateEntity = "update-entity"
	EventDeleteEntity = "delete-entity"
	EventCreateField  = "create-field"
	EventUpdateField  = "update-field"
	EventDeleteField  = "delete-field"
)
