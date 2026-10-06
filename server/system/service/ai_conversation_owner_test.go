package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
)

// startOnlyAccess may start conversations and nothing else: an end-user role
// given "use" on an agent.
type startOnlyAccess struct{}

func (startOnlyAccess) CanCreateAiConversation(context.Context) bool  { return true }
func (startOnlyAccess) CanSearchAiConversations(context.Context) bool { return false }
func (startOnlyAccess) CanReadAiConversation(context.Context, *types.AiConversation) bool {
	return false
}
func (startOnlyAccess) CanUpdateAiConversation(context.Context, *types.AiConversation) bool {
	return false
}
func (startOnlyAccess) CanDeleteAiConversation(context.Context, *types.AiConversation) bool {
	return false
}

// TL;DR: a conversation is its starter's — they read, continue and list it,
// nobody else without the permission does.
// Example: an applicant allowed to start conversations with the help agent
// could not read the one they had just started, so every answer failed with
// "conversation not found"; a conversation did not even record who started it.
func TestAiConversation_StarterHoldsIt(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: startOnlyAccess{}}

	as := func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }
	vesna, tina := as(101), as(102)

	conv, err := svc.Create(vesna, &types.AiConversation{AgentID: 7})
	require.NoError(t, err)
	require.Equal(t, uint64(101), conv.CreatedBy, "the starter is recorded")

	t.Run("the starter reads and continues it", func(t *testing.T) {
		got, err := svc.FindByID(vesna, conv.ID)
		require.NoError(t, err)
		got.Messages = types.AiConversationMessages{{Role: "user", Content: "When does the round close?"}}
		_, err = svc.Update(vesna, got)
		require.NoError(t, err)
	})

	t.Run("someone else cannot read or continue it", func(t *testing.T) {
		_, err := svc.FindByID(tina, conv.ID)
		require.Error(t, err)
		_, err = svc.Update(tina, &types.AiConversation{ID: conv.ID})
		require.Error(t, err)
	})

	t.Run("a missing conversation reads as not allowed to a stranger", func(t *testing.T) {
		_, err := svc.FindByID(tina, nextID())
		require.Error(t, err)
	})

	t.Run("without search, each lists only their own", func(t *testing.T) {
		_, err := svc.Create(tina, &types.AiConversation{AgentID: 7})
		require.NoError(t, err)

		mine, _, err := svc.Search(vesna, types.AiConversationFilter{})
		require.NoError(t, err)
		require.Len(t, mine, 1)
		require.Equal(t, conv.ID, mine[0].ID)
	})
}
