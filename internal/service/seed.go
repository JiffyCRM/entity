package service

// DefaultEntities describes the platform-owned entities that are seeded
// when a new organization is created.
// All of them are created with is_default = true.
// Their MCP descriptions are locked and cannot be changed later.

type DefaultField struct {
	Name        string
	DisplayName string
	Description string // MCP description — locked
	FieldType   string
	IsRequired  bool
	IsUnique    bool
	IsSensitive bool
	EnumOptions []string
	SortOrder   int
}

type DefaultEntity struct {
	Name        string
	DisplayName string
	Description string // MCP description — locked
	Fields      []DefaultField
}

// DefaultEntities is the canonical list of entities every new organization receives.
// Keep descriptions clear and useful for agents.
var DefaultEntities = []DefaultEntity{
	{
		Name:        "account",
		DisplayName: "Account",
		Description: "An organization or company that the tenant does business with. Central record for B2B relationships.",
		Fields: []DefaultField{
			{Name: "name", DisplayName: "Name", Description: "Primary name of the account. Mandatory.", FieldType: "text", IsRequired: true, SortOrder: 10},
			{Name: "website", DisplayName: "Website", Description: "Public website URL of the account.", FieldType: "url", SortOrder: 20},
			{Name: "type", DisplayName: "Type", Description: "User-defined account type (e.g. Customer, Partner, Prospect).", FieldType: "text", SortOrder: 30},
			{Name: "description", DisplayName: "Description", Description: "Free-text description of the account.", FieldType: "text", SortOrder: 40},
			{Name: "phone", DisplayName: "Phone", Description: "Primary phone number. Sensitive by default.", FieldType: "phone", IsSensitive: true, SortOrder: 50},
			{Name: "email", DisplayName: "Email", Description: "Primary email address. Sensitive by default.", FieldType: "email", IsSensitive: true, SortOrder: 60},
			{Name: "country", DisplayName: "Country", Description: "Country where the account is located.", FieldType: "text", SortOrder: 70},
			{Name: "address", DisplayName: "Address", Description: "Street address. Sensitive by default.", FieldType: "text", IsSensitive: true, SortOrder: 80},
			{Name: "postal_code", DisplayName: "Postal Code", Description: "Postal / ZIP code. Sensitive by default.", FieldType: "text", IsSensitive: true, SortOrder: 90},
		},
	},
	{
		Name:        "contact",
		DisplayName: "Contact",
		Description: "A person associated with an account. Decision makers, influencers, and other individuals.",
		Fields: []DefaultField{
			{Name: "name", DisplayName: "Name", Description: "Full name of the contact. Mandatory.", FieldType: "text", IsRequired: true, SortOrder: 10},
			{Name: "account_id", DisplayName: "Account", Description: "The account this contact belongs to. Mandatory.", FieldType: "reference", IsRequired: true, SortOrder: 20},
			{Name: "title", DisplayName: "Title", Description: "Job title of the contact.", FieldType: "text", SortOrder: 30},
			{Name: "description", DisplayName: "Description", Description: "Free-text notes about the contact.", FieldType: "text", SortOrder: 40},
			{Name: "phone", DisplayName: "Phone", Description: "Phone number. Sensitive by default.", FieldType: "phone", IsSensitive: true, SortOrder: 50},
			{Name: "email", DisplayName: "Email", Description: "Email address. Sensitive by default.", FieldType: "email", IsSensitive: true, SortOrder: 60},
			{Name: "country", DisplayName: "Country", Description: "Country of the contact.", FieldType: "text", SortOrder: 70},
			{Name: "city", DisplayName: "City", Description: "City of the contact.", FieldType: "text", SortOrder: 80},
			{Name: "address", DisplayName: "Address", Description: "Street address. Sensitive by default.", FieldType: "text", IsSensitive: true, SortOrder: 90},
			{Name: "postal_code", DisplayName: "Postal Code", Description: "Postal / ZIP code. Sensitive by default.", FieldType: "text", IsSensitive: true, SortOrder: 100},
		},
	},
	{
		Name:        "lead",
		DisplayName: "Lead",
		Description: "A potential customer that has not yet been qualified or converted into an Account + Contact.",
		Fields: []DefaultField{
			{Name: "name", DisplayName: "Name", Description: "Name of the lead. Mandatory.", FieldType: "text", IsRequired: true, SortOrder: 10},
			{Name: "company", DisplayName: "Company", Description: "Company name associated with the lead.", FieldType: "text", SortOrder: 20},
			{Name: "title", DisplayName: "Title", Description: "Job title of the lead.", FieldType: "text", SortOrder: 30},
			{Name: "email", DisplayName: "Email", Description: "Email address. Sensitive by default.", FieldType: "email", IsSensitive: true, SortOrder: 40},
			{Name: "phone", DisplayName: "Phone", Description: "Phone number. Sensitive by default.", FieldType: "phone", IsSensitive: true, SortOrder: 50},
			{Name: "source", DisplayName: "Source", Description: "Where the lead came from (can be customized by the organization).", FieldType: "text", SortOrder: 60},
			{Name: "status", DisplayName: "Status", Description: "Current qualification status of the lead.", FieldType: "enum", EnumOptions: []string{"new", "contacted", "qualified", "unqualified", "converted"}, SortOrder: 70},
			{Name: "description", DisplayName: "Description", Description: "Free-text notes about the lead.", FieldType: "text", SortOrder: 80},
			{Name: "country", DisplayName: "Country", Description: "Country of the lead.", FieldType: "text", SortOrder: 90},
			{Name: "city", DisplayName: "City", Description: "City of the lead.", FieldType: "text", SortOrder: 100},
		},
	},
	{
		Name:        "deal",
		DisplayName: "Deal",
		Description: "A potential sale linked to an account. Tracks value, stage, and expected close date.",
		Fields: []DefaultField{
			{Name: "name", DisplayName: "Name", Description: "Name of the deal. Mandatory.", FieldType: "text", IsRequired: true, SortOrder: 10},
			{Name: "account_id", DisplayName: "Account", Description: "The account this deal belongs to. Mandatory.", FieldType: "reference", IsRequired: true, SortOrder: 20},
			{Name: "stage", DisplayName: "Stage", Description: "Current stage in the sales pipeline. Mandatory.", FieldType: "text", IsRequired: true, SortOrder: 30},
			{Name: "value", DisplayName: "Value", Description: "Monetary value of the deal. Can be marked sensitive by the organization.", FieldType: "number", SortOrder: 40},
			{Name: "currency", DisplayName: "Currency", Description: "Currency code for the deal value (e.g. USD, EUR).", FieldType: "text", SortOrder: 50},
			{Name: "probability", DisplayName: "Probability", Description: "Win probability (0-100). Can be marked sensitive.", FieldType: "number", SortOrder: 60},
			{Name: "expected_close_date", DisplayName: "Expected Close Date", Description: "Date the deal is expected to close.", FieldType: "date", SortOrder: 70},
			{Name: "description", DisplayName: "Description", Description: "Free-text notes about the deal.", FieldType: "text", SortOrder: 80},
			{Name: "pipeline", DisplayName: "Pipeline", Description: "Sales pipeline this deal belongs to.", FieldType: "text", SortOrder: 90},
		},
	},
	{
		Name:        "activity",
		DisplayName: "Activity",
		Description: "Any interaction related to an account, contact, lead, or deal (Note, Call, Meeting, Email, Task, or custom types).",
		Fields: []DefaultField{
			{Name: "subject", DisplayName: "Subject", Description: "Short subject of the activity. Mandatory.", FieldType: "text", IsRequired: true, SortOrder: 10},
			{Name: "type", DisplayName: "Type", Description: "Type of activity (Note, Call, Meeting, Email, Task, or custom).", FieldType: "text", SortOrder: 20},
			{Name: "description", DisplayName: "Description", Description: "Detailed notes about the activity.", FieldType: "text", SortOrder: 30},
			{Name: "date_time", DisplayName: "Date / Time", Description: "When the activity occurred or is scheduled.", FieldType: "datetime", SortOrder: 40},
			{Name: "duration", DisplayName: "Duration", Description: "Duration of the activity in minutes.", FieldType: "number", SortOrder: 50},
			{Name: "outcome", DisplayName: "Outcome", Description: "Result or outcome of the activity.", FieldType: "text", SortOrder: 60},
		},
	},
	{
		Name:        "task",
		DisplayName: "Task",
		Description: "An actionable item that can be assigned to a user. Supports due dates, priority, and related records.",
		Fields: []DefaultField{
			{Name: "title", DisplayName: "Title", Description: "Title of the task. Mandatory.", FieldType: "text", IsRequired: true, SortOrder: 10},
			{Name: "due_date", DisplayName: "Due Date", Description: "When the task is due.", FieldType: "date", SortOrder: 20},
			{Name: "priority", DisplayName: "Priority", Description: "Priority level of the task.", FieldType: "enum", EnumOptions: []string{"low", "medium", "high", "urgent"}, SortOrder: 30},
			{Name: "status", DisplayName: "Status", Description: "Current status of the task.", FieldType: "enum", EnumOptions: []string{"open", "in_progress", "completed", "cancelled"}, SortOrder: 40},
			{Name: "description", DisplayName: "Description", Description: "Detailed description of the task.", FieldType: "text", SortOrder: 50},
		},
	},
}
