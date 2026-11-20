package rest

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/rest/request"
)

// TL;DR: `mine` lists the conversations the person asking started; without it
// the list is the agent's whole history.
func TestAiConversation_ListMine(t *testing.T) {
	ctrl := &AiConversation{}
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(101))

	f, err := ctrl.makeFilter(ctx, &request.AiConversationList{AgentID: 7, Mine: true})
	require.NoError(t, err)
	require.Equal(t, uint64(101), f.CreatedBy)

	f, err = ctrl.makeFilter(ctx, &request.AiConversationList{AgentID: 7})
	require.NoError(t, err)
	require.Zero(t, f.CreatedBy)

	_, err = ctrl.makeFilter(context.Background(), &request.AiConversationList{Mine: true})
	require.Error(t, err, "nobody signed in has no conversations of their own")
}
