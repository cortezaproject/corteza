package agentic

import (
	"context"
	"testing"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeCdns stands in for the content delivery network service; the jsDelivr
// host is named by one custom app, and cdnjs is switched as the tools ask.
type fakeCdns struct {
	*fakeRecords[sysTypes.ProjectCdn, sysTypes.ProjectCdnSet, sysTypes.ProjectCdnFilter]
	cdnjs map[uint64]bool
}

func (f fakeCdns) Cdnjs(_ context.Context, projectID uint64, allowed bool) (*sysTypes.Project, error) {
	f.cdnjs[projectID] = allowed
	return &sysTypes.Project{ID: projectID, Config: sysTypes.ProjectConfig{CdnjsOff: !allowed}}, nil
}

func (f fakeCdns) CdnjsAllowed(_ context.Context, projectID uint64) (bool, error) {
	on, set := f.cdnjs[projectID]
	return on || !set, nil
}

func (f fakeCdns) Uses(_ context.Context, _ uint64) (map[string][]sysTypes.ProjectCdnUse, error) {
	return map[string][]sysTypes.ProjectCdnUse{
		"https://cdn.jsdelivr.net": {{Kind: sysTypes.CdnUseApplication, ID: 9, Name: "Decisions"}},
	}, nil
}

// cdnFixture is a chain rooted at activeProjectID with draftProjectID its
// draft; CDN 80 is the draft's, 81 another project's, 82 the live version's.
func cdnFixture(t *testing.T) fakeCdns {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Revision: 1, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: draftProjectID, ProjectID: activeProjectID, Status: sysTypes.ProjectStatusDraft, Revision: 2, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: otherProjectID, Status: sysTypes.ProjectStatusDraft},
	)

	fake := fakeCdns{
		fakeRecords: newFake[sysTypes.ProjectCdn, sysTypes.ProjectCdnSet, sysTypes.ProjectCdnFilter](
			func(r *sysTypes.ProjectCdn) uint64 { return r.ID },
			func(r *sysTypes.ProjectCdn, id uint64) { r.ID = id },
			&sysTypes.ProjectCdn{
				ID: 80, ProjectID: draftProjectID, Name: "jsDelivr", Status: sysTypes.CdnStatusApproved,
				Meta: sysTypes.ProjectCdnMeta{
					Hosts:      []string{"https://cdn.jsdelivr.net"},
					Purpose:    "Charts on the Decisions dashboard.",
					Assets:     []sysTypes.ProjectCdnAsset{{Name: "chart.js", Version: "4.4.1", Kind: "JavaScript", Pin: "sha384 pinned"}},
					ApproverID: "5",
				},
			},
			&sysTypes.ProjectCdn{ID: 81, ProjectID: otherProjectID, Name: "Elsewhere"},
			&sysTypes.ProjectCdn{ID: 82, ProjectID: activeProjectID, Name: "Live"},
		),
		cdnjs: map[uint64]bool{},
	}

	orig := cdnService
	t.Cleanup(func() { cdnService = orig })
	cdnService = func() sysService.ProjectCdnService { return fake }
	return fake
}

func TestProjectCdnToolContracts(t *testing.T) {
	reg := projectTools(t)
	for name, want := range map[string][]string{
		"system_project_cdn_lookup": {"projectID"},
		"system_project_cdn_create": {"projectID", "name", "hosts"},
		"system_project_cdn_update": {"projectID", "cdnID"},
		"system_project_cdn_delete": {"projectID", "cdnID"},
		"system_project_cdnjs_set":  {"projectID", "allowed"},
	} {
		tool, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.ElementsMatch(t, want, tool.InputSchema.Required, name)
		assert.Contains(t, tool.Description, "Setup › Content Delivery Networks", name)
	}
}

