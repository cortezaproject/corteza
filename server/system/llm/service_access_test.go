package llm

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type searchAccess struct{ search, builds bool }

func (searchAccess) CanCreateLlmProvider(context.Context) bool                        { return false }
func (a searchAccess) CanSearchLlmProviders(context.Context) bool                     { return a.search }
func (a searchAccess) CanBuildInSomeProject(context.Context) bool                     { return a.builds }
func (searchAccess) CanReadLlmProvider(context.Context, *sysTypes.LlmProvider) bool   { return false }
func (searchAccess) CanUpdateLlmProvider(context.Context, *sysTypes.LlmProvider) bool { return false }
func (searchAccess) CanDeleteLlmProvider(context.Context, *sysTypes.LlmProvider) bool { return false }

// TL;DR: whoever builds in a project lists the LLM providers, to pick a model.
// Example: a builder created an agent, could not list providers to choose its
// model ("failed: not allowed to search LLM providers"), and guessed one.
func TestSearch_BuildersListProviders(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	for _, tc := range []struct {
		name string
		ac   searchAccess
		ok   bool
	}{
		{"with search", searchAccess{search: true}, true},
		{"a builder", searchAccess{builds: true}, true},
		{"neither", searchAccess{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := (&Service{store: s, ac: tc.ac}).Search(ctx, sysTypes.LlmProviderFilter{})
			if tc.ok {
				require.NoError(t, err)
				return
			}
			require.True(t, errors.IsUnauthorized(err), "a refusal reads as forbidden, not as a failure")
		})
	}
}
