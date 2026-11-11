package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// rename runs a Summary save of `name` the way Update does, and returns the
// stored project and the slug and name of its namespace.
func rename(t *testing.T, svc *project, s store.Storer, p *types.Project, name string) (*types.Project, string, string) {
	t.Helper()
	ctx := context.Background()

	upd := p.Clone()
	upd.Meta.Short = name
	require.NoError(t, svc.beforeUpdate(ctx, upd, p))
	p.Handle, p.Meta, p.Config = upd.Handle, upd.Meta, upd.Config
	require.NoError(t, store.UpdateProject(ctx, s, p))

	stored, err := loadProject(ctx, s, p.ID)
	require.NoError(t, err)
	ns, err := store.LookupComposeNamespaceByID(ctx, s, stored.Config.NamespaceID)
	require.NoError(t, err)
	return stored, ns.Slug, ns.Name
}

// A project created without a name takes its handle, namespace slug and
// namespace name from the first name it is given; after that they stay.
func TestProject_FirstNameMintsHandle(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	p := &types.Project{}
	require.NoError(t, svc.onCreate(ctx, p))
	require.Empty(t, p.Meta.Short)
	require.Regexp(t, `^project(_\d+)?$`, p.Handle)

	p, slug, nsName := rename(t, svc, s, p, "Claims triage")
	require.Equal(t, "claims_triage", p.Handle)
	require.Equal(t, "claims_triage", slug)
	require.Equal(t, "Claims triage", nsName)

	p, slug, _ = rename(t, svc, s, p, "Claims desk")
	require.Equal(t, "claims_triage", p.Handle)
	require.Equal(t, "claims_triage", slug)
}

// A project named at creation keeps the handle it was created with.
func TestProject_NamedAtCreateKeepsHandle(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	p := &types.Project{Meta: types.ProjectMeta{Short: "Supplier onboarding"}}
	require.NoError(t, svc.onCreate(ctx, p))
	require.Equal(t, "supplier_onboarding", p.Handle)

	p, slug, _ := rename(t, svc, s, p, "Vendor onboarding")
	require.Equal(t, "supplier_onboarding", p.Handle)
	require.Equal(t, "supplier_onboarding", slug)
}
