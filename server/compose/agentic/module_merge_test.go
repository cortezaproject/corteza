package agentic

import (
	"encoding/json"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/stretchr/testify/require"
)

func mergeRaw(t *testing.T, stored cmpTypes.ModuleFieldSet, raw string) cmpTypes.ModuleFieldSet {
	t.Helper()
	in, err := parseFieldEntries(raw)
	require.NoError(t, err)
	out, _, err := mergeModuleFields(stored, in)
	require.NoError(t, err)
	return out
}

// TL;DR: an update that resends a field without "expressions" keeps the
// field's stored sanitizers, validators and formatters.
// Example: an agent relabelled a field and, by sending it back without its
// expressions, deleted every rule the console had set on it.
func TestMergeModuleFieldsExpressions(t *testing.T) {
	stored := func() cmpTypes.ModuleFieldSet {
		return cmpTypes.ModuleFieldSet{{ID: 7, Name: "code", Kind: "String", Label: "Code",
			Expressions: cmpTypes.ModuleFieldExpr{Sanitizers: []string{"trim(value)"}}}}
	}

	t.Run("an omitted key keeps them", func(t *testing.T) {
		out := mergeRaw(t, stored(), `[{"name":"code","kind":"String","label":"Product code"}]`)
		require.Equal(t, "Product code", out[0].Label)
		require.Equal(t, []string{"trim(value)"}, out[0].Expressions.Sanitizers)
		require.Equal(t, uint64(7), out[0].ID)
	})

	t.Run("a sent key replaces them, empty included", func(t *testing.T) {
		out := mergeRaw(t, stored(), `[{"name":"code","kind":"String","expressions":{}}]`)
		require.Empty(t, out[0].Expressions.Sanitizers)
	})
}

// TL;DR: a listed field changes only the keys its entry carries.
// Example: an agent made "body" required by sending {"name":"body",
// "isRequired":true} and expected nothing else about the field to move.
func TestMergeModuleFieldsChangesOnlyTheKeysSent(t *testing.T) {
	stored := cmpTypes.ModuleFieldSet{{
		ID: 7, Name: "body", Kind: "String", Label: "Body", Multi: true,
		Options: cmpTypes.ModuleFieldOptions{"multiLine": true},
		Config:  cmpTypes.ModuleFieldConfig{RecordRevisions: cmpTypes.ModuleFieldConfigRecordRevisions{Skip: true}},
		Labels:  map[string]labelTypes.LabelValue{"pii": {Val: "yes"}},
	}}

	out := mergeRaw(t, stored, `[{"name":"body","isRequired":true}]`)
	require.True(t, out[0].Required)
	require.True(t, out[0].Multi)
	require.Equal(t, "String", out[0].Kind)
	require.Equal(t, "Body", out[0].Label)
	require.Equal(t, cmpTypes.ModuleFieldOptions{"multiLine": true}, out[0].Options)
	require.True(t, out[0].Config.RecordRevisions.Skip)
	require.Equal(t, map[string]labelTypes.LabelValue{"pii": {Val: "yes"}}, out[0].Labels)

	out = mergeRaw(t, out, `[{"name":"body","isRequired":false,"isMulti":false}]`)
	require.False(t, out[0].Required, "an explicit false clears it")
	require.False(t, out[0].Multi)
}

// TL;DR: the fields a module lookup returns can be sent back as they are.
// Example: an agent looked a module up, set one field required in the list it
// got and sent the list back; every other field lost its required flag and
// its revision setting.
func TestMergeModuleFieldsTakesTheLookupShape(t *testing.T) {
	stored := cmpTypes.ModuleFieldSet{
		{ID: 1, Name: "subject", Kind: "String", Required: true,
			Config: cmpTypes.ModuleFieldConfig{RecordRevisions: cmpTypes.ModuleFieldConfigRecordRevisions{Skip: true}}},
		{ID: 2, Name: "tags", Kind: "String", Multi: true,
			Expressions: cmpTypes.ModuleFieldExpr{Sanitizers: []string{"trim(value)"}}},
	}
	mod := &cmpTypes.Module{Fields: stored}

	sent, err := json.Marshal(moduleSummary(mod)["fields"])
	require.NoError(t, err)

	out := mergeRaw(t, stored.Clone(), string(sent))
	require.True(t, out[0].Required)
	require.True(t, out[0].Config.RecordRevisions.Skip)
	require.True(t, out[1].Multi)
	require.Equal(t, []string{"trim(value)"}, out[1].Expressions.Sanitizers)

	out = mergeRaw(t, out, `[{"name":"tags","valueExpression":"lower(tags)"}]`)
	require.Equal(t, "lower(tags)", out[1].Expressions.ValueExpr)
	require.Equal(t, []string{"trim(value)"}, out[1].Expressions.Sanitizers, "one expression slot leaves the others")
}

