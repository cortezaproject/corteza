package agentic

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

func TestProjectPublishNamesTheGatesStillOpen(t *testing.T) {
	was, wasGates := publishProject, projectGates
	t.Cleanup(func() { publishProject, projectGates = was, wasGates })

	published := 0
	publishProject = func(context.Context, uint64) (*sysTypes.Project, error) {
		published++
		return nil, sysService.ProjectErrGatesUnsigned()
	}
	projectGates = func(context.Context, uint64) (*sysTypes.ProjectGateView, error) {
		return &sysTypes.ProjectGateView{Gates: []*sysTypes.ProjectGate{
			{Key: "setup", State: "signed", Signatories: []sysTypes.ProjectMemberRole{"project-owner"}},
			{Key: "build.dataLayer", State: "not-requested", Signatories: []sysTypes.ProjectMemberRole{"dpo"}},
		}}, nil
	}

	h := &projectHandler{}
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"projectID": "12"}
	_, err := h.publish(context.Background(), req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "confirm")
	require.Zero(t, published, "nothing is published without confirm")

	req.Params.Arguments = map[string]any{"projectID": "12", "confirm": true}
	_, err = h.publish(context.Background(), req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "build.dataLayer (not-requested; signed by dpo)")
	require.NotContains(t, err.Error(), "setup (", "a signed gate is not named")
}
