package agentic

import (
	"context"
	"errors"
	"testing"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeExternalForms stands in for the external form service; requirements are
// worked out by the type against the fixture's auth clients.
type fakeExternalForms struct {
	*fakeRecords[sysTypes.ProjectExternalForm, sysTypes.ProjectExternalFormSet, sysTypes.ProjectExternalFormFilter]
	clients map[uint64]*sysTypes.AuthClient
}

func (f fakeExternalForms) Requirements(_ context.Context, form *sysTypes.ProjectExternalForm) ([]sysTypes.ProjectExternalFormRequirement, error) {
	return form.Requirements(f.clients[form.ClientID]), nil
}

// externalFormFixture is a chain rooted at activeProjectID with
// draftProjectID its draft; form 70 is the draft's, 71 another project's, 72
// the live version's. Auth client 40 (authorization_code) and 43
// (client_credentials) are the chain's, 41 another project's.
func externalFormFixture(t *testing.T) fakeExternalForms {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Revision: 1, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: draftProjectID, ProjectID: activeProjectID, Status: sysTypes.ProjectStatusDraft, Revision: 2, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: otherProjectID, Status: sysTypes.ProjectStatusDraft},
	)

	clients := map[uint64]*sysTypes.AuthClient{
		40: {ID: 40, ProjectID: activeProjectID, Handle: "portal", ValidGrant: "authorization_code", Meta: &sysTypes.AuthClientMeta{Name: "Portal"}},
		41: {ID: 41, ProjectID: otherProjectID, Handle: "elsewhere", ValidGrant: "authorization_code"},
		43: {ID: 43, ProjectID: activeProjectID, Handle: "machine", ValidGrant: "client_credentials"},
	}
	origClients := projectAuthClients
	t.Cleanup(func() { projectAuthClients = origClients })
	projectAuthClients.lookup = func(_ context.Context, id uint64) (*sysTypes.AuthClient, error) {
		if c, ok := clients[id]; ok {
			cp := *c
			return &cp, nil
		}
		return nil, errors.New("auth client not found")
	}
	projectAuthClients.search = func(_ context.Context, f sysTypes.AuthClientFilter) (sysTypes.AuthClientSet, sysTypes.AuthClientFilter, error) {
		var out sysTypes.AuthClientSet
		for _, c := range clients {
			if c.ProjectID == f.ProjectID && (f.Handle == "" || c.Handle == f.Handle) {
				cp := *c
				out = append(out, &cp)
			}
		}
		return out, f, nil
	}

	fake := fakeExternalForms{
		fakeRecords: newFake[sysTypes.ProjectExternalForm, sysTypes.ProjectExternalFormSet, sysTypes.ProjectExternalFormFilter](
			func(r *sysTypes.ProjectExternalForm) uint64 { return r.ID },
			func(r *sysTypes.ProjectExternalForm, id uint64) { r.ID = id },
			&sysTypes.ProjectExternalForm{
				ID: 70, ProjectID: draftProjectID, Name: "Claim intake", URL: "https://forms.example.com/claim",
				Access: sysTypes.ExternalFormAccessSignIn, ClientID: 40,
				Meta: sysTypes.ProjectExternalFormMeta{
					Description: "Claimants file a claim.",
					Controls:    []string{"https", "validate", "nostore", "csp"},
					Maintainer:  sysTypes.ProjectExternalFormMaintainer{Type: sysTypes.ExternalFormMaintainerOrg, Name: "Acme", Contact: "ops@acme.example"},
					Source:      sysTypes.ProjectExternalFormSource{Version: "1.4.0", Repo: "git@example.com:acme/forms.git", Ref: "v1.4.0"},
				},
			},
			&sysTypes.ProjectExternalForm{ID: 71, ProjectID: otherProjectID, Name: "Elsewhere", Access: sysTypes.ExternalFormAccessPublic},
			&sysTypes.ProjectExternalForm{ID: 72, ProjectID: activeProjectID, Name: "Live intake", Access: sysTypes.ExternalFormAccessPublic},
		),
		clients: clients,
	}

	orig := externalFormService
	t.Cleanup(func() { externalFormService = orig })
	externalFormService = func() sysService.ProjectExternalFormService { return fake }
	return fake
}

