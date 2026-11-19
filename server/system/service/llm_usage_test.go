package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// usageIDs are the fixture's agents, providers and conversations; the
// in-memory store is shared between tests, so each fixture takes fresh ones.
type usageIDs struct{ builder, assistant, claude, mistral, conv uint64 }

// usageAccess grants update on the agents and providers it names.
type usageAccess struct {
	agents    map[uint64]bool
	providers map[uint64]bool
}

func (a usageAccess) CanUpdateAgent(_ context.Context, ag *types.Agent) bool {
	return a.agents[ag.ID]
}

func (a usageAccess) CanUpdateLlmProvider(_ context.Context, p *types.LlmProvider) bool {
	return a.providers[p.ID]
}

func usageFixture(t *testing.T, ac func(usageIDs) usageAccess) (*llmUsage, usageIDs) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	now := time.Date(2026, 11, 5, 12, 0, 0, 0, time.Local)
	ids := usageIDs{id.Next(), id.Next(), id.Next(), id.Next(), id.Next()}
	require.NoError(t, store.CreateAgent(ctx, s,
		&types.Agent{ID: ids.builder, Handle: fmt.Sprintf("builder_%d", ids.builder), Meta: types.AgentMeta{Short: "App Builder"}, CreatedAt: now},
		&types.Agent{ID: ids.assistant, Handle: fmt.Sprintf("assistant_%d", ids.assistant), CreatedAt: now},
	))
	require.NoError(t, store.CreateLlmProvider(ctx, s,
		&types.LlmProvider{ID: ids.claude, Handle: fmt.Sprintf("claude_%d", ids.claude), Provider: "anthropic", Meta: types.LLMProviderMeta{Short: "Claude"}, CreatedAt: now},
		&types.LlmProvider{ID: ids.mistral, Handle: fmt.Sprintf("mistral_%d", ids.mistral), Provider: "mistral", CreatedAt: now},
	))
	require.NoError(t, store.CreateAiConversation(ctx, s,
		&types.AiConversation{ID: ids.conv, AgentID: ids.builder, CreatedAt: now.Add(-time.Hour), Messages: types.AiConversationMessages{
			{Role: "context", Content: "Current date"}, {Role: "user", Content: " Build a weather tracker "},
		}},
	))

	svc := &llmUsage{ac: ac(ids), store: s, now: func() time.Time { return now }}
	for _, u := range []*types.LlmUsage{
		{AgentID: ids.builder, ConversationID: ids.conv, LlmProviderID: ids.claude, Model: "opus", Kind: types.LlmUsageKindTurn, InputTokens: 100, CacheReadTokens: 1000, CacheWriteTokens: 50, OutputTokens: 10},
		{AgentID: ids.builder, ConversationID: ids.conv, LlmProviderID: ids.claude, Model: "opus", Kind: types.LlmUsageKindTurn, InputTokens: 20, CacheReadTokens: 1100, OutputTokens: 30, CreatedAt: now.AddDate(0, 0, -3)},
		{AgentID: ids.builder, ConversationID: ids.conv, LlmProviderID: ids.mistral, Model: "guard", Kind: types.LlmUsageKindGuard, InputTokens: 7, OutputTokens: 1},
		{AgentID: ids.assistant, ConversationID: id.Next(), LlmProviderID: ids.claude, Model: "sonnet", Kind: types.LlmUsageKindTurn, InputTokens: 5, OutputTokens: 5},
	} {
		if u.CreatedAt.IsZero() {
			u.CreatedAt = now.Add(-time.Minute)
		}
		require.NoError(t, svc.Record(ctx, u))
	}

	return svc, ids
}

