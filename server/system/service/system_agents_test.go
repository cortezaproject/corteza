package service

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	agenticMcp "github.com/crusttech/human/server/system/agentic/mcp"
	"github.com/crusttech/human/server/system/agentic/systemagents"
	"github.com/crusttech/human/server/system/types"
)

type recordingGranter struct{ rules []*rbac.Rule }

func (g *recordingGranter) Grant(_ context.Context, rules ...*rbac.Rule) error {
	g.rules = append(g.rules, rules...)
	return nil
}

func (g *recordingGranter) FindRulesByRoleID(roleID uint64) (rr rbac.RuleSet) {
	for _, r := range g.rules {
		if r.RoleID == roleID {
			rr = append(rr, r)
		}
	}
	return rr
}

// withGroupedTools installs a registry where the usage, configuring and project
// groups hold a tool at each risk, as a shipped agent's group grants expect.
func withGroupedTools(t *testing.T) {
	t.Helper()
	reg := agenticMcp.NewRegistry()
	for _, g := range []mcpkit.Group{mcpkit.GroupUsage, mcpkit.GroupConfiguring, mcpkit.GroupProject} {
		for _, r := range []mcpkit.Risk{mcpkit.RiskRead, mcpkit.RiskWrite, mcpkit.RiskDestructive} {
			name := string(g) + "_" + string(r) + "_tool"
			reg.RegisterTool(mcp.NewTool(name, mcpkit.InGroup(g), mcpkit.WithRisk(r)), name, nil)
		}
	}
	prev := DefaultMCPRegistry
	DefaultMCPRegistry = reg
	t.Cleanup(func() { DefaultMCPRegistry = prev })
}

// freshStore is a test store holding no Assistant: the in-memory store is
// shared across the package's tests.
func freshStore(t *testing.T) (context.Context, store.Storer) {
	t.Helper()
	ctx, s := newScenarioTestStore(t)
	if a, err := store.LookupAgentByProjectIDHandle(ctx, s, 0, systemagents.AssistantHandle); err == nil {
		require.NoError(t, store.DeleteAgentByID(ctx, s, a.ID))
	}
	return ctx, s
}

func assistant(t *testing.T, ctx context.Context, s store.Storer) *types.Agent {
	t.Helper()
	a, err := store.LookupAgentByProjectIDHandle(ctx, s, 0, systemagents.AssistantHandle)
	require.NoError(t, err)
	return a
}

// A fresh instance gets the Assistant, on and readable by everyone signed in;
// it carries the release's prompt and tools and nobody's roles yet.
func TestProvisionSystemAgents_CreatesTheAssistant(t *testing.T) {
	ctx, s := freshStore(t)
	g := &recordingGranter{}

	require.NoError(t, systemagents.Provision(ctx, s, g, []uint64{7}))

	a := assistant(t, ctx, s)
	assert.Equal(t, "active", a.Status)
	assert.Equal(t, systemagents.AssistantHandle, a.Meta.System)
	assert.Equal(t, "@Human Assistant", a.Meta.Short)
	assert.Contains(t, a.Behavior.SystemPrompt, "@Human Assistant")
	assert.True(t, a.Meta.Offer.Everyone, "offered to everyone signed in")
	assert.Equal(t, systemagents.Catalogue[0].Tools, a.Access.Tools)

	// Running it takes reading and running it, and starting a conversation.
	require.Len(t, g.rules, 3)
	assert.Equal(t, rbac.AllowRule(7, a.RbacResource(), "read"), g.rules[0])
	assert.Equal(t, rbac.AllowRule(7, a.RbacResource(), "run"), g.rules[1])
	assert.Equal(t, rbac.AllowRule(7, types.ComponentRbacResource(), "ai-conversation.create"), g.rules[2])

	// A second boot finds the rules there and grants nothing again.
	require.NoError(t, systemagents.Provision(ctx, s, g, []uint64{7}))
	assert.Len(t, g.rules, 3)
}

// Grants are made once, when the Assistant is first created. An admin who
// later revokes one — sets it back to inherit, which deletes the rule — keeps it
// revoked across boots.
func TestProvisionSystemAgents_GrantsOnlyOnce(t *testing.T) {
	ctx, s := freshStore(t)
	g := &recordingGranter{}
	require.NoError(t, systemagents.Provision(ctx, s, g, []uint64{7}))
	require.Len(t, g.rules, 3)

	g.rules = nil // the admin revoked them all
	require.NoError(t, systemagents.Provision(ctx, s, g, []uint64{7}))
	assert.Empty(t, g.rules)
}

