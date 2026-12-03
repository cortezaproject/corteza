package compose

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/store"
	sysAgentic "github.com/crusttech/human/server/system/agentic"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/stretchr/testify/require"
)

// Every item a lookup returns lists what the caller may do with it: an
// operation a rule denies is missing, and in a project version that is not a
// draft the build operations are gone and the item says the version is locked.
func TestLookupItemsListWhatTheCallerCanDo(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update", "delete", "record.create", "records.search", "export", "records.export")
	ctx := h.secCtx()

	inProject := func(status sysTypes.ProjectStatus) *types.Namespace {
		p := &sysTypes.Project{ID: id.Next(), Handle: "can_" + rs(), Status: status, CreatedAt: time.Now()}
		h.noError(store.CreateProject(context.Background(), service.DefaultStore, p))
		ns := h.makeNamespace("can_" + rs())
		ns.ProjectID = p.ID
		h.noError(store.UpdateComposeNamespace(context.Background(), service.DefaultStore, ns))
		return ns
	}

	open := h.makeNamespace("can_" + rs())
	free := h.makeModule(open, "Free")
	denied := h.makeModule(open, "Denied")
	helpers.DenyMe(h, types.ModuleRbacResource(open.ID, denied.ID), "update")
	draft := inProject(sysTypes.ProjectStatusDraft)
	h.makeModule(draft, "Draft")
	live := inProject(sysTypes.ProjectStatusActive)
	h.makeModule(live, "Live")

	reg := hmcp.NewRegistry()
	agentic.ModuleHandler(reg, nil)
	reg.SetItemAccess(sysAgentic.ItemAccess)

	type item struct {
		Can    []string
		Locked string
	}
	list := func(ns *types.Namespace) map[string]item {
		t.Helper()
		out, err := reg.ExecuteTool(ctx, "compose_module_lookup", map[string]any{"namespace": ns.Slug})
		require.NoError(t, err)
		got := map[string]item{}
		for _, m := range out.(map[string]any)["modules"].([]any) {
			m := m.(map[string]any)
			it := item{}
			for _, op := range m["can"].([]any) {
				it.Can = append(it.Can, op.(string))
			}
			it.Locked, _ = m["locked"].(string)
			got[m["name"].(string)] = it
		}
		return got
	}

	all := []string{"delete", "export", "read", "record.create", "records.export", "records.search", "update"}
	openItems := list(open)
	require.Equal(t, item{Can: all}, openItems[free.Name])
	require.Equal(t, item{Can: []string{"delete", "export", "read", "record.create", "records.export", "records.search"}}, openItems[denied.Name],
		"a denied update is not listed")

	require.Equal(t, item{Can: all}, list(draft)["Draft"], "a draft takes every change")
	require.Equal(t, item{Can: []string{"export", "read", "record.create", "records.export", "records.search"}, Locked: "active"}, list(live)["Live"],
		"a live version keeps reads, exports and records, and says it is locked")

	one, err := reg.ExecuteTool(ctx, "compose_module_lookup", map[string]any{"namespace": live.Slug, "module": "Live"})
	require.NoError(t, err)
	require.Equal(t, "active", one.(map[string]any)["locked"], "a single module, in its summary shape, is an item too")
}