func TestParseFieldEntriesRefusesWhatItCannotRead(t *testing.T) {
	for raw, want := range map[string]string{
		`[{"name":"a","kind":"String","requird":true}]`:                          `did you mean "required"?`,
		`[{"name":"a","kind":"String","colour":"red"}]`:                          `a field takes`,
		`[{"name":"a","required":true,"isRequired":false}]`:                      `disagree`,
		`[{"name":"a","sanitizers":["trim(value)"],"expressions":{"value":""}}]`: `send one of them`,
	} {
		_, err := parseFieldEntries(raw)
		require.ErrorContains(t, err, want, raw)
	}

	in, err := parseFieldEntries(`[{"name":"a","kind":"String","fieldID":"9","createdAt":"2026-01-01T00:00:00Z"}]`)
	require.NoError(t, err, "a stored field's own keys are read and ignored")
	require.Zero(t, in[0].field.ID)
}

func TestMergeModuleFieldsNeedsAKindForANewField(t *testing.T) {
	in, err := parseFieldEntries(`[{"name":"fresh","isRequired":true}]`)
	require.NoError(t, err)
	_, _, err = mergeModuleFields(nil, in)
	require.ErrorContains(t, err, `field "fresh" is new: kind is required`)

	_, err = parseModuleFields(`[{"name":"fresh"}]`)
	require.ErrorContains(t, err, "kind is required")
}

// A field kind written in another case is the platform's kind; any other is
// refused with the kinds a field may take, so the caller can correct it.
func TestParseModuleFieldsChecksTheKind(t *testing.T) {
	got, err := parseModuleFields(`[{"name":"item","kind":"string"},{"name":"returned","kind":"BOOL"}]`)
	require.NoError(t, err)
	require.Equal(t, "String", got[0].Kind)
	require.Equal(t, "Bool", got[1].Kind)

	_, err = parseModuleFields(`[{"name":"due","kind":"date"}]`)
	require.ErrorContains(t, err, `field "due": kind "date" is not one @Human has; use one of String, Number, Bool, DateTime`)

	in, err := parseFieldEntries(`[{"name":"note","kind":"text"}]`)
	require.NoError(t, err)
	_, _, err = mergeModuleFields(cmpTypes.ModuleFieldSet{{Name: "item", Kind: "String"}}, in)
	require.ErrorContains(t, err, `kind "text" is not one @Human has`)
}

// TL;DR: a module update changes only the config sections it sends.
// Example: an agent turned record revisions on and, by sending the config
// without recordDeDup, deleted every uniqueness rule set in the console.
func TestMergeModuleConfig(t *testing.T) {
	stored := func() cmpTypes.ModuleConfig {
		cfg := cmpTypes.ModuleConfig{}
		cfg.RecordDeDup.Rules = cmpTypes.DeDupRuleSet{{Name: "unique-email", Strict: true}}
		cfg.DAL.Ident = "contacts"
		return cfg
	}

	t.Run("an unsent section stays", func(t *testing.T) {
		out, err := mergeModuleConfig(stored(), `{"recordRevisions":{"enabled":true}}`)
		require.NoError(t, err)
		require.True(t, out.RecordRevisions.Enabled)
		require.Len(t, out.RecordDeDup.Rules, 1)
		require.Equal(t, "contacts", out.DAL.Ident)
	})

	t.Run("a section sent empty clears it", func(t *testing.T) {
		out, err := mergeModuleConfig(stored(), `{"recordDeDup":{}}`)
		require.NoError(t, err)
		require.Empty(t, out.RecordDeDup.Rules)
		require.Equal(t, "contacts", out.DAL.Ident)
	})

	t.Run("anything but an object is refused", func(t *testing.T) {
		_, err := mergeModuleConfig(stored(), `[1]`)
		require.Error(t, err)
	})
}
