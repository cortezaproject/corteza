package compose

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// A package carries a project's namespace through the namespace clone: its
// modules with their fields in order, pages, layouts, charts and labels, each
// reference inside it naming the installed copy.
func TestProjectPackageCarriesTheNamespace(t *testing.T) {
	h := newHelper(t)
	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	parent := &sysTypes.Project{ID: id.Next(), Handle: "pkgsrc_" + rs(), Status: sysTypes.ProjectStatusActive}
	parent.Meta.Short = "Package source"
	ns := &types.Namespace{ID: id.Next(), Name: "Package source", Slug: parent.Handle, Enabled: true, ProjectID: parent.ID}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	parent.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, parent))

	mod := &types.Module{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, Handle: "invoice", Name: "Invoice"}
	h.noError(store.CreateComposeModule(ctx, s, mod))
	// Created last to first, so their order is not the order of their IDs
	for i, name := range []string{"alpha", "amount", "zeta"} {
		h.noError(store.CreateComposeModuleField(ctx, s, &types.ModuleField{ID: id.Next(), NamespaceID: ns.ID, ModuleID: mod.ID, Kind: "String", Name: name, Place: 2 - i}))
	}
	ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{mod.ID}})
	h.noError(err)
	fid := strconv.FormatUint(ff.FindByName("amount").ID, 10)
	h.noError(store.UpsertLabel(ctx, s, &labelTypes.Label{Kind: "compose:module", ResourceID: mod.ID, Name: "team", Value: labelTypes.LabelValue{Val: "billing"}}))

	h.noError(store.UpsertLabel(ctx, s, &labelTypes.Label{Kind: "compose:namespace", ResourceID: ns.ID, Name: "stage", Value: labelTypes.LabelValue{Val: "pilot"}}))

	chart := &types.Chart{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, Handle: "totals", Name: "Totals"}
	chart.Config.Reports = []*types.ChartConfigReport{{ModuleID: mod.ID}}
	h.noError(store.CreateComposeChart(ctx, s, chart))

	page := &types.Page{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, ModuleID: mod.ID, Title: "Invoice", Blocks: types.PageBlocks{
		{BlockID: 1, Kind: "Record", Options: map[string]interface{}{"referenceField": fid}},
		{BlockID: 2, Kind: "Chart", Options: map[string]interface{}{"chartID": strconv.FormatUint(chart.ID, 10)}},
	}}
	h.noError(store.CreateComposePage(ctx, s, page))
	layout := &types.PageLayout{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, PageID: page.ID, Handle: "primary"}
	h.noError(store.CreateComposePageLayout(ctx, s, layout))

	exported, err := sysService.DefaultProject.ExportPackage(ctx, parent.ID)
	h.noError(err)
	doc, err := json.Marshal(exported)
	h.noError(err)
	pkg := &sysService.ProjectPackage{}
	h.noError(json.Unmarshal(doc, pkg))

	// The project moves on after the export; the package does not
	mod.Name = "Renamed after the export"
	h.noError(store.UpdateComposeModule(ctx, s, mod))
	h.noError(store.DeleteComposeChartByID(ctx, s, chart.ID))

	res, err := sysService.DefaultProject.InstallPackage(ctx, sysService.ProjectPackageInstall{Package: pkg, Name: "Installed " + rs()})
	h.noError(err)
	got := res.Project
	h.a.Equal(sysTypes.ProjectStatusDraft, got.Status)
	h.a.NotEqual(ns.ID, got.Config.NamespaceID)

	gotNs, err := store.LookupComposeNamespaceByID(ctx, s, got.Config.NamespaceID)
	h.noError(err)
	h.a.Equal(got.ID, gotNs.ProjectID)
	h.a.Equal(got.Handle, gotNs.Slug)

	mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: gotNs.ID})
	h.noError(err)
	h.a.Len(mm, 1)
	h.a.Equal(got.ID, mm[0].ProjectID)
	h.a.Equal("Invoice", mm[0].Name)
	h.a.NotEqual(mod.ID, mm[0].ID)

	gf, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{mm[0].ID}})
	h.noError(err)
	sort.Sort(gf)
	var names []string
	for _, f := range gf {
		names = append(names, f.Name)
	}
	h.a.Equal([]string{"zeta", "amount", "alpha"}, names, "fields keep their order")
	gfid := strconv.FormatUint(gf.FindByName("amount").ID, 10)
	h.a.NotEqual(fid, gfid)

	cc, _, err := store.SearchComposeCharts(ctx, s, types.ChartFilter{NamespaceID: gotNs.ID})
	h.noError(err)
	h.a.Len(cc, 1)
	h.a.Equal(mm[0].ID, cc[0].Config.Reports[0].ModuleID)

	pp, _, err := store.SearchComposePages(ctx, s, types.PageFilter{NamespaceID: gotNs.ID})
	h.noError(err)
	h.a.Len(pp, 1)
	h.a.Equal(mm[0].ID, pp[0].ModuleID)
	h.a.Equal(gfid, pp[0].Blocks[0].Options["referenceField"])
	h.a.Equal(strconv.FormatUint(cc[0].ID, 10), pp[0].Blocks[1].Options["chartID"])

	ll, _, err := store.SearchComposePageLayouts(ctx, s, types.PageLayoutFilter{NamespaceID: gotNs.ID})
	h.noError(err)
	h.a.Len(ll, 1)
	h.a.Equal(pp[0].ID, ll[0].PageID)

	labels, _, err := store.SearchLabels(ctx, s, labelTypes.LabelFilter{Kind: "compose:module", ResourceID: []uint64{mm[0].ID}})
	h.noError(err)
	h.a.Len(labels, 1)
	h.a.Equal("billing", labels[0].Value.Val)

	labels, _, err = store.SearchLabels(ctx, s, labelTypes.LabelFilter{Kind: "compose:namespace", ResourceID: []uint64{gotNs.ID}})
	h.noError(err)
	h.a.Len(labels, 1)
	h.a.Equal("pilot", labels[0].Value.Val)

	// The source is as it was
	src, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: ns.ID})
	h.noError(err)
	h.a.Len(src, 1)
	h.a.Equal(parent.ID, src[0].ProjectID)
}
