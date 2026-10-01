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

func (permissiveAgentAccess) CanCreateAgent(context.Context) bool               { return true }
func (permissiveAgentAccess) CanSearchAgents(context.Context) bool              { return true }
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
		a.Access.TAQs = []types.AgentAccessTAQ{{ID: 424242}}
		_, err := svc.Create(ctx, a)
		require.ErrorContains(t, err, "no TAQ with ID 424242")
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
