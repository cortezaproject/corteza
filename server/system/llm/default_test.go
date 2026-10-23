package llm

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type allowAll struct{}

func (allowAll) CanCreateLlmProvider(context.Context) bool                        { return true }
func (allowAll) CanSearchLlmProviders(context.Context) bool                       { return true }
func (allowAll) CanBuildInSomeProject(context.Context) bool                       { return true }
func (allowAll) CanReadLlmProvider(context.Context, *sysTypes.LlmProvider) bool   { return true }
func (allowAll) CanUpdateLlmProvider(context.Context, *sysTypes.LlmProvider) bool { return true }
func (allowAll) CanDeleteLlmProvider(context.Context, *sysTypes.LlmProvider) bool { return true }

// memStore is the package's shared in-memory store with no providers or agents
// in it, emptied again once the test is done.
func memStore(t *testing.T) store.Storer {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	empty := func() {
		require.NoError(t, store.TruncateLlmProviders(ctx, s))
		require.NoError(t, store.TruncateAgents(ctx, s))
		require.NoError(t, store.TruncateCredentials(ctx, s))
	}
	empty()
	t.Cleanup(empty)
	return s
}

func seedProvider(t *testing.T, s store.Storer, id uint64, status string) *sysTypes.LlmProvider {
	p := &sysTypes.LlmProvider{ID: id, Provider: "other", Status: status, CreatedAt: time.Now(), Meta: sysTypes.LLMProviderMeta{Short: "p"}}
	require.NoError(t, store.CreateLlmProvider(context.Background(), s, p))
	return p
}

// TL;DR: a run naming no provider fails, even when the instance has only one;
// the default is given to an agent when it is created, never when it runs.
// Example: registering a second provider made every agent without one fail
// with "several to choose from".
func TestResolveProvider_NamesNone(t *testing.T) {
	ctx := context.Background()
	s := memStore(t)
	svc := &Service{store: s}

	_, err := svc.resolveProvider(ctx, 0)
	require.ErrorIs(t, err, ErrNoProvider)

	seedProvider(t, s, 1, StatusActive)
	_, err = svc.resolveProvider(ctx, 0)
	require.ErrorIs(t, err, ErrProviderNotChosen)
	require.ErrorContains(t, err, "1 (p)", "the error lists the providers to choose from")

	got, err := svc.resolveProvider(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, uint64(1), got.ID)
}

// TL;DR: a deleted provider is never called, whatever its stored status.
// Example: an agent pinned to a deleted provider kept running on it, with the
// deleted provider's API key.
func TestResolveProvider_RefusesDeleted(t *testing.T) {
	ctx := context.Background()
	s := memStore(t)
	svc := &Service{store: s, ac: allowAll{}}

	seedProvider(t, s, 7, StatusActive)
	require.NoError(t, svc.Delete(ctx, 7, 1))

	_, err := svc.resolveProvider(ctx, 7)
	require.ErrorContains(t, err, "was deleted")
}

// TL;DR: one provider at most is the default, a guard cannot be it, and making
// one the default gives it to every shipped agent still naming none — and to
// no other agent.
func TestDefaultProvider(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	s := memStore(t)
	svc := &Service{store: s, ac: allowAll{}}

	shipped := &sysTypes.Agent{ID: 101, Meta: sysTypes.AgentMeta{Short: "Assistant", System: "human_assistant"}, CreatedAt: time.Now()}
	pinned := &sysTypes.Agent{ID: 102, Meta: sysTypes.AgentMeta{Short: "Pinned", System: "human_other"}, CreatedAt: time.Now()}
	pinned.Execution.Model.LLMProviderID = 99
	own := &sysTypes.Agent{ID: 103, Meta: sysTypes.AgentMeta{Short: "Mine"}, CreatedAt: time.Now()}
	require.NoError(t, store.CreateAgent(ctx, s, shipped, pinned, own))

	none, err := DefaultProvider(ctx, s)
	require.NoError(t, err)
	require.Nil(t, none)

	// Nothing listens there, so the status check fails fast.
	cfg := sysTypes.LLMProviderConfig{PromptURL: closedURL(t), Default: true}
	a, _, err := svc.Create(ctx, &sysTypes.LlmProvider{Provider: "other", Config: cfg}, "")
	require.NoError(t, err)
	b, _, err := svc.Create(ctx, &sysTypes.LlmProvider{Provider: "other", Config: cfg}, "")
	require.NoError(t, err)

	def, err := DefaultProvider(ctx, s)
	require.NoError(t, err)
	require.Equal(t, b.ID, def.ID, "the last one made default is the only default")
	a, err = store.LookupLlmProviderByID(ctx, s, a.ID)
	require.NoError(t, err)
	require.False(t, a.Config.Default)

	agentProvider := func(id uint64) uint64 {
		ag, err := store.LookupAgentByID(ctx, s, id)
		require.NoError(t, err)
		return ag.Execution.Model.LLMProviderID
	}
	require.Equal(t, a.ID, agentProvider(shipped.ID), "the first default pinned the shipped agent")
	require.Equal(t, uint64(99), agentProvider(pinned.ID), "a shipped agent naming a provider keeps it")
	require.Zero(t, agentProvider(own.ID), "an agent of someone's own is never touched")

	guard := &sysTypes.LLMProviderGuardConfig{Enabled: true, Provider: "llama-guard", Model: "llama-guard3:8b"}
	_, _, err = svc.Create(ctx, &sysTypes.LlmProvider{Provider: "other", Config: sysTypes.LLMProviderConfig{
		PromptURL: closedURL(t), Model: "llama-guard3:8b", Guard: guard, Default: true,
	}}, "")
	require.True(t, errors.IsInvalidData(err), "a guard is no chat model, so it cannot be the default")
}
