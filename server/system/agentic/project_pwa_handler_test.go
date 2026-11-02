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

// fakePwas stands in for the progressive web app service; requirements are
// worked out by the type against the fixture's auth clients.
type fakePwas struct {
	*fakeRecords[sysTypes.ProjectPwa, sysTypes.ProjectPwaSet, sysTypes.ProjectPwaFilter]
	clients map[uint64]*sysTypes.AuthClient
}

func (f fakePwas) Requirements(_ context.Context, w *sysTypes.ProjectPwa) ([]sysTypes.ProjectExternalRequirement, error) {
	return w.Requirements(f.clients[w.ClientID]), nil
}

// pwaFixture is a chain rooted at activeProjectID with draftProjectID its
// draft; PWA 70 is the draft's, 71 another project's, 72 the live version's. Auth client 40 (authorization_code) and 43
// (client_credentials) are the chain's, 41 another project's.
func pwaFixture(t *testing.T) fakePwas {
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

	fake := fakePwas{
		fakeRecords: newFake[sysTypes.ProjectPwa, sysTypes.ProjectPwaSet, sysTypes.ProjectPwaFilter](
			func(r *sysTypes.ProjectPwa) uint64 { return r.ID },
			func(r *sysTypes.ProjectPwa, id uint64) { r.ID = id },
			&sysTypes.ProjectPwa{
				ID: 70, ProjectID: draftProjectID, Name: "Field inspections", URL: "https://inspect.example.com",
				Access: sysTypes.ExternalAccessSignIn, ClientID: 40,
				Meta: sysTypes.ProjectPwaMeta{
					Description: "Inspectors record site visits offline.",
					Controls:    []string{"https", "csp", "tokens", "swscope", "cachepd", "wipe", "session"},
					Stores: []sysTypes.ProjectPwaStore{
						{Name: "inspections", Kind: sysTypes.PwaStoreIndexedDB, Encryption: sysTypes.PwaEncryptionSession},
						{Name: "settings", Kind: sysTypes.PwaStoreLocal, Encryption: sysTypes.PwaEncryptionNone},
					},
					Maintainer: sysTypes.ProjectExternalMaintainer{Type: sysTypes.ExternalMaintainerOrg, Name: "Acme", Contact: "ops@acme.example"},
					Source:     sysTypes.ProjectExternalSource{Version: "1.4.0", Repo: "git@example.com:acme/forms.git", Ref: "v1.4.0"},
				},
			},
			&sysTypes.ProjectPwa{ID: 71, ProjectID: otherProjectID, Name: "Elsewhere", Access: sysTypes.ExternalAccessSignIn},
			&sysTypes.ProjectPwa{ID: 72, ProjectID: activeProjectID, Name: "Live inspections", Access: sysTypes.ExternalAccessSignIn},
		),
		clients: clients,
	}

	orig := pwaService
	t.Cleanup(func() { pwaService = orig })
	pwaService = func() sysService.ProjectPwaService { return fake }
	return fake
}

func TestProjectPwaToolContracts(t *testing.T) {
	reg := projectTools(t)
	for name, want := range map[string][]string{
		"system_project_pwa_lookup": {"projectID"},
		"system_project_pwa_create": {"projectID", "name"},
		"system_project_pwa_update": {"projectID", "pwaID"},
		"system_project_pwa_delete": {"projectID", "pwaID"},
	} {
		tool, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.ElementsMatch(t, want, tool.InputSchema.Required, name)
		assert.Contains(t, tool.Description, "Build › Progressive web apps", name)
	}
}

func TestProjectPwaLookupReportsRequirements(t *testing.T) {
	pwaFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_pwa_lookup", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)
	items := out["pwas"].([]any)
	require.Len(t, items, 1, "only the version's own PWAs are listed")
	item := items[0].(map[string]any)
	assert.Equal(t, "70", item["pwaID"])
	assert.Equal(t, []any{"sec"}, item["open"], "a store kept in plain text")
	assert.Contains(t, out["url"], "/projects/1/build/pwa")

	out, err = reg.call(t, "system_project_pwa_lookup", map[string]any{"projectID": pid(draftProjectID), "pwaID": "70"})
	require.NoError(t, err)
	assert.Equal(t, "https://inspect.example.com", out["startURL"], "the app's own address, beside the console link")
	assert.Len(t, out["stores"], 2)
	sec := out["requirements"].([]any)[1].(map[string]any)
	assert.Equal(t, []any{"settings"}, sec["plain"])
}

