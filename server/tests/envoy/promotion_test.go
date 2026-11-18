package envoy

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/require"
)

// Promotion is an export from one instance imported into another that already
// holds the same resources by handle, under its own IDs.

func promoImport(ctx context.Context, t *testing.T, src string) error {
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(src)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + f.Name()}})
	if err != nil {
		return err
	}
	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeStore, Params: map[string]any{"storer": defaultStore, "dal": defaultDal}}
	gg, err := defaultEnvoy.Bake(ctx, p, nil, nodes...)
	if err != nil {
		return err
	}
	return defaultEnvoy.Encode(ctx, p, gg)
}

func promoExport(ctx context.Context, t *testing.T, filter map[string]envoyx.ResourceFilter) string {
	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeStore, Params: map[string]any{"storer": defaultStore, "dal": defaultDal}, Filter: filter})
	require.NoError(t, err)
	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeIo, Params: map[string]any{}}
	gg, err := defaultEnvoy.Bake(ctx, p, nil, nodes...)
	require.NoError(t, err)
	var sb strings.Builder
	p.Params["writer"] = &sb
	require.NoError(t, defaultEnvoy.Encode(ctx, p, gg))
	return sb.String()
}

func promoNamespace(ctx context.Context, t *testing.T, slug string) *types.Namespace {
	ns, err := store.LookupComposeNamespaceBySlug(ctx, defaultStore, slug)
	require.NoError(t, err, slug)
	return ns
}

func promoModule(ctx context.Context, t *testing.T, nsID uint64, handle string) *types.Module {
	m, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, defaultStore, nsID, handle)
	require.NoError(t, err, handle)
	ff, _, err := store.SearchComposeModuleFields(ctx, defaultStore, types.ModuleFieldFilter{ModuleID: []uint64{m.ID}})
	require.NoError(t, err)
	m.Fields = ff
	return m
}

func promoCount(ctx context.Context, t *testing.T, nsID uint64) (modules, charts, pages int) {
	mm, _, err := store.SearchComposeModules(ctx, defaultStore, types.ModuleFilter{NamespaceID: nsID})
	require.NoError(t, err)
	cc, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: nsID})
	require.NoError(t, err)
	pp, _, err := store.SearchComposePages(ctx, defaultStore, types.PageFilter{NamespaceID: nsID})
	require.NoError(t, err)
	return len(mm), len(cc), len(pp)
}

var promoComposeFilter = map[string]envoyx.ResourceFilter{
	types.NamespaceResourceType:  {},
	types.ModuleResourceType:     {},
	types.ChartResourceType:      {},
	types.PageResourceType:       {},
	types.PageLayoutResourceType: {},
}

const promoStagingCompose = `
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
        name: Deal from staging
        fields:
          title: { label: Deal title }
          account:
            label: Account
            kind: Record
            options: { module: account }
    charts:
      deal_chart:
        name: Deals
        config:
          reports:
            - filter: true
              module: deal
    pages:
      deals:
        title: Deals
        blocks:
          - title: List
            kind: RecordList
            options: { module: deal }
        page_layouts:
          primary: { meta: { title: Deals layout } }
      accounts:
        title: Accounts
        page_layouts:
          primary: { meta: { title: Accounts layout } }
      deal_record:
        title: Deal record
        module: deal
`

const promoProductionCompose = `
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
          prod_only: { label: Production only }
  other:
    name: Other
    enabled: true
    modules:
      deal:
        name: Other deal
        fields:
          title: { label: Other title }
    charts:
      deal_chart: { name: Other deals }
    pages:
      deals: { title: Other deals }
`

// promoDropRecordPageHandle leaves the record page with no handle, as the
// webapp creates them
func promoDropRecordPageHandle(ctx context.Context, t *testing.T) {
	ns := promoNamespace(ctx, t, "crm")
	p, err := store.LookupComposePageByNamespaceIDHandle(ctx, defaultStore, ns.ID, "deal_record")
	require.NoError(t, err)
	p.Handle = ""
	require.NoError(t, store.UpdateComposePage(ctx, defaultStore, p))
}

