package envoy

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
)

// selectionExport exports a selection of the staging fixture
func selectionExport(ctx context.Context, t *testing.T, req commands.ExportRequest) (bundle.Part, string) {
	t.Helper()
	var file bytes.Buffer
	part, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, req, commands.ExportAccess{}, &file)
	require.NoError(t, err)
	require.Equal(t, commands.SelectionResourcesPart, part.Path)
	require.Equal(t, bundle.PartResources, part.Kind)
	return part, file.String()
}

func items(list []bundle.Item) (out []string) {
	out = []string{}
	for _, it := range list {
		out = append(out, it.Kind+" "+it.Handle)
	}
	return
}

func selectionStaging(ctx context.Context, t *testing.T) {
	t.Helper()
	cleanup(t)
	require.NoError(t, promoImport(ctx, t, promoStagingCompose))
	require.NoError(t, promoCLIImport(ctx, t, wfStagingFile, commands.ImportOptions{}))
}

func TestSelectionExportDepths(t *testing.T) {
	ctx := context.Background()
	selectionStaging(ctx, t)

	deal := commands.ExportSelection{Kind: "module", Namespace: "crm", Handle: "deal"}

	t.Run("alone is the resource and what the target must hold", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}, Depth: commands.DepthAlone})
		require.Equal(t, []string{"module crm/deal"}, items(part.Holds))
		require.Equal(t, []string{"module crm/account", "namespace crm"}, items(part.Requires))
		require.Equal(t, []string{"chart crm/deal_chart", "page crm/deal_record", "page crm/deals", "workflow wf_deal"}, items(part.UsedBy))
	})

	t.Run("related follows what it refers to, one way", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}})
		require.Equal(t, []string{"module crm/account", "module crm/deal", "namespace crm", "page crm/deal_record"}, items(part.Holds))
		require.Empty(t, part.Requires)
		require.Equal(t, []string{"chart crm/deal_chart", "page crm/deals", "workflow wf_deal"}, items(part.UsedBy), "what uses it is listed, not taken")
	})

	t.Run("a page brings what its blocks show", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{{Kind: "page", Namespace: "crm", Handle: "deals"}}})
		require.Equal(t, []string{"module crm/account", "module crm/deal", "namespace crm", "page crm/deal_record", "page crm/deals"}, items(part.Holds))
	})

	t.Run("a chart brings the modules it reports on", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{{Kind: "chart", Namespace: "crm", Handle: "deal_chart"}}})
		require.Contains(t, items(part.Holds), "chart crm/deal_chart")
		require.Contains(t, items(part.Holds), "module crm/deal")
		require.NotContains(t, items(part.Holds), "page crm/deals")
	})

	t.Run("a workflow brings the modules its steps name", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{{Kind: "workflow", Handle: "wf_deal"}}})
		require.Equal(t, []string{"module crm/account", "module crm/deal", "namespace crm", "page crm/deal_record", "workflow wf_deal"}, items(part.Holds))

		part, _ = selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{{Kind: "workflow", Handle: "wf_deal"}}, Depth: commands.DepthAlone})
		require.Equal(t, []string{"workflow wf_deal"}, items(part.Holds))
		require.Equal(t, []string{"module crm/deal", "namespace crm"}, items(part.Requires))
	})

	t.Run("a namespace is everything in it and the workflows on it", func(t *testing.T) {
		whole := []string{"chart crm/deal_chart", "module crm/account", "module crm/deal", "namespace crm", "page crm/accounts", "page crm/deal_record", "page crm/deals", "workflow wf_deal"}
		part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{{Kind: "namespace", Handle: "crm"}}})
		require.Equal(t, whole, items(part.Holds))
		require.Empty(t, part.Requires)
		require.Empty(t, part.UsedBy)

		part, _ = selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}, Depth: commands.DepthEverything})
		require.Equal(t, whole, items(part.Holds), "everything takes the namespace of what was chosen")
	})

	t.Run("each command-line flag means the same for every kind", func(t *testing.T) {
		depth := func(alone, everything bool) string {
			d, err := commands.ExportFlagDepth(alone, everything)
			require.NoError(t, err)
			return d
		}
		ns := commands.ExportSelection{Kind: "namespace", Handle: "crm"}
		wf := commands.ExportSelection{Kind: "workflow", Handle: "wf_deal"}
		holds := func(sel commands.ExportSelection, d string) []string {
			part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{sel}, Depth: d})
			return items(part.Holds)
		}

		// --alone is the resource itself, a namespace without what it holds
		require.Equal(t, []string{"namespace crm"}, holds(ns, depth(true, false)))
		require.Equal(t, []string{"module crm/deal"}, holds(deal, depth(true, false)))
		require.Equal(t, []string{"workflow wf_deal"}, holds(wf, depth(true, false)))

		// --everything is the whole namespace, which a namespace's default
		// already is, and a kind in no namespace takes the default
		require.Equal(t, holds(ns, depth(false, false)), holds(ns, depth(false, true)))
		require.Equal(t, holds(ns, depth(false, false)), holds(deal, depth(false, true)))
		require.Equal(t, holds(wf, depth(false, false)), holds(wf, depth(false, true)))

		_, err := commands.ExportFlagDepth(true, true)
		require.ErrorContains(t, err, "do not go together")
	})

	t.Run("what is left out on purpose is required", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, commands.ExportRequest{
			Select:  []commands.ExportSelection{deal},
			Without: []commands.ExportSelection{{Kind: "module", Namespace: "crm", Handle: "account"}},
		})
		require.NotContains(t, items(part.Holds), "module crm/account")
		require.Equal(t, []string{"module crm/account"}, items(part.Requires))
	})

	t.Run("what cannot be found is refused by name", func(t *testing.T) {
		for req, says := range map[*commands.ExportRequest]string{
			{Select: []commands.ExportSelection{{Kind: "module", Namespace: "crm", Handle: "nope"}}}:  "no module crm/nope",
			{Select: []commands.ExportSelection{{Kind: "module", Handle: "deal"}}}:                    "with the namespace it is in",
			{Select: []commands.ExportSelection{{Kind: "module", Namespace: "nope", Handle: "deal"}}}: `no namespace "nope"`,
			{Select: []commands.ExportSelection{{Kind: "agent", Handle: "helper"}}}:                   `unknown kind "agent"`,
			{Select: []commands.ExportSelection{deal}, Depth: "deep"}:                                 `unknown depth "deep"`,
			{}: "nothing was chosen",
		} {
			_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, *req, commands.ExportAccess{}, &bytes.Buffer{})
			require.ErrorContains(t, err, says)
		}
	})
}