func TestProjectPwaCreateTakesStores(t *testing.T) {
	fake := pwaFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_pwa_create", map[string]any{
		"projectID": pid(draftProjectID), "name": "Case notes", "clientID": "portal",
		"controls":       "https,csp,tokens,swscope,cachepd,wipe,session",
		"stores":         `[{"name":"drafts","kind":"IndexedDB","encryption":"Session"}]`,
		"maintainerType": "ai", "maintainerName": "Claude Code",
		"sourceVersion": "0.1.0", "sourceRepo": "https://git.example.com/notes", "sourceRef": "v0.1.0",
	})
	require.NoError(t, err)
	assert.Equal(t, []any{}, out["open"], "every requirement is met")
	require.Len(t, fake.created, 1)
	assert.Equal(t, []sysTypes.ProjectPwaStore{{Name: "drafts", Kind: "indexeddb", Encryption: "session"}}, fake.created[0].Meta.Stores)

	for name, c := range map[string]struct {
		args map[string]any
		want string
	}{
		"a store of no kind":         {map[string]any{"stores": `[{"name":"x","kind":"cookies","encryption":"none"}]`}, "a store's kind must be one of"},
		"a store of no encryption":   {map[string]any{"stores": `[{"name":"x","kind":"opfs","encryption":"rot13"}]`}, "a store's encryption must be one of"},
		"stores that are not a list": {map[string]any{"stores": "drafts"}, "a JSON array"},
		"a form's control":           {map[string]any{"controls": "https,bot"}, "controls must hold only"},
	} {
		t.Run(name, func(t *testing.T) {
			args := map[string]any{"projectID": pid(draftProjectID), "name": "Bad"}
			for k, v := range c.args {
				args[k] = v
			}
			_, err := reg.call(t, "system_project_pwa_create", args)
			require.ErrorContains(t, err, c.want)
		})
	}
	assert.Len(t, fake.created, 1)
}

func TestProjectPwaUpdateMerges(t *testing.T) {
	fake := pwaFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_pwa_update", map[string]any{
		"projectID": pid(draftProjectID), "pwaID": "70",
		"stores": `[{"name":"inspections","kind":"indexeddb","encryption":"device"}]`,
	})
	require.NoError(t, err)
	assert.Equal(t, []any{}, out["open"], "the plain store gone, sec is met")

	require.Len(t, fake.updated, 1)
	w := fake.updated[0]
	assert.Equal(t, "Field inspections", w.Name, "a name not sent is kept")
	assert.Equal(t, uint64(40), w.ClientID)
	assert.Len(t, w.Meta.Stores, 1, "the stores are replaced whole")
	assert.Equal(t, "Acme", w.Meta.Maintainer.Name)
}

func TestProjectPwaOfAnotherVersionIsRefused(t *testing.T) {
	reg := projectTools(t)

	for _, id := range []string{"71", "72"} {
		t.Run(id, func(t *testing.T) {
			fake := pwaFixture(t)
			_, err := reg.call(t, "system_project_pwa_lookup", map[string]any{"projectID": pid(draftProjectID), "pwaID": id})
			require.ErrorContains(t, err, "not project 1")

			_, err = reg.call(t, "system_project_pwa_update", map[string]any{"projectID": pid(draftProjectID), "pwaID": id, "name": "Taken"})
			require.ErrorContains(t, err, "not project 1")

			_, err = reg.call(t, "system_project_pwa_delete", map[string]any{"projectID": pid(draftProjectID), "pwaID": id})
			require.ErrorContains(t, err, "not project 1")

			assert.Empty(t, fake.updated)
			assert.Empty(t, fake.deleted)
		})
	}

	t.Run("a published version's own PWA is not written", func(t *testing.T) {
		fake := pwaFixture(t)
		_, err := reg.call(t, "system_project_pwa_delete", map[string]any{"projectID": pid(activeProjectID), "pwaID": "72"})
		require.ErrorContains(t, err, "is not a draft")
		assert.Empty(t, fake.deleted)
	})
}