func TestTokenUsage_AgentSumsItsCalls(t *testing.T) {
	svc, ids := usageFixture(t, func(ids usageIDs) usageAccess { return usageAccess{agents: map[uint64]bool{ids.builder: true}} })

	got, err := svc.ForAgent(context.Background(), ids.builder, StatisticsRequest{Bucket: types.SystemStatsBucketDay})
	require.NoError(t, err)

	require.Equal(t, types.LlmUsageTotals{Calls: 3, InputTokens: 127, CacheReadTokens: 2100, CacheWriteTokens: 50, OutputTokens: 41}, got.Totals)

	var series uint
	for i := range got.Range.Buckets {
		series += got.Series.InputTokens[i] + got.Series.CacheReadTokens[i] + got.Series.CacheWriteTokens[i] + got.Series.OutputTokens[i]
	}
	require.Equal(t, got.Totals.Tokens(), series, "the series sums to the totals")

	require.Len(t, got.ByModel, 2)
	require.Equal(t, "opus", got.ByModel[0].Model, "costliest first")
	require.Equal(t, "Claude", got.ByModel[0].Provider)

	require.Len(t, got.ByConversation, 1)
	require.Equal(t, "Build a weather tracker", got.ByConversation[0].FirstMessage)
	require.Equal(t, uint(3), got.ByConversation[0].Calls)
}

func TestTokenUsage_ProviderSumsByAgent(t *testing.T) {
	svc, ids := usageFixture(t, func(ids usageIDs) usageAccess { return usageAccess{providers: map[uint64]bool{ids.claude: true}} })

	got, err := svc.ForProvider(context.Background(), ids.claude, StatisticsRequest{})
	require.NoError(t, err)
	require.Equal(t, uint(3), got.Totals.Calls)
	require.Len(t, got.ByAgent, 2)
	require.Equal(t, "App Builder", got.ByAgent[0].Name)
	require.Equal(t, fmt.Sprintf("assistant_%d", ids.assistant), got.ByAgent[1].Name, "the handle when there is no name")
}

// Usage is shown to those who can update the agent or provider; reading it is
// not enough, and the list totals leave out providers the caller cannot update.
func TestTokenUsage_NeedsTheRightToUpdate(t *testing.T) {
	svc, ids := usageFixture(t, func(ids usageIDs) usageAccess { return usageAccess{providers: map[uint64]bool{ids.mistral: true}} })
	ctx := context.Background()

	_, err := svc.ForAgent(ctx, ids.builder, StatisticsRequest{})
	require.True(t, errors.IsUnauthorized(err), "agent: %v", err)

	_, err = svc.ForProvider(ctx, ids.claude, StatisticsRequest{})
	require.True(t, errors.IsUnauthorized(err), "provider: %v", err)

	totals, err := svc.ProviderTotals(ctx, StatisticsRequest{})
	require.NoError(t, err)
	var mistral []TokenUsageProviderTotal
	for _, p := range totals.Providers {
		require.NotEqual(t, ids.claude, p.LlmProviderID, "a provider the caller cannot update is left out")
		if p.LlmProviderID == ids.mistral {
			mistral = append(mistral, p)
		}
	}
	require.Len(t, mistral, 1)
	require.Equal(t, uint(1), mistral[0].Calls)
}

