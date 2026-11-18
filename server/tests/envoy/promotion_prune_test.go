package envoy

import (
	"context"
	"os"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/stretchr/testify/require"
)

// promoProductionWithMore is production holding the staging CRM and, beyond
// it, a module, a field, a page, a page layout and a chart of its own
const promoProductionWithMore = `
namespace:
  crm:
    name: CRM
    enabled: true
    modules:
      account:
        name: Account
        fields:
          name: { label: Name }
      deal:
        name: Deal in production
        fields:
          title: { label: Title }
          account:
            label: Account
            kind: Record
            options: { module: account }
          prod_only: { label: Production only }
      legacy_notes:
        name: Legacy notes
        fields:
          body: { label: Body }
    charts:
      deal_chart:
        name: Deals
        config:
          reports:
            - filter: true
              module: deal
      old_chart: { name: Old chart }
    pages:
      deals:
        title: Deals
        page_layouts:
          primary: { meta: { title: Deals layout } }
          old_layout: { meta: { title: Old layout } }
      accounts:
        title: Accounts
        page_layouts:
          primary: { meta: { title: Accounts layout } }
      deal_record:
        title: Deal record
        module: deal
      old_page: { title: Old page }
  other:
    name: Other
    enabled: true
    modules:
      deal:
        name: Other deal
        fields:
          title: { label: Other title }
    pages:
      deals: { title: Other deals }
`

var promoLeftInProduction = []string{
	"chart crm/old_chart",
	"field crm/deal.prod_only",
	"module crm/legacy_notes",
	"page crm/old_page",
	"page layout crm/deals.old_layout",
}

func promoCLIImportReport(ctx context.Context, t *testing.T, src string, opt commands.ImportOptions) (commands.ImportReport, error) {
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(src)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	nodes, providers, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + f.Name()}})
	require.NoError(t, err)
	return commands.ImportNodesReport(ctx, defaultStore, defaultDal, defaultEnvoy, providers, nodes, opt)
}

func promoLabels(report commands.ImportReport) (out []string) {
	for _, l := range report.Leftovers {
		out = append(out, l.Label())
	}
	return
}

// promoHeld names what the namespace holds, the way leftovers are labelled
func promoHeld(ctx context.Context, t *testing.T, slug string) (out []string) {
	ns := promoNamespace(ctx, t, slug)

	mm, _, err := store.SearchComposeModules(ctx, defaultStore, types.ModuleFilter{NamespaceID: ns.ID})
	require.NoError(t, err)
	for _, m := range mm {
		out = append(out, "module "+slug+"/"+m.Handle)
		ff, _, err := store.SearchComposeModuleFields(ctx, defaultStore, types.ModuleFieldFilter{ModuleID: []uint64{m.ID}})
		require.NoError(t, err)
		for _, f := range ff {
			out = append(out, "field "+slug+"/"+m.Handle+"."+f.Name)
		}
	}

	pp, _, err := store.SearchComposePages(ctx, defaultStore, types.PageFilter{NamespaceID: ns.ID})
	require.NoError(t, err)
	for _, p := range pp {
		out = append(out, "page "+slug+"/"+p.Handle)
		ll, _, err := store.SearchComposePageLayouts(ctx, defaultStore, types.PageLayoutFilter{NamespaceID: ns.ID, PageID: p.ID})
		require.NoError(t, err)
		for _, l := range ll {
			out = append(out, "page layout "+slug+"/"+p.Handle+"."+l.Handle)
		}
	}

	cc, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: ns.ID})
	require.NoError(t, err)
	for _, c := range cc {
		out = append(out, "chart "+slug+"/"+c.Handle)
	}
	return
}

func promoModelAttributes(ctx context.Context, t *testing.T, moduleID uint64) (out []string, found bool) {
	mm, err := defaultDal.SearchModels(ctx)
	require.NoError(t, err)
	for _, m := range mm {
		if m.ResourceID == moduleID && m.ResourceType == types.ModuleResourceType {
			found = true
			for _, a := range m.Attributes {
				out = append(out, a.Ident)
			}
		}
	}
	return
}

func promoStagingBundle(ctx context.Context, t *testing.T, filter map[string]envoyx.ResourceFilter) string {
	cleanup(t)
	require.NoError(t, promoImport(ctx, t, promoStagingCompose))
	bundle := promoExport(ctx, t, filter)
	cleanup(t)
	return bundle
}

func TestPromotionListsWhatTheBundleLeftBehindAndKeepsIt(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoStagingBundle(ctx, t, promoComposeFilter)
	req.NoError(promoImport(ctx, t, promoProductionWithMore))
	before := promoHeld(ctx, t, "crm")

	report, err := promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{})
	req.NoError(err)
	req.Equal(promoLeftInProduction, promoLabels(report))
	req.False(report.Pruned)
	req.ElementsMatch(before, promoHeld(ctx, t, "crm"))

	// The import itself landed
	req.Equal("Deal from staging", promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal").Name)
	cleanup(t)
}