func TestPromotionUpdatesAnExistingNamespaceInPlace(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	promoDropRecordPageHandle(ctx, t)
	bundle := promoExport(ctx, t, promoComposeFilter)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoProductionCompose))
	crm := promoNamespace(ctx, t, "crm")

	// production binds the namespace and its modules to a project
	crm.ProjectID = 777
	req.NoError(store.UpdateComposeNamespace(ctx, defaultStore, crm))
	other := promoNamespace(ctx, t, "other")
	account := promoModule(ctx, t, crm.ID, "account")
	deal := promoModule(ctx, t, crm.ID, "deal")
	otherDeal := promoModule(ctx, t, other.ID, "deal")
	dealTitle := deal.Fields.FindByName("title")
	otherTitle := otherDeal.Fields.FindByName("title")

	for release := 1; release <= 2; release++ {
		req.NoError(promoImport(ctx, t, bundle), "release %d", release)

		nss, _, err := store.SearchComposeNamespaces(ctx, defaultStore, types.NamespaceFilter{})
		req.NoError(err)
		req.Len(nss, 2, "release %d", release)
		req.Equal(crm.ID, promoNamespace(ctx, t, "crm").ID)

		req.Equal(uint64(777), promoNamespace(ctx, t, "crm").ProjectID, "release %d: the project binding stays", release)

		modules, charts, pages := promoCount(ctx, t, crm.ID)
		req.Equal([]int{2, 1, 3}, []int{modules, charts, pages}, "release %d", release)

		// Layouts share a handle across pages; each stays on its own page
		ll, _, err := store.SearchComposePageLayouts(ctx, defaultStore, types.PageLayoutFilter{NamespaceID: crm.ID})
		req.NoError(err)
		req.Len(ll, 2, "release %d", release)
		titles := map[string]string{}
		pp, _, err := store.SearchComposePages(ctx, defaultStore, types.PageFilter{NamespaceID: crm.ID})
		req.NoError(err)
		for _, l := range ll {
			titles[pp.FindByID(l.PageID).Handle] = l.Meta.Title
		}
		req.Equal(map[string]string{"deals": "Deals layout", "accounts": "Accounts layout"}, titles)

		got := promoModule(ctx, t, crm.ID, "deal")
		req.Equal(deal.ID, got.ID)
		req.Equal("Deal from staging", got.Name)
		req.Len(got.Fields, 3, "release %d: title, account and the production-only field", release)
		req.Equal(dealTitle.ID, got.Fields.FindByName("title").ID)
		req.Equal("Deal title", got.Fields.FindByName("title").Label)
		req.NotNil(got.Fields.FindByName("prod_only"))
		req.Equal(account.ID, cast.ToUint64(got.Fields.FindByName("account").Options["moduleID"]))

		// The same handles in another namespace are not touched
		gotOther := promoModule(ctx, t, other.ID, "deal")
		req.Equal("Other deal", gotOther.Name)
		req.Len(gotOther.Fields, 1)
		req.Equal(otherTitle.ID, gotOther.Fields[0].ID)
		req.Equal("Other title", gotOther.Fields[0].Label)
		oc, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: other.ID})
		req.NoError(err)
		req.Len(oc, 1)
		req.Equal("Other deals", oc[0].Name)
		op, _, err := store.SearchComposePages(ctx, defaultStore, types.PageFilter{NamespaceID: other.ID})
		req.NoError(err)
		req.Len(op, 1)
		req.Equal("Other deals", op[0].Title)

		cc, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: crm.ID})
		req.NoError(err)
		req.Equal(deal.ID, cc[0].Config.Reports[0].ModuleID)
	}
}

func TestPromotionReimportAfterAModuleHandleChanged(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	bundle := promoExport(ctx, t, promoComposeFilter)

	crm := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, crm.ID, "deal")
	deal.Handle = "renamed"
	req.NoError(store.UpdateComposeModule(ctx, defaultStore, deal))

	req.NoError(promoImport(ctx, t, bundle))

	got := promoModule(ctx, t, crm.ID, "deal")
	req.Equal(deal.ID, got.ID)
	req.Len(got.Fields, 2)
	for _, f := range deal.Fields {
		req.Equal(f.ID, got.Fields.FindByName(f.Name).ID, f.Name)
	}
	cleanup(t)
}

func TestPromotionBundleLeavesTheInstanceBehind(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	crm := promoNamespace(ctx, t, "crm")
	crm.ProjectID, crm.TenantID, crm.CreatedBy = 777, 888, 424242424242424242
	req.NoError(store.UpdateComposeNamespace(ctx, defaultStore, crm))
	deal := promoModule(ctx, t, crm.ID, "deal")
	deal.Config.DAL.ConnectionID = 999
	deal.ProjectID = 777
	req.NoError(store.UpdateComposeModule(ctx, defaultStore, deal))

	bundle := promoExport(ctx, t, promoComposeFilter)
	for _, key := range []string{"projectID", "tenantID", "createdAt", "updatedAt", "deletedAt"} {
		req.NotContains(bundle, key+":", key)
	}
	req.NotContains(bundle, "connectionid: 999", "the DAL connection stays with the instance")
	req.Contains(bundle, "connectionid: 0")
	req.NotContains(bundle, "424242424242424242", "users the export does not carry are left behind")
	cleanup(t)
}

func TestPromotionMatchesANamespaceBySlugBeforeID(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	// staging's CRM holds IDs this instance gave to another namespace
	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	bundle := promoExport(ctx, t, promoComposeFilter)
	crm := promoNamespace(ctx, t, "crm")
	crm.Slug = "archive"
	req.NoError(store.UpdateComposeNamespace(ctx, defaultStore, crm))
	req.NoError(promoImport(ctx, t, promoProductionCompose))
	target := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, target.ID, "deal")

	req.NoError(promoImport(ctx, t, bundle))

	req.Equal(target.ID, promoNamespace(ctx, t, "crm").ID)
	req.Equal("Deal from staging", promoModule(ctx, t, target.ID, "deal").Name)
	req.Equal(deal.ID, promoModule(ctx, t, target.ID, "deal").ID)
	req.Equal(crm.ID, promoNamespace(ctx, t, "archive").ID, "the namespace holding the IDs keeps its slug")
	req.Equal("Deal from staging", promoModule(ctx, t, crm.ID, "deal").Name)
	cleanup(t)
}