func TestProjectExternalFormToolContracts(t *testing.T) {
	reg := projectTools(t)
	for name, want := range map[string][]string{
		"system_project_external_form_lookup": {"projectID"},
		"system_project_external_form_create": {"projectID", "name"},
		"system_project_external_form_update": {"projectID", "externalFormID"},
		"system_project_external_form_delete": {"projectID", "externalFormID"},
	} {
		tool, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.ElementsMatch(t, want, tool.InputSchema.Required, name)
		assert.Contains(t, tool.Description, "Build › External Forms", name)
	}
}

func TestProjectExternalFormLookupReportsRequirements(t *testing.T) {
	externalFormFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_external_form_lookup", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)
	items := out["externalForms"].([]any)
	require.Len(t, items, 1, "only the version's own forms are listed")
	item := items[0].(map[string]any)
	assert.Equal(t, "70", item["externalFormID"])
	assert.Equal(t, "40", item["clientID"])
	assert.Equal(t, []any{"sec"}, item["open"], "a sign-in form without the session control")
	assert.Contains(t, out["url"], "/projects/1/build/externalForms")

	out, err = reg.call(t, "system_project_external_form_lookup", map[string]any{"projectID": pid(draftProjectID), "externalFormID": "70"})
	require.NoError(t, err)
	assert.Equal(t, []any{"https", "validate", "nostore", "csp", "session"}, out["requiredControls"])
	reqs := out["requirements"].([]any)
	require.Len(t, reqs, 4)
	sec := reqs[1].(map[string]any)
	assert.Equal(t, "sec", sec["key"])
	assert.Equal(t, []any{"session"}, sec["missing"])
}

func TestProjectExternalFormCreate(t *testing.T) {
	fake := externalFormFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_external_form_create", map[string]any{
		"projectID": pid(draftProjectID), "name": "Feedback", "url": "https://forms.example.com/feedback",
		"access": "public", "clientID": "portal", "controls": "https, validate,nostore,csp,bot,rate,scope,https",
		"maintainerType": "person", "maintainerUserID": "7",
		"sourceVersion": "2.0", "sourceRepo": "git@example.com:acme/feedback.git", "sourceRef": "abc123",
	})
	require.NoError(t, err)
	assert.Equal(t, []any{}, out["open"], "every requirement is met")
	assert.Equal(t, "https://forms.example.com/feedback", out["formURL"], "the form's own address, beside the console link")
	assert.Contains(t, out["url"], "/build/externalForms")

	require.Len(t, fake.created, 1)
	f := fake.created[0]
	assert.Equal(t, draftProjectID, f.ProjectID)
	assert.Equal(t, uint64(40), f.ClientID, "the handle resolves among the chain's clients")
	assert.Equal(t, []string{"https", "validate", "nostore", "csp", "bot", "rate", "scope"}, f.Meta.Controls)
	assert.Equal(t, uint64(7), f.Meta.Maintainer.UserID)

	t.Run("a sign-in form on a machine client says so", func(t *testing.T) {
		out, err := reg.call(t, "system_project_external_form_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Portal form", "access": "sign-in", "clientID": "43",
			"controls": []any{"https"},
		})
		require.NoError(t, err)
		auth := out["requirements"].([]any)[0].(map[string]any)
		assert.Equal(t, false, auth["met"])
		assert.Equal(t, "machine", auth["reason"])
		assert.Equal(t, "signin", out["access"])
	})
}

