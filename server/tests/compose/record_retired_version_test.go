package compose

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
)

const (
	versionReplacedMsg = "record.errors.versionReplaced"
	projectArchivedMsg = "record.errors.projectArchived"
)

// A record write on a version a publish replaced, or on an archived version,
// is refused and writes nothing; the draft and the live version take writes,
// and the publish still copies the live records into the new version.
func TestRecordWritesOnRetiredAndArchivedVersions(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "record.create", "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read", "update", "delete", "undelete")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read", "record.value.update")

	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	live := &sysTypes.Project{ID: id.Next(), Handle: "retired_" + rs(), Status: sysTypes.ProjectStatusActive}
	ns := &types.Namespace{ID: id.Next(), Name: "Retired writes", Slug: live.Handle, Enabled: true, ProjectID: live.ID, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	live.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, live))

	m := h.createModule(ns, &types.Module{
		Name:        "Ticket",
		Handle:      "ticket",
		NamespaceID: ns.ID,
		ProjectID:   live.ID,
		Fields:      types.ModuleFieldSet{{Kind: "String", Name: "title"}},
	})
	kept := h.makeRecord(m, &types.RecordValue{Name: "title", Value: "kept"})
	removed := h.makeRecord(m, &types.RecordValue{Name: "title", Value: "removed"})

	recordsURL := func(nsID, modID uint64) string {
		return fmt.Sprintf("/namespace/%d/module/%d/record/", nsID, modID)
	}
	call := func(t *testing.T, method, url, body string) *apitest.Response {
		return h.apiInit().
			Method(method).
			URL(url).
			Header("Accept", "application/json").
			JSON(body).
			Expect(t).
			Status(http.StatusOK)
	}
	create := func(t *testing.T, nsID, modID uint64, title string) *apitest.Response {
		return call(t, http.MethodPost, recordsURL(nsID, modID), fmt.Sprintf(`{"values": [{"name": "title", "value": %q}]}`, title))
	}
	stored := func(mod *types.Module) map[string]bool {
		f := types.RecordFilter{}
		f.Deleted = filter.StateInclusive
		rr, _, err := dalutils.ComposeRecordsList(context.Background(), defDal, mod, f)
		h.noError(err)
		out := map[string]bool{}
		for _, r := range rr {
			v := r.Values.Get("title", 0)
			if v != nil {
				out[fmt.Sprintf("%s deleted=%t", v.Value, r.DeletedAt != nil)] = true
			}
		}
		return out
	}

	// The live version takes writes before a publish.
	create(t, ns.ID, m.ID, "live before").Assert(helpers.AssertNoErrors).End()
	call(t, http.MethodDelete, fmt.Sprintf("%s%d", recordsURL(ns.ID, m.ID), removed.ID), "").Assert(helpers.AssertNoErrors).End()

	draft, err := sysService.DefaultProject.CreateRevision(ctx, live.ID)
	h.noError(err)
	mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: draft.Config.NamespaceID})
	h.noError(err)
	h.a.Len(mm, 1)
	draftModule := mm[0]

	// A draft's namespace is disabled and still takes record writes.
	create(t, draft.Config.NamespaceID, draftModule.ID, "draft").Assert(helpers.AssertNoErrors).End()

	// No gates to sign: the publish below is the point, not its approval.
	draft.Config.Gates = &sysTypes.ProjectGates{}
	h.noError(store.UpdateProject(ctx, s, draft))

	_, err = sysService.DefaultProject.Publish(ctx, draft.ID, sysTypes.PublishRequest{Confirm: true})
	h.noError(err)

	// The publish copied the live records into the new version.
	copied := stored(h.lookupModuleByID(draftModule.ID))
	h.a.True(copied["kept deleted=false"], "the publish copies the live records: %v", copied)
	h.a.True(copied["live before deleted=false"], "the publish copies the live records: %v", copied)

	before := stored(m)

	t.Run("retired version refuses every record write", func(t *testing.T) {
		create(t, ns.ID, m.ID, "after publish").Assert(helpers.AssertError(versionReplacedMsg)).End()

		call(t, http.MethodPost, fmt.Sprintf("%s%d", recordsURL(ns.ID, m.ID), kept.ID),
			`{"values": [{"name": "title", "value": "changed"}]}`).
			Assert(helpers.AssertError(versionReplacedMsg)).End()

		call(t, http.MethodPatch, recordsURL(ns.ID, m.ID),
			fmt.Sprintf(`{"recordID": ["%d"], "values": [{"name": "title", "value": "patched"}]}`, kept.ID)).
			Assert(helpers.AssertError(versionReplacedMsg)).End()

		call(t, http.MethodDelete, fmt.Sprintf("%s%d", recordsURL(ns.ID, m.ID), kept.ID), "").
			Assert(helpers.AssertError(versionReplacedMsg)).End()

		call(t, http.MethodDelete, recordsURL(ns.ID, m.ID), fmt.Sprintf(`{"recordID": ["%d"]}`, kept.ID)).
			Assert(helpers.AssertError(versionReplacedMsg)).End()

		call(t, http.MethodPost, fmt.Sprintf("%s%d/undelete", recordsURL(ns.ID, m.ID), removed.ID), "").
			Assert(helpers.AssertError(versionReplacedMsg)).End()

		call(t, http.MethodPatch, recordsURL(ns.ID, m.ID)+"undelete", fmt.Sprintf(`{"recordID": ["%d"]}`, removed.ID)).
			Assert(helpers.AssertError(versionReplacedMsg)).End()

		call(t, http.MethodPost, recordsURL(ns.ID, m.ID)+"exec/organize",
			fmt.Sprintf(`{"args": [{"name": "recordID", "value": "%d"}, {"name": "groupField", "value": "title"}, {"name": "group", "value": "organized"}]}`, kept.ID)).
			Assert(helpers.AssertError(versionReplacedMsg)).End()

		h.a.Equal(before, stored(m), "nothing was written to the retired version")
	})

	t.Run("live version and a new draft take record writes", func(t *testing.T) {
		create(t, draft.Config.NamespaceID, draftModule.ID, "live after").Assert(helpers.AssertNoErrors).End()

		next, err := sysService.DefaultProject.CreateRevision(ctx, draft.ID)
		h.noError(err)
		nm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: next.Config.NamespaceID})
		h.noError(err)
		h.a.Len(nm, 1)
		create(t, next.Config.NamespaceID, nm[0].ID, "next draft").Assert(helpers.AssertNoErrors).End()
	})

	t.Run("archived version refuses record writes until unarchived", func(t *testing.T) {
		_, err := sysService.DefaultProject.Archive(ctx, draft.ID)
		h.noError(err)
		create(t, draft.Config.NamespaceID, draftModule.ID, "archived").Assert(helpers.AssertError(projectArchivedMsg)).End()
		h.a.False(stored(h.lookupModuleByID(draftModule.ID))["archived deleted=false"], "nothing was written to the archived version")

		_, err = sysService.DefaultProject.Unarchive(ctx, draft.ID)
		h.noError(err)
		create(t, draft.Config.NamespaceID, draftModule.ID, "unarchived").Assert(helpers.AssertNoErrors).End()
	})
}

