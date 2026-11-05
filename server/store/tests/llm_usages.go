package tests

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testLlmUsages(t *testing.T, s store.LlmUsages) {
	var (
		ctx      = context.Background()
		req      = require.New(t)
		agent    = id.Next()
		other    = id.Next()
		provider = id.Next()
		guard    = id.Next()
		convA    = id.Next()
		convB    = id.Next()
		day1     = time.Date(2026, 10, 1, 10, 0, 0, 0, time.Local)
		day2     = day1.AddDate(0, 0, 1)
	)

	call := func(at time.Time, ag, prov, conv uint64, model string, in, read, write, out int) *types.LlmUsage {
		return &types.LlmUsage{
			ID: id.Next(), AgentID: ag, LlmProviderID: prov, ConversationID: conv, Model: model, Kind: types.LlmUsageKindTurn,
			InputTokens: in, CacheReadTokens: read, CacheWriteTokens: write, OutputTokens: out, CreatedAt: at,
		}
	}

	req.NoError(s.TruncateLlmUsages(ctx))
	req.NoError(s.CreateLlmUsage(ctx,
		call(day1, agent, provider, convA, "opus", 100, 1000, 50, 10),
		call(day1.Add(time.Hour), agent, provider, convA, "opus", 20, 1100, 0, 30),
		call(day2, agent, provider, convB, "sonnet", 300, 0, 400, 5),
		call(day2, agent, guard, convB, "guard", 7, 0, 0, 1),
		// another agent on the same provider, and a call outside the range
		call(day2, other, provider, id.Next(), "opus", 1, 1, 1, 1),
		call(day1.AddDate(0, 0, -10), agent, provider, convA, "opus", 9999, 0, 0, 0),
	))

	rng := types.LlmUsageSumFilter{From: day1.Add(-time.Hour), To: day2.Add(time.Hour)}

	t.Run("totals", func(t *testing.T) {
		f := rng
		f.AgentID = agent
		got, err := s.SumLlmUsage(ctx, f)
		req.NoError(err)
		req.Len(got, 1)
		req.Equal(types.LlmUsageTotals{Calls: 4, InputTokens: 427, CacheReadTokens: 2100, CacheWriteTokens: 450, OutputTokens: 46}, got[0].LlmUsageTotals)
	})

	t.Run("by day", func(t *testing.T) {
		f := rng
		f.AgentID = agent
		f.By = []string{types.LlmUsageByDay}
		got, err := s.SumLlmUsage(ctx, f)
		req.NoError(err)
		sort.Slice(got, func(i, j int) bool { return got[i].Day < got[j].Day })
		req.Len(got, 2)
		req.Equal(day1.Format("2006-01-02"), got[0].Day)
		req.Equal(uint(2), got[0].Calls)
		req.Equal(uint(120), got[0].InputTokens)
		req.Equal(uint(307), got[1].InputTokens)
	})

	t.Run("by provider and model", func(t *testing.T) {
		f := rng
		f.AgentID = agent
		f.By = []string{types.LlmUsageByProvider, types.LlmUsageByModel}
		got, err := s.SumLlmUsage(ctx, f)
		req.NoError(err)
		byModel := map[string]types.LlmUsageSum{}
		for _, g := range got {
			byModel[g.Model] = g
		}
		req.Len(byModel, 3)
		req.Equal(provider, byModel["opus"].LlmProviderID)
		req.Equal(uint(2100), byModel["opus"].CacheReadTokens)
		req.Equal(guard, byModel["guard"].LlmProviderID)
	})

	t.Run("by conversation", func(t *testing.T) {
		f := rng
		f.AgentID = agent
		f.By = []string{types.LlmUsageByConversation}
		got, err := s.SumLlmUsage(ctx, f)
		req.NoError(err)
		byConv := map[uint64]uint{}
		for _, g := range got {
			byConv[g.ConversationID] = g.Calls
		}
		req.Equal(map[uint64]uint{convA: 2, convB: 2}, byConv)
	})

	t.Run("provider scope by agent", func(t *testing.T) {
		f := rng
		f.LlmProviderID = provider
		f.By = []string{types.LlmUsageByAgent}
		got, err := s.SumLlmUsage(ctx, f)
		req.NoError(err)
		byAgent := map[uint64]uint{}
		for _, g := range got {
			byAgent[g.AgentID] = g.Calls
		}
		req.Equal(map[uint64]uint{agent: 3, other: 1}, byAgent)
	})

	t.Run("limited to providers", func(t *testing.T) {
		f := rng
		f.LlmProviderIDs = []uint64{guard}
		f.By = []string{types.LlmUsageByProvider}
		got, err := s.SumLlmUsage(ctx, f)
		req.NoError(err)
		req.Len(got, 1)
		req.Equal(guard, got[0].LlmProviderID)
	})

	t.Run("empty range", func(t *testing.T) {
		f := rng
		f.AgentID = id.Next()
		got, err := s.SumLlmUsage(ctx, f)
		req.NoError(err)
		req.Empty(got)
	})
}
