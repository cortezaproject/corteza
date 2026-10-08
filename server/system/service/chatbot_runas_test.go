package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
)

// impersonating answers impersonate checks for the users it lists
type impersonating struct {
	permissiveChatbotAccess
	may map[uint64]bool
}

func (i impersonating) CanImpersonateUser(_ context.Context, u *types.User) bool { return i.may[u.ID] }

// A widget visitor's conversation runs as its scenario's runAs user, so only
// someone who may impersonate that user may point a scenario at them, or
// change one that already runs as them. Example: a project builder set runAs
// to the super-admin, granted the agent a user-list tool, and an anonymous
// visitor listed every user's email.
func TestChatbotScenarioRunAs(t *testing.T) {
	const (
		me    = uint64(10)
		admin = uint64(20)
		mine  = uint64(30)
	)

	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(me))
	svc := &chatbot{ac: impersonating{may: map[uint64]bool{mine: true}}}
	scenario := func(runAs, agentID uint64) types.ChatbotScenarios {
		return types.ChatbotScenarios{{ID: "chat", Type: "conversation", AgentID: agentID, RunAs: runAs}}
	}

	require.NoError(t, svc.checkScenarioRunAs(ctx, scenario(0, 1), nil), "nobody")
	require.NoError(t, svc.checkScenarioRunAs(ctx, scenario(me, 1), nil), "the caller")
	require.NoError(t, svc.checkScenarioRunAs(ctx, scenario(mine, 1), nil), "someone the caller may impersonate")
	require.Error(t, svc.checkScenarioRunAs(ctx, scenario(admin, 1), nil), "anybody else")

	require.NoError(t, svc.checkScenarioRunAs(ctx, scenario(admin, 1), scenario(admin, 1)), "an unchanged scenario")
	require.Error(t, svc.checkScenarioRunAs(ctx, scenario(admin, 2), scenario(admin, 1)), "a new agent under someone else")

	require.Error(t, (&chatbot{ac: permissiveChatbotAccess{}}).checkScenarioRunAs(ctx, scenario(admin, 1), nil), "no impersonate check at all")
}
