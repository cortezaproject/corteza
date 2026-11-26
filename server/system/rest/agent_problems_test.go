package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixedProblems says agent 2 has lost its namespace and nothing else.
type fixedProblems struct{}

func (fixedProblems) Of(_ context.Context, a *types.Agent) []service.AgentProblem {
	if a.ID == 2 {
		return []service.AgentProblem{{Code: service.AgentProblemNamespaceGone, NamespaceID: 8}}
	}
	return nil
}

// An agent's read and its row in a list both carry what keeps it from running.
func TestAgentPayloadCarriesProblems(t *testing.T) {
	ctx := context.Background()
	ctrl := &Agent{ac: setupAccess{}, problems: fixedProblems{}}

	p, err := ctrl.makePayload(ctx, &types.Agent{ID: 2}, nil)
	require.NoError(t, err)
	assert.Equal(t, []service.AgentProblem{{Code: service.AgentProblemNamespaceGone, NamespaceID: 8}}, p.Problems)

	out, err := ctrl.makeFilterPayload(ctx, types.AgentSet{{ID: 1}, {ID: 2}}, types.AgentFilter{}, nil)
	require.NoError(t, err)
	assert.Empty(t, out.Set[0].Problems)
	assert.Len(t, out.Set[1].Problems, 1)
}
