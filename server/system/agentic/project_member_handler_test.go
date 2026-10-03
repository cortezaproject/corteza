package agentic

import (
	"context"
	"errors"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memberCalls records what the member writes handed the service.
type memberCalls struct {
	added   []*sysTypes.ProjectMember
	removed []string
	matrix  sysTypes.ProjectRoleMatrix
	reset   sysTypes.ProjectMemberRole
}

func withMemberFakes(t *testing.T) *memberCalls {
	t.Helper()
	calls := &memberCalls{}

	origM, origS := projectMembers, searchProjectMembers
	t.Cleanup(func() { projectMembers, searchProjectMembers = origM, origS })

	projectMembers.findUser = func(_ context.Context, ref string) (*sysTypes.User, error) {
		if ref == "ana@example.com" || ref == "7" {
			return &sysTypes.User{ID: 7, Email: "ana@example.com"}, nil
		}
		return nil, errors.New("user not found")
	}
	projectMembers.add = func(_ context.Context, m *sysTypes.ProjectMember) (*sysTypes.ProjectMember, error) {
		calls.added = append(calls.added, m)
		return m, nil
	}
	projectMembers.remove = func(_ context.Context, projectID, userID uint64, role sysTypes.ProjectMemberRole) error {
		calls.removed = append(calls.removed, string(role))
		return nil
	}
	projectMembers.updateRole = func(_ context.Context, _ uint64, role sysTypes.ProjectMemberRole, m sysTypes.ProjectRoleMatrix) (*sysTypes.ProjectRole, error) {
		calls.matrix = m
		return &sysTypes.ProjectRole{Role: role, Capabilities: m, Customised: true}, nil
	}
	projectMembers.resetRole = func(_ context.Context, _ uint64, role sysTypes.ProjectMemberRole) (*sysTypes.ProjectRole, error) {
		calls.reset = role
		return &sysTypes.ProjectRole{Role: role, Capabilities: role.DefaultMatrix()}, nil
	}
	searchProjectMembers = func(_ context.Context, f sysTypes.ProjectMemberFilter) (sysTypes.ProjectMemberSet, sysTypes.ProjectMemberFilter, error) {
		var out sysTypes.ProjectMemberSet
		for _, m := range calls.added {
			if m.UserID == f.UserID {
				out = append(out, m)
			}
		}
		return out, f, nil
	}
	return calls
}

func TestProjectMemberAdd(t *testing.T) {
	reg := projectTools(t)

	t.Run("adds one role, by email, on any version", func(t *testing.T) {
		calls := withMemberFakes(t)
		out, err := reg.call(t, "system_project_member_add", map[string]any{
			"projectID": pid(activeProjectID), "user": "ana@example.com", "role": "governance-owner",
		})
		require.NoError(t, err)
		require.Len(t, calls.added, 1)
		assert.Equal(t, sysTypes.ProjectMember{ProjectID: activeProjectID, UserID: 7, Role: "governance-owner"}, *calls.added[0])
		assert.Equal(t, []any{"governance-owner"}, out["member"].(map[string]any)["roles"])
	})

	t.Run("the implicit and unknown roles are refused", func(t *testing.T) {
		calls := withMemberFakes(t)
		for _, role := range []string{"organisation-owner", "admin", ""} {
			_, err := reg.call(t, "system_project_member_add", map[string]any{
				"projectID": pid(draftProjectID), "user": "7", "role": role,
			})
			require.Error(t, err, role)
		}
		assert.Empty(t, calls.added)
	})

	t.Run("an unknown user is refused", func(t *testing.T) {
		calls := withMemberFakes(t)
		_, err := reg.call(t, "system_project_member_add", map[string]any{
			"projectID": pid(draftProjectID), "user": "nobody", "role": "builder",
		})
		require.ErrorContains(t, err, "user lookup")
		assert.Empty(t, calls.added)
	})
}

func TestProjectMemberRemove(t *testing.T) {
	reg := projectTools(t)
	calls := withMemberFakes(t)

	_, err := reg.call(t, "system_project_member_remove", map[string]any{"projectID": pid(draftProjectID), "user": "7"})
	require.NoError(t, err)
	_, err = reg.call(t, "system_project_member_remove", map[string]any{"projectID": pid(draftProjectID), "user": "7", "role": "builder"})
	require.NoError(t, err)
	assert.Equal(t, []string{"", "builder"}, calls.removed, "no role takes every role")
}

func TestProjectMemberRoleUpdate(t *testing.T) {
	reg := projectTools(t)

	t.Run("passes the matrix through", func(t *testing.T) {
		calls := withMemberFakes(t)
		_, err := reg.call(t, "system_project_member_role_update", map[string]any{
			"projectID": pid(draftProjectID), "role": "builder",
			"capabilities": map[string]any{"build": []any{"read", "edit"}, "build.dataLayer": []any{"read"}},
		})
		require.NoError(t, err)
		assert.Equal(t, sysTypes.ProjectRoleMatrix{"build": {"read", "edit"}, "build.dataLayer": {"read"}}, calls.matrix)
	})

	t.Run("a bad area or capability is refused before the service", func(t *testing.T) {
		calls := withMemberFakes(t)
		for _, caps := range []string{`{"deploy":["read"]}`, `{"build":["approve"]}`} {
			_, err := reg.call(t, "system_project_member_role_update", map[string]any{
				"projectID": pid(draftProjectID), "role": "builder", "capabilities": caps,
			})
			require.ErrorContains(t, err, "capabilities", caps)
		}
		assert.Nil(t, calls.matrix)
	})

	t.Run("capabilities are required", func(t *testing.T) {
		withMemberFakes(t)
		_, err := reg.call(t, "system_project_member_role_update", map[string]any{"projectID": pid(draftProjectID), "role": "builder"})
		require.ErrorContains(t, err, "capabilities is required")
	})

	t.Run("reset", func(t *testing.T) {
		calls := withMemberFakes(t)
		_, err := reg.call(t, "system_project_member_role_reset", map[string]any{"projectID": pid(draftProjectID), "role": "executive-authority"})
		require.NoError(t, err)
		assert.Equal(t, sysTypes.ProjectMemberRole("executive-authority"), calls.reset)

		_, err = reg.call(t, "system_project_member_role_reset", map[string]any{"projectID": pid(draftProjectID), "role": "organisation-owner"})
		require.Error(t, err)
	})
}

func TestProjectLookupChain(t *testing.T) {
	reg := projectTools(t)
	orig := listRevisions
	t.Cleanup(func() { listRevisions = orig })
	listRevisions = func(context.Context, uint64) (sysTypes.ProjectSet, error) {
		return sysTypes.ProjectSet{
			{ID: 1, Status: sysTypes.ProjectStatusDeprecated},
			{ID: 2, Status: sysTypes.ProjectStatusActive, Revision: 1, ParentRevisionID: 1},
			{ID: 3, Status: sysTypes.ProjectStatusDraft, Revision: 2, ParentRevisionID: 2},
		}, nil
	}

	out, err := projectChain(context.Background(), &sysTypes.Project{ID: 2, ParentRevisionID: 1})
	require.NoError(t, err)
	require.NotNil(t, out)

	_, err = reg.call(t, "system_project_lookup", map[string]any{"chain": true})
	require.ErrorContains(t, err, "pass 'projectID' or 'handle'")
}

func TestProjectTileArgs(t *testing.T) {
	m := sysTypes.ProjectMeta{Icon: defaultProjectIcon, Color: defaultProjectColor}
	require.NoError(t, tileArgs(map[string]any{"icon": "pi pi-truck", "color": "Emerald"}, &m))
	assert.Equal(t, "pi pi-truck", m.Icon)
	assert.Equal(t, "emerald", m.Color)

	require.Error(t, tileArgs(map[string]any{"icon": "pi pi-rocket"}, &m))
	require.Error(t, tileArgs(map[string]any{"color": "fuchsia"}, &m))
	require.NoError(t, tileArgs(map[string]any{}, &m))
	assert.Equal(t, "emerald", m.Color, "absent leaves it")
}
