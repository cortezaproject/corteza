package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/revisions"
	"reflect"
	"time"
)

type (
	LlmUsage struct {
		ID               uint64    `json:"llmUsageID,string"`
		TenantID         uint64    `json:"tenantID,string,omitempty"`
		ProjectID        uint64    `json:"projectID,string,omitempty"`
		AgentID          uint64    `json:"agentID,string"`
		ConversationID   uint64    `json:"conversationID,string"`
		ChatRoomID       uint64    `json:"chatRoomID,omitempty,string"`
		LlmProviderID    uint64    `json:"llmProviderID,string"`
		Model            string    `json:"model"`
		Kind             string    `json:"kind"`
		InputTokens      int       `json:"inputTokens"`
		CacheReadTokens  int       `json:"cacheReadTokens"`
		CacheWriteTokens int       `json:"cacheWriteTokens"`
		OutputTokens     int       `json:"outputTokens"`
		CreatedAt        time.Time `json:"createdAt,omitempty"`
		CreatedBy        uint64    `json:"createdBy,string"`
	}
)

func (r LlmUsage) Clone() *LlmUsage {
	dup := r
	return &dup
}

func (r LlmUsage) Diff(cmp *LlmUsage) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &LlmUsage{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "llmUsageID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.AgentID != cmp.AgentID {
		out = append(out, &revisions.Change{Key: "agentID", Old: []any{cmp.AgentID}, New: []any{r.AgentID}})
	}

	if r.ConversationID != cmp.ConversationID {
		out = append(out, &revisions.Change{Key: "conversationID", Old: []any{cmp.ConversationID}, New: []any{r.ConversationID}})
	}

	if r.ChatRoomID != cmp.ChatRoomID {
		out = append(out, &revisions.Change{Key: "chatRoomID", Old: []any{cmp.ChatRoomID}, New: []any{r.ChatRoomID}})
	}

	if r.LlmProviderID != cmp.LlmProviderID {
		out = append(out, &revisions.Change{Key: "llmProviderID", Old: []any{cmp.LlmProviderID}, New: []any{r.LlmProviderID}})
	}

	if r.Model != cmp.Model {
		out = append(out, &revisions.Change{Key: "model", Old: []any{cmp.Model}, New: []any{r.Model}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.InputTokens != cmp.InputTokens {
		out = append(out, &revisions.Change{Key: "inputTokens", Old: []any{cmp.InputTokens}, New: []any{r.InputTokens}})
	}

	if r.CacheReadTokens != cmp.CacheReadTokens {
		out = append(out, &revisions.Change{Key: "cacheReadTokens", Old: []any{cmp.CacheReadTokens}, New: []any{r.CacheReadTokens}})
	}

	if r.CacheWriteTokens != cmp.CacheWriteTokens {
		out = append(out, &revisions.Change{Key: "cacheWriteTokens", Old: []any{cmp.CacheWriteTokens}, New: []any{r.CacheWriteTokens}})
	}

	if r.OutputTokens != cmp.OutputTokens {
		out = append(out, &revisions.Change{Key: "outputTokens", Old: []any{cmp.OutputTokens}, New: []any{r.OutputTokens}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	return out
}
