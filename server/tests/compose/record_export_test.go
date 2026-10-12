package compose

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/tests/helpers"
)

// A failed export reports its error, not an empty file, and not as an
// attachment, which browsers hide behind their own error page.
func TestRecordExport_failureReportsTheError(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("record export failure module")
	helpers.AllowMe(h, module.RbacResource(), "records.search")
	h.makeRecord(module, &types.RecordValue{Name: "name", Value: "a"})

	rsp := h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", module.NamespaceID, module.ID)).
		Query("fields", "name").
		Query("filter", "nope = 1").
		Expect(t).
		Status(http.StatusInternalServerError).
		End()

	raw, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)

	h.a.Empty(rsp.Response.Header.Get("Content-Disposition"))
	h.a.NotEmpty(string(raw))
}

// A reference that cannot be resolved exports its record ID instead of
// failing the export.
func TestRecordExport_resolveRefsUnresolvable(t *testing.T) {
	missingModuleID := strconv.FormatUint(id.Next(), 10)

	for name, setup := range map[string]func(ref *types.Module) types.ModuleFieldOptions{
		"missing module": func(*types.Module) types.ModuleFieldOptions {
			return types.ModuleFieldOptions{"moduleID": missingModuleID, "labelField": "label"}
		},
		"nested label field missing": func(ref *types.Module) types.ModuleFieldOptions {
			return types.ModuleFieldOptions{"moduleID": strconv.FormatUint(ref.ID, 10), "labelField": "gone", "recordLabelField": "name"}
		},
		"nested module missing": func(ref *types.Module) types.ModuleFieldOptions {
			return types.ModuleFieldOptions{"moduleID": strconv.FormatUint(ref.ID, 10), "labelField": "nested", "recordLabelField": "name"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHelper(t)
			h.clearRecords()

			ref := h.repoMakeRecordModuleWithFields("record export module",
				&types.ModuleField{Name: "label", Kind: "String"},
				&types.ModuleField{Name: "nested", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": missingModuleID}},
			)
			refRec := h.makeRecord(ref,
				&types.RecordValue{Name: "label", Value: "Label"},
				&types.RecordValue{Name: "nested", Value: strconv.FormatUint(id.Next(), 10)},
			)
			refID := strconv.FormatUint(refRec.ID, 10)

			module := h.makeModule(h.lookupNamespaceByID(ref.NamespaceID), "record export referencing module",
				&types.ModuleField{Name: "name", Kind: "String"},
				&types.ModuleField{Name: "ref", Kind: "Record", Options: setup(ref)},
			)
			helpers.AllowMe(h, module.RbacResource(), "records.search")
			h.makeRecord(module,
				&types.RecordValue{Name: "name", Value: "a"},
				&types.RecordValue{Name: "ref", Value: refID},
			)

			rsp := h.apiInit().
				Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", module.NamespaceID, module.ID)).
				Query("fields", "name,ref").
				Query("resolveRefs", "true").
				Expect(t).
				Status(http.StatusOK).
				End()

			raw, err := io.ReadAll(rsp.Response.Body)
			h.noError(err)
			h.a.Contains(string(raw), refID)
		})
	}
}