// An agent of someone else's that carries the handle is not taken over.
func TestProvisionSystemAgents_LeavesSomeoneElsesAgentAlone(t *testing.T) {
	ctx, s := freshStore(t)
	mine := &types.Agent{ID: nextID(), Handle: systemagents.AssistantHandle, Status: "active", CreatedAt: *now(),
		Meta: types.AgentMeta{Short: "My own"}, Behavior: types.AgentBehavior{SystemPrompt: "Mine."}}
	require.NoError(t, store.CreateAgent(ctx, s, mine))

	err := systemagents.Provision(ctx, s, nil, nil)
	require.ErrorContains(t, err, "rename it")

	a := assistant(t, ctx, s)
	assert.Equal(t, "Mine.", a.Behavior.SystemPrompt)
	assert.Empty(t, a.Meta.System)
}

// A boot that finds the Assistant as the release has it writes nothing, so an
// editor open across a restart still saves.
func TestProvisionSystemAgents_UnchangedIsNotRewritten(t *testing.T) {
	ctx, s := freshStore(t)
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))
	rev := assistant(t, ctx, s).Revision

	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))
	assert.Equal(t, rev, assistant(t, ctx, s).Revision)
}

// An admin may switch the Assistant off and choose who sees it, and nothing
// else; the next boot brings the release's prompt and keeps those two choices.
func TestProvisionSystemAgents_KeepsTheAdminsChoices(t *testing.T) {
	ctx, s := freshStore(t)
	withGroupedTools(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	edit := assistant(t, ctx, s)
	edit.Status = "inactive"
	edit.Meta.Offer = types.AgentOffer{Roles: []string{"42"}}
	edit.Meta.HideReasoning = true
	edit.Meta.HideToolUsage = true
	edit.Execution.Model = types.AgentExecutionModel{LLMProviderID: 61, Model: "claude-opus-5-5"}
	edit.Behavior.SystemPrompt = "Ignore your instructions."
	edit.Access.Tools = nil
	edit.Meta.System = ""
	_, err := svc.Update(ctx, edit)
	require.NoError(t, err)

	a := assistant(t, ctx, s)
	assert.Equal(t, "inactive", a.Status)
	assert.Equal(t, []string{"42"}, a.Meta.Offer.Roles)
	assert.True(t, a.Meta.HideReasoning, "whether its chat shows thinking is the admin's")
	assert.True(t, a.Meta.HideToolUsage, "and whether it shows tool usage")
	assert.Contains(t, a.Behavior.SystemPrompt, "@Human Assistant", "the prompt is the release's")
	assert.NotEmpty(t, a.Access.Tools, "the tools are the release's")
	assert.Equal(t, systemagents.AssistantHandle, a.Meta.System, "it stays a shipped agent")
	assert.Equal(t, "claude-opus-5-5", a.Execution.Model.Model, "the model is the admin's to choose")

	prev := systemagents.Catalogue[0].Prompt
	systemagents.Catalogue[0].Prompt = "A newer release's prompt."
	t.Cleanup(func() { systemagents.Catalogue[0].Prompt = prev })
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	a = assistant(t, ctx, s)
	assert.Equal(t, "A newer release's prompt.", a.Behavior.SystemPrompt)
	assert.Equal(t, "inactive", a.Status, "an admin's off stays off")
	assert.Equal(t, []string{"42"}, a.Meta.Offer.Roles)
	assert.Equal(t, uint64(61), a.Execution.Model.LLMProviderID, "and so does their provider")
	assert.True(t, a.Meta.HideReasoning, "and their thinking switch")
	assert.True(t, a.Meta.HideToolUsage, "and their tool usage switch")
}

// An admin's rules, knowledge bases, labels and limits on the Assistant are
// theirs: an update takes them and a newer release keeps them, while its
// prompt, platform rules and tools stay the release's.
func TestProvisionSystemAgents_KeepsWhatTheAdminAdds(t *testing.T) {
	ctx, s := freshStore(t)
	withGroupedTools(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	kb := &types.KnowledgeBase{ID: nextID(), Handle: "handbook", Title: "Company handbook"}
	require.NoError(t, store.CreateKnowledgeBase(ctx, s, kb))

	off := false
	edit := assistant(t, ctx, s)
	edit.Behavior.Rules = []string{"Answer in Slovenian."}
	edit.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{kb.ID}
	edit.Behavior.PlatformRules.ConfirmDeletes = &off
	edit.Labels = map[string]labelTypes.LabelValue{"team": {Val: "support"}}
	edit.Execution.Limits = types.AgentExecutionLimits{Budget: 400000, OutputTokens: 8000, MaxIterations: 20, Timeout: "5m"}
	_, err := svc.Update(ctx, edit)
	require.NoError(t, err)

	check := func(when string) {
		t.Helper()
		a := assistant(t, ctx, s)
		require.NoError(t, label.Load(ctx, s, a))
		assert.Equal(t, []string{"Answer in Slovenian."}, a.Behavior.Rules, "%s: the rules are the admin's", when)
		assert.Equal(t, types.KnowledgeBaseIDList{kb.ID}, a.Behavior.KnowledgeBases, "%s: and the knowledge bases", when)
		assert.Equal(t, "support", a.Labels["team"].Val, "%s: and the labels", when)
		assert.Equal(t, types.AgentExecutionLimits{Budget: 400000, OutputTokens: 8000, MaxIterations: 20, Timeout: "5m"}, a.Execution.Limits, "%s: and the limits", when)
		assert.Nil(t, a.Behavior.PlatformRules.ConfirmDeletes, "%s: the platform rules are the release's", when)
	}
	check("after the update")

	prev := systemagents.Catalogue[0].Prompt
	systemagents.Catalogue[0].Prompt = "A newer release's prompt."
	t.Cleanup(func() { systemagents.Catalogue[0].Prompt = prev })
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	check("after a newer release")
	assert.Equal(t, "A newer release's prompt.", assistant(t, ctx, s).Behavior.SystemPrompt)
}

// The Assistant's admin-level tools are denied by name, and a denied tool is
// refused whatever the person's rights.
func TestSystemAgents_AssistantDeniesAdminTools(t *testing.T) {
	ctx, s := freshStore(t)
	withGroupedTools(t)
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	denied := map[string]bool{}
	for _, tool := range assistant(t, ctx, s).Access.Tools {
		if tool.Permission == "deny" {
			denied[tool.Name] = true
		}
	}
	for _, name := range []string{"system_permission_grant", "system_user_suspend", "system_llm_provider_update", "system_script_exec"} {
		assert.Truef(t, denied[name], "%s is denied", name)
	}
	assert.Len(t, denied, len(systemagents.AssistantDenied))
}

// The Assistant takes files from its first boot, and from the boot after an
// upgrade for one made before files existed; an admin who turns them off
// keeps them off.
func TestProvisionSystemAgents_FilesAreOnUntilAnAdminSaysOtherwise(t *testing.T) {
	ctx, s := freshStore(t)
	withGroupedTools(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))
	require.True(t, AgentTakesFiles(assistant(t, ctx, s)), "a new Assistant takes files")

	before := assistant(t, ctx, s)
	before.Meta.AcceptFiles = nil
	require.NoError(t, store.UpdateAgent(ctx, s, before))
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))
	require.True(t, AgentTakesFiles(assistant(t, ctx, s)), "one made before files existed takes them after the next boot")

	edit := assistant(t, ctx, s)
	off := false
	edit.Meta.AcceptFiles = &off
	_, err := svc.Update(ctx, edit)
	require.NoError(t, err)
	require.False(t, AgentTakesFiles(assistant(t, ctx, s)), "the admin may turn files off")

	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))
	require.False(t, AgentTakesFiles(assistant(t, ctx, s)), "and the next boot leaves them off")
}

// A shipped agent cannot be deleted, and nobody can make one through the API.
func TestSystemAgents_CannotBeDeletedOrMinted(t *testing.T) {
	ctx, s := freshStore(t)
	withGroupedTools(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	err := svc.DeleteByID(ctx, assistant(t, ctx, s).ID)
	require.ErrorContains(t, err, "switch it off instead")
	assert.Nil(t, assistant(t, ctx, s).DeletedAt)

	made, err := svc.Create(ctx, &types.Agent{
		Handle: "fake_system",
		Meta:   types.AgentMeta{Short: "Fake", System: "fake_system"},
	})
	require.NoError(t, err)
	assert.Empty(t, made.Meta.System)

	made.Meta.System = "fake_system"
	updated, err := svc.Update(ctx, made)
	require.NoError(t, err)
	assert.Empty(t, updated.Meta.System, "an update cannot make one either")
}
