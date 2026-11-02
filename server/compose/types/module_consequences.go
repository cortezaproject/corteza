package types

import "github.com/spf13/cast"

// Kinds of a module change that costs data or breaks what uses it.
const (
	ModuleConsequenceFieldDeleted  = "fieldDeleted"
	ModuleConsequenceModuleDeleted = "moduleDeleted"
	ModuleConsequenceOptionRemoved = "optionRemoved"
)

// ModuleFieldOptionMoves is the Select field option saying where the stored
// values of its removed options go: to another option's value, or "" to
// clear them.
const ModuleFieldOptionMoves = "optionMoves"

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

		// Option is the removed option's value, and OptionLabel its text;
		// Remaining are the options the field keeps, the ones its values may
		// move to; MovedTo is where the save moves them, "" clearing them,
		// nil when it does not say.
		Option      string              `json:"option,omitempty"`
		OptionLabel string              `json:"optionLabel,omitempty"`
		Remaining   []ModuleFieldOption `json:"remaining,omitempty"`
		MovedTo     *string             `json:"movedTo,omitempty"`

		// Records is how many of the module's records hold a value that
		// would be lost; LiveRecords how many of the live version's do, for
		// a module on a draft, lost when the draft is published.
		Records     uint64 `json:"records"`
		LiveRecords uint64 `json:"liveRecords"`

		Uses []*ModuleConsequenceUse `json:"uses"`
	}

	// ModuleFieldOption is one option of a Select field: its stored value and
	// the text shown for it.
	ModuleFieldOption struct {
		Value string `json:"value"`
		Text  string `json:"text"`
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

		// Fixable is a list entry a save that fixes uses takes out: the person
		// may update what holds it.
		Fixable bool `json:"fixable,omitempty"`

		// ParentID is what the holder is edited in: a layout's page, a
		// trigger's workflow.
		ParentID uint64 `json:"parentID,string,omitempty"`
	}
)

// ModuleConsequenceUseModule is the form of a use of the module as a whole.
const ModuleConsequenceUseModule = "module"

// SelectOptionTexts are a Select field's options with their texts; an option
// without a text shows its value.
func (f *ModuleField) SelectOptionTexts() (out []ModuleFieldOption) {
	oo, _ := f.Options["options"].([]interface{})
	texts := make(map[string]string, len(oo))
	for _, o := range oo {
		if m, ok := o.(map[string]interface{}); ok {
			texts[cast.ToString(m["value"])] = cast.ToString(m["text"])
		}
	}

	for _, v := range f.SelectOptions() {
		t := texts[v]
		if t == "" {
			t = v
		}
		out = append(out, ModuleFieldOption{Value: v, Text: t})
	}

	return
}

// OptionMoves is where the field's stored values of removed options go, by
// the removed value: another option's value, or "" to clear them.
func (f *ModuleField) OptionMoves() map[string]string {
	out := cast.ToStringMapString(f.Options[ModuleFieldOptionMoves])
	if len(out) == 0 {
		return nil
	}

	return out
}

// MoveOption is the values with field's value from moved to the value to, or
// dropped when to is ""; a value the field already holds is not doubled, and
// the field's values are numbered again from 0.
func (set RecordValueSet) MoveOption(field, from, to string) (out RecordValueSet) {
	held := make(map[string]bool)
	for _, v := range set {
		if v.Name == field && v.Value != from {
			held[v.Value] = true
		}
	}

	place := uint(0)
	for _, v := range set {
		if v.Name != field {
			out = append(out, v)
			continue
		}
		if v.Value == from {
			if to == "" || held[to] {
				continue
			}
			held[to] = true
			v = &RecordValue{RecordID: v.RecordID, Name: v.Name, Value: to, Updated: true, OldValue: from}
		}
		c := *v
		c.Place = place
		place++
		out = append(out, &c)
	}

	return
}

// Unmoved is the first removed option still holding values that the save
// does not say where they go.
func (cc ModuleConsequences) Unmoved() *ModuleConsequence {
	for _, c := range cc.Changes {
		if c.Kind == ModuleConsequenceOptionRemoved && c.Records+c.LiveRecords > 0 && c.MovedTo == nil {
			return c
		}
	}

	return nil
}
