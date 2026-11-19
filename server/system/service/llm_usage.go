package service

import (
	"context"
	"sort"
	"strings"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	llmUsage struct {
		ac    llmUsageAccessControl
		store store.Storer
		now   func() time.Time
	}

	llmUsageAccessControl interface {
		CanUpdateAgent(context.Context, *types.Agent) bool
		CanUpdateLlmProvider(context.Context, *types.LlmProvider) bool
	}

	// TokenUsage is what an agent's or a provider's model calls used over a
	// range: totals, a series per token kind, and the calls broken down by
	// model and by conversation (an agent) or agent (a provider).
	TokenUsage struct {
		Range          types.SystemStatsRangeInfo `json:"range"`
		Totals         types.LlmUsageTotals       `json:"totals"`
		Series         TokenUsageSeries           `json:"series"`
		ByModel        []TokenUsageModel          `json:"byModel"`
		ByConversation []TokenUsageConversation   `json:"byConversation,omitempty"`
		ByAgent        []TokenUsageAgent          `json:"byAgent,omitempty"`
	}

	// TokenUsageSeries holds one value per bucket of the range, per kind.
	TokenUsageSeries struct {
		InputTokens      []uint `json:"inputTokens"`
		CacheReadTokens  []uint `json:"cacheReadTokens"`
		CacheWriteTokens []uint `json:"cacheWriteTokens"`
		OutputTokens     []uint `json:"outputTokens"`
	}

	TokenUsageModel struct {
		LlmProviderID uint64 `json:"llmProviderID,string"`
		Provider      string `json:"provider"`
		Model         string `json:"model"`
		types.LlmUsageTotals
	}

	TokenUsageConversation struct {
		ConversationID uint64    `json:"conversationID,string"`
		FirstMessage   string    `json:"firstMessage"`
		StartedAt      time.Time `json:"startedAt"`
		UserID         uint64    `json:"userID,string"`
		User           string    `json:"user"`
		// Messaging: the run answered in a Messaging conversation, which
		// keeps no AI conversation behind.
		Messaging bool `json:"messaging,omitempty"`
		// ChatRoomID, ChatRoom and ChatRoomKind are that Messaging
		// conversation, for a caller who is in it: its ID, its name (empty for
		// a private conversation) and its kind, "room" or "direct".
		ChatRoomID   uint64 `json:"chatRoomID,string,omitempty"`
		ChatRoom     string `json:"chatRoom,omitempty"`
		ChatRoomKind string `json:"chatRoomKind,omitempty"`
		types.LlmUsageTotals
	}

	TokenUsageAgent struct {
		AgentID   uint64 `json:"agentID,string"`
		ProjectID uint64 `json:"projectID,string"`
		Name      string `json:"name"`
		types.LlmUsageTotals
	}

	// TokenUsageProviderTotals is each provider's totals over a range, for
	// the providers the caller can update.
	TokenUsageProviderTotals struct {
		Range     types.SystemStatsRangeInfo `json:"range"`
		Providers []TokenUsageProviderTotal  `json:"providers"`
	}

	TokenUsageProviderTotal struct {
		LlmProviderID uint64 `json:"llmProviderID,string"`
		types.LlmUsageTotals
	}
)

// tokenUsageConversationLimit caps the conversations an agent's usage lists,
// costliest first.
const tokenUsageConversationLimit = 25

func LlmUsage() *llmUsage {
	return &llmUsage{
		ac:    DefaultAccessControl,
		store: DefaultStore,
		now:   time.Now,
	}
}

// Record stores one model call.
func (svc *llmUsage) Record(ctx context.Context, u *types.LlmUsage) error {
	if u.ID == 0 {
		u.ID = id.Next()
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = svc.now()
	}
	return store.CreateLlmUsage(ctx, svc.store, u)
}

