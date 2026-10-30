package agentic

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const storedSecret = "stored-secret-the-store-holds"

// authClientCalls records what the project auth client tools asked of the
// service.
type authClientCalls struct {
	rows     map[uint64]*sysTypes.AuthClient
	created  []*sysTypes.AuthClient
	updated  []*sysTypes.AuthClient
	deleted  []uint64
	searched []sysTypes.AuthClientFilter
}

// authClientFixture is a chain rooted at activeProjectID, the live version,
// with draftProjectID its draft; client 40 is the chain's, 41 another
// project's, 42 outside any project. The stubbed service returns rows with the
// secret the store holds, so a tool that does not blank it leaks it.
func authClientFixture(t *testing.T) *authClientCalls {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Revision: 1, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: draftProjectID, ProjectID: activeProjectID, Status: sysTypes.ProjectStatusDraft, Revision: 2, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: otherProjectID, Status: sysTypes.ProjectStatusDraft},
	)
	withEndUserRoles(t, map[uint64]sysTypes.RoleSet{
		activeProjectID: {{ID: 601, ProjectID: activeProjectID, Name: "Agent", Handle: "proj_2_agent"}},
		draftProjectID:  {{ID: 501, ProjectID: draftProjectID, Name: "Agent", Handle: "proj_1_agent"}},
		otherProjectID:  {{ID: 701, ProjectID: otherProjectID, Name: "Other"}},
	}, nil)

	origRev := listRevisions
	t.Cleanup(func() { listRevisions = origRev })
	listRevisions = func(_ context.Context, id uint64) (sysTypes.ProjectSet, error) {
		if id == otherProjectID {
			return sysTypes.ProjectSet{{ID: otherProjectID, Status: sysTypes.ProjectStatusDraft}}, nil
		}
		return sysTypes.ProjectSet{
			{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Revision: 1},
			{ID: draftProjectID, ProjectID: activeProjectID, Status: sysTypes.ProjectStatusDraft, Revision: 2},
		}, nil
	}

	calls := &authClientCalls{rows: map[uint64]*sysTypes.AuthClient{
		40: {ID: 40, ProjectID: activeProjectID, Handle: "portal", Secret: storedSecret, Enabled: true, Meta: &sysTypes.AuthClientMeta{Name: "Portal"}},
		41: {ID: 41, ProjectID: otherProjectID, Handle: "elsewhere", Secret: storedSecret, Meta: &sysTypes.AuthClientMeta{Name: "Elsewhere"}},
		42: {ID: 42, Handle: "global", Secret: storedSecret, Meta: &sysTypes.AuthClientMeta{Name: "Global"}},
	}}
	clone := func(c *sysTypes.AuthClient) *sysTypes.AuthClient { cp := *c; return &cp }

	orig := projectAuthClients
	t.Cleanup(func() { projectAuthClients = orig })
	projectAuthClients.lookup = func(_ context.Context, id uint64) (*sysTypes.AuthClient, error) {
		if c, ok := calls.rows[id]; ok {
			return clone(c), nil
		}
		return nil, errors.New("auth client not found")
	}
	projectAuthClients.search = func(_ context.Context, f sysTypes.AuthClientFilter) (sysTypes.AuthClientSet, sysTypes.AuthClientFilter, error) {
		calls.searched = append(calls.searched, f)
		var out sysTypes.AuthClientSet
		for _, id := range []uint64{40, 41, 42, 50} {
			c, ok := calls.rows[id]
			if !ok || (f.ProjectID != 0 && c.ProjectID != f.ProjectID) || (f.Handle != "" && c.Handle != f.Handle) {
				continue
			}
			out = append(out, clone(c))
		}
		return out, f, nil
	}
	projectAuthClients.create = func(_ context.Context, c *sysTypes.AuthClient) (*sysTypes.AuthClient, error) {
		calls.created = append(calls.created, clone(c))
		c.ID, c.Secret = 50, "fresh-secret-shown-once"
		calls.rows[50] = clone(c)
		return clone(c), nil
	}
	projectAuthClients.update = func(_ context.Context, c *sysTypes.AuthClient) (*sysTypes.AuthClient, error) {
		calls.updated = append(calls.updated, clone(c))
		res := clone(c)
		res.Secret = calls.rows[c.ID].Secret
		calls.rows[c.ID] = clone(res)
		return res, nil
	}
	projectAuthClients.delete = func(_ context.Context, id uint64) error {
		calls.deleted = append(calls.deleted, id)
		return nil
	}
	projectAuthClients.isDefault = func(*sysTypes.AuthClient) bool { return false }
	projectAuthClients.findGroup = func(_ context.Context, ref string) (*sysTypes.UserGroup, error) {
		if ref == "900" || ref == "claims_staff" {
			return &sysTypes.UserGroup{ID: 900}, nil
		}
		return nil, errors.New("user group not found")
	}
	return calls
}

func TestProjectAuthClientToolContracts(t *testing.T) {
	reg := projectTools(t)
	for name, want := range map[string][]string{
		"system_project_auth_client_lookup": {"projectID"},
		"system_project_auth_client_create": {"projectID", "name"},
		"system_project_auth_client_update": {"projectID", "authClient"},
		"system_project_auth_client_delete": {"projectID", "authClient"},
	} {
		tool, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.ElementsMatch(t, want, tool.InputSchema.Required, name)
		assert.Contains(t, tool.Description, "Build › Auth clients", name)
	}
}

