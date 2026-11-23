package provision

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// Whether a base grant ever reaches an existing install comes down to this
// check, and getting it wrong is silent: the grant lands for new installs and
// nobody else, which is exactly the failure the markers exist to prevent.
func Test_baseMarkerMissing(t *testing.T) {
	const (
		adminID  = 10
		probeID  = 20
		memberID = 30
	)

	roles := types.RoleSet{
		{ID: adminID, Handle: "admin"},
		{ID: memberID, Handle: "project-member"},
		{ID: memberID + 1, Handle: "project-builder"},
		{ID: memberID + 2, Handle: "project-context-editor"},
		{ID: memberID + 3, Handle: "project-setup-editor"},
		{ID: memberID + 4, Handle: "authenticated"},
		// The kind of role a deployment or an earlier probe leaves lying about.
		{ID: probeID, Handle: "some-ad-hoc-role"},
	}

	allow := func(roleID uint64, resource, op string) *rbac.Rule {
		return &rbac.Rule{RoleID: roleID, Resource: resource, Operation: op, Access: rbac.Allow}
	}

	// Everything the markers ask for, granted to the role they name.
	complete := rbac.RuleSet{}
	for _, m := range baseMarkers {
		complete = append(complete, allow(roles.FindByHandle(m.role).ID, m.resource, m.operation))
	}

	t.Run("an install holding every marker is left alone", func(t *testing.T) {
		require.False(t, baseMarkerMissing(roles, complete, zap.NewNop()))
	})

	t.Run("a missing marker triggers the re-import", func(t *testing.T) {
		for i := range baseMarkers {
			short := rbac.RuleSet{}
			short = append(short, complete[:i]...)
			short = append(short, complete[i+1:]...)
			require.True(t, baseMarkerMissing(roles, short, zap.NewNop()),
				"dropping %q should have triggered a re-import", baseMarkers[i].what)
		}
	})

	t.Run("another role holding the grant does not count", func(t *testing.T) {
		// The regression: a probe role carrying one user-group rule convinced
		// the old check that the install had permissions admin never got.
		foreign := rbac.RuleSet{}
		for _, m := range baseMarkers {
			foreign = append(foreign, allow(probeID, m.resource, m.operation))
		}
		require.True(t, baseMarkerMissing(roles, foreign, zap.NewNop()))
	})

	t.Run("a deny does not count as holding the grant", func(t *testing.T) {
		denied := rbac.RuleSet{}
		for _, m := range baseMarkers {
			denied = append(denied, &rbac.Rule{
				RoleID: roles.FindByHandle(m.role).ID, Resource: m.resource, Operation: m.operation, Access: rbac.Deny,
			})
		}
		require.True(t, baseMarkerMissing(roles, denied, zap.NewNop()))
	})

	t.Run("a marker of any access is held by a deny too", func(t *testing.T) {
		// A deployment that denies everyone starting rooms has seen the
		// permission; re-importing would grant it back on every start.
		for i, m := range baseMarkers {
			ruled := rbac.RuleSet{}
			ruled = append(ruled, complete[:i]...)
			ruled = append(ruled, &rbac.Rule{
				RoleID: roles.FindByHandle(m.role).ID, Resource: m.resource, Operation: m.operation, Access: rbac.Deny,
			})
			ruled = append(ruled, complete[i+1:]...)
			require.Equal(t, !m.anyAccess, baseMarkerMissing(roles, ruled, zap.NewNop()),
				"denying %q", m.what)

			none := rbac.RuleSet{}
			none = append(none, complete[:i]...)
			none = append(none, complete[i+1:]...)
			require.True(t, baseMarkerMissing(roles, none, zap.NewNop()), "no rule for %q", m.what)
		}

		var held int
		for _, m := range baseMarkers {
			if m.anyAccess {
				held++
				require.Equal(t, "messaging-messages.read", m.operation)
			}
		}
		require.Equal(t, 1, held)
	})

	t.Run("a rule whose role no longer exists is ignored", func(t *testing.T) {
		orphan := rbac.RuleSet{}
		for _, m := range baseMarkers {
			orphan = append(orphan, allow(999, m.resource, m.operation))
		}
		require.True(t, baseMarkerMissing(roles, orphan, zap.NewNop()))
	})
}

// A system template added after an install existed reaches it only through
// this check; a template an admin deleted counts as there, so it is not
// brought back.
func Test_templateMarkerMissing(t *testing.T) {
	complete := types.TemplateSet{{Handle: "email_general_header"}}
	for _, h := range templateMarkers {
		complete = append(complete, &types.Template{Handle: h})
	}

	require.False(t, templateMarkerMissing(complete, zap.NewNop()), "every marker present")

	for i := range templateMarkers {
		without := append(types.TemplateSet{}, complete[:i+1]...)
		without = append(without, complete[i+2:]...)
		require.True(t, templateMarkerMissing(without, zap.NewNop()), "missing %s", templateMarkers[i])
	}
}

// Every marker names a template the config actually provisions.
func Test_templateMarkersAreProvisioned(t *testing.T) {
	files, err := filepath.Glob("../../provision/002_templates/*.yml")
	require.NoError(t, err)

	var all string
	for _, f := range files {
		raw, err := os.ReadFile(f)
		require.NoError(t, err)
		all += string(raw)
	}

	for _, h := range templateMarkers {
		require.Contains(t, all, "\n  "+h+":\n")
	}
}