// ForAgent is the agent's usage; it takes the right to update the agent.
func (svc *llmUsage) ForAgent(ctx context.Context, agentID uint64, req StatisticsRequest) (*TokenUsage, error) {
	ag, err := store.LookupAgentByID(ctx, svc.store, agentID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanUpdateAgent(ctx, ag) {
		return nil, errors.Unauthorized("not allowed to read this agent's token usage")
	}

	out, err := svc.summary(ctx, types.LlmUsageSumFilter{AgentID: agentID}, req)
	if err != nil {
		return nil, err
	}

	sums, err := svc.sum(ctx, types.LlmUsageSumFilter{AgentID: agentID, By: []string{types.LlmUsageByConversation}}, out.Range)
	if err != nil {
		return nil, err
	}
	sortByTokens(sums)
	if len(sums) > tokenUsageConversationLimit {
		sums = sums[:tokenUsageConversationLimit]
	}

	users := map[uint64]string{}
	caller := a.GetIdentityFromContext(ctx).Identity()
	out.ByConversation = make([]TokenUsageConversation, 0, len(sums))
	for _, s := range sums {
		row := TokenUsageConversation{ConversationID: s.ConversationID, LlmUsageTotals: s.LlmUsageTotals}
		if c, err := store.LookupAiConversationByID(ctx, svc.store, s.ConversationID); err == nil {
			row.FirstMessage = firstUserMessage(c.Messages)
			row.StartedAt = c.CreatedAt
			row.UserID = c.CreatedBy
			row.User = svc.userName(ctx, users, c.CreatedBy)
		} else {
			svc.messagingRun(ctx, &row, users, caller)
		}
		out.ByConversation = append(out.ByConversation, row)
	}

	return out, nil
}

// ForProvider is the usage of every call made through the provider; it takes
// the right to update the provider.
func (svc *llmUsage) ForProvider(ctx context.Context, providerID uint64, req StatisticsRequest) (*TokenUsage, error) {
	p, err := store.LookupLlmProviderByID(ctx, svc.store, providerID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanUpdateLlmProvider(ctx, p) {
		return nil, errors.Unauthorized("not allowed to read this LLM provider's token usage")
	}

	out, err := svc.summary(ctx, types.LlmUsageSumFilter{LlmProviderID: providerID}, req)
	if err != nil {
		return nil, err
	}

	sums, err := svc.sum(ctx, types.LlmUsageSumFilter{LlmProviderID: providerID, By: []string{types.LlmUsageByAgent}}, out.Range)
	if err != nil {
		return nil, err
	}
	sortByTokens(sums)

	out.ByAgent = make([]TokenUsageAgent, 0, len(sums))
	for _, s := range sums {
		row := TokenUsageAgent{AgentID: s.AgentID, LlmUsageTotals: s.LlmUsageTotals}
		if ag, err := store.LookupAgentByID(ctx, svc.store, s.AgentID); err == nil {
			row.ProjectID = ag.ProjectID
			row.Name = ag.Meta.Short
			if row.Name == "" {
				row.Name = ag.Handle
			}
		}
		out.ByAgent = append(out.ByAgent, row)
	}

	return out, nil
}

// ProviderTotals is each provider's totals, for the providers the caller can
// update; the others are left out.
func (svc *llmUsage) ProviderTotals(ctx context.Context, req StatisticsRequest) (*TokenUsageProviderTotals, error) {
	r, bucket, err := statsResolveRange(req, svc.now())
	if err != nil {
		return nil, err
	}

	out := &TokenUsageProviderTotals{
		Range:     types.SystemStatsRangeInfo{From: r.From, To: r.To, Bucket: bucket, Buckets: []string{}},
		Providers: []TokenUsageProviderTotal{},
	}

	set, _, err := store.SearchLlmProviders(ctx, svc.store, types.LlmProviderFilter{})
	if err != nil {
		return nil, err
	}

	allowed := make([]uint64, 0, len(set))
	for _, p := range set {
		if svc.ac.CanUpdateLlmProvider(ctx, p) {
			allowed = append(allowed, p.ID)
		}
	}
	if len(allowed) == 0 {
		return out, nil
	}

	sums, err := svc.sum(ctx, types.LlmUsageSumFilter{LlmProviderIDs: allowed, By: []string{types.LlmUsageByProvider}}, out.Range)
	if err != nil {
		return nil, err
	}
	for _, s := range sums {
		out.Providers = append(out.Providers, TokenUsageProviderTotal{LlmProviderID: s.LlmProviderID, LlmUsageTotals: s.LlmUsageTotals})
	}

	return out, nil
}

// summary fills the range, totals, series and by-model breakdown for a scope.
func (svc *llmUsage) summary(ctx context.Context, scope types.LlmUsageSumFilter, req StatisticsRequest) (*TokenUsage, error) {
	r, bucket, err := statsResolveRange(req, svc.now())
	if err != nil {
		return nil, err
	}

	buckets := statsBuckets(r, bucket)
	out := &TokenUsage{
		Range:   types.SystemStatsRangeInfo{From: r.From, To: r.To, Bucket: bucket, Buckets: buckets.labels},
		ByModel: []TokenUsageModel{},
	}

	daily := scope
	daily.By = []string{types.LlmUsageByDay}
	days, err := svc.sum(ctx, daily, out.Range)
	if err != nil {
		return nil, err
	}

	rows := make([]types.SystemStatsDaily, 0, len(days)*4)
	for _, d := range days {
		out.Totals.Add(d.LlmUsageTotals)
		rows = append(rows,
			types.SystemStatsDaily{Day: d.Day, Key: "input", Count: d.InputTokens},
			types.SystemStatsDaily{Day: d.Day, Key: "cacheRead", Count: d.CacheReadTokens},
			types.SystemStatsDaily{Day: d.Day, Key: "cacheWrite", Count: d.CacheWriteTokens},
			types.SystemStatsDaily{Day: d.Day, Key: "output", Count: d.OutputTokens},
		)
	}

	rolled := buckets.roll(rows)
	out.Series = TokenUsageSeries{
		InputTokens:      buckets.orEmpty(rolled["input"]),
		CacheReadTokens:  buckets.orEmpty(rolled["cacheRead"]),
		CacheWriteTokens: buckets.orEmpty(rolled["cacheWrite"]),
		OutputTokens:     buckets.orEmpty(rolled["output"]),
	}

	byModel := scope
	byModel.By = []string{types.LlmUsageByProvider, types.LlmUsageByModel}
	models, err := svc.sum(ctx, byModel, out.Range)
	if err != nil {
		return nil, err
	}
	sortByTokens(models)

	names := map[uint64]string{}
	for _, m := range models {
		name, ok := names[m.LlmProviderID]
		if !ok {
			if p, err := store.LookupLlmProviderByID(ctx, svc.store, m.LlmProviderID); err == nil {
				name = p.Meta.Short
			}
			names[m.LlmProviderID] = name
		}
		out.ByModel = append(out.ByModel, TokenUsageModel{LlmProviderID: m.LlmProviderID, Provider: name, Model: m.Model, LlmUsageTotals: m.LlmUsageTotals})
	}

	return out, nil
}

// messagingRun fills row, whose AI conversation is gone, from one of its
// calls when that call was made in a Messaging conversation. The conversation
// itself is named only to a caller in it: to anyone else it reads as one that
// does not exist.
func (svc *llmUsage) messagingRun(ctx context.Context, row *TokenUsageConversation, users map[uint64]string, caller uint64) {
	if row.ConversationID == 0 {
		return
	}
	calls, _, err := store.SearchLlmUsages(ctx, svc.store, types.LlmUsageFilter{
		ConversationID: row.ConversationID,
		Paging:         filter.Paging{Limit: 1},
	})
	if err != nil || len(calls) == 0 || calls[0].ChatRoomID == 0 {
		return
	}

	call := calls[0]
	row.Messaging = true
	row.StartedAt = call.CreatedAt
	row.UserID = call.CreatedBy
	row.User = svc.userName(ctx, users, call.CreatedBy)

	if room, _, err := chatMemberOf(ctx, svc.store, call.ChatRoomID, caller); err == nil {
		row.ChatRoomID = room.ID
		row.ChatRoomKind = room.Kind
		if room.Kind != types.ChatRoomKindDirect {
			row.ChatRoom = room.Name
		}
	}
}

func (svc *llmUsage) sum(ctx context.Context, f types.LlmUsageSumFilter, r types.SystemStatsRangeInfo) ([]types.LlmUsageSum, error) {
	f.From, f.To = r.From, r.To
	return store.SumLlmUsage(ctx, svc.store, f)
}

func (svc *llmUsage) userName(ctx context.Context, seen map[uint64]string, userID uint64) string {
	if userID == 0 {
		return ""
	}
	if name, ok := seen[userID]; ok {
		return name
	}
	name := ""
	if u, err := store.LookupUserByID(ctx, svc.store, userID); err == nil {
		name = u.Name
		if name == "" {
			name = u.Email
		}
	}
	seen[userID] = name
	return name
}

func sortByTokens(ss []types.LlmUsageSum) {
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].Tokens() > ss[j].Tokens() })
}

// firstUserMessage is what the conversation was opened with.
func firstUserMessage(mm types.AiConversationMessages) string {
	for _, m := range mm {
		if m.Role == "user" {
			return strings.TrimSpace(m.Content)
		}
	}
	return ""
}
