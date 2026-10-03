package agentic

import (
	"context"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectApplicationLink(t *testing.T) {
	reg := projectTools(t)
	withProjects(t,
		&sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft},
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive},
	)

	var linked, unlinked []uint64
	orig := projectApplications
	t.Cleanup(func() { projectApplications = orig })
	projectApplications.find = func(context.Context, string) (*sysTypes.Application, error) {
		return &sysTypes.Application{ID: 80, Name: "Board"}, nil
	}
	projectApplications.inProj = func(_ context.Context, projectID uint64, ref string) (uint64, error) {
		return ownedBy("application", 80, otherProjectID, projectID)
	}
	projectApplications.link = func(_ context.Context, id, projectID uint64) (*sysTypes.Application, error) {
		linked = append(linked, id)
		return &sysTypes.Application{ID: id, ProjectID: projectID, Name: "Board"}, nil
	}
	projectApplications.unlink = func(_ context.Context, id uint64) (*sysTypes.Application, error) {
		unlinked = append(unlinked, id)
		return &sysTypes.Application{ID: id}, nil
	}

	out, err := reg.call(t, "system_project_application_link", map[string]any{"projectID": pid(draftProjectID), "application": "Board"})
	require.NoError(t, err)
	assert.Equal(t, "1", out["projectID"])
	assert.Equal(t, []uint64{80}, linked)

	_, err = reg.call(t, "system_project_application_link", map[string]any{"projectID": pid(activeProjectID), "application": "Board"})
	require.ErrorContains(t, err, "not a draft")

	_, err = reg.call(t, "system_project_application_unlink", map[string]any{"projectID": pid(draftProjectID), "application": "80"})
	require.ErrorContains(t, err, "does not belong to project")
	assert.Empty(t, unlinked)
}
