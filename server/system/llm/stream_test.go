package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	rt "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// replay serves a recorded event stream from testdata and keeps the request
// body it was sent.
func replay(t *testing.T, file string, gotBody *map[string]any, gotHeaders *http.Header) *httptest.Server {
	t.Helper()
	stream, err := os.ReadFile(filepath.Join("testdata", file))
	require.NoError(t, err)

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if gotBody != nil {
			b, _ := io.ReadAll(r.Body)
			require.NoError(t, json.Unmarshal(b, gotBody))
		}
		if gotHeaders != nil {
			*gotHeaders = r.Header.Clone()
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write(stream)
	}))
}

func streamCall(url string, p Profile) (call, *[]rt.Delta) {
	var deltas []rt.Delta
	return call{
		baseURL:          url,
		apiKey:           "test-key",
		anthropicVersion: "2023-06-01",
		timeout:          5 * time.Second,
		model:            "model-x",
		profile:          p,
		maxTokens:        1000,
		history:          sampleHistory("")[:2],
		onDelta:          func(d rt.Delta) { deltas = append(deltas, d) },
	}, &deltas
}

func deltaText(deltas []rt.Delta, kind string) string {
	var b strings.Builder
	for _, d := range deltas {
		if d.Kind == kind {
			b.WriteString(d.Text)
		}
	}
	return b.String()
}

