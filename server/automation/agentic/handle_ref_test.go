package agentic

import (
	"context"
	"testing"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	"github.com/stretchr/testify/require"
)

// A handle resolves in the project the call works for: a project tool's, else
// a project agent's; outside both it reaches only TAQs outside any project.
func TestPickByHandle_CallerProject(t *testing.T) {
	set := []*autoTypes.NgAutomation{
		{ID: 1, ProjectID: 0, Handle: "h"},
		{ID: 2, ProjectID: 7, Handle: "h"},
		{ID: 3, ProjectID: 8, Handle: "h"},
		{ID: 4, ProjectID: 8, Handle: "h"},
	}
	projectOf := func(a *autoTypes.NgAutomation) uint64 { return a.ProjectID }

	pick := func(ctx context.Context) (uint64, error) {
		a, err := pickByHandle(ctx, set, projectOf, "TAQ", "h")
		if a == nil {
			return 0, err
		}
		return a.ID, err
	}

	got, err := pick(context.Background())
	require.NoError(t, err)
	require.Equal(t, uint64(1), got)

	got, err = pick(projectlink.With(context.Background(), 7))
	require.NoError(t, err)
	require.Equal(t, uint64(2), got, "a project tool's project")

	got, err = pick(projectlink.WithCaller(context.Background(), 7))
	require.NoError(t, err)
	require.Equal(t, uint64(2), got, "a project agent's project")

	got, err = pick(projectlink.WithCaller(projectlink.With(context.Background(), 7), 9))
	require.NoError(t, err)
	require.Equal(t, uint64(2), got, "the tool's project outranks the agent's")

	_, err = pick(projectlink.With(context.Background(), 8))
	require.ErrorContains(t, err, "matches more than one TAQ")

	_, err = pickByHandle(context.Background(), set[1:2], projectOf, "TAQ", "h")
	var coded interface{ ToolErrorCode() string }
	require.ErrorAs(t, err, &coded)
	require.Equal(t, toolkit.CodeNotFound, coded.ToolErrorCode(), "another project's TAQ needs its ID")
}