func TestProjectExternalFormCreateRefuses(t *testing.T) {
	reg := projectTools(t)

	cases := map[string]struct {
		args map[string]any
		want string
	}{
		"a published version":        {map[string]any{"projectID": pid(activeProjectID)}, "is not a draft"},
		"an unknown control":         {map[string]any{"controls": "https,firewall"}, `controls must hold only`},
		"an unknown access":          {map[string]any{"access": "private"}, "access must be one of"},
		"an unknown maintainer":      {map[string]any{"maintainerType": "team"}, "maintainerType must be one of"},
		"another project's client":   {map[string]any{"clientID": "41"}, "is not an auth client of project"},
		"another project's handle":   {map[string]any{"clientID": "elsewhere"}, "is not an auth client of project"},
		"an empty name":              {map[string]any{"name": " "}, "name is required"},
		"controls that are not JSON": {map[string]any{"controls": "[https"}, "controls must be"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			fake := externalFormFixture(t)
			args := map[string]any{"projectID": pid(draftProjectID), "name": "Feedback"}
			for k, v := range c.args {
				args[k] = v
			}
			_, err := reg.call(t, "system_project_external_form_create", args)
			require.ErrorContains(t, err, c.want)
			assert.Empty(t, fake.created)
		})
	}
}

func TestProjectExternalFormUpdateMerges(t *testing.T) {
	fake := externalFormFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_external_form_update", map[string]any{
		"projectID": pid(draftProjectID), "externalFormID": "70",
		"controls": `["https","validate","nostore","csp","session"]`, "clientID": "", "sourceNote": "Deployed by CI",
	})
	require.NoError(t, err)
	assert.Equal(t, []any{"auth"}, out["open"], "unlinking the client opens auth, the controls close sec")

	require.Len(t, fake.updated, 1)
	f := fake.updated[0]
	assert.Equal(t, "Claim intake", f.Name, "a name not sent is kept")
	assert.Equal(t, "https://forms.example.com/claim", f.URL)
	assert.Equal(t, uint64(0), f.ClientID)
	assert.Equal(t, "Acme", f.Meta.Maintainer.Name, "the maintainer not sent is kept")
	assert.Equal(t, "v1.4.0", f.Meta.Source.Ref)
	assert.Equal(t, "Deployed by CI", f.Meta.Source.Note)
}

func TestProjectExternalFormOfAnotherVersionIsRefused(t *testing.T) {
	reg := projectTools(t)

	for _, id := range []string{"71", "72"} {
		t.Run(id, func(t *testing.T) {
			fake := externalFormFixture(t)
			_, err := reg.call(t, "system_project_external_form_lookup", map[string]any{"projectID": pid(draftProjectID), "externalFormID": id})
			require.ErrorContains(t, err, "not project 1")

			_, err = reg.call(t, "system_project_external_form_update", map[string]any{"projectID": pid(draftProjectID), "externalFormID": id, "name": "Taken"})
			require.ErrorContains(t, err, "not project 1")

			_, err = reg.call(t, "system_project_external_form_delete", map[string]any{"projectID": pid(draftProjectID), "externalFormID": id})
			require.ErrorContains(t, err, "not project 1")

			assert.Empty(t, fake.updated)
			assert.Empty(t, fake.deleted)
		})
	}

	t.Run("a published version's own form is not written", func(t *testing.T) {
		fake := externalFormFixture(t)
		_, err := reg.call(t, "system_project_external_form_delete", map[string]any{"projectID": pid(activeProjectID), "externalFormID": "72"})
		require.ErrorContains(t, err, "is not a draft")
		assert.Empty(t, fake.deleted)
	})

	t.Run("the draft's own form is deleted", func(t *testing.T) {
		fake := externalFormFixture(t)
		_, err := reg.call(t, "system_project_external_form_delete", map[string]any{"projectID": pid(draftProjectID), "externalFormID": "70"})
		require.NoError(t, err)
		assert.Equal(t, []uint64{70}, fake.deleted)
	})
}
