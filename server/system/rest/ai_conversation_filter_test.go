package rest

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/types"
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

// TL;DR: startedBy names one person, or the public chat's visitors as
// "website"; it does not combine with mine.
func TestAiConversation_ListStartedBy(t *testing.T) {
	auth.SetSystemUsers(
		types.UserSet{{ID: 9, Handle: auth.ServiceUserHandle}},
		types.RoleSet{{ID: 1, Handle: auth.BypassRoleHandle}},
	)
	ctrl := &AiConversation{}
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(101))

	f, err := ctrl.makeFilter(ctx, &request.AiConversationList{StartedBy: "202"})
	require.NoError(t, err)
	require.Equal(t, uint64(202), f.CreatedBy)

	f, err = ctrl.makeFilter(ctx, &request.AiConversationList{StartedBy: "website"})
	require.NoError(t, err)
	require.Equal(t, uint64(9), f.CreatedBy)

	_, err = ctrl.makeFilter(ctx, &request.AiConversationList{StartedBy: "someone"})
	require.Error(t, err)

	_, err = ctrl.makeFilter(ctx, &request.AiConversationList{StartedBy: "202", Mine: true})
	require.Error(t, err)
}

// TL;DR: a page of conversations says which starter is the public chat's, so
// its rows read as website visitors without another call.
func TestAiConversation_ListNamesWebsiteStarter(t *testing.T) {
	auth.SetSystemUsers(
		types.UserSet{{ID: 9, Handle: auth.ServiceUserHandle}},
		types.RoleSet{{ID: 1, Handle: auth.BypassRoleHandle}},
	)
	ctrl := &AiConversation{}

	page, err := ctrl.makeFilterPayload(context.Background(), types.AiConversationSet{{ID: 1, CreatedBy: 9}}, types.AiConversationFilter{}, nil)
	require.NoError(t, err)
	require.Equal(t, "9", page.WebsiteUserID)
}
