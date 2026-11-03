package service

import (
	"context"

	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// rbacUserResolver loads what a contextual role expression reads as `user`
func rbacUserResolver(ctx context.Context, log *zap.Logger, s store.Storer) func(uint64) map[string]interface{} {
	return func(userID uint64) map[string]interface{} {
		u, err := store.LookupUserByID(ctx, s, userID)
		if err != nil || u == nil {
			return nil
		}

		if err = label.Load(ctx, s, u); err != nil {
			log.Warn("failed to load user labels for contextual roles", zap.Uint64("userID", userID), zap.Error(err))
		}

		return rbacUserProps(u)
	}
}

// rbacUserProps is the `user` of a contextual role expression: Corteza's
// email, username, handle, name and labels (a label with one value as text,
// with several as a list), and the user's status
func rbacUserProps(u *types.User) map[string]interface{} {
	labels := make(map[string]interface{}, len(u.Labels))
	for k, v := range u.Labels {
		if len(v.Values) > 0 {
			labels[k] = v.Values
		} else {
			labels[k] = v.Val
		}
	}

	return map[string]interface{}{
		"email":          u.Email,
		"username":       u.Username,
		"handle":         u.Handle,
		"name":           u.Name,
		"labels":         labels,
		"kind":           string(u.Kind),
		"emailConfirmed": u.EmailConfirmed,
		"suspended":      u.SuspendedAt != nil,
	}
}

// invalidateRbacUser makes the next contextual role check read the user again
func invalidateRbacUser(userID uint64) {
	if g := rbac.Global(); g != nil {
		g.InvalidateUser(userID)
	}
}