// TL;DR: a run that answered in Messaging, whose AI conversation is deleted
// afterwards, is listed as a Messaging run from its own calls: when it started
// and for whom. Its room is named, with its ID, only to someone in that room;
// to anyone else it is a Messaging run and nothing more. An ordinary
// conversation is listed as before.
// Example: Ana asked in Launch and in a private conversation with Bor; both
// runs' conversations are gone. Ana sees Launch by name and the private
// conversation by kind, both with their IDs; Cene, in neither, sees two
// Messaging runs with no name and no ID. The weather tracker conversation
// reads the same to both.
func TestTokenUsage_MessagingRunNamesItsRoomToItsMembers(t *testing.T) {
	svc, ids := usageFixture(t, func(ids usageIDs) usageAccess { return usageAccess{agents: map[uint64]bool{ids.builder: true}} })
	ctx := context.Background()
	now := svc.now()
	ana, bor, cene := id.Next(), id.Next(), id.Next()
	require.NoError(t, store.CreateUser(ctx, svc.store,
		&types.User{ID: ana, Email: fmt.Sprintf("ana_%d@example.test", ana), Name: "Ana", CreatedAt: now},
	))

	launch := &types.ChatRoom{ID: id.Next(), Kind: types.ChatRoomKindRoom, Name: "Launch", CreatedAt: now}
	direct := &types.ChatRoom{ID: id.Next(), Kind: types.ChatRoomKindDirect, Name: "ana-bor", DirectKey: fmt.Sprintf("%d:%d", ana, bor), CreatedAt: now}
	require.NoError(t, store.CreateChatRoom(ctx, svc.store, launch, direct))
	require.NoError(t, store.CreateChatMember(ctx, svc.store,
		&types.ChatMember{RoomID: launch.ID, UserID: ana, CreatedAt: now},
		&types.ChatMember{RoomID: direct.ID, UserID: ana, CreatedAt: now},
		&types.ChatMember{RoomID: direct.ID, UserID: bor, CreatedAt: now},
	))

	inLaunch, inDirect := id.Next(), id.Next()
	asked := now.Add(-2 * time.Hour)
	for _, u := range []*types.LlmUsage{
		{AgentID: ids.builder, ConversationID: inLaunch, ChatRoomID: launch.ID, LlmProviderID: ids.claude, Model: "opus", Kind: types.LlmUsageKindTurn, InputTokens: 5000, CreatedAt: asked, CreatedBy: ana},
		{AgentID: ids.builder, ConversationID: inDirect, ChatRoomID: direct.ID, LlmProviderID: ids.claude, Model: "opus", Kind: types.LlmUsageKindTurn, InputTokens: 4000, CreatedAt: asked, CreatedBy: ana},
	} {
		require.NoError(t, svc.Record(ctx, u))
	}

	byConv := func(userID uint64) map[uint64]TokenUsageConversation {
		got, err := svc.ForAgent(a.SetIdentityToContext(ctx, a.Authenticated(userID)), ids.builder, StatisticsRequest{})
		require.NoError(t, err)
		out := map[uint64]TokenUsageConversation{}
		for _, row := range got.ByConversation {
			out[row.ConversationID] = row
		}
		require.Len(t, out, 3)
		return out
	}

	member := byConv(ana)
	require.True(t, member[inLaunch].Messaging)
	require.Equal(t, launch.ID, member[inLaunch].ChatRoomID)
	require.Equal(t, "Launch", member[inLaunch].ChatRoom)
	require.Equal(t, types.ChatRoomKindRoom, member[inLaunch].ChatRoomKind)
	require.Equal(t, ana, member[inLaunch].UserID)
	require.Equal(t, "Ana", member[inLaunch].User)
	require.True(t, asked.Equal(member[inLaunch].StartedAt), "started when its first call was made")

	require.True(t, member[inDirect].Messaging)
	require.Equal(t, direct.ID, member[inDirect].ChatRoomID)
	require.Empty(t, member[inDirect].ChatRoom, "a private conversation has no name to show")
	require.Equal(t, types.ChatRoomKindDirect, member[inDirect].ChatRoomKind)

	outsider := byConv(cene)
	for _, conv := range []uint64{inLaunch, inDirect} {
		row := outsider[conv]
		require.True(t, row.Messaging)
		require.Zero(t, row.ChatRoomID, "the room is not named to someone outside it")
		require.Empty(t, row.ChatRoom)
		require.Empty(t, row.ChatRoomKind)
		require.Equal(t, ana, row.UserID)
	}

	for _, rows := range []map[uint64]TokenUsageConversation{member, outsider} {
		weather := rows[ids.conv]
		require.False(t, weather.Messaging)
		require.Zero(t, weather.ChatRoomID)
		require.Equal(t, "Build a weather tracker", weather.FirstMessage)
	}
}
