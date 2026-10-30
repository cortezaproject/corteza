package types

// Kinds of a module change that costs data or breaks what uses it.
const (
	ModuleConsequenceFieldDeleted  = "fieldDeleted"
	ModuleConsequenceModuleDeleted = "moduleDeleted"
)

type (
	// ModuleConsequences is what saving or deleting a module would cost, one
	// entry per change that loses data or breaks what uses it.
	ModuleConsequences struct {
		Changes []*ModuleConsequence `json:"changes"`
	}

	// ModuleConsequence is one such change: the records holding values it
	// would lose, and every configuration using what it removes.
	ModuleConsequence struct {
		Kind    string `json:"kind"`
		FieldID uint64 `json:"fieldID,string,omitempty"`
		Field   string `json:"field,omitempty"`
		Label   string `json:"label,omitempty"`

		// Records is how many of the module's records hold a value that
		// would be lost; LiveRecords how many of the live version's do, for
		// a module on a draft, lost when the draft is published.
		Records     uint64 `json:"records"`
		LiveRecords uint64 `json:"liveRecords"`

		Uses []*ModuleConsequenceUse `json:"uses"`
	}

	// ModuleConsequenceUse is one place a configuration uses what a change
	// removes: the resource holding it, where in it, and how it is named
	// (see the resourceref FieldIn forms; "module" when it uses the module
	// as a whole).
	ModuleConsequenceUse struct {
		ResourceType string `json:"resourceType"`
		ResourceID   uint64 `json:"resourceID,string"`
		Name         string `json:"name"`
		Path         string `json:"path,omitempty"`
		Form         string `json:"form"`
	}
)

// ModuleConsequenceUseModule is the form of a use of the module as a whole.
const ModuleConsequenceUseModule = "module"
