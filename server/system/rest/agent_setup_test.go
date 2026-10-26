package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func countingProviders(n int, asked *int) func(context.Context) (int, error) {
	return func(context.Context) (int, error) {
		*asked++
		return n, nil
	}
}

// An agent naming no provider says what it lacks, coded as its run would
// fail, and whether the person reading can set it up; one naming a provider
// says nothing.
func TestAgentPayloadNamesTheMissingSetup(t *testing.T) {
	ctx := context.Background()
	unset := &types.Agent{ID: 1}
	set := &types.Agent{ID: 2}
	set.Execution.Model.LLMProviderID = 7

	var asked int
	admin := &Agent{ac: setupAccess{providers: true, agents: true}, chatProviders: countingProviders(0, &asked)}
	p, err := admin.makePayload(ctx, unset, nil)
	require.NoError(t, err)
	assert.Equal(t, &agentSetup{Code: "no_provider", CanFix: true}, p.Setup)

	member := &Agent{ac: setupAccess{}, chatProviders: countingProviders(2, &asked)}
	p, err = member.makePayload(ctx, unset, nil)
	require.NoError(t, err)
	assert.Equal(t, &agentSetup{Code: "provider_not_chosen", CanFix: false}, p.Setup)

	p, err = member.makePayload(ctx, set, nil)
	require.NoError(t, err)
	assert.Nil(t, p.Setup)
}

// A list counts the providers once, however many agents name none.
func TestAgentListCountsProvidersOnce(t *testing.T) {
	var asked int
	ctrl := &Agent{ac: setupAccess{providers: true}, chatProviders: countingProviders(0, &asked)}
	named := &types.Agent{ID: 3}
	named.Execution.Model.LLMProviderID = 7

	out, err := ctrl.makeFilterPayload(context.Background(), types.AgentSet{{ID: 1}, {ID: 2}, named}, types.AgentFilter{}, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, asked)
	assert.Equal(t, "no_provider", out.Set[0].Setup.Code)
	assert.Equal(t, "no_provider", out.Set[1].Setup.Code)
	assert.Nil(t, out.Set[2].Setup)
}
