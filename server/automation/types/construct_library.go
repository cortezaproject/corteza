package types

type (
	// Trigger definitions
	ConstructTrigger struct {
		ResourceType string                       `json:"resourceType"`
		EventType    string                       `json:"eventType"`
		Groups       []string                     `json:"groups,omitempty"`
		GroupIcon    *NgAutomationIcon            `json:"groupIcon,omitempty"`
		Meta         *ConstructTriggerMeta        `json:"meta,omitempty"`
		Constraints  []ConstructTriggerConstraint `json:"constraints"`
		Properties   []ConstructTriggerProperty   `json:"properties"`

		Segments []ConstructSegment `json:"segments"`
	}

	ConstructTriggerMeta struct {
		Short       string            `json:"short,omitempty"`
		Description string            `json:"description,omitempty"`
		Icon        *NgAutomationIcon `json:"icon,omitempty"`
	}

	ConstructTriggerProperty struct {
		Name string                       `json:"name"`
		Type string                       `json:"type"`
		Meta ConstructTriggerPropertyMeta `json:"meta,omitempty"`
	}

	ConstructTriggerPropertyMeta struct {
		Short       string `json:"short,omitempty"`
		Description string `json:"description,omitempty"`
	}

	ConstructTriggerConstraint struct {
		Name     string                         `json:"name"`
		Types    []string                       `json:"types"`
		Required bool                           `json:"required,omitempty"`
		Meta     ConstructTriggerConstraintMeta `json:"meta,omitempty"`
	}

	ConstructTriggerConstraintMeta struct {
		Short       string `json:"short,omitempty"`
		Description string `json:"description,omitempty"`
	}

	// Function definitions
	ConstructFunction struct {
		Ref       string                 `json:"ref,omitempty"`
		Kind      string                 `json:"kind,omitempty"`
		Groups    []string               `json:"groups,omitempty"`
		GroupIcon *NgAutomationIcon      `json:"groupIcon,omitempty"`
		Meta      *ConstructFunctionMeta `json:"meta,omitempty"`

		Parameters ParamSet `json:"parameters,omitempty"`
		Results    ParamSet `json:"results,omitempty"`

		Segments []ConstructSegment `json:"segments"`

		ArgsMerger FunctionMerger  `json:"-"`
		Handler    FunctionHandler `json:"-"`
		Iterator   IteratorHandler `json:"-"`

		Labels   map[string]string `json:"labels,omitempty"`
		Disabled bool              `json:"disabled,omitempty"`
	}

	ConstructFunctionMeta struct {
		Short       string            `json:"short,omitempty"`
		Description string            `json:"description,omitempty"`
		Icon        *NgAutomationIcon `json:"icon,omitempty"`
		Weight      int               `json:"weight,omitempty"`
	}

	// UI structure
	ConstructSegment struct {
		Meta     ConstructSegmentMeta `json:"meta,omitempty"`
		Sections []ConstructSection   `json:"sections,omitempty"`
	}

	ConstructSegmentMeta struct {
		Short       string `json:"short,omitempty"`
		Description string `json:"description,omitempty"`
	}

	ConstructSection struct {
		Meta     ConstructSectionMeta `json:"meta,omitempty"`
		Elements []SectionElement     `json:"elements,omitempty"`
	}

	ConstructSectionMeta struct {
		Short       string `json:"short,omitempty"`
		Description string `json:"description,omitempty"`
	}

	SectionElement struct {
		Action struct{}            `json:"action,omitempty"`
		Input  SectionElementInput `json:"input,omitempty"`
	}

	SectionElementInput struct {
		Type        string       `json:"type,omitempty"`
		Label       string       `json:"label,omitempty"`
		Description string       `json:"description,omitempty"`
		Placeholder string       `json:"placeholder,omitempty"`
		Argument    string       `json:"argument,omitempty"`
		Required    bool         `json:"required,omitempty"`
		Advanced    bool         `json:"advanced,omitempty"`
		Options     []SelectItem `json:"options,omitempty"`
		Default     interface{}  `json:"default,omitempty"`
		Disabled    bool         `json:"disabled,omitempty"`

		// Hidden keeps the input out of the form while still binding its
		// argument — for a value resolved for the user, not chosen by them.
		Hidden bool `json:"hidden,omitempty"`

		// Context defines data dependencies between inputs
		Context SectionElementInputContext `json:"context,omitempty"`
		// Visual is for styling/display options
		Visual struct{} `json:"visual,omitempty"`
	}

	SelectItem struct {
		Label string `json:"label,omitempty"`
		Value string `json:"value,omitempty"`

		// Scoped marks an option offered only to automations of ProjectID
		// (0: to automations outside projects), as a configured connection is.
		Scoped    bool   `json:"-"`
		ProjectID uint64 `json:"-"`
	}

	SectionElementInputContext struct {
		// DependsOn maps prop names to source argument names
		// e.g., {"namespaceID": "namespace"} means this input needs
		// the value of "namespace" argument passed as "namespaceID" prop
		DependsOn map[string]string `json:"dependsOn,omitempty"`

		// VisibleWhen maps a source argument name to the value it must hold
		// for this input to show; every pair must match, or the input hides.
		VisibleWhen map[string]string `json:"visibleWhen,omitempty"`

		// VisibleWhenPicked lists arguments that must hold a value picked in
		// the form for this input to show; empty or bound to an earlier step's
		// output, the input hides — e.g. Variables until a template is chosen.
		VisibleWhenPicked []string `json:"visibleWhenPicked,omitempty"`

		// ReferenceReadonly makes this input's reference chip read-only, so a
		// reference is picked from the panel and never typed.
		ReferenceReadonly bool `json:"referenceReadonly,omitempty"`

		// ReferenceTypes narrows which earlier-step results the reference panel
		// offers for this input; empty offers whatever the parameter accepts.
		ReferenceTypes []string `json:"referenceTypes,omitempty"`

		// Clears names arguments removed together with this one when it is
		// cleared, e.g. an attachment's name with its content.
		Clears []string `json:"clears,omitempty"`

		// ListFields lays a field-value input out as one row per field of its
		// module, an empty row writing nothing, in place of rows added one by one.
		ListFields bool `json:"listFields,omitempty"`
	}
)
