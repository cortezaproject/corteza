package compose

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/compose/types"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An update asked for a preview names the record and lists each field it
// would change, now and after, and writes nothing. A value the call sends that
// the record already holds is no change; replace=true clears what it leaves
// out. A tool with no preview is never called for one.
func TestRecordUpdatePreviewListsTheChangeAndWritesNothing(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read", "update", "delete")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read", "record.value.update")
	ctx := h.secCtx()

	ns := h.makeNamespace("preview_" + rs())
	mod := h.makeModule(ns, "Opportunities",
		&types.ModuleField{Name: "name", Label: "Name", Kind: "String"},
		&types.ModuleField{Name: "stage", Label: "Stage", Kind: "Select", Options: types.ModuleFieldOptions{"options": []any{
			map[string]any{"value": "proposal", "text": "Proposal"},
			map[string]any{"value": "negotiation", "text": "Negotiation"},
		}}},
		&types.ModuleField{Name: "amount", Label: "Amount", Kind: "Number"},
		&types.ModuleField{Name: "notes", Label: "Notes", Kind: "String"},
	)
	rec := h.makeRecord(mod,
		&types.RecordValue{Name: "name", Value: "Brightline — POS refresh"},
		&types.RecordValue{Name: "stage", Value: "proposal"},
		&types.RecordValue{Name: "amount", Value: "92000"},
		&types.RecordValue{Name: "notes", Value: "40 tills"},
	)

	reg := hmcp.NewRegistry()
	agentic.RecordHandler(reg)

	args := func(values string, replace bool) map[string]any {
		return map[string]any{
			"namespace": strconv.FormatUint(ns.ID, 10),
			"module":    strconv.FormatUint(mod.ID, 10),
			"recordID":  strconv.FormatUint(rec.ID, 10),
			"values":    values,
			"replace":   replace,
		}
	}
	view := func(v any) map[string]any {
		t.Helper()
		b, err := json.Marshal(v)
		require.NoError(t, err)
		var out map[string]any
		require.NoError(t, json.Unmarshal(b, &out))
		return out
	}
	names := func(v map[string]any) (out []string) {
		for _, f := range v["fields"].([]any) {
			out = append(out, f.(map[string]any)["name"].(string))
		}
		return
	}

	got, err := reg.Preview(ctx, "compose_record_update", args(`{"name":"Brightline — POS refresh","stage":"negotiation","amount":"92000.00"}`, false))
	require.NoError(t, err)
	v := view(got)
	assert.Equal(t, "Brightline — POS refresh", v["title"])
	assert.Equal(t, "Opportunities", v["module"].(map[string]any)["name"])
	assert.Equal(t, []string{"stage"}, names(v), "a value already held is no change, a number by its worth")
	assert.Equal(t, map[string]any{"stage": "proposal"}, v["now"])
	assert.Equal(t, map[string]any{"stage": "negotiation"}, v["after"])
	assert.EqualValues(t, 3, v["unchanged"])

	got, err = reg.Preview(ctx, "compose_record_update", args(`{"name":"Brightline — POS refresh","stage":"proposal","amount":87400}`, true))
	require.NoError(t, err)
	v = view(got)
	assert.Equal(t, []string{"amount", "notes"}, names(v), "replace clears what it leaves out")
	assert.Equal(t, map[string]any{"amount": "87400"}, v["after"])
	assert.Equal(t, map[string]any{"amount": "92000", "notes": "40 tills"}, v["now"])

	stored := h.lookupRecordByID(mod, rec.ID)
	assert.Equal(t, "proposal", stored.Values.Get("stage", 0).Value, "a preview writes nothing")
	assert.Equal(t, "40 tills", stored.Values.Get("notes", 0).Value)

	got, err = reg.Preview(ctx, "compose_record_delete", map[string]any{
		"namespace": strconv.FormatUint(ns.ID, 10), "module": strconv.FormatUint(mod.ID, 10), "recordID": strconv.FormatUint(rec.ID, 10),
	})
	require.NoError(t, err)
	assert.Nil(t, got)
	require.NotNil(t, h.lookupRecordByID(mod, rec.ID), "a tool with no preview is not called for one")
}
