package envoy

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/stretchr/testify/require"
)

// txSpy records the transaction the import saves in; the test database runs
// without transactions, so a rollback itself is checked on Postgres
type txSpy struct {
	store.Storer
	began  bool
	failed error
}

func (s *txSpy) Tx(ctx context.Context, fn func(context.Context, store.Storer) error) error {
	s.began = true
	s.failed = fn(ctx, s.Storer)
	return s.failed
}

// promoCLIImport imports a bundle the way the import command does
func promoCLIImport(ctx context.Context, t *testing.T, src string, opt commands.ImportOptions) error {
	return promoCLIImportInto(ctx, t, defaultStore, src, opt)
}

func promoCLIImportInto(ctx context.Context, t *testing.T, s store.Storer, src string, opt commands.ImportOptions) error {
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(src)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	nodes, providers, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + f.Name()}})
	require.NoError(t, err)
	return commands.ImportNodes(ctx, s, defaultDal, defaultEnvoy, providers, nodes, opt)
}

const promoRulesBundle = `
namespace:
  crm:
    name: CRM
    enabled: true
    modules:
      deal: { name: Deal }
allow:
  sales:
    corteza::compose:namespace/crm:
      - read
    corteza::compose:module/crm/deal:
      - record.create
`

func promoNamespaceCount(ctx context.Context, t *testing.T) int {
	nss, _, err := store.SearchComposeNamespaces(ctx, defaultStore, types.NamespaceFilter{})
	require.NoError(t, err)
	return len(nss)
}

func TestPromotionCLIKeepsRulesForRolesOfThisInstance(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, "roles:\n  sales: { name: Sales }\n"))
	role, err := store.LookupRoleByHandle(ctx, defaultStore, "sales")
	req.NoError(err)

	req.NoError(promoCLIImport(ctx, t, promoRulesBundle, commands.ImportOptions{}))

	ns := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, ns.ID, "deal")
	rr, _, err := store.SearchRbacRules(ctx, defaultStore, rbac.RuleFilter{})
	req.NoError(err)

	got := map[string]uint64{}
	for _, r := range rr {
		got[r.Resource+" "+r.Operation] = r.RoleID
	}
	req.Equal(map[string]uint64{
		fmt.Sprintf("corteza::compose:namespace/%d read", ns.ID):                   role.ID,
		fmt.Sprintf("corteza::compose:module/%d/%d record.create", ns.ID, deal.ID): role.ID,
	}, got)
	cleanup(t)
}

func TestPromotionCLIRefusesRulesForMissingRoles(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	err := promoCLIImport(ctx, t, promoRulesBundle, commands.ImportOptions{})
	req.Error(err)
	req.Contains(err.Error(), "corteza::system:role [sales]")
	req.Zero(promoNamespaceCount(ctx, t), "nothing is written")
	cleanup(t)
}

func TestPromotionCLISavesInOneTransaction(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	// the compose resources are saved before the workflow refuses its module
	const bundle = `
namespace:
  crm: { name: CRM, enabled: true, modules: { deal: { name: Deal } } }
workflow:
  wf_broken:
    enabled: true
    meta: { name: Broken }
    steps:
      - id: 1
        kind: function
        ref: composeRecordsLookup
        arguments:
          - { target: module, type: Handle, value: nope }
          - { target: namespace, type: Handle, value: crm }
`

	cleanup(t)
	spy := &txSpy{Storer: defaultStore}
	err := promoCLIImportInto(ctx, t, spy, bundle, commands.ImportOptions{})
	req.Error(err)
	req.Contains(err.Error(), `module "nope"`)
	req.True(spy.began)
	req.Equal(err, spy.failed, "the failure ends the transaction the namespace was saved in")
	cleanup(t)
}