func TestPromotionPruneRemovesWhatTheBundleLeftBehind(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoStagingBundle(ctx, t, promoComposeFilter)
	req.NoError(promoImport(ctx, t, promoProductionWithMore))
	crm := promoNamespace(ctx, t, "crm")
	legacy := promoModule(ctx, t, crm.ID, "legacy_notes")
	other := promoHeld(ctx, t, "other")

	report, err := promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{Prune: true})
	req.NoError(err)
	req.Equal(promoLeftInProduction, promoLabels(report))
	req.True(report.Pruned)

	req.ElementsMatch([]string{
		"module crm/account", "field crm/account.name",
		"module crm/deal", "field crm/deal.title", "field crm/deal.account",
		"page crm/deals", "page layout crm/deals.primary",
		"page crm/accounts", "page layout crm/accounts.primary",
		"page crm/deal_record",
		"chart crm/deal_chart",
	}, promoHeld(ctx, t, "crm"))

	// A removed module is marked deleted, so it can be restored
	removed, err := store.LookupComposeModuleByID(ctx, defaultStore, legacy.ID)
	req.NoError(err)
	req.NotNil(removed.DeletedAt)

	// The live models follow: the removed field and module are gone from them
	attrs, found := promoModelAttributes(ctx, t, promoModule(ctx, t, crm.ID, "deal").ID)
	req.True(found)
	req.Contains(attrs, "title")
	req.NotContains(attrs, "prod_only")
	_, found = promoModelAttributes(ctx, t, legacy.ID)
	req.False(found)

	// Another namespace with the same handles is not touched
	req.ElementsMatch(other, promoHeld(ctx, t, "other"))

	// A second release has nothing left to remove
	report, err = promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{Prune: true})
	req.NoError(err)
	req.Empty(report.Leftovers)
	req.False(report.Pruned)
	cleanup(t)
}

func TestPromotionComparesOnlyTheKindsTheBundleCarries(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoStagingBundle(ctx, t, map[string]envoyx.ResourceFilter{
		types.NamespaceResourceType: {},
		types.ModuleResourceType:    {},
	})
	req.NoError(promoImport(ctx, t, promoProductionWithMore))

	report, err := promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{Prune: true})
	req.NoError(err)
	req.Equal([]string{"field crm/deal.prod_only", "module crm/legacy_notes"}, promoLabels(report))

	held := promoHeld(ctx, t, "crm")
	req.Contains(held, "page crm/old_page")
	req.Contains(held, "page layout crm/deals.old_layout")
	req.Contains(held, "chart crm/old_chart")
	cleanup(t)
}

func TestPromotionARefusedImportRemovesNothing(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const missingModule = `
namespace:
  crm:
    name: CRM
    enabled: true
    modules:
      account: { name: Account }
    pages:
      deals:
        title: Deals
        blocks:
          - title: List
            kind: RecordList
            options: { module: nowhere }
`

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoProductionWithMore))
	before := promoHeld(ctx, t, "crm")

	_, err := promoCLIImportReport(ctx, t, missingModule, commands.ImportOptions{Prune: true})
	req.Error(err)
	req.ElementsMatch(before, promoHeld(ctx, t, "crm"))
	cleanup(t)
}

func TestPromotionANewNamespaceHasNothingLeftBehind(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoStagingBundle(ctx, t, promoComposeFilter)
	report, err := promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{Prune: true})
	req.NoError(err)
	req.Empty(report.Leftovers)
	mods, charts, pages := promoCount(ctx, t, promoNamespace(ctx, t, "crm").ID)
	req.Equal([]int{2, 1, 3}, []int{mods, charts, pages})
	cleanup(t)
}

func TestPromotionMatchingWritesNothing(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoStagingBundle(ctx, t, promoComposeFilter)
	req.NoError(promoImport(ctx, t, promoProductionWithMore))
	crm := promoNamespace(ctx, t, "crm")
	before := promoHeld(ctx, t, "crm")

	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	req.NoError(err)
	_, err = f.WriteString(bundle)
	req.NoError(err)
	req.NoError(f.Close())
	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + f.Name()}})
	req.NoError(err)

	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeStore, Params: map[string]any{"storer": defaultStore, "dal": defaultDal}}
	gg, err := defaultEnvoy.Bake(ctx, p, nil, nodes...)
	req.NoError(err)
	req.NoError(defaultEnvoy.Prepare(ctx, p, gg))

	req.ElementsMatch(before, promoHeld(ctx, t, "crm"))
	req.Equal("Deal in production", promoModule(ctx, t, crm.ID, "deal").Name)

	// The nodes took the IDs of what they matched here
	for _, n := range nodes {
		if n.ResourceType == types.NamespaceResourceType {
			req.Equal(crm.ID, n.Resource.GetID())
		}
	}

	// Encoding the prepared graph writes the import once
	req.NoError(defaultEnvoy.Encode(ctx, p, gg))
	req.Equal("Deal from staging", promoModule(ctx, t, crm.ID, "deal").Name)
	mods, charts, pages := promoCount(ctx, t, crm.ID)
	req.Equal([]int{3, 2, 4}, []int{mods, charts, pages})
	cleanup(t)
}

func TestPromotionRefusesANamespaceOfAProject(t *testing.T) {
	ctx := context.Background()
	bundle := promoStagingBundle(ctx, t, promoComposeFilter)

	require.NoError(t, promoImport(ctx, t, promoProductionWithMore))
	ns := promoNamespace(ctx, t, "crm")
	ns.ProjectID = 42
	require.NoError(t, store.UpdateComposeNamespace(ctx, defaultStore, ns))
	before := promoHeld(ctx, t, "crm")

	_, err := promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{Prune: true})
	require.ErrorContains(t, err, "belong to a project")
	require.ErrorContains(t, err, "crm")
	require.ElementsMatch(t, before, promoHeld(ctx, t, "crm"))
	cleanup(t)
}
