package compose

import (
	"context"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// Page blocks and layouts that name a field by ID name the draft's copy of it
// once CreateRevision branches the project; field names and system field
// names stay as they are.
func TestCreateRevisionRemapsFieldIDs(t *testing.T) {
	h := newHelper(t)
	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	parent := &sysTypes.Project{ID: id.Next(), Handle: "revfields_" + rs(), Status: sysTypes.ProjectStatusActive}
	ns := &types.Namespace{ID: id.Next(), Name: "Revision fields", Slug: parent.Handle, Enabled: true, ProjectID: parent.ID}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	parent.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, parent))

	mod := &types.Module{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, Handle: "invoice", Name: "Invoice"}
	h.noError(store.CreateComposeModule(ctx, s, mod))
	field := &types.ModuleField{ID: id.Next(), NamespaceID: ns.ID, ModuleID: mod.ID, Kind: "String", Name: "amount"}
	h.noError(store.CreateComposeModuleField(ctx, s, field))
	fid := strconv.FormatUint(field.ID, 10)

	page := &types.Page{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, ModuleID: mod.ID, Title: "Invoice", Blocks: types.PageBlocks{
		{BlockID: 1, Kind: "Record", Options: map[string]interface{}{
			"referenceField": fid,
			"fieldConditions": []interface{}{
				map[string]interface{}{"field": fid, "condition": "true"},
				map[string]interface{}{"field": "createdAt", "condition": "true"},
			},
		}},
		{BlockID: 2, Kind: "Chart", Options: map[string]interface{}{
			"drillDown": map[string]interface{}{
				"enabled": true,
				"recordListOptions": map[string]interface{}{
					"fields": []interface{}{fid, map[string]interface{}{"name": fid}, "amount"},
				},
			},
		}},
		{BlockID: 3, Kind: "Metric", Options: map[string]interface{}{
			"drillDown": map[string]interface{}{
				"recordListOptions": map[string]interface{}{"fields": []interface{}{fid}},
			},
		}},
	}}
	h.noError(store.CreateComposePage(ctx, s, page))

	layout := &types.PageLayout{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, PageID: page.ID}
	layout.Config.Validation.RequiredFields = []types.PageLayoutRequiredField{{Field: fid}, {Field: "ownedBy"}}
	h.noError(store.CreateComposePageLayout(ctx, s, layout))

	rev, err := sysService.DefaultProject.CreateRevision(ctx, parent.ID)
	h.noError(err)
	draftNs := rev.Config.NamespaceID

	mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: draftNs})
	h.noError(err)
	h.a.Len(mm, 1)
	ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{mm[0].ID}})
	h.noError(err)
	h.a.Len(ff, 1)
	dfid := strconv.FormatUint(ff[0].ID, 10)
	h.a.NotEqual(fid, dfid)

	pp, _, err := store.SearchComposePages(ctx, s, types.PageFilter{NamespaceID: draftNs})
	h.noError(err)
	h.a.Len(pp, 1)
	bb := pp[0].Blocks
	h.a.Len(bb, 3)

	h.a.Equal(dfid, bb[0].Options["referenceField"], "Record block reference field")
	conds := bb[0].Options["fieldConditions"].([]interface{})
	h.a.Equal(dfid, conds[0].(map[string]interface{})["field"], "Record block field condition")
	h.a.Equal("createdAt", conds[1].(map[string]interface{})["field"], "a system field stays")

	drill := func(b types.PageBlock) []interface{} {
		dd := b.Options["drillDown"].(map[string]interface{})
		return dd["recordListOptions"].(map[string]interface{})["fields"].([]interface{})
	}
	chart := drill(bb[1])
	h.a.Equal(dfid, chart[0], "chart drill-down field ID")
	h.a.Equal(dfid, chart[1].(map[string]interface{})["name"], "chart drill-down field ID in an object")
	h.a.Equal("amount", chart[2], "a field name stays")
	h.a.Equal(dfid, drill(bb[2])[0], "metric drill-down field ID")

	ll, _, err := store.SearchComposePageLayouts(ctx, s, types.PageLayoutFilter{NamespaceID: draftNs})
	h.noError(err)
	h.a.Len(ll, 1)
	req := ll[0].Config.Validation.RequiredFields
	h.a.Len(req, 2)
	h.a.Equal(dfid, req[0].Field, "layout required field")
	h.a.Equal("ownedBy", req[1].Field, "a system field stays")
}
