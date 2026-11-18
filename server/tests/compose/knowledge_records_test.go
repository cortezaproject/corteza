package compose

import (
	"testing"

	cmpAgentic "github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A knowledge search over records returns only records the caller may read,
// and neither matches nor shows a field the caller may not read
func TestKnowledgeRecordsHonourRecordAndFieldRead(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("knowledge records module",
		&types.ModuleField{Name: "notes", Kind: "String", Label: "Notes"},
		&types.ModuleField{Name: "secret", Kind: "String"},
		&types.ModuleField{Name: "amount", Kind: "Number"},
	)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "records.search")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read")
	helpers.DenyMe(h, types.ModuleFieldRbacResource(module.NamespaceID, module.ID, module.Fields.FindByName("secret").ID), "record.value.read")

	readable := h.makeRecord(module,
		&types.RecordValue{Name: "notes", Value: "refund approved for the kettle"},
		&types.RecordValue{Name: "secret", Value: "kettle supplier margin"},
	)
	hidden := h.makeRecord(module, &types.RecordValue{Name: "notes", Value: "refund the kettle too"})
	h.makeRecord(module, &types.RecordValue{Name: "secret", Value: "only the secret says kettle"})

	helpers.DenyMe(h, types.RecordRbacResource(0, 0, 0), "read")
	helpers.AllowMe(h, types.RecordRbacResource(module.NamespaceID, module.ID, readable.ID), "read")

	got, err := cmpAgentic.KnowledgeRecords().SearchKnowledgeRecords(h.secCtx(), module.NamespaceID, module.ID,
		[]string{"notes", "secret", "amount"}, []string{"kettle", "margin"}, 10)
	h.noError(err)

	h.a.Len(got, 1, "the unreadable record is not returned")
	h.a.Equal(readable.ID, got[0].ID)
	h.a.NotEqual(hidden.ID, got[0].ID)
	h.a.Equal("Notes: refund approved for the kettle", got[0].Text, "the unreadable field is not shown")
	h.a.Equal("refund approved for the kettle", got[0].Title)
	h.a.Equal(module.Name, got[0].ModuleName)

	got, err = cmpAgentic.KnowledgeRecords().SearchKnowledgeRecords(h.secCtx(), module.NamespaceID, module.ID,
		[]string{"notes", "secret"}, []string{"margin"}, 10)
	h.noError(err)
	h.a.Empty(got, "a word only an unreadable field holds matches nothing")
}