func TestSelectionExportImports(t *testing.T) {
	ctx := context.Background()
	deal := commands.ExportSelection{Kind: "module", Namespace: "crm", Handle: "deal"}

	t.Run("with related it lands on an empty instance", func(t *testing.T) {
		selectionStaging(ctx, t)
		_, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}})

		cleanup(t)
		require.NoError(t, promoCLIImport(ctx, t, file, commands.ImportOptions{}))

		ns := promoNamespace(ctx, t, "crm")
		got := promoModule(ctx, t, ns.ID, "deal")
		require.Equal(t, "Deal from staging", got.Name)
		account := promoModule(ctx, t, ns.ID, "account")
		require.Equal(t, account.ID, got.Fields.FindByName("account").Options.UInt64("moduleID"), "the record field points at the module that arrived with it")

		pages, _, err := store.SearchComposePages(ctx, defaultStore, types.PageFilter{NamespaceID: ns.ID})
		require.NoError(t, err)
		require.Len(t, pages, 1, "only the module's record page came")
		charts, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: ns.ID})
		require.NoError(t, err)
		require.Empty(t, charts)
	})

	t.Run("alone it updates one module and leaves the rest of the target", func(t *testing.T) {
		selectionStaging(ctx, t)
		_, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}, Depth: commands.DepthAlone})

		cleanup(t)
		require.NoError(t, promoImport(ctx, t, promoProductionCompose))
		before := promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "account")
		other := promoModule(ctx, t, promoNamespace(ctx, t, "other").ID, "deal")

		require.NoError(t, promoCLIImport(ctx, t, file, commands.ImportOptions{}))

		ns := promoNamespace(ctx, t, "crm")
		require.Equal(t, "CRM", ns.Name)
		got := promoModule(ctx, t, ns.ID, "deal")
		require.Equal(t, "Deal from staging", got.Name)
		require.Equal(t, before.ID, got.Fields.FindByName("account").Options.UInt64("moduleID"), "the record field points at the target's own module")
		require.Equal(t, before.UpdatedAt, promoModule(ctx, t, ns.ID, "account").UpdatedAt)
		require.Equal(t, "Other deal", promoModule(ctx, t, promoNamespace(ctx, t, "other").ID, "deal").Name)
		require.Equal(t, other.ID, promoModule(ctx, t, promoNamespace(ctx, t, "other").ID, "deal").ID)
	})

	t.Run("alone it is refused where what it needs is missing", func(t *testing.T) {
		selectionStaging(ctx, t)
		_, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}, Depth: commands.DepthAlone})

		cleanup(t)
		require.Error(t, promoCLIImport(ctx, t, file, commands.ImportOptions{}))
		_, err := store.LookupComposeNamespaceBySlug(ctx, defaultStore, "crm")
		require.Error(t, err, "nothing was written")
	})
}

