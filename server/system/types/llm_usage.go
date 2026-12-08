package types

import (
	"time"

	"github.com/crusttech/human/server/pkg/filter"
)

// What a model call was for.
const (
	LlmUsageKindTurn       = "turn"
	LlmUsageKindCompaction = "compaction"
	LlmUsageKindGuard      = "guard"
	LlmUsageKindTitle      = "title"
	// The Service Desk's triage advisor recommending how to work a request.
	LlmUsageKindTriage = "triage"
	// An agent's provider transcribing a scanned page or a picture sent to it.
	LlmUsageKindTranscription = "transcription"
)

// The columns token sums can be grouped by.
const (
	LlmUsageByDay          = "day"
	LlmUsageByProvider     = "provider"
	LlmUsageByModel        = "model"
	LlmUsageByAgent        = "agent"
	LlmUsageByConversation = "conversation"
)

type (
	LlmUsageFilter struct {
		AgentID        uint64 `json:"agentID,string,omitempty"`
		LlmProviderID  uint64 `json:"llmProviderID,string,omitempty"`
		ConversationID uint64 `json:"conversationID,string,omitempty"`

		filter.Sorting
		filter.Paging
	}

	// LlmUsageSumFilter scopes token sums to an agent or a provider (or
	// neither) over [From, To), grouped by the By columns.
	LlmUsageSumFilter struct {
		AgentID       uint64
		LlmProviderID uint64
		// Limits the sums to these providers; empty means any.
		LlmProviderIDs []uint64
		From           time.Time
		To             time.Time
		By             []string
	}

	// LlmUsageSum is one group's sums. Only the columns the filter grouped by
	// are set; Day is YYYY-MM-DD.
	LlmUsageSum struct {
		Day            string
		LlmProviderID  uint64
		Model          string
		AgentID        uint64
		ConversationID uint64
		LlmUsageTotals
	}

	// LlmUsageTotals counts calls and the tokens they used, by kind.
	LlmUsageTotals struct {
		Calls            uint `json:"calls"`
		InputTokens      uint `json:"inputTokens"`
		CacheReadTokens  uint `json:"cacheReadTokens"`
		CacheWriteTokens uint `json:"cacheWriteTokens"`
		OutputTokens     uint `json:"outputTokens"`
	}
)

// Add sums o into t.
func (t *LlmUsageTotals) Add(o LlmUsageTotals) {
	t.Calls += o.Calls
	t.InputTokens += o.InputTokens
	t.CacheReadTokens += o.CacheReadTokens
	t.CacheWriteTokens += o.CacheWriteTokens
	t.OutputTokens += o.OutputTokens
}

// Tokens is every token counted, of all four kinds.
func (t LlmUsageTotals) Tokens() uint {
	return t.InputTokens + t.CacheReadTokens + t.CacheWriteTokens + t.OutputTokens
}
