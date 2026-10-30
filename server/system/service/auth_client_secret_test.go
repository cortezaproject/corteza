package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// clientEditor may update auth clients and impersonate the users it lists
type clientEditor struct{ impersonate map[uint64]bool }

func (clientEditor) CanSearchAuthClients(context.Context) bool                   { return true }
func (clientEditor) CanCreateAuthClient(context.Context) bool                    { return true }
func (clientEditor) CanReadAuthClient(context.Context, *types.AuthClient) bool   { return true }
func (clientEditor) CanUpdateAuthClient(context.Context, *types.AuthClient) bool { return true }
func (clientEditor) CanManageMembersOnRole(context.Context, *types.Role) bool    { return false }
func (clientEditor) CanDeleteAuthClient(context.Context, *types.AuthClient) bool { return true }
func (clientEditor) CanEditChainSection(context.Context, uint64, ...string) bool { return false }
func (clientEditor) CanReadInProject(context.Context, uint64) bool               { return false }
func (c clientEditor) CanImpersonateUser(_ context.Context, u *types.User) bool {
	return c.impersonate[u.ID]
}

// A new secret is a way in as the client's user with its forced roles, so it
// takes what naming that user and those roles takes.
func TestAuthClientSecretTakesItsSecurityRights(t *testing.T) {
	const admin = uint64(20)
	var (
		s   = newGuardStore(t)
		ctx = a.SetIdentityToContext(context.Background(), a.Authenticated(10))
		c   = &types.AuthClient{ID: nextID(), Handle: "integration", Secret: "old", Security: &types.AuthClientSecurity{ImpersonateUser: admin}}
		f   = &types.AuthClient{ID: nextID(), Handle: "forced", Secret: "old", Security: &types.AuthClientSecurity{ForcedRoles: []string{"30"}}}
	)
	require.NoError(t, store.CreateAuthClient(ctx, s, c, f))

	regenerate := func(ac clientEditor, id uint64) error {
		_, err := (&authClient{store: s, ac: ac}).onRegenerateSecret(ctx, &authClientActionProps{}, id)
		return err
	}

	require.ErrorIs(t, regenerate(clientEditor{}, c.ID), AuthClientErrNotAllowedToImpersonate())
	require.NoError(t, regenerate(clientEditor{impersonate: map[uint64]bool{admin: true}}, c.ID))
	require.ErrorIs(t, regenerate(clientEditor{}, f.ID), AuthClientErrNotAllowedToForceRoles())
}