func TestSelectionBundle(t *testing.T) {
	ctx := context.Background()
	selectionStaging(ctx, t)

	var file bytes.Buffer
	part, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, commands.ExportRequest{
		Select: []commands.ExportSelection{commands.ParseExportSelection("module", "crm/deal")},
		Depth:  commands.DepthAlone,
	}, commands.ExportAccess{}, &file)
	require.NoError(t, err)

	path := t.TempDir() + "/deal.zip"
	m, err := commands.WriteSelectionExport(path, file.Bytes(), part)
	require.NoError(t, err)
	require.True(t, m.PartsOf(bundle.PartResources)[0].Partial)

	pp := &fakePromoter{}

	t.Run("refused where the target lacks what it needs", func(t *testing.T) {
		cleanup(t)
		plan, err := commands.PlanInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.NotEmpty(t, plan.FileRefusal)
	})

	t.Run("imports and leaves the rest of the namespace", func(t *testing.T) {
		cleanup(t)
		require.NoError(t, promoImport(ctx, t, promoProductionCompose))

		_, err := commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, commands.InstanceImportOptions{Prune: true})
		require.ErrorContains(t, err, "without --prune")

		plan, err := commands.PlanInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Empty(t, plan.Refusals())
		require.Empty(t, plan.File.Leftovers, "what the namespace holds beyond a chosen module is not left over")
		require.Equal(t, "Deal in production", promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal").Name, "a check writes nothing")

		res, err := commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.True(t, res.FileImported)
		require.Equal(t, "Deal from staging", promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal").Name)
	})

	t.Run("an access check refuses what the caller may not take", func(t *testing.T) {
		selectionStaging(ctx, t)
		deny := commands.ExportAccess{Namespace: func(*types.Namespace) bool { return false }}
		_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, commands.ExportRequest{
			Select: []commands.ExportSelection{{Kind: "workflow", Handle: "wf_deal"}},
		}, deny, &bytes.Buffer{})
		require.ErrorContains(t, err, "not allowed to export")

		part, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, commands.ExportRequest{
			Select: []commands.ExportSelection{{Kind: "workflow", Handle: "wf_deal"}},
			Depth:  commands.DepthAlone,
		}, deny, &bytes.Buffer{})
		require.NoError(t, err, "alone, a workflow takes nothing from the namespace")
		require.Equal(t, []string{"workflow wf_deal"}, items(part.Holds))
	})
}
