package provision

import (
	"context"

	"github.com/crusttech/human/server/pkg/options"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// setDefaultUserGroupRefs puts every person and auth client without a user
// group in the group a new user is placed in.
func setDefaultUserGroupRefs(ctx context.Context, log *zap.Logger, s store.Storer, authOpt options.AuthOpt) (err error) {
	log.Info("provision start")
	defer log.Info("provision end")

	gid, err := service.DefaultUserGroupID(ctx, s, authOpt)
	if err != nil {
		return
	}
	if gid == 0 {
		// Missing/deleted groups; nothing to backfill, don't abort provisioning
		log.Warn("default user group not found or deleted, skipping user/auth-client backfill")
		return nil
	}

	// ---
	// Users
	// ---

	uu, _, err := store.SearchUsers(ctx, s, types.UserFilter{
		Kind: types.NormalUser,
	})
	if err != nil {
		return
	}

	for _, u := range uu {
		if u.UserGroupID != 0 {
			continue
		}

		u.UserGroupID = gid
		err = store.UpdateUser(ctx, s, u)
		if err != nil {
			return
		}
	}

	// ---
	// auth clients
	// ---

	cc, _, err := store.SearchAuthClients(ctx, s, types.AuthClientFilter{})
	if err != nil {
		return
	}

	for _, c := range cc {
		if c.Security.UserGroup != 0 {
			continue
		}

		c.Security.UserGroup = gid
		err = store.UpdateAuthClient(ctx, s, c)
		if err != nil {
			return
		}
	}

	return
}
