package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: while the instance only allows governed projects, no namespace is
// made on its own — create, clone and import are refused.
// Example: a namespace built over MCP for a demo ("Lenny's Place") existed
// with no project around it; an administrator needs a way to rule that out.
func TestNamespace_GovernedOnly(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	svc := &namespace{store: s, ac: &accessControl{rbac: &rbac.ServiceAllowAll{}}}
	me := auth.SetIdentityToContext(ctx, auth.Authenticated(nextID()))

	src := &types.Namespace{ID: nextID(), Slug: "lennys_place", Name: "Lenny's Place", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, src))

	orig := governedOnly
	t.Cleanup(func() { governedOnly = orig })
	governedOnly = func() bool { return true }
	refused := NamespaceErrGovernedOnly().Error()

	require.EqualError(t, svc.onCreate(me, &types.Namespace{Slug: "standalone", Name: "Standalone"}), refused, "create")

	_, err = svc.Clone(me, src.ID, &types.Namespace{Slug: "copy", Name: "Copy"}, nil)
	require.EqualError(t, err, refused, "clone")

	_, err = svc.ImportInit(me, nil, 0)
	require.EqualError(t, err, refused, "import upload")

	_, err = svc.ImportCheck(me, nextID(), &types.Namespace{Name: "imported"}, NamespaceImportOptions{})
	require.EqualError(t, err, refused, "import review")

	_, err = svc.ImportRun(me, nextID(), &types.Namespace{Name: "imported"}, NamespaceImportOptions{})
	require.EqualError(t, err, refused, "import run")

	governedOnly = func() bool { return false }
	err = svc.onCreate(me, &types.Namespace{Slug: "bad slug!", Name: "Bad"})
	require.EqualError(t, err, NamespaceErrInvalidHandle().Error(), "with the setting off, create goes on to its usual checks")
}
