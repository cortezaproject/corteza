package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	autoService "github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	agenticMcp "github.com/crusttech/human/server/system/agentic/mcp"
	"github.com/crusttech/human/server/system/types"
)

type permissiveAgentAccess struct{}

func (permissiveAgentAccess) CanCreateAgent(context.Context) bool  { return true }
func (permissiveAgentAccess) CanSearchAgents(context.Context) bool { return true }
func (permissiveAgentAccess) CanReadKnowledgeBase(context.Context, *types.KnowledgeBase) bool {
	return true
}
func (permissiveAgentAccess) CanReadAgent(context.Context, *types.Agent) bool   { return true }
func (permissiveAgentAccess) CanUpdateAgent(context.Context, *types.Agent) bool { return true }
func (permissiveAgentAccess) CanDeleteAgent(context.Context, *types.Agent) bool { return true }

// withAgentToolRegistry installs a registry holding the named tools for the
// duration of the test.
func withAgentToolRegistry(t *testing.T, names ...string) {
	t.Helper()

	reg := agenticMcp.NewRegistry()
	for _, n := range names {
		reg.RegisterTool(mcp.Tool{Name: n}, n, nil)
	}

	prev := DefaultMCPRegistry
	DefaultMCPRegistry = reg
	t.Cleanup(func() { DefaultMCPRegistry = prev })
}

// withTAQService wires the automation service the TAQ existence check asks.
func withTAQService(t *testing.T, s store.Storer) {
	t.Helper()

	prevStore, prevSvc := autoService.DefaultStore, autoService.DefaultNgAutomation
	autoService.DefaultStore = s
	autoService.DefaultNgAutomation = autoService.NgAutomation(zap.NewNop(), options.CorredorOpt{})
	t.Cleanup(func() {
		autoService.DefaultStore, autoService.DefaultNgAutomation = prevStore, prevSvc
	})
}

func seedAgentProject(t *testing.T, s store.Storer, status types.ProjectStatus) *types.Project {
	t.Helper()

	id := nextID()
	p := &types.Project{ID: id, Handle: fmt.Sprintf("agent-create-%s-%d", status, id), Status: status}
	require.NoError(t, store.CreateProject(context.Background(), s, p))
	return p
}

