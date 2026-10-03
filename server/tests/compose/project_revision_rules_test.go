package compose

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// A role's rules on the parent's pages, page layouts, charts and module fields
// land on the draft's copies when CreateRevision branches the project. The
// page, layout and chart carry no handle, so only the clone's ID map can pair
// them.
func TestCreateRevisionRemapsRoleRulesOntoClonedResources(t *testing.T) {
	h := newHelper(t)
	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	parent := &sysTypes.Project{
		ID:     id.Next(),
		Handle: "revrules_" + rs(),
		Status: sysTypes.ProjectStatusActive,
	}

	ns := &types.Namespace{ID: id.Next(), Name: "Revision rules", Slug: parent.Handle, Enabled: true, ProjectID: parent.ID}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	parent.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, parent))

	mod := &types.Module{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, Handle: "ticket", Name: "Ticket"}
	h.noError(store.CreateComposeModule(ctx, s, mod))
	field := &types.ModuleField{ID: id.Next(), NamespaceID: ns.ID, ModuleID: mod.ID, Kind: "String", Name: "title"}
	h.noError(store.CreateComposeModuleField(ctx, s, field))

	page := &types.Page{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, Title: "Tickets"}
	h.noError(store.CreateComposePage(ctx, s, page))
	layout := &types.PageLayout{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, PageID: page.ID}
	h.noError(store.CreateComposePageLayout(ctx, s, layout))
	chart := &types.Chart{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, Name: "Tickets by status"}
	h.noError(store.CreateComposeChart(ctx, s, chart))

	role := &sysTypes.Role{ID: id.Next(), ProjectID: parent.ID, Name: "End user", Handle: "proj_" + rs() + "_end_user"}
	h.noError(store.CreateRole(ctx, s, role))

	parentRules := []string{
		types.NamespaceRbacResource(ns.ID),
		types.ModuleRbacResource(ns.ID, mod.ID),
		types.ModuleFieldRbacResource(ns.ID, mod.ID, field.ID),
		types.PageRbacResource(ns.ID, page.ID),
		types.PageLayoutRbacResource(ns.ID, page.ID, layout.ID),
		types.ChartRbacResource(ns.ID, chart.ID),
	}
	for _, res := range parentRules {
		h.noError(store.CreateRbacRule(ctx, s, rbac.AllowRule(role.ID, res, "read")))
	}

	rev, err := sysService.DefaultProject.CreateRevision(ctx, parent.ID)
	h.noError(err)
	draftNs := rev.Config.NamespaceID
	h.a.NotEqual(ns.ID, draftNs)

	mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: draftNs})
	h.noError(err)
	h.a.Len(mm, 1)
	ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{mm[0].ID}})
	h.noError(err)
	h.a.Len(ff, 1)
	pp, _, err := store.SearchComposePages(ctx, s, types.PageFilter{NamespaceID: draftNs})
	h.noError(err)
	h.a.Len(pp, 1)
	ll, _, err := store.SearchComposePageLayouts(ctx, s, types.PageLayoutFilter{NamespaceID: draftNs})
	h.noError(err)
	h.a.Len(ll, 1)
	cc, _, err := store.SearchComposeCharts(ctx, s, types.ChartFilter{NamespaceID: draftNs})
	h.noError(err)
	h.a.Len(cc, 1)

	rr, _, err := store.SearchRoles(ctx, s, sysTypes.RoleFilter{ProjectID: rev.ID})
	h.noError(err)
	h.a.Len(rr, 1)

	all, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
	h.noError(err)
	var got []string
	for _, r := range all {
		if r.RoleID == rr[0].ID {
			got = append(got, r.Resource)
		}
	}

	h.a.ElementsMatch([]string{
		types.NamespaceRbacResource(draftNs),
		types.ModuleRbacResource(draftNs, mm[0].ID),
		types.ModuleFieldRbacResource(draftNs, mm[0].ID, ff[0].ID),
		types.PageRbacResource(draftNs, pp[0].ID),
		types.PageLayoutRbacResource(draftNs, pp[0].ID, ll[0].ID),
		types.ChartRbacResource(draftNs, cc[0].ID),
	}, got, "the draft's copied role names the draft's own resources")
}
