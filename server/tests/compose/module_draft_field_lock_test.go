package compose

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// A draft revision starts without records, so the module its publish migrates
// records from decides whether a field's name and kind, and the module's
// handle, are locked.
func TestModuleFieldsUpdate_draftLockedByLiveRecords(t *testing.T) {
	const (
		fieldLocked  = "module.errors.fieldLocked"
		handleLocked = "module.errors.handleLocked"
	)

	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")

	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	// setup branches a draft from a live project whose invoice module holds a
	// record when withRecord, and returns the draft's namespace, module and field.
	setup := func(withRecord bool) (uint64, *types.Module, *types.ModuleField) {
		live := &sysTypes.Project{ID: id.Next(), Handle: "draftlock_" + rs(), Status: sysTypes.ProjectStatusActive}
		ns := &types.Namespace{ID: id.Next(), Name: "Draft lock", Slug: live.Handle, Enabled: true, ProjectID: live.ID, CreatedAt: time.Now()}
		h.noError(store.CreateComposeNamespace(ctx, s, ns))
		live.Config.NamespaceID = ns.ID
		h.noError(store.CreateProject(ctx, s, live))

		m := h.createModule(ns, &types.Module{
			Name:        "Invoice",
			Handle:      "invoice",
			NamespaceID: ns.ID,
			ProjectID:   live.ID,
			Fields:      types.ModuleFieldSet{{Kind: "String", Name: "amount"}},
		})
		if withRecord {
			h.makeRecord(m, &types.RecordValue{Name: "amount", Value: "12"})
		}

		draft, err := sysService.DefaultProject.CreateRevision(ctx, live.ID)
		h.noError(err)

		mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: draft.Config.NamespaceID})
		h.noError(err)
		h.a.Len(mm, 1)
		ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{mm[0].ID}})
		h.noError(err)
		h.a.Len(ff, 1)

		return draft.Config.NamespaceID, mm[0], ff[0]
	}

	update := func(t *testing.T, nsID uint64, m *types.Module, handle, field string) *apitest.Response {
		return h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", nsID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "Invoice", "handle": "%s", "fields": [%s] }`, handle, field)).
			Expect(t).
			Status(http.StatusOK)
	}

	cases := []struct {
		name   string
		record bool
		handle string
		field  string
		err    string
	}{
		{"field rename", true, "invoice", `"name": "total", "kind": "String"`, fieldLocked},
		{"field kind change", true, "invoice", `"name": "amount", "kind": "Number"`, fieldLocked},
		{"module handle change", true, "bill", `"name": "amount", "kind": "String"`, handleLocked},
		{"field label change", true, "invoice", `"name": "amount", "kind": "String", "label": "Amount"`, ""},
		{"field rename without live records", false, "invoice", `"name": "total", "kind": "String"`, ""},
		{"module handle change without live records", false, "bill", `"name": "amount", "kind": "String"`, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			nsID, m, f := setup(c.record)
			rsp := update(t, nsID, m, c.handle, fmt.Sprintf(`{ "fieldID": "%d", %s }`, f.ID, c.field))
			if c.err != "" {
				rsp.Assert(helpers.AssertError(c.err)).End()
				return
			}
			rsp.Assert(helpers.AssertNoErrors).End()
		})
	}

	read := func(t *testing.T, nsID uint64, m *types.Module) *apitest.Response {
		return h.apiInit().
			Get(fmt.Sprintf("/namespace/%d/module/%d", nsID, m.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors)
	}

	t.Run("read flags a draft module whose live module has records", func(t *testing.T) {
		nsID, m, _ := setup(true)
		read(t, nsID, m).Assert(jsonpath.Equal(`$.response.hasRecords`, true)).End()
	})

	t.Run("read does not flag a draft module whose live module has none", func(t *testing.T) {
		nsID, m, _ := setup(false)
		read(t, nsID, m).Assert(jsonpath.NotPresent(`$.response.hasRecords`)).End()
	})
}
