package service

import (
	"context"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// revokedAccessPrefix marks an OAuth2 token whose access half was revoked; no
// issued token's ID starts with it.
const revokedAccessPrefix = "revoked:"

// revokeRetiredRoleTokens makes the members of a retired version's project
// roles take a new token. A token carries its holder's role IDs and each
// version has roles of its own, so a token from before the publish names the
// retired version's roles and reaches nothing on the live one. The access half
// is revoked and the refresh half kept: the next request is refused, and a
// refresh issues a token with the roles the person holds now. A failure is
// logged: it runs after the publish has been committed.
func revokeRetiredRoleTokens(ctx context.Context, s store.Storer, retiredID uint64) {
	if err := revokeProjectRoleTokens(ctx, s, retiredID); err != nil && DefaultLogger != nil {
		DefaultLogger.Warn(
			"could not revoke the tokens of the retired version's role members; they keep the old roles until their token is refreshed",
			zap.Uint64("projectID", retiredID),
			zap.Error(err),
		)
	}
}

func revokeProjectRoleTokens(ctx context.Context, s store.Storer, projectID uint64) error {
	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{
		ProjectID: projectID,
		Deleted:   filter.StateInclusive,
		Archived:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	users := make(map[uint64]bool)
	for _, r := range rr {
		mm, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{RoleID: r.ID})
		if err != nil {
			return err
		}
		for _, m := range mm {
			if id, ok := strings.CutPrefix(m.Resource, types.UserResourceType+"/"); ok {
				if uid, _ := strconv.ParseUint(id, 10, 64); uid > 0 {
					users[uid] = true
				}
				continue
			}
			id, ok := strings.CutPrefix(m.Resource, types.UserGroupResourceType+"/")
			if !ok {
				continue
			}
			gid, _ := strconv.ParseUint(id, 10, 64)
			if gid == 0 {
				continue
			}
			uu, _, err := store.SearchUsers(ctx, s, types.UserFilter{UserGroupID: gid, AllKinds: true})
			if err != nil {
				return err
			}
			for _, u := range uu {
				users[u.ID] = true
			}
		}
	}

	for userID := range users {
		tt, _, err := store.SearchAuthOa2tokens(ctx, s, types.AuthOa2tokenFilter{UserID: userID})
		if err != nil {
			return err
		}

		revoke := make(types.AuthOa2tokenSet, 0, len(tt))
		for _, t := range tt {
			if t.Access == "" || strings.HasPrefix(t.Access, revokedAccessPrefix) {
				continue
			}
			t.Access = revokedAccessPrefix + strconv.FormatUint(t.ID, 10)
			revoke = append(revoke, t)
		}
		if len(revoke) == 0 {
			continue
		}
		if err = store.UpdateAuthOa2token(ctx, s, revoke...); err != nil {
			return err
		}
	}

	return nil
}
