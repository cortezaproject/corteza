package service

import (
	"context"
	"errors"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// inviterSpy stands in for the auth service at a user's creation: it records
// who was invited and fails when told to.
type inviterSpy struct {
	userAuth

	invited []string
	err     error
}

func (spy *inviterSpy) SendInvite(_ context.Context, u *types.User) error {
	spy.invited = append(spy.invited, u.Email)
	return spy.err
}

// The setting that invites every new account applies to whatever creates the
// user, since every creation ends in the service.
func TestUser_CreateInvitesWhenTheSettingAsks(t *testing.T) {
	svc, _, s, ctx := newUserTreeTestService(t)

	var (
		req   = require.New(t)
		group = seedUserGroup(t, s, false)
		spy   = &inviterSpy{}

		create = func(ctx context.Context, handle string) *types.User {
			u, err := svc.Create(ctx, &types.User{Email: handle + "@us.er", Handle: handle, UserGroupID: group})
			req.NoError(err)
			return u
		}
	)

	svc.services.auth = spy

	u := create(ctx, "off")
	req.Empty(spy.invited, "no invitation while the setting is off")
	req.Empty(u.Invite())

	svc.services.settings.Auth.Internal.Enabled = true
	svc.services.settings.Auth.Internal.SendUserInviteEmail.Enabled = true

	u = create(ctx, "on")
	req.Equal([]string{"on@us.er"}, spy.invited, "one invitation for the new account")
	req.Equal(types.UserInviteSent, u.Invite())

	u = create(WithoutInvite(ctx), "password")
	req.Equal([]string{"on@us.er"}, spy.invited, "none for a creation that opts out")
	req.Empty(u.Invite())

	spy.err = errors.New("could not send email")
	u = create(ctx, "unreachable")
	req.Equal(types.UserInviteFailed, u.Invite())

	_, err := store.LookupUserByEmail(ctx, s, "unreachable@us.er")
	req.NoError(err, "a failed invitation leaves the account as created")
}

// An invitation link sets a password, so none goes out while password sign-in
// is off, and the account reads as neither invited nor failed.
func TestUser_CreateInvitesNoneWithoutPasswordSignIn(t *testing.T) {
	svc, _, s, ctx := newUserTreeTestService(t)

	var (
		req   = require.New(t)
		group = seedUserGroup(t, s, false)
		spy   = &inviterSpy{}
	)

	svc.services.auth = spy
	svc.services.settings.Auth.Internal.Enabled = false
	svc.services.settings.Auth.Internal.SendUserInviteEmail.Enabled = true

	u, err := svc.Create(ctx, &types.User{Email: "nopassword@us.er", Handle: "nopassword", UserGroupID: group})
	req.NoError(err)
	req.Empty(spy.invited, "no invitation while password sign-in is off")
	req.Empty(u.Invite())
}
