package customapp

import (
	"context"
	"testing"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// A declared automation or chatbot is the app's own project's — or, for an app
// outside any project, one outside a project; the same name elsewhere is not it.
func TestCheckRunnables(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	prev := sysService.DefaultStore
	sysService.DefaultStore = s
	t.Cleanup(func() { sysService.DefaultStore = prev })

	const projectA, projectB = 71, 72
	require.NoError(t, store.CreateAutomationNgAutomation(ctx, s, &autoTypes.NgAutomation{ID: 801, Handle: "make_audit", ProjectID: projectA}))
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, &autoTypes.Workflow{ID: 802, Handle: "global_flow"}))
	require.NoError(t, store.CreateChatbot(ctx, s, &types.Chatbot{ID: 803, Handle: "helpdesk", ProjectID: projectB}))

	ok := func(projectID uint64, automations, chatbots []string) error {
		return checkRunnables(ctx, projectID, &types.ApplicationSourceMeta{Automations: automations, Chatbots: chatbots})
	}

	require.NoError(t, ok(projectA, []string{"make_audit"}, nil))
	require.ErrorContains(t, ok(projectB, []string{"make_audit"}, nil), "not a workflow or TAQ of the app's project")
	require.NoError(t, ok(0, []string{"global_flow"}, nil), "an app outside any project runs what is outside one")
	require.Error(t, ok(projectA, []string{"global_flow"}, nil))
	require.Error(t, ok(projectA, []string{"no_such"}, nil))

	require.NoError(t, ok(projectB, nil, []string{"helpdesk"}))
	require.ErrorContains(t, ok(projectA, nil, []string{"helpdesk"}), "not a chatbot of the app's project")
}