// A public app still open on a version a publish replaced gets the refusal as
// an error from the bridge, and nothing is written.
func TestCustomAppBridge_retiredVersionRefusesWrites(t *testing.T) {
	f := newBridgeFixture(t)
	helpers.AllowMe(f, types.ModuleRbacResource(0, 0), "record.create")
	rec := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "one"})

	retired := &sysTypes.Project{ID: id.Next(), Handle: "bridge_retired_" + rs(), Status: sysTypes.ProjectStatusDeprecated}
	f.noError(store.CreateProject(context.Background(), service.DefaultStore, retired))
	f.ns.ProjectID = retired.ID
	f.noError(store.UpdateComposeNamespace(context.Background(), service.DefaultStore, f.ns))

	_, err := f.run("records.create", map[string]any{"module": "tasks", "values": []any{map[string]any{"name": "title", "value": "two"}}})
	f.a.True(isVersionReplaced(err), "refused as replaced: %v", err)

	_, err = f.run("records.update", map[string]any{"module": "tasks", "recordID": fmt.Sprint(rec.ID), "values": []any{map[string]any{"name": "note", "value": "x"}}})
	f.a.True(isVersionReplaced(err), "refused as replaced: %v", err)

	f.a.Nil(f.lookupRecordByID(f.tasks, rec.ID).Values.Get("note", 0), "the record is unchanged")
}

func isVersionReplaced(err error) bool {
	var e *errors.Error
	if !errors.As(err, &e) {
		return false
	}
	typ, _ := e.MetaValue("type")
	return typ == "versionReplaced"
}
