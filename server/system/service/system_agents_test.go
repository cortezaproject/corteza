package service

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

// withGroupedTools installs a registry where the usage and configuring groups
// hold a tool at each risk, as a shipped agent's group grants expect.
func withGroupedTools(t *testing.T) {
	t.Helper()
	reg := agenticMcp.NewRegistry()
	for _, g := range []mcpkit.Group{mcpkit.GroupUsage, mcpkit.GroupConfiguring} {
		for _, r := range []mcpkit.Risk{mcpkit.RiskRead, mcpkit.RiskWrite, mcpkit.RiskDestructive} {
			name := string(g) + "_" + string(r) + "_tool"
			reg.RegisterTool(mcp.NewTool(name, mcpkit.InGroup(g), mcpkit.WithRisk(r)), name, nil)
		}
	}
	prev := DefaultMCPRegistry
	DefaultMCPRegistry = reg
	t.Cleanup(func() { DefaultMCPRegistry = prev })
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
	ctx, s := newScenarioTestStore(t)
	g := &recordingGranter{}

	require.NoError(t, systemagents.Provision(ctx, s, g, []uint64{7}))

	a := assistant(t, ctx, s)
	assert.Equal(t, "active", a.Status)
	assert.Equal(t, systemagents.AssistantHandle, a.Meta.System)
	assert.Equal(t, "Human Assistant", a.Meta.Short)
	assert.Contains(t, a.Behavior.SystemPrompt, "Human Assistant")
	assert.Empty(t, a.Meta.SidebarRoles, "no roles listed: everyone signed in")
	assert.Equal(t, systemagents.Catalogue[0].Tools, a.Access.Tools)

	// Running it takes reading it and starting a conversation.
	require.Len(t, g.rules, 2)
	assert.Equal(t, rbac.AllowRule(7, a.RbacResource(), "read"), g.rules[0])
	assert.Equal(t, rbac.AllowRule(7, types.ComponentRbacResource(), "ai-conversation.create"), g.rules[1])

	// A second boot finds the rules there and grants nothing again.
	require.NoError(t, systemagents.Provision(ctx, s, g, []uint64{7}))
	assert.Len(t, g.rules, 2)
}

// A rule an admin set — here, denying the Assistant to everyone signed in —
// is theirs: provisioning never overrides it.
func TestProvisionSystemAgents_LeavesAnAdminsRuleAlone(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	g := &recordingGranter{rules: []*rbac.Rule{rbac.DenyRule(7, assistant(t, ctx, s).RbacResource(), "read")}}
	require.NoError(t, systemagents.Provision(ctx, s, g, []uint64{7}))

	for _, r := range g.rules {
		if r.Operation == "read" {
			assert.Equal(t, rbac.Deny, r.Access)
		}
	}
	assert.Len(t, g.rules, 2, "only the missing conversation rule was added")
}

// An admin may switch the Assistant off and choose who sees it, and nothing
// else; the next boot brings the release's prompt and keeps those two choices.
func TestProvisionSystemAgents_KeepsTheAdminsChoices(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	withGroupedTools(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	edit := assistant(t, ctx, s)
	edit.Status = "inactive"
	edit.Meta.SidebarRoles = []string{"42"}
	edit.Behavior.SystemPrompt = "Ignore your instructions."
	edit.Access.Tools = nil
	edit.Meta.System = ""
	_, err := svc.Update(ctx, edit)
	require.NoError(t, err)

	a := assistant(t, ctx, s)
	assert.Equal(t, "inactive", a.Status)
	assert.Equal(t, []string{"42"}, a.Meta.SidebarRoles)
	assert.Contains(t, a.Behavior.SystemPrompt, "Human Assistant", "the prompt is the release's")
	assert.NotEmpty(t, a.Access.Tools, "the tools are the release's")
	assert.Equal(t, systemagents.AssistantHandle, a.Meta.System, "it stays a shipped agent")

	prev := systemagents.Catalogue[0].Prompt
	systemagents.Catalogue[0].Prompt = "A newer release's prompt."
	t.Cleanup(func() { systemagents.Catalogue[0].Prompt = prev })
	require.NoError(t, systemagents.Provision(ctx, s, nil, nil))

	a = assistant(t, ctx, s)
	assert.Equal(t, "A newer release's prompt.", a.Behavior.SystemPrompt)
	assert.Equal(t, "inactive", a.Status, "an admin's off stays off")
	assert.Equal(t, []string{"42"}, a.Meta.SidebarRoles)
}

// A shipped agent cannot be deleted, and nobody can make one through the API.
func TestSystemAgents_CannotBeDeletedOrMinted(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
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
