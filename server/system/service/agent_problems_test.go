package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
)

// problemsFixture: provider 1 works and lists two models, 2 is deleted, 3's
// key is refused, 4 cannot list its models; namespace 7 exists, 6 is
// deleted and 8 is gone.
func problemsFixture() (*agentProblems, *int) {
	fetches := 0
	gone := time.Now()
	providers := map[uint64]*types.LlmProvider{
		1: {ID: 1, Handle: "mistral", Meta: types.LLMProviderMeta{Short: "Mistral AI"}, Status: llm.StatusActive},
		2: {ID: 2, Handle: "old", DeletedAt: &gone},
		3: {ID: 3, Handle: "claude", Status: llm.StatusUnauthorized},
		4: {ID: 4, Handle: "down", Status: llm.StatusActive},
	}
	p := &agentProblems{
		provider: func(_ context.Context, id uint64) (*types.LlmProvider, error) {
			if pr, ok := providers[id]; ok {
				return pr, nil
			}
			return nil, errors.NotFound("llm provider not found")
		},
		namespace: func(_ context.Context, id uint64) (*composeTypes.Namespace, error) {
			switch id {
			case 7:
				return &composeTypes.Namespace{ID: 7}, nil
			case 6:
				return &composeTypes.Namespace{ID: 6, DeletedAt: &gone}, nil
			}
			return nil, errors.NotFound("namespace does not exist")
		},
		models: func(_ context.Context, id uint64) ([]llm.Model, error) {
			fetches++
			if id == 4 {
				return nil, fmt.Errorf("connection refused")
			}
			return []llm.Model{{ID: "mistral-large-latest"}, {ID: "claude-sonnet-4-5-20250929"}, {ID: "codestral-2508", Aliases: []string{"codestral-latest"}}, {ID: "mistral-embed", NotForAgents: true}}, nil
		},
		now:   time.Now,
		lists: map[modelListKey]modelList{},
	}
	return p, &fetches
}

func agentOn(provider uint64, model string, nsIDs ...uint64) *types.Agent {
	a := &types.Agent{}
	a.Execution.Model = types.AgentExecutionModel{LLMProviderID: provider, Model: model}
	for _, id := range nsIDs {
		a.Access.Tools = append(a.Access.Tools, types.AgentAccessTool{Name: "compose_record_lookup", Allow: []types.AgentAccessAllow{{NamespaceID: id}}})
	}
	return a
}

func TestAgentProblems(t *testing.T) {
	p, _ := problemsFixture()
	ctx := context.Background()

	assert.Empty(t, p.Of(ctx, agentOn(1, "mistral-large-latest", 7)), "a working agent")
	assert.Empty(t, p.Of(ctx, agentOn(1, "")), "the provider's default model")
	assert.Empty(t, p.Of(ctx, agentOn(1, "claude-sonnet-4-5")), "an undated name of a listed release")
	assert.Empty(t, p.Of(ctx, agentOn(1, "codestral-latest")), "an alias of a listed model")
	assert.Equal(t, []AgentProblem{{Code: AgentProblemModelCannotChat, Provider: "Mistral AI", Model: "mistral-embed"}},
		p.Of(ctx, agentOn(1, "mistral-embed")), "a listed model that cannot chat")
	assert.Equal(t, []AgentProblem{{Code: AgentProblemModelUnavailable, Provider: "Mistral AI", Model: "mistral-large"}},
		p.Of(ctx, agentOn(1, "mistral-large")), "a name a listed id merely starts with")

	assert.Equal(t, []AgentProblem{{Code: AgentProblemProviderMissing}}, p.Of(ctx, agentOn(0, "")))
	assert.Equal(t, []AgentProblem{{Code: AgentProblemProviderGone, Provider: "old"}}, p.Of(ctx, agentOn(2, "x")))
	assert.Equal(t, []AgentProblem{{Code: AgentProblemProviderGone}}, p.Of(ctx, agentOn(9, "x")))
	assert.Equal(t, []AgentProblem{{Code: AgentProblemProviderUnauthorized, Provider: "claude"}}, p.Of(ctx, agentOn(3, "x")))
	assert.Equal(t, []AgentProblem{{Code: AgentProblemModelUnavailable, Provider: "Mistral AI", Model: "mistral-medium-2505"}},
		p.Of(ctx, agentOn(1, "mistral-medium-2505")))
	assert.Equal(t, []AgentProblem{{Code: AgentProblemNamespaceGone, NamespaceID: 8}}, p.Of(ctx, agentOn(1, "", 7, 8)))
	assert.Equal(t, []AgentProblem{{Code: AgentProblemNamespaceGone, NamespaceID: 6}}, p.Of(ctx, agentOn(1, "", 6)), "deleted, not yet purged")
}

// A provider that cannot list its models skips the check, and is asked once
// for a whole list of agents.
func TestAgentProblems_ModelListIsCachedAndAFailureIsNotAProblem(t *testing.T) {
	p, fetches := problemsFixture()
	ctx := context.Background()

	for range 5 {
		assert.Empty(t, p.Of(ctx, agentOn(4, "anything")))
	}
	assert.Equal(t, 1, *fetches, "a failure is remembered for a while")

	for range 5 {
		p.Of(ctx, agentOn(1, "mistral-large-latest"))
	}
	assert.Equal(t, 2, *fetches, "a list is fetched once")

	later := time.Now().Add(modelListTTL + time.Second)
	p.now = func() time.Time { return later }
	p.Of(ctx, agentOn(1, "mistral-large-latest"))
	assert.Equal(t, 3, *fetches, "and again once it is stale")
}

// A person who may not read the provider gets no model check, and that does
// not stop the next person's.
func TestAgentProblems_RefusedListIsNotRemembered(t *testing.T) {
	p, fetches := problemsFixture()
	refuse := true
	p.models = func(context.Context, uint64) ([]llm.Model, error) {
		*fetches++
		if refuse {
			return nil, errors.Unauthorized("not allowed to read LLM provider")
		}
		return []llm.Model{{ID: "mistral-large-latest"}}, nil
	}
	ctx := context.Background()

	assert.Empty(t, p.Of(ctx, agentOn(1, "mistral-medium-2505")))
	refuse = false
	assert.Equal(t, AgentProblemModelUnavailable, p.Of(ctx, agentOn(1, "mistral-medium-2505"))[0].Code)
	assert.Equal(t, 2, *fetches)
}

func TestAgentProblems_NilChecksNothing(t *testing.T) {
	var p *agentProblems
	assert.Nil(t, p.Of(context.Background(), agentOn(0, "")))
}
