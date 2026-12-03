package compose

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A failed export reports its error, not an empty file, and not as an
// attachment, which browsers hide behind their own error page.
func TestRecordExport_failureReportsTheError(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("record export failure module")
	helpers.AllowMe(h, module.RbacResource(), "records.export")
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
			helpers.AllowMe(h, module.RbacResource(), "records.export")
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

// A referenced record the user may not read, or a label field they may not
// read, exports as the raw reference ID instead of its label
func TestRecordExport_hiddenReferenceLabel(t *testing.T) {
	for name, deny := range map[string]func(h helper, ref *types.Module, refRec *types.Record){
		"hidden record": func(h helper, ref *types.Module, refRec *types.Record) {
			helpers.DenyMe(h, types.RecordRbacResource(ref.NamespaceID, ref.ID, refRec.ID), "read")
		},
		"hidden label field": func(h helper, ref *types.Module, _ *types.Record) {
			helpers.DenyMe(h, types.ModuleFieldRbacResource(ref.NamespaceID, ref.ID, ref.Fields.FindByName("label").ID), "record.value.read")
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHelper(t)
			h.clearRecords()

			ref := h.repoMakeRecordModuleWithFields("record export module",
				&types.ModuleField{Name: "label", Kind: "String"},
			)
			refRec := h.makeRecord(ref, &types.RecordValue{Name: "label", Value: "Visible label"})
			refID := strconv.FormatUint(refRec.ID, 10)

			module := h.makeModule(h.lookupNamespaceByID(ref.NamespaceID), "record export referencing module",
				&types.ModuleField{Name: "name", Kind: "String"},
				&types.ModuleField{Name: "ref", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": strconv.FormatUint(ref.ID, 10), "labelField": "label"}},
			)
			helpers.AllowMe(h, module.RbacResource(), "records.export")
			h.makeRecord(module,
				&types.RecordValue{Name: "name", Value: "a"},
				&types.RecordValue{Name: "ref", Value: refID},
			)

			export := func() string {
				rsp := h.apiInit().
					Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", module.NamespaceID, module.ID)).
					Query("fields", "name,ref").
					Query("resolveRefs", "true").
					Expect(t).
					Status(http.StatusOK).
					End()

				raw, err := io.ReadAll(rsp.Response.Body)
				h.noError(err)
				return string(raw)
			}

			h.a.Contains(export(), "Visible label", "readable reference resolves to its label")

			deny(h, ref, refRec)
			out := export()
			h.a.NotContains(out, "Visible label", "hidden reference keeps its label to itself")
			h.a.Contains(out, refID)
		})
	}
}

// A two-level label whose second-level field the user may not read exports
// as the raw reference ID instead of that field's value
func TestRecordExport_hiddenTwoLevelReferenceLabel(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	account := h.repoMakeRecordModuleWithFields("record export account module",
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	accountRec := h.makeRecord(account, &types.RecordValue{Name: "name", Value: "Acme Ltd"})

	ns := h.lookupNamespaceByID(account.NamespaceID)
	contact := h.makeModule(ns, "record export contact module",
		&types.ModuleField{Name: "account", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": strconv.FormatUint(account.ID, 10), "labelField": "name"}},
	)
	contactRec := h.makeRecord(contact, &types.RecordValue{Name: "account", Value: strconv.FormatUint(accountRec.ID, 10)})
	contactID := strconv.FormatUint(contactRec.ID, 10)

	note := h.makeModule(ns, "record export note module",
		&types.ModuleField{Name: "name", Kind: "String"},
		&types.ModuleField{Name: "contact", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":         strconv.FormatUint(contact.ID, 10),
			"labelField":       "account",
			"recordLabelField": "name",
		}},
	)
	helpers.AllowMe(h, note.RbacResource(), "records.export")
	h.makeRecord(note,
		&types.RecordValue{Name: "name", Value: "a"},
		&types.RecordValue{Name: "contact", Value: contactID},
	)

	export := func() string {
		rsp := h.apiInit().
			Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", note.NamespaceID, note.ID)).
			Query("fields", "name,contact").
			Query("resolveRefs", "true").
			Expect(t).
			Status(http.StatusOK).
			End()

		raw, err := io.ReadAll(rsp.Response.Body)
		h.noError(err)
		return string(raw)
	}

	h.a.Contains(export(), "Acme Ltd", "readable two-level reference resolves to its label")

	helpers.DenyMe(h, types.ModuleFieldRbacResource(account.NamespaceID, account.ID, account.Fields.FindByName("name").ID), "record.value.read")
	out := export()
	h.a.NotContains(out, "Acme Ltd", "hidden second-level label field keeps its value to itself")
	h.a.Contains(out, contactID)
}

// Export takes records.export on the module: searching its records is not
// enough, and is not needed
func TestRecordExport_needsRecordsExport(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("record export module",
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	h.makeRecord(module, &types.RecordValue{Name: "name", Value: "exported-value"})
	helpers.AllowMe(h, module.RbacResource(), "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(module.NamespaceID, module.ID, 0), "read")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(module.NamespaceID, module.ID, 0), "record.value.read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", module.NamespaceID, module.ID)).
		Query("fields", "name").
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("record.errors.notAllowedToExport")).
		End()

	helpers.DenyMe(h, module.RbacResource(), "records.search")
	helpers.AllowMe(h, module.RbacResource(), "records.export")
	rsp := h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", module.NamespaceID, module.ID)).
		Query("fields", "name").
		Expect(t).
		Status(http.StatusOK).
		End()
	defer rsp.Response.Body.Close()
	bb, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)
	h.a.Contains(string(bb), "exported-value")
	h.a.NotContains(string(bb), "not allowed")
}

// A resolved User field shows only what the exporter may see of that user:
// nothing of a user they may not read, and no email the privacy mask hides
func TestRecordExport_resolvedUserLabel(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	email := fmt.Sprintf("nohandle_%d@example.test", id.Next())
	u := &sysTypes.User{ID: id.Next(), Name: "Nora Nohandle", Email: email, CreatedAt: time.Now()}
	h.noError(store.CreateUser(context.Background(), service.DefaultStore, u))
	userID := strconv.FormatUint(u.ID, 10)

	module := h.repoMakeRecordModuleWithFields("record export user module",
		&types.ModuleField{Name: "assignee", Kind: "User"},
	)
	helpers.AllowMe(h, module.RbacResource(), "records.export")
	helpers.AllowMe(h, sysTypes.UserRbacResource(0), "read")
	h.makeRecord(module, &types.RecordValue{Name: "assignee", Value: userID})

	export := func() string {
		rsp := h.apiInit().
			Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", module.NamespaceID, module.ID)).
			Query("fields", "assignee").
			Query("resolveRefs", "true").
			Expect(t).
			Status(http.StatusOK).
			End()

		raw, err := io.ReadAll(rsp.Response.Body)
		h.noError(err)
		return string(raw)
	}

	unsearched := export()
	h.a.NotContains(unsearched, email, "an exporter who may not search users gets no labels")
	h.a.Contains(unsearched, userID, "but the export still succeeds, with the IDs")

	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "users.search")
	h.a.Contains(export(), email, "a readable user resolves to their label")

	systemService.CurrentSettings.Privacy.Mask.Email = true
	defer func() { systemService.CurrentSettings.Privacy.Mask.Email = false }()
	masked := export()
	h.a.NotContains(masked, email, "a masked email stays out of the export")
	h.a.NotContains(masked, "#", "and so does the mask")
	h.a.Contains(masked, "Nora Nohandle", "the label falls through to the name")

	helpers.DenyMe(h, sysTypes.UserRbacResource(u.ID), "read")
	out := export()
	h.a.NotContains(out, "Nora Nohandle", "a user the exporter may not read keeps their name to themselves")
	h.a.NotContains(out, "#", "and shows no mask either")
	h.a.NotContains(out, email, "nor their email")
	h.a.Contains(out, userID)
}
