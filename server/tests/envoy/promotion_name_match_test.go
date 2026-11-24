package envoy

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// promoNameMatchStaging is staging with a namespace without a slug, a role
// without a handle, and a module, chart and page of crm without a handle
func promoNameMatchStaging(ctx context.Context, t *testing.T) string {
	req := require.New(t)
	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	promoDropHandles(ctx, t)

	now := time.Now()
	ns := &types.Namespace{ID: id.Next(), Name: "Validation", Enabled: true, CreatedAt: now}
	req.NoError(store.CreateComposeNamespace(ctx, defaultStore, ns))
	req.NoError(store.CreateComposeModule(ctx, defaultStore, &types.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: "check", Name: "Check", CreatedAt: now}))
	req.NoError(store.CreateRole(ctx, defaultStore, &systemTypes.Role{ID: id.Next(), Name: "Reviewers", CreatedAt: now}))

	filter := map[string]envoyx.ResourceFilter{systemTypes.RoleResourceType: {}}
	for k, v := range promoComposeFilter {
		filter[k] = v
	}
	return promoExport(ctx, t, filter)
}

// promoReport imports a bundle the way the import command does, with its report
func promoReport(ctx context.Context, t *testing.T, src string, opt commands.ImportOptions) (commands.ImportReport, error) {
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(src)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	nodes, providers, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + f.Name()}})
	require.NoError(t, err)
	return commands.ImportNodesReport(ctx, defaultStore, defaultDal, defaultEnvoy, providers, nodes, opt)
}

func byName(items []commands.ImportItem) map[string]commands.ImportItem {
	out := map[string]commands.ImportItem{}
	for _, it := range items {
		if it.MatchedByName {
			out[it.Kind+" "+it.Name] = it
		}
	}
	return out
}

func promoCountNamed(ctx context.Context, t *testing.T, name string) (namespaces, roles int) {
	nn, _, err := store.SearchComposeNamespaces(ctx, defaultStore, types.NamespaceFilter{})
	require.NoError(t, err)
	for _, ns := range nn {
		if ns.Name == name {
			namespaces++
		}
	}
	rr, _, err := store.SearchRoles(ctx, defaultStore, systemTypes.RoleFilter{})
	require.NoError(t, err)
	for _, r := range rr {
		if r.Name == name {
			roles++
		}
	}
	return
}

func TestPromotionAsksAboutWhatItFindsByName(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoNameMatchStaging(ctx, t)

	// production received the first release under IDs of its own
	cleanup(t)
	rep, err := promoReport(ctx, t, bundle, commands.ImportOptions{})
	req.NoError(err)
	req.Empty(byName(rep.Items), "nothing is here to be found")

	plan, err := promoReport(ctx, t, bundle, commands.ImportOptions{CheckOnly: true})
	req.NoError(err, "a plan lists what it finds by name")
	found := byName(plan.Items)
	req.ElementsMatch([]string{"namespace Validation", "role Reviewers", "module Account", "chart Deals", "page Accounts"}, keys(found))
	for _, it := range found {
		req.NotEmpty(it.Ref)
		req.Empty(it.Choice)
		req.NotNil(it.Matched, "%s %s says what it found", it.Kind, it.Name)
		req.Equal(it.Name, it.Matched.Name)
		req.False(it.Matched.CreatedAt.IsZero())
	}
	req.NotEmpty(found["module Account"].Matched.Namespace, "a module found by name says which namespace it is in")
	req.NotNil(found["role Reviewers"].Matched.Members, "a role found by name says how many members it has here")

	_, err = promoReport(ctx, t, bundle, commands.ImportOptions{})
	req.Error(err, "an import nobody answered is refused")
	req.Contains(err.Error(), "found here by name alone")
	req.Contains(err.Error(), "namespace")
	req.Contains(err.Error(), "(Validation)")
	req.Contains(err.Error(), "(Reviewers)")
	ns, roles := promoCountNamed(ctx, t, "Validation")
	req.Equal(1, ns, "a refused import writes nothing")
	_ = roles

	// production gave its Validation namespace a subtitle; leaving it keeps it
	nn, _, err := store.SearchComposeNamespaces(ctx, defaultStore, types.NamespaceFilter{})
	req.NoError(err)
	for _, n := range nn {
		if n.Name == "Validation" {
			n.Meta.Subtitle = "production's own"
			req.NoError(store.UpdateComposeNamespace(ctx, defaultStore, n))
		}
	}

	rep, err = promoReport(ctx, t, bundle, commands.ImportOptions{
		NameMatchesAll: commands.NameMatchUpdate,
		NameMatches:    map[string]string{found["namespace Validation"].Ref: commands.NameMatchSkip},
	})
	req.NoError(err)
	answered := byName(rep.Items)
	req.Equal(commands.NameMatchSkip, answered["namespace Validation"].Choice)
	req.Equal(commands.ImportActionSkip, answered["namespace Validation"].Action)
	req.Equal(commands.NameMatchUpdate, answered["role Reviewers"].Choice)
	req.Equal(commands.ImportActionUpdate, answered["role Reviewers"].Action)

	ns, roles = promoCountNamed(ctx, t, "Validation")
	req.Equal(1, ns, "the namespace found by name is the one")
	_, roles = promoCountNamed(ctx, t, "Reviewers")
	req.Equal(1, roles, "the role found by name is the one")

	nn, _, err = store.SearchComposeNamespaces(ctx, defaultStore, types.NamespaceFilter{})
	req.NoError(err)
	var validation *types.Namespace
	for _, n := range nn {
		if n.Name == "Validation" {
			validation = n
		}
	}
	req.Equal("production's own", validation.Meta.Subtitle, "a namespace left as it is")
	mm, _, err := store.SearchComposeModules(ctx, defaultStore, types.ModuleFilter{NamespaceID: validation.ID})
	req.NoError(err)
	req.Len(mm, 1, "what is in it is matched inside it")

	crm := promoNamespace(ctx, t, "crm")
	modules, charts, pages := promoCount(ctx, t, crm.ID)
	req.Equal([]int{2, 1, 3}, []int{modules, charts, pages})

	// the next plan finds the same, and creates none of it
	plan, err = promoReport(ctx, t, bundle, commands.ImportOptions{CheckOnly: true, NameMatchesAll: commands.NameMatchUpdate})
	req.NoError(err)
	for _, it := range plan.Items {
		if it.Kind == "namespace" || it.Kind == "role" || it.Kind == "module" || it.Kind == "chart" || it.Kind == "page" {
			req.NotEqual(commands.ImportActionCreate, it.Action, "%s %s", it.Kind, it.Handle)
		}
	}
	cleanup(t)
}

func TestPromotionRefusesNamespaceNamesItCannotTellApart(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoNameMatchStaging(ctx, t)
	cleanup(t)
	_, err := promoReport(ctx, t, bundle, commands.ImportOptions{})
	req.NoError(err)
	req.NoError(store.CreateComposeNamespace(ctx, defaultStore, &types.Namespace{ID: id.Next(), Name: "validation", CreatedAt: time.Now()}))

	_, err = promoReport(ctx, t, bundle, commands.ImportOptions{NameMatchesAll: commands.NameMatchUpdate})
	req.Error(err)
	req.Contains(err.Error(), `namespace "Validation": 2 without a slug here and 1 in the import share this name`)
	cleanup(t)
}

func keys(m map[string]commands.ImportItem) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	return
}
