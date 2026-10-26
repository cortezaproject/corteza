package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
)

// readOnlyNamespaces reads everything and creates no namespace
type readOnlyNamespaces struct{ *accessControl }

func (readOnlyNamespaces) CanCreateNamespace(context.Context) bool { return false }

// A clone is a new namespace, so it takes what creating one takes: a reader
// could copy any namespace they could read into one of their own.
func TestNamespaceCloneTakesCreate(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	src := &types.Namespace{ID: nextID(), Slug: "source", Name: "Source", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, src))

	svc := &namespace{
		store:     s,
		ac:        readOnlyNamespaces{&accessControl{rbac: &rbac.ServiceAllowAll{}}},
		actionlog: actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeDisabledPolicy()),
	}
	me := auth.SetIdentityToContext(ctx, auth.Authenticated(nextID()))

	_, _, err = svc.clone(me, src.ID, &types.Namespace{Slug: "copy", Name: "Copy"}, nil)
	require.ErrorIs(t, err, NamespaceErrNotAllowedToCreate())
}
