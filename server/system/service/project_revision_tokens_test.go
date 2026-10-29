package service

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func seedToken(t *testing.T, s store.Storer, userID uint64, access string) *types.AuthOa2token {
	t.Helper()
	tk := &types.AuthOa2token{ID: nextID(), Access: access, Refresh: access + "-refresh", UserID: userID, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, store.CreateAuthOa2token(context.Background(), s, tk))
	return tk
}

// TL;DR: a publish revokes the access half of every token held by a member of
// the retired version's project roles, and keeps the refresh half.
// Example: after a publish an end-user's page answered "namespace not found"
// until they signed in again: their token named the retired version's roles.
func TestPublishRevokesTheRetiredRolesTokens(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	ctx := context.Background()

	live := seedRevisionProject(t, s, "project-revision-token-revoke")

	member, grouped, outsider := nextID(), nextID(), nextID()
	group := nextID()
	require.NoError(t, store.CreateUser(ctx, s, &types.User{ID: grouped, Email: "grouped@revoke.test", Handle: "grouped_revoke", UserGroupID: group, CreatedAt: time.Now()}))

	role := &types.Role{ID: nextID(), ProjectID: live.ID, Handle: projectRoleHandle(live.ID, "end_user"), Name: "End user", CreatedAt: time.Now()}
	require.NoError(t, store.CreateRole(ctx, s, role))
	require.NoError(t, store.CreateRoleMember(ctx, s,
		&types.RoleMember{RoleID: role.ID, Resource: types.UserResourceType + "/" + strconv.FormatUint(member, 10)},
		&types.RoleMember{RoleID: role.ID, Resource: types.UserGroupResourceType + "/" + strconv.FormatUint(group, 10)},
	))

	memberTk := seedToken(t, s, member, "jti-member")
	groupedTk := seedToken(t, s, grouped, "jti-grouped")
	outsiderTk := seedToken(t, s, outsider, "jti-outsider")

	draft, err := svc.CreateRevision(ctx, live.ID)
	require.NoError(t, err)
	approveDraft(t, svc, s, draft)
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	for _, tk := range []*types.AuthOa2token{memberTk, groupedTk} {
		_, err = store.LookupAuthOa2tokenByAccess(ctx, s, tk.Access)
		require.Error(t, err, "the old access token no longer verifies")
		got, err := store.LookupAuthOa2tokenByRefresh(ctx, s, tk.Refresh)
		require.NoError(t, err, "the refresh token still exchanges")
		require.True(t, strings.HasPrefix(got.Access, revokedAccessPrefix))
	}

	_, err = store.LookupAuthOa2tokenByAccess(ctx, s, outsiderTk.Access)
	require.NoError(t, err, "someone who holds none of the retired roles keeps their token")
}
