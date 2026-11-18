package envoy

import (
	"context"
	"testing"

	"github.com/spf13/cast"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

// promoDropHandles leaves the account module, the chart and the accounts page
// without a handle, as the webapp allows
func promoDropHandles(ctx context.Context, t *testing.T) {
	ns := promoNamespace(ctx, t, "crm")
	m := promoModule(ctx, t, ns.ID, "account")
	m.Handle = ""
	require.NoError(t, store.UpdateComposeModule(ctx, defaultStore, m))
	c, err := store.LookupComposeChartByNamespaceIDHandle(ctx, defaultStore, ns.ID, "deal_chart")
	require.NoError(t, err)
	c.Handle = ""
	require.NoError(t, store.UpdateComposeChart(ctx, defaultStore, c))
	p, err := store.LookupComposePageByNamespaceIDHandle(ctx, defaultStore, ns.ID, "accounts")
	require.NoError(t, err)
	p.Handle = ""
	require.NoError(t, store.UpdateComposePage(ctx, defaultStore, p))
}

func TestPromotionReleasesHandlelessResourcesInPlace(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	promoDropHandles(ctx, t)
	bundle := promoExport(ctx, t, promoComposeFilter)

	// production received the first release under IDs of its own
	cleanup(t)
	req.NoError(promoImport(ctx, t, bundle))
	crm := promoNamespace(ctx, t, "crm")
	modules, charts, pages := promoCount(ctx, t, crm.ID)
	req.Equal([]int{2, 1, 3}, []int{modules, charts, pages}, "first release")
	first := promoHandlelessIDs(ctx, t, crm.ID)

	for release := 2; release <= 3; release++ {
		req.NoError(promoImport(ctx, t, bundle), "release %d", release)
		modules, charts, pages = promoCount(ctx, t, crm.ID)
		req.Equal([]int{2, 1, 3}, []int{modules, charts, pages}, "release %d", release)
		req.Equal(first, promoHandlelessIDs(ctx, t, crm.ID), "release %d", release)

		deal := promoModule(ctx, t, crm.ID, "deal")
		req.Equal(first["module"], cast.ToUint64(deal.Fields.FindByName("account").Options["moduleID"]), "release %d", release)
		ff, _, err := store.SearchComposeModuleFields(ctx, defaultStore, types.ModuleFieldFilter{ModuleID: []uint64{first["module"]}})
		req.NoError(err)
		req.Len(ff, 1, "release %d", release)
	}
	cleanup(t)
}

// promoHandlelessIDs is the ID of the namespace's module, chart and page
// that have no handle
func promoHandlelessIDs(ctx context.Context, t *testing.T, nsID uint64) map[string]uint64 {
	out := map[string]uint64{}
	mm, _, err := store.SearchComposeModules(ctx, defaultStore, types.ModuleFilter{NamespaceID: nsID})
	require.NoError(t, err)
	for _, m := range mm {
		if m.Handle == "" {
			out["module"] = m.ID
		}
	}
	cc, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: nsID})
	require.NoError(t, err)
	for _, c := range cc {
		if c.Handle == "" {
			out["chart"] = c.ID
		}
	}
	pp, _, err := store.SearchComposePages(ctx, defaultStore, types.PageFilter{NamespaceID: nsID})
	require.NoError(t, err)
	for _, p := range pp {
		if p.Handle == "" && p.ModuleID == 0 {
			out["page"] = p.ID
		}
	}
	return out
}

func TestPromotionRefusesHandlelessNamesItCannotTellApart(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	promoDropHandles(ctx, t)
	bundle := promoExport(ctx, t, promoComposeFilter)

	// production holds two charts named Deals, neither with a handle
	cleanup(t)
	req.NoError(promoImport(ctx, t, bundle))
	crm := promoNamespace(ctx, t, "crm")
	cc, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: crm.ID})
	req.NoError(err)
	req.Len(cc, 1)
	req.NoError(promoImport(ctx, t, `
namespace:
  crm:
    charts:
      twin: { name: Deals }
`))
	twinChart, err := store.LookupComposeChartByNamespaceIDHandle(ctx, defaultStore, crm.ID, "twin")
	req.NoError(err)
	twinChart.Handle = ""
	req.NoError(store.UpdateComposeChart(ctx, defaultStore, twinChart))

	err = promoImport(ctx, t, bundle)
	req.Error(err)
	req.Contains(err.Error(), `chart "Deals": 2 without a handle here and 1 in the import share this name`)
	cleanup(t)
}

func TestPromotionLeavesAHandledResourceToItsHandle(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	promoDropHandles(ctx, t)
	bundle := promoExport(ctx, t, promoComposeFilter)

	// production's Account module has a handle of its own
	cleanup(t)
	req.NoError(promoImport(ctx, t, `
namespace:
  crm:
    name: CRM
    modules:
      customer:
        name: Account
        fields:
          name: { label: Name }
`))
	crm := promoNamespace(ctx, t, "crm")
	customer := promoModule(ctx, t, crm.ID, "customer")

	req.NoError(promoImport(ctx, t, bundle))

	got := promoModule(ctx, t, crm.ID, "customer")
	req.Equal(customer.ID, got.ID)
	req.Equal("customer", got.Handle)
	modules, _, _ := promoCount(ctx, t, crm.ID)
	req.Equal(3, modules, "the release's handle-less Account is created beside it")
	cleanup(t)
}
