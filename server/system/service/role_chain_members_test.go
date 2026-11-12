package service

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// groupRoleRecorder records the org-tree updates a group membership makes.
type groupRoleRecorder struct {
	noopRoleRules
	added, removed []uint64
}

func (g *groupRoleRecorder) AddGroupRole(_ id.ID, rr ...id.ID) error {
	for _, r := range rr {
		g.added = append(g.added, r.Num())
	}
	return nil
}

func (g *groupRoleRecorder) RemoveGroupRole(_ id.ID, rr ...id.ID) error {
	for _, r := range rr {
		g.removed = append(g.removed, r.Num())
	}
	return nil
}

func sortedIDs(ids ...uint64) []uint64 {
	out := append([]uint64(nil), ids...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// TL;DR: who holds a project role is shared by every version of the project.
// A member added or removed on any version's role is added or removed on the
// role with the same handle suffix in every other version — retired, live and
// draft — survives a publish, and is what a session's roles are read from; the
// role definition stays locked on published versions.
func TestRole_MembershipIsChainWide(t *testing.T) {
	psvc, s := newTestProjectRevisionService(t)
	psvc.services.dalSvc = fakeProjectPublishDeps{}
	psvc.services.dalConns = fakeProjectPublishDeps{}
	psvc.services.recordSvc = fakeProjectPublishDeps{}
	withRecordingTAQRuntime(t, s)
	withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	groups := &groupRoleRecorder{}
	rsvc := &role{
		store: s,
		ac:    permissiveRoleAccess{},
		services: &roleServices{
			eventbus: quietEvents{},
			rbac:     groups,
			user:     storeUsers{s: s},
			system:   map[string]bool{},
			closed:   map[string]bool{},
		},
	}

	root := seedRevisionProject(t, s, "chain-members")
	rootRole := seedRoleIn(t, s, root.ID, func(r *types.Role) {
		r.Name = "End user"
		r.Handle = projectRoleHandle(root.ID, "end_user")
	})

	early := seedRoleUser(t, s)
	require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: rootRole.ID, Resource: userResource(early.ID)}))

	// root retired, v1 live, v2 draft
	v1, err := psvc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)
	approveDraft(t, psvc, s, v1)
	_, err = psvc.Publish(ctx, v1.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)
	v2, err := psvc.CreateRevision(ctx, v1.ID)
	require.NoError(t, err)

	roleIn := func(p *types.Project) *types.Role {
		r, err := store.LookupRoleByProjectIDHandle(ctx, s, p.ID, projectRoleHandle(p.ID, "end_user"))
		require.NoError(t, err)
		return r
	}

	status := func(p *types.Project) types.ProjectStatus {
		got, err := store.LookupProjectByID(ctx, s, p.ID)
		require.NoError(t, err)
		return got.Status
	}
	require.Equal(t, types.ProjectStatusDeprecated, status(root))
	require.Equal(t, types.ProjectStatusActive, status(v1))
	require.Equal(t, types.ProjectStatusDraft, status(v2))

	retired, live, draft := roleIn(root), roleIn(v1), roleIn(v2)
	chain := []*types.Role{retired, live, draft}

	// a project outside the chain with a role of the same suffix
	other := seedAgentProject(t, s, types.ProjectStatusDraft)
	stranger := seedRoleIn(t, s, other.ID, func(r *types.Role) { r.Handle = projectRoleHandle(other.ID, "end_user") })

	holds := func(r *types.Role, userID uint64) bool {
		for _, m := range roleMembers(t, s, r.ID) {
			if m == userResource(userID) {
				return true
			}
		}
		return false
	}

	// the role memberships a session for this user is built from; read from
	// the member rows, as the role search by member misreads its subquery on
	// SQLite (dev/gotchas/server.md)
	sessionRoles := func(userID uint64) []uint64 {
		mm, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{Resource: userResource(userID)})
		require.NoError(t, err)
		ids := make([]uint64, 0, len(mm))
		for _, m := range mm {
			ids = append(ids, m.RoleID)
		}
		return sortedIDs(ids...)
	}

	t.Run("a draft branched from the chain starts in sync", func(t *testing.T) {
		for _, r := range chain {
			require.True(t, holds(r, early.ID), "role %d", r.ID)
		}
	})

	late := seedRoleUser(t, s)

	t.Run("adding on the live version adds on the retired and the draft one", func(t *testing.T) {
		require.NoError(t, rsvc.MemberAdd(ctx, live.ID, late.ID))
		for _, r := range chain {
			require.True(t, holds(r, late.ID), "role %d", r.ID)
		}
		require.False(t, holds(stranger, late.ID), "another project's role is left alone")
	})

	t.Run("a session holds every version's role", func(t *testing.T) {
		require.Equal(t, sortedIDs(retired.ID, live.ID, draft.ID), sessionRoles(late.ID))
	})

	t.Run("adding again, where some versions already hold it, lands", func(t *testing.T) {
		require.NoError(t, store.DeleteRoleMember(ctx, s, &types.RoleMember{RoleID: draft.ID, Resource: userResource(late.ID)}))
		require.NoError(t, rsvc.MemberAdd(ctx, retired.ID, late.ID))
		for _, r := range chain {
			require.Len(t, roleMembers(t, s, r.ID), 2, "role %d", r.ID)
		}
	})

	t.Run("the role itself stays locked on published versions", func(t *testing.T) {
		for _, r := range []*types.Role{retired, live} {
			_, err := rsvc.Update(ctx, &types.Role{ID: r.ID, Name: "Renamed", Handle: r.Handle, Meta: &types.RoleMeta{}})
			require.ErrorContains(t, err, lockedMsg)
			require.ErrorContains(t, rsvc.CloneRules(ctx, stranger.ID, r.ID), lockedMsg)
			require.ErrorContains(t, rsvc.Archive(ctx, r.ID), lockedMsg)
		}
	})

	t.Run("membership survives a publish", func(t *testing.T) {
		approveDraft(t, psvc, s, v2)
		_, err := psvc.Publish(ctx, v2.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
		require.NoError(t, err)
		require.Equal(t, types.ProjectStatusActive, status(v2))

		for _, r := range chain {
			require.True(t, holds(r, early.ID), "role %d", r.ID)
			require.True(t, holds(r, late.ID), "role %d", r.ID)
		}
	})

	t.Run("removing on a retired version removes everywhere", func(t *testing.T) {
		require.NoError(t, rsvc.MemberRemove(ctx, retired.ID, late.ID))
		for _, r := range chain {
			require.False(t, holds(r, late.ID), "role %d", r.ID)
			require.True(t, holds(r, early.ID), "role %d", r.ID)
		}
		require.Empty(t, sessionRoles(late.ID))
	})

	t.Run("a group is added on every version and to the org tree for each", func(t *testing.T) {
		g := seedRoleGroup(t, s, root.ID)
		require.NoError(t, rsvc.MemberAddGroup(ctx, draft.ID, g.ID))
		res := fmt.Sprintf("corteza::system:user-group/%d", g.ID)
		for _, r := range chain {
			require.Contains(t, roleMembers(t, s, r.ID), res, "role %d", r.ID)
		}
		require.Equal(t, sortedIDs(retired.ID, live.ID, draft.ID), sortedIDs(groups.added...))

		require.NoError(t, rsvc.MemberRemoveGroup(ctx, retired.ID, g.ID))
		for _, r := range chain {
			require.NotContains(t, roleMembers(t, s, r.ID), res, "role %d", r.ID)
		}
		require.Equal(t, sortedIDs(retired.ID, live.ID, draft.ID), sortedIDs(groups.removed...))
	})

	t.Run("a deleted version's role is left alone", func(t *testing.T) {
		gone := seedRoleIn(t, s, v2.ID, func(r *types.Role) {
			r.Handle = projectRoleHandle(v2.ID, "field")
			r.DeletedAt = now()
		})
		kept := seedRoleIn(t, s, v1.ID, func(r *types.Role) { r.Handle = projectRoleHandle(v1.ID, "field") })

		u := seedRoleUser(t, s)
		require.NoError(t, rsvc.MemberAdd(ctx, kept.ID, u.ID))
		require.True(t, holds(kept, u.ID))
		require.False(t, holds(gone, u.ID))
	})
}

func userResource(userID uint64) string {
	return fmt.Sprintf("corteza::system:user/%d", userID)
}