func TestProjectCdnLookupReportsUse(t *testing.T) {
	cdnFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_cdn_lookup", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)
	items := out["cdns"].([]any)
	require.Len(t, items, 1, "only the version's own CDNs are listed")
	item := items[0].(map[string]any)
	assert.Equal(t, "80", item["cdnID"])
	assert.Equal(t, "Decisions", item["usedBy"].([]any)[0].(map[string]any)["name"])
	assert.Equal(t, true, out["cdnjs"], "cdnjs is on unless switched off")
	assert.Contains(t, out["url"], "/projects/1/setup/cdn")

	out, err = reg.call(t, "system_project_cdn_lookup", map[string]any{"projectID": pid(draftProjectID), "cdnID": "80"})
	require.NoError(t, err)
	assert.Equal(t, "5", out["approverUserID"])
	assert.Len(t, out["assets"], 1)
}

func TestProjectCdnCreateAndUpdate(t *testing.T) {
	fake := cdnFixture(t)
	reg := projectTools(t)

	_, err := reg.call(t, "system_project_cdn_create", map[string]any{
		"projectID": pid(draftProjectID), "name": "Fonts",
		"hosts":  "https://fonts.googleapis.com, https://fonts.gstatic.com",
		"assets": `[{"name":"Inter","version":"variable","kind":"Font","pin":"not pinnable"}]`,
		"ai":     false,
	})
	require.NoError(t, err)
	require.Len(t, fake.created, 1)
	assert.Equal(t, []string{"https://fonts.googleapis.com", "https://fonts.gstatic.com"}, fake.created[0].Meta.Hosts)
	assert.Equal(t, "Inter", fake.created[0].Meta.Assets[0].Name)

	_, err = reg.call(t, "system_project_cdn_create", map[string]any{"projectID": pid(draftProjectID), "name": "Bad", "hosts": "x", "assets": "chart.js"})
	require.ErrorContains(t, err, "a JSON array")

	_, err = reg.call(t, "system_project_cdn_update", map[string]any{
		"projectID": pid(draftProjectID), "cdnID": "80", "status": "declined", "declineReason": "Unpinned",
	})
	require.NoError(t, err)
	require.Len(t, fake.updated, 1)
	c := fake.updated[0]
	assert.Equal(t, "jsDelivr", c.Name, "a name not sent is kept")
	assert.Equal(t, []string{"https://cdn.jsdelivr.net"}, c.Meta.Hosts)
	assert.Equal(t, "5", c.Meta.ApproverID)
	assert.Equal(t, "Unpinned", c.Meta.DeclineReason)
}

func TestProjectCdnjsSet(t *testing.T) {
	fake := cdnFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_cdnjs_set", map[string]any{"projectID": pid(draftProjectID), "allowed": false})
	require.NoError(t, err)
	assert.Equal(t, false, out["cdnjs"])
	assert.Equal(t, false, fake.cdnjs[draftProjectID])

	_, err = reg.call(t, "system_project_cdnjs_set", map[string]any{"projectID": pid(activeProjectID), "allowed": false})
	require.Error(t, err, "a published version is not switched")
}

func TestProjectCdnOfAnotherVersionIsRefused(t *testing.T) {
	reg := projectTools(t)

	for _, id := range []string{"81", "82"} {
		t.Run(id, func(t *testing.T) {
			fake := cdnFixture(t)
			_, err := reg.call(t, "system_project_cdn_lookup", map[string]any{"projectID": pid(draftProjectID), "cdnID": id})
			require.ErrorContains(t, err, "not project 1")

			_, err = reg.call(t, "system_project_cdn_update", map[string]any{"projectID": pid(draftProjectID), "cdnID": id, "name": "Taken"})
			require.ErrorContains(t, err, "not project 1")

			_, err = reg.call(t, "system_project_cdn_delete", map[string]any{"projectID": pid(draftProjectID), "cdnID": id})
			require.ErrorContains(t, err, "not project 1")

			assert.Empty(t, fake.updated)
			assert.Empty(t, fake.deleted)
		})
	}
}
