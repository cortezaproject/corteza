package agentic

import (
	"context"
	"errors"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// conversationTools stands in for the conversation service: what a read
// returns or is refused with, and the filter a search was asked with.
func conversationTools(t *testing.T, conv *sysTypes.AiConversation, refuse error) (*callRegistrar, *sysTypes.AiConversationFilter) {
	t.Helper()
	origFind, origSearch := findConversation, searchConversations
	t.Cleanup(func() { findConversation, searchConversations = origFind, origSearch })

	asked := &sysTypes.AiConversationFilter{}
	findConversation = func(context.Context, uint64) (*sysTypes.AiConversation, error) { return conv, refuse }
	searchConversations = func(_ context.Context, f sysTypes.AiConversationFilter) (sysTypes.AiConversationSet, sysTypes.AiConversationFilter, error) {
		*asked = f
		if refuse != nil {
			return nil, f, refuse
		}
		return sysTypes.AiConversationSet{conv}, f, nil
	}

	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	AiConversationHandler(reg)
	return reg, asked
}

func aRun() *sysTypes.AiConversation {
	return &sysTypes.AiConversation{
		ID: 7, AgentID: 42, Title: "Late orders", CreatedBy: 9, SystemPrompt: "SECRET PROMPT",
		Messages: sysTypes.AiConversationMessages{
			{Role: "user", Content: "Which orders are late?"},
			{Role: "assistant", ToolCalls: []sysTypes.AiConversationToolCall{{CallID: "c1", Name: "compose_record_lookup", Data: `{"module":"orders"}`}}},
			{Role: "tool", ToolResults: []sysTypes.AiConversationToolResult{{CallID: "c1", Error: "no module orders"}}},
			{Role: "assistant", Content: "I could not find an orders module."},
		},
	}
}

func TestAiConversationLookup_OneShowsWhatTheAgentDid(t *testing.T) {
	reg, _ := conversationTools(t, aRun(), nil)

	out, err := reg.call(t, "system_ai_conversation_lookup", map[string]any{"aiConversation": "7"})
	require.NoError(t, err)

	assert.Equal(t, "7", out["aiConversationID"])
	assert.Equal(t, float64(4), out["messageCount"])
	assert.NotContains(t, out, "systemPrompt")
	assert.NotContains(t, out, "nextMessage")

	msgs := out["messages"].([]any)
	require.Len(t, msgs, 4)
	call := msgs[1].(map[string]any)["toolCalls"].([]any)[0].(map[string]any)
	assert.Equal(t, "compose_record_lookup", call["name"])
	assert.Equal(t, `{"module":"orders"}`, call["data"])
	result := msgs[2].(map[string]any)["toolResults"].([]any)[0].(map[string]any)
	assert.Equal(t, "no module orders", result["error"])
}

func TestAiConversationLookup_PagesThroughMessages(t *testing.T) {
	reg, _ := conversationTools(t, aRun(), nil)

	out, err := reg.call(t, "system_ai_conversation_lookup", map[string]any{"aiConversation": "7", "fromMessage": 1, "messageLimit": 2})
	require.NoError(t, err)

	msgs := out["messages"].([]any)
	require.Len(t, msgs, 2)
	assert.Equal(t, float64(1), msgs[0].(map[string]any)["n"])
	assert.Equal(t, float64(3), out["nextMessage"])
}

// What the service refuses, the tool refuses: it adds no access of its own.
func TestAiConversationLookup_RefusedAsTheServiceRefuses(t *testing.T) {
	reg, _ := conversationTools(t, nil, errors.New("not allowed to read this conversation"))

	_, err := reg.call(t, "system_ai_conversation_lookup", map[string]any{"aiConversation": "7"})
	require.ErrorContains(t, err, "not allowed to read")
	_, err = reg.call(t, "system_ai_conversation_lookup", map[string]any{})
	require.ErrorContains(t, err, "not allowed to read")
}

func TestAiConversationLookup_ListCarriesNoMessages(t *testing.T) {
	reg, asked := conversationTools(t, aRun(), nil)

	out, err := reg.call(t, "system_ai_conversation_lookup", map[string]any{"startedBy": "9"})
	require.NoError(t, err)

	assert.Equal(t, uint64(9), asked.CreatedBy)
	list := out["conversations"].([]any)
	require.Len(t, list, 1)
	item := list[0].(map[string]any)
	assert.Equal(t, "Late orders", item["title"])
	assert.Equal(t, float64(4), item["messageCount"])
	assert.NotContains(t, item, "messages")

	_, err = reg.call(t, "system_ai_conversation_lookup", map[string]any{"startedBy": "9", "mine": true})
	require.Error(t, err)
}
