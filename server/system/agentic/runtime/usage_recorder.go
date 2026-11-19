package runtime

import (
	"context"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/system/agentic/guard"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// UsageRecorder stores what one model call used.
type UsageRecorder interface {
	Record(ctx context.Context, u *types.LlmUsage) error
}

// chatRoomKey holds the Messaging conversation a run answers in.
type chatRoomKey struct{}

// withChatRoom is ctx answering in the Messaging conversation roomID; 0 is
// none.
func withChatRoom(ctx context.Context, roomID uint64) context.Context {
	return context.WithValue(ctx, chatRoomKey{}, roomID)
}

// chatRoomOf is the Messaging conversation ctx answers in, 0 outside one.
func chatRoomOf(ctx context.Context) uint64 {
	id, _ := ctx.Value(chatRoomKey{}).(uint64)
	return id
}

// SetUsageRecorder sets where every model call of a run is recorded.
func (r *runtime) SetUsageRecorder(u UsageRecorder) {
	r.usageRecorder = u
}

// recordCall stores one model call of the conversation. A call that cannot be
// recorded is logged; the run goes on.
func (r *runtime) recordCall(ctx context.Context, conversation *types.AiConversation, kind string, resp *LLMResponse) {
	if resp == nil {
		return
	}

	fresh := resp.Usage.InputTokens - resp.Usage.CacheReadTokens - resp.Usage.CacheWriteTokens
	if fresh < 0 {
		fresh = 0
	}

	r.storeCall(ctx, conversation, &types.LlmUsage{
		Kind:             kind,
		LlmProviderID:    resp.ProviderID,
		Model:            resp.Model,
		InputTokens:      fresh,
		CacheReadTokens:  resp.Usage.CacheReadTokens,
		CacheWriteTokens: resp.Usage.CacheWriteTokens,
		OutputTokens:     resp.Usage.OutputTokens,
	})
}

// recordGuardCall stores the model call a guard check made, if it made one.
func (r *runtime) recordGuardCall(ctx context.Context, conversation *types.AiConversation, result *guard.GuardResult) {
	if result == nil || result.Usage == nil {
		return
	}

	r.storeCall(ctx, conversation, &types.LlmUsage{
		Kind:          types.LlmUsageKindGuard,
		LlmProviderID: result.Usage.ProviderID,
		Model:         result.Usage.Model,
		InputTokens:   result.Usage.InputTokens,
		OutputTokens:  result.Usage.OutputTokens,
	})
}

func (r *runtime) storeCall(ctx context.Context, conversation *types.AiConversation, u *types.LlmUsage) {
	if r.usageRecorder == nil || conversation == nil {
		return
	}

	u.TenantID = conversation.TenantID
	u.ProjectID = conversation.ProjectID
	u.AgentID = conversation.AgentID
	u.ConversationID = conversation.ID
	u.ChatRoomID = chatRoomOf(ctx)
	u.CreatedBy = auth.GetIdentityFromContext(ctx).Identity()

	// A run cut short by its deadline still made the call it is billed for.
	if err := r.usageRecorder.Record(context.WithoutCancel(ctx), u); err != nil {
		logger.Default().Warn("model call not recorded", zap.Error(err),
			zap.Uint64("agentID", u.AgentID), zap.String("kind", u.Kind))
	}
}
