package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pausedStream is one answer that says a few words, starts a server tool and
// is paused before the tool's result arrives.
func pausedStream(n int) string {
	return fmt.Sprintf(`event: message_start
data: {"type":"message_start","message":{"id":"msg_%[1]d","type":"message","role":"assistant","content":[],"model":"model-x","stop_reason":null,"usage":{"input_tokens":1,"output_tokens":0}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"part %[1]d. "}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: content_block_start
data: {"type":"content_block_start","index":1,"content_block":{"type":"server_tool_use","id":"srvtoolu_%[1]d","name":"web_search","input":{}}}

event: content_block_stop
data: {"type":"content_block_stop","index":1}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"pause_turn","stop_sequence":null},"usage":{"output_tokens":3}}

event: message_stop
data: {"type":"message_stop"}

`, n)
}

// A turn the API keeps pausing is resumed a bounded number of times. What it
// has said by then is kept; a server tool call still waiting for its result is
// not, since the API refuses a conversation that holds one.
func TestStreamAnthropicDropsTheCallLeftUnansweredAtTheLimit(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(pausedStream(requests)))
	}))
	defer srv.Close()

	c, _ := streamCall(srv.URL, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	got, err := streamAnthropic(context.Background(), c)
	require.NoError(t, err)

	assert.Equal(t, anthropicMaxContinuations+1, requests)
	assert.Equal(t, "part 1. part 2. part 3. part 4. ", got.text)

	var blocks []map[string]any
	require.NoError(t, json.Unmarshal([]byte(got.native.Data), &blocks))
	for _, b := range blocks {
		assert.NotEqual(t, "server_tool_use", b["type"], "an unanswered server tool call is stored")
	}
	assert.Len(t, blocks, 4)
}

func TestAnsweredOnlyKeepsACallWithItsResult(t *testing.T) {
	blocks := []map[string]any{
		{"type": "server_tool_use", "id": "a"},
		{"type": "web_search_tool_result", "tool_use_id": "a"},
		{"type": "text", "text": "done"},
		{"type": "server_tool_use", "id": "b"},
	}

	got := answeredOnly(blocks)

	require.Len(t, got, 3)
	assert.Equal(t, "a", got[0]["id"])
	assert.Equal(t, "done", got[2]["text"])
}