// TL;DR: creating an agent goes through the same checks as updating one —
// the project draft lock, the handle format and the access references.
func TestAgentCreate_Guards(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}

	withAgentToolRegistry(t, "compose_record_lookup")
	withTAQService(t, s)

	draft := seedAgentProject(t, s, types.ProjectStatusDraft)
	live := seedAgentProject(t, s, types.ProjectStatusActive)

	named := func(projectID uint64, handle string) *types.Agent {
		return &types.Agent{ProjectID: projectID, Handle: handle, Meta: types.AgentMeta{Short: "Agent"}}
	}

	t.Run("a draft project accepts a new agent", func(t *testing.T) {
		res, err := svc.Create(ctx, named(draft.ID, "draft_agent"))
		require.NoError(t, err)
		require.NotZero(t, res.ID)
	})

	t.Run("a non-draft project refuses a new agent", func(t *testing.T) {
		_, err := svc.Create(ctx, named(live.ID, "live_agent"))
		require.ErrorContains(t, err, "only draft projects can be modified")

		set, _, err := store.SearchAgents(ctx, s, types.AgentFilter{ProjectID: live.ID})
		require.NoError(t, err)
		require.Empty(t, set)
	})

	t.Run("a malformed handle is refused", func(t *testing.T) {
		_, err := svc.Create(ctx, named(draft.ID, "not a handle!"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "invalid handle")
	})

	t.Run("an unknown tool is refused", func(t *testing.T) {
		a := named(draft.ID, "typo_agent")
		a.Access.Tools = []types.AgentAccessTool{{Name: "compose_record_lookkup"}}
		_, err := svc.Create(ctx, a)
		require.ErrorContains(t, err, `no tool named "compose_record_lookkup"`)
		require.ErrorContains(t, err, `"compose_record_lookup"`)
		require.True(t, errors.IsInvalidData(err))
	})

	t.Run("a registered tool is accepted", func(t *testing.T) {
		a := named(draft.ID, "tool_agent")
		a.Access.Tools = []types.AgentAccessTool{{Name: "compose_record_lookup"}}
		_, err := svc.Create(ctx, a)
		require.NoError(t, err)
	})

	t.Run("a dangling TAQ is refused", func(t *testing.T) {
		a := named(draft.ID, "taq_agent")
		a.Access.Tools = []types.AgentAccessTool{{Name: "taq_424242"}}
		_, err := svc.Create(ctx, a)
		require.ErrorContains(t, err, "access.tools[0]: no TAQ with ID 424242")
	})

	t.Run("a knowledge base of another project is refused", func(t *testing.T) {
		other := seedAgentProject(t, s, types.ProjectStatusDraft)
		own := &types.KnowledgeBase{ID: nextID(), ProjectID: draft.ID, Handle: "own-kb", Title: "Own"}
		foreign := &types.KnowledgeBase{ID: nextID(), ProjectID: other.ID, Handle: "foreign-kb", Title: "Foreign"}
		global := &types.KnowledgeBase{ID: nextID(), Handle: "global-kb", Title: "Global"}
		for _, kb := range []*types.KnowledgeBase{own, foreign, global} {
			require.NoError(t, store.CreateKnowledgeBase(ctx, s, kb))
		}

		a := named(draft.ID, "kb_agent")
		a.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{own.ID, global.ID}
		res, err := svc.Create(ctx, a)
		require.NoError(t, err)

		a = named(draft.ID, "kb_foreign_agent")
		a.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{foreign.ID}
		_, err = svc.Create(ctx, a)
		require.ErrorContains(t, err, fmt.Sprintf("knowledge base %d belongs to project %d", foreign.ID, other.ID))
		require.True(t, errors.IsInvalidData(err))

		a = named(draft.ID, "kb_missing_agent")
		a.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{424242}
		_, err = svc.Create(ctx, a)
		require.ErrorContains(t, err, "no knowledge base with ID 424242")

		// An update without the project in its payload is still checked
		// against the stored agent's project.
		upd := res.Clone()
		upd.ProjectID = 0
		upd.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{foreign.ID}
		_, err = svc.Update(ctx, upd)
		require.ErrorContains(t, err, "belongs to project")

		// An agent in no project is not narrowed.
		a = named(0, "kb_global_agent")
		a.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{foreign.ID}
		_, err = svc.Create(ctx, a)
		require.NoError(t, err)
	})

	t.Run("update checks access references too", func(t *testing.T) {
		res, err := svc.Create(ctx, named(draft.ID, "update_agent"))
		require.NoError(t, err)

		upd := res.Clone()
		upd.Access.Tools = []types.AgentAccessTool{{Name: "nope_not_here"}}
		_, err = svc.Update(ctx, upd)
		require.ErrorContains(t, err, `no tool named "nope_not_here"`)
	})
}

// TL;DR: a project agent may name its own project's automations and global
// ones, never another project's.
func TestAgentRefInProject(t *testing.T) {
	a := &types.Agent{ProjectID: 7}

	require.NoError(t, agentRefInProject(a, "access.tools", 0, "TAQ", 1, 7))
	require.NoError(t, agentRefInProject(a, "access.tools", 0, "TAQ", 1, 0))
	require.ErrorContains(t, agentRefInProject(a, "access.tools", 2, "workflow", 1, 8),
		"access.tools[2]: workflow 1 belongs to project 8")
	require.NoError(t, agentRefInProject(&types.Agent{}, "access.tools", 0, "TAQ", 1, 8))
}

func (permissiveAgentAccess) CanBuildInProject(context.Context, uint64) bool { return true }
