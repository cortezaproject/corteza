package service

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: an agent's usage lists every chatbot scenario, workflow step, TAQ,
// page and sidebar role that names it, by ID or by handle, and only those the
// caller may read.
// Example: a workflow whose agentRun step names the agent "triage" by handle
// is listed beside one naming it by ID; a chatbot handing off to another
// agent is not.
func TestAgentUsage(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	ag := &types.Agent{ID: nextID(), Handle: "triage", CreatedAt: *now()}
	other := &types.Agent{ID: nextID(), Handle: "other", CreatedAt: *now()}
	require.NoError(t, store.CreateAgent(ctx, s, ag, other))

	role := &types.Role{ID: nextID(), Name: "Support", Handle: "support", CreatedAt: *now()}
	hidden := &types.Role{ID: nextID(), Name: "Secret", Handle: "secret", CreatedAt: *now()}
	require.NoError(t, store.CreateRole(ctx, s, role, hidden))
	ag.Meta.Offer.Roles = []string{strconv.FormatUint(role.ID, 10), strconv.FormatUint(hidden.ID, 10), "not-an-id"}

	desk := &types.Chatbot{ID: nextID(), Name: "Help desk", Handle: "desk", CreatedAt: *now(), Scenarios: types.ChatbotScenarios{
		{ID: "s1", Name: "Ask", Type: "conversation", AgentID: ag.ID},
		{ID: "s2", Name: "Elsewhere", Type: "conversation", AgentID: other.ID},
		{ID: "s3", Type: "conversation", AgentID: ag.ID},
	}}
	unrelated := &types.Chatbot{ID: nextID(), Name: "Unrelated", Handle: "unrelated", CreatedAt: *now(), Scenarios: types.ChatbotScenarios{
		{ID: "s1", Name: "Ask", Type: "conversation", AgentID: other.ID},
	}}
	require.NoError(t, store.CreateChatbot(ctx, s, desk, unrelated))

	agentStep := func(arg any) automationTypes.WorkflowStepSet {
		return automationTypes.WorkflowStepSet{{ID: nextID(), Kind: "function", Ref: "agentRun", Arguments: []*automationTypes.Expr{{Target: "agentID", Value: arg}}}}
	}
	byID := &automationTypes.Workflow{ID: nextID(), Handle: "by_id", Meta: &automationTypes.WorkflowMeta{Name: "By ID"}, Steps: agentStep(strconv.FormatUint(ag.ID, 10)), CreatedAt: *now()}
	byHandle := &automationTypes.Workflow{ID: nextID(), Handle: "by_handle", Steps: agentStep("triage"), CreatedAt: *now()}
	elsewhere := &automationTypes.Workflow{ID: nextID(), Handle: "elsewhere", Steps: agentStep("other"), CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, byID, byHandle, elsewhere))

	taq := &automationTypes.NgAutomation{ID: nextID(), Handle: "score", Meta: &automationTypes.NgAutomationMeta{Short: "Score"}, CreatedAt: *now(),
		Steps: []*automationTypes.NgAutomationStep{{Kind: "function", Ref: "agentPrompt", Arguments: []*automationTypes.Expr{{Target: "agentID", Value: strconv.FormatUint(ag.ID, 10)}}}}}
	require.NoError(t, store.CreateAutomationNgAutomation(ctx, s, taq))

	page := &composeTypes.Page{ID: nextID(), NamespaceID: 77, Title: "Tickets", CreatedAt: *now(), Blocks: composeTypes.PageBlocks{
		{Kind: "AgentChat", Options: map[string]any{"defaultAgentID": strconv.FormatUint(ag.ID, 10)}},
	}}
	require.NoError(t, store.CreateComposePage(ctx, s, page))

	readable := func(_ context.Context, res rbac.Resource) bool {
		return res.RbacResource() != hidden.RbacResource()
	}
	u, err := agentUsageOf(ctx, s, ag, readable)
	require.NoError(t, err)

	require.Equal(t, []AgentUsageRole{{RoleID: role.ID, Name: "Support"}}, u.Offer.Roles)
	require.Equal(t, []AgentUsageChatbot{{ChatbotID: desk.ID, Name: "Help desk", Scenarios: []string{"Ask", "s3"}}}, u.Chatbots)
	require.ElementsMatch(t, []AgentUsageWorkflow{{WorkflowID: byID.ID, Name: "By ID"}, {WorkflowID: byHandle.ID, Name: "by_handle"}}, u.Workflows)
	require.Equal(t, []AgentUsageTAQ{{TAQID: taq.ID, Name: "Score"}}, u.TAQs)
	require.Equal(t, []AgentUsagePage{{PageID: page.ID, NamespaceID: 77, Title: "Tickets"}}, u.Pages)

	t.Run("an unreadable item is skipped, not an error", func(t *testing.T) {
		u, err := agentUsageOf(ctx, s, ag, func(context.Context, rbac.Resource) bool { return false })
		require.NoError(t, err)
		require.Empty(t, u.Offer.Roles)
		require.Empty(t, u.Chatbots)
		require.Empty(t, u.Workflows)
		require.Empty(t, u.TAQs)
		require.Empty(t, u.Pages)
	})

	t.Run("nothing found is empty arrays, never null", func(t *testing.T) {
		u, err := agentUsageOf(ctx, s, &types.Agent{ID: nextID(), Handle: "unused"}, readable)
		require.NoError(t, err)
		b, err := json.Marshal(u)
		require.NoError(t, err)
		require.JSONEq(t, `{"offer":{"everyone":false,"roles":[],"users":[]},"chatbots":[],"workflows":[],"taqs":[],"pages":[]}`, string(b))
	})

	t.Run("a project agent is looked for in its project only", func(t *testing.T) {
		scoped := *ag
		scoped.ProjectID = 999
		u, err := agentUsageOf(ctx, s, &scoped, readable)
		require.NoError(t, err)
		require.Empty(t, u.Chatbots)
		require.Empty(t, u.Workflows)
		require.Empty(t, u.Pages)
	})
}

// TL;DR: a conversation keeps the prompt it last ran with across a store
// round trip, so the column exists once the store is upgraded.
func TestAiConversationStoresSystemPrompt(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	c := &types.AiConversation{ID: nextID(), AgentID: 1, SystemPrompt: "## Rules\n\n- Stay on topic.", CreatedAt: *now()}
	require.NoError(t, store.CreateAiConversation(ctx, s, c))

	got, err := store.LookupAiConversationByID(ctx, s, c.ID)
	require.NoError(t, err)
	require.Equal(t, c.SystemPrompt, got.SystemPrompt)
}