// A recorded Messages stream: thinking with its signature, text, and a tool
// call whose arguments arrive in pieces, with keep-alive pings between.
func TestStreamAnthropic(t *testing.T) {
	var (
		body    map[string]any
		headers http.Header
	)
	srv := replay(t, "anthropic_stream.sse", &body, &headers)
	defer srv.Close()

	c, deltas := streamCall(srv.URL, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	got, err := streamAnthropic(context.Background(), c)
	require.NoError(t, err)

	assert.Equal(t, "Let me count them.", got.text)
	assert.Equal(t, "The user wants a count.", got.reasoning)
	require.Len(t, got.toolCalls, 1)
	assert.Equal(t, "toolu_1", got.toolCalls[0].ID)
	assert.Equal(t, map[string]any{"module": "lead", "limit": float64(5)}, got.toolCalls[0].Args)

	assert.Equal(t, "Let me count them.", deltaText(*deltas, "text"), "text streams as it arrives")
	assert.Equal(t, "The user wants a count.", deltaText(*deltas, "reasoning"))

	assert.Equal(t, rt.Usage{InputTokens: 1210, OutputTokens: 42, CacheReadTokens: 1000, CacheWriteTokens: 200}, got.usage)
	assert.Equal(t, "claude-opus-5-5", got.model, "the model the provider says answered")

	// The turn is kept as the API sent it, signature included, for replay.
	var blocks []map[string]any
	require.NoError(t, json.Unmarshal([]byte(got.native.Data), &blocks))
	require.Len(t, blocks, 3)
	assert.Equal(t, "sig-abc", blocks[0]["signature"])
	assert.Equal(t, APIAnthropicMessages, got.native.API)

	assert.Equal(t, true, body["stream"])
	assert.Equal(t, "server-side-fallback-2026-07-01,compact-2026-01-12", headers.Get("anthropic-beta"))
	assert.Equal(t, "test-key", headers.Get("x-api-key"))
}

// An error event mid-stream fails the turn with the provider's reason.
func TestStreamAnthropicMidStreamError(t *testing.T) {
	srv := replay(t, "anthropic_error.sse", nil, nil)
	defer srv.Close()

	c, _ := streamCall(srv.URL, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	_, err := streamAnthropic(context.Background(), c)
	require.ErrorContains(t, err, "overloaded_error: Overloaded")
}

// A recorded Responses stream: a reasoning summary, text, and a function call;
// the output items are kept for replay.
func TestStreamResponses(t *testing.T) {
	var body map[string]any
	srv := replay(t, "openai_responses_stream.sse", &body, nil)
	defer srv.Close()

	c, deltas := streamCall(srv.URL, ResolveProfile("openai", "gpt-5.4", nil))
	got, err := streamResponses(context.Background(), c)
	require.NoError(t, err)

	assert.Equal(t, "Counting.", got.text)
	assert.Equal(t, "Need the lead count.", got.reasoning)
	require.Len(t, got.toolCalls, 1)
	assert.Equal(t, "call_9", got.toolCalls[0].ID)
	assert.Equal(t, map[string]any{"module": "lead"}, got.toolCalls[0].Args)
	assert.Equal(t, "Counting.", deltaText(*deltas, "text"))
	assert.Equal(t, rt.Usage{InputTokens: 900, OutputTokens: 30, CacheReadTokens: 768}, got.usage)
	assert.Equal(t, "gpt-5.4-2026-03-05", got.model, "the dated model behind the alias asked for")

	var items []map[string]any
	require.NoError(t, json.Unmarshal([]byte(got.native.Data), &items))
	assert.Equal(t, "enc-xyz", items[0]["encrypted_content"])

	assert.Equal(t, false, body["store"])
	assert.Equal(t, []any{"reasoning.encrypted_content"}, body["include"])
}

// A recorded chat stream: tool call arguments split over chunks, usage in the
// final chunk, and the [DONE] sentinel.
func TestStreamChatCompletions(t *testing.T) {
	var body map[string]any
	srv := replay(t, "openai_chat_stream.sse", &body, nil)
	defer srv.Close()

	c, deltas := streamCall(srv.URL, ResolveProfile("mistral", "mistral-large", nil))
	got, err := streamChatCompletions(context.Background(), c)
	require.NoError(t, err)

	assert.Equal(t, "Looking.", got.text)
	assert.Equal(t, "Looking.", deltaText(*deltas, "text"))
	require.Len(t, got.toolCalls, 2)
	assert.Equal(t, "abc123def", got.toolCalls[0].ID)
	assert.Equal(t, map[string]any{"module": "lead", "limit": float64(5)}, got.toolCalls[0].Args)
	assert.Equal(t, "compose_module_lookup", got.toolCalls[1].Name)
	assert.Equal(t, rt.Usage{InputTokens: 300, OutputTokens: 20}, got.usage)
	assert.Equal(t, "mistral-large", got.model, "the model the provider says answered")

	_, asked := body["stream_options"]
	assert.False(t, asked, "Mistral is not sent stream_options it would refuse")
}

func TestReadSSE(t *testing.T) {
	in := ": keep-alive\n\nevent: a\ndata: {\"x\":1}\n\ndata: line one\ndata: line two\n\ndata: [DONE]\n\ndata: after\n\n"
	var got []sseEvent
	require.NoError(t, readSSE(strings.NewReader(in), func(e sseEvent) error {
		got = append(got, e)
		return nil
	}))
	assert.Equal(t, []sseEvent{{Name: "a", Data: `{"x":1}`}, {Data: "line one\nline two"}}, got)
}

func TestProviderError(t *testing.T) {
	assert.EqualError(t, providerError(400, []byte(`{"error":{"type":"invalid_request_error","message":"bad thing"}}`)), "bad thing (HTTP 400)")
	assert.EqualError(t, providerError(422, []byte(`{"message":"Extra inputs are not permitted"}`)), "Extra inputs are not permitted (HTTP 422)")
	assert.EqualError(t, providerError(500, []byte(`oops`)), "HTTP 500: oops")
}

// Mistral streams a reasoning model's output as typed parts, and one chunk
// can close the thinking and open the answer: the answer starts there, not at
// the first plain string.
func TestStreamChatCompletions_TypedParts(t *testing.T) {
	var body map[string]any
	srv := replay(t, "mistral_reasoning_stream.sse", &body, nil)
	defer srv.Close()

	c, deltas := streamCall(srv.URL, ResolveProfile("mistral", "zai-glm-5-3", nil))
	got, err := streamChatCompletions(context.Background(), c)
	require.NoError(t, err)

	assert.Equal(t, "Hello there, my wonderful friend!", got.text)
	assert.Equal(t, "Five words, warm.", got.reasoning)
	assert.Equal(t, got.text, deltaText(*deltas, "text"))
	assert.Equal(t, got.reasoning, deltaText(*deltas, "reasoning"))
}