func TestProjectAuthClientCreateShowsTheSecretOnce(t *testing.T) {
	calls := authClientFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_auth_client_create", map[string]any{
		"projectID": pid(draftProjectID), "name": "Claims portal", "handle": "claims_portal",
		"validGrant": "client_credentials", "impersonateUser": "ana", "scope": "profile api",
		"forcedRoles": `["agent"]`, "permittedRoles": `["601"]`, "userGroup": "claims_staff",
	})
	require.NoError(t, err)
	assert.Equal(t, "fresh-secret-shown-once", out["secret"])
	assert.Contains(t, out["note"], "shown here and nowhere else")

	require.Len(t, calls.created, 1)
	c := calls.created[0]
	assert.Equal(t, activeProjectID, c.ProjectID, "the client is the chain root's")
	assert.Equal(t, uint64(7), c.Security.ImpersonateUser)
	assert.Equal(t, uint64(900), c.Security.UserGroup)
	assert.Equal(t, []string{"601"}, c.Security.ForcedRoles, "roles resolve on the live version")
	assert.Equal(t, []string{"601"}, c.Security.PermittedRoles)

	for _, args := range []map[string]any{
		{"projectID": pid(draftProjectID), "authClient": "50"},
		{"projectID": pid(activeProjectID), "authClient": "claims_portal"},
		{"projectID": pid(draftProjectID)},
	} {
		out, err = reg.call(t, "system_project_auth_client_lookup", args)
		require.NoError(t, err)
		raw := toJSON(t, out)
		assert.NotContains(t, raw, "fresh-secret-shown-once", args)
		assert.NotContains(t, raw, storedSecret, args)
	}

	out, err = reg.call(t, "system_project_auth_client_update", map[string]any{
		"projectID": pid(draftProjectID), "authClient": "50", "name": "Renamed",
	})
	require.NoError(t, err)
	assert.NotContains(t, toJSON(t, out), "fresh-secret-shown-once", "update returns the stored row")
	assert.Equal(t, uint64(7), calls.updated[0].Security.ImpersonateUser, "update hands security back unchanged")
}

func TestProjectAuthClientCreateRefuses(t *testing.T) {
	reg := projectTools(t)

	cases := map[string]struct {
		args map[string]any
		want string
	}{
		"client_credentials without a user":    {map[string]any{"validGrant": "client_credentials"}, "impersonateUser is required"},
		"an unknown grant":                     {map[string]any{"validGrant": "password"}, `validGrant "password" is not one of`},
		"a draft role while a version is live": {map[string]any{"forcedRoles": `["501"]`}, "is not an end-user role of project"},
		"another project's role":               {map[string]any{"permittedRoles": `["701"]`}, "is not an end-user role of project"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			calls := authClientFixture(t)
			args := map[string]any{"projectID": pid(draftProjectID), "name": "Portal"}
			for k, v := range c.args {
				args[k] = v
			}
			_, err := reg.call(t, "system_project_auth_client_create", args)
			require.ErrorContains(t, err, c.want)
			assert.Empty(t, calls.created)
		})
	}
}

func TestProjectAuthClientOfAnotherProjectIsNotFound(t *testing.T) {
	reg := projectTools(t)

	for _, ref := range []string{"41", "42", "elsewhere", "global"} {
		t.Run(ref, func(t *testing.T) {
			calls := authClientFixture(t)
			_, err := reg.call(t, "system_project_auth_client_lookup", map[string]any{"projectID": pid(draftProjectID), "authClient": ref})
			require.ErrorContains(t, err, "is not an auth client of project")

			_, err = reg.call(t, "system_project_auth_client_update", map[string]any{"projectID": pid(draftProjectID), "authClient": ref, "name": "Taken"})
			require.ErrorContains(t, err, "is not an auth client of project")

			_, err = reg.call(t, "system_project_auth_client_delete", map[string]any{"projectID": pid(draftProjectID), "authClient": ref})
			require.ErrorContains(t, err, "is not an auth client of project")

			assert.Empty(t, calls.updated)
			assert.Empty(t, calls.deleted)
		})
	}

	t.Run("the project's own client is reached from any version", func(t *testing.T) {
		calls := authClientFixture(t)
		out, err := reg.call(t, "system_project_auth_client_lookup", map[string]any{"projectID": pid(draftProjectID)})
		require.NoError(t, err)
		items := out["authClients"].([]any)
		require.Len(t, items, 1)
		assert.Equal(t, "40", items[0].(map[string]any)["authClientID"])
		assert.Equal(t, activeProjectID, calls.searched[0].ProjectID, "the list asks for the chain root's clients")

		_, err = reg.call(t, "system_project_auth_client_delete", map[string]any{"projectID": pid(activeProjectID), "authClient": "portal"})
		require.NoError(t, err)
		assert.Equal(t, []uint64{40}, calls.deleted)
	})
}

func toJSON(t *testing.T, v map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return string(raw)
}
