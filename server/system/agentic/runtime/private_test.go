package runtime

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// obsCapture keeps every span and event the bus hands it, as text.
type obsCapture struct {
	mu  sync.Mutex
	out strings.Builder
}

func (c *obsCapture) ID() string { return "capture" }
func (c *obsCapture) OnSpan(s observability.AgentSpan) error {
	errText := ""
	if s.Error != nil {
		errText = s.Error.Error()
	}
	return c.write(map[string]any{"name": s.Name, "attributes": s.Attributes, "error": errText})
}
func (c *obsCapture) OnEvent(e observability.AgentEvent) error {
	return c.write(map[string]any{"event": e.Event, "details": e.Details})
}
func (c *obsCapture) Flush() error    { return nil }
func (c *obsCapture) Shutdown() error { return nil }

func (c *obsCapture) write(v any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return json.NewEncoder(&c.out).Encode(v)
}

// TL;DR: a private run's events and spans say what happened and how much,
// never what was said: not the input, the answer, a tool's arguments or the
// error a tool gave.
// Example: asked "secret question" with a tool called on "secret argument"
// that fails with "secret failure", answering "secret answer": the events of
// an ordinary run hold all four, a private run's none, and its invoked event
// still has the input's length.
func TestRun_PrivateKeepsTextOutOfObservability(t *testing.T) {
	run := func(private bool) string {
		capture := &obsCapture{}
		llm := &mockLLM{responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{"q": "secret argument"}}}},
			{Text: "secret answer"},
		}}
		mcp := &mockMCP{tools: []Tool{{Name: "test_tool"}}, execErr: errors.New("secret failure")}
		rt := Runtime(&mockRegistry{agent: activeAgent()}, llm, mcp, &mockStore{}, nil, observability.NewBus(capture))

		resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "secret question", Private: private})
		require.NoError(t, err)
		require.Equal(t, "secret answer", resp.Output)
		return capture.out.String()
	}

	open := run(false)
	for _, s := range []string{"secret question", "secret answer", "secret argument", "secret failure"} {
		assert.Contains(t, open, s, "an ordinary run's events hold it")
	}

	private := run(true)
	assert.NotContains(t, private, "secret")
	assert.Contains(t, private, `"event":"agent.invoked"`)
	assert.Contains(t, private, `"inputLength":15`)
	assert.Contains(t, private, `"event":"agent.completed"`)
	assert.Contains(t, private, `"responseLength":13`)
	assert.Contains(t, private, `"event":"tool.called"`)
	assert.Contains(t, private, `"tool":"test_tool"`)
}

// TL;DR: when the model itself fails in a private run, the spans say that it
// failed and not what the provider answered.
// Example: the provider refuses with "secret refusal"; an ordinary run's
// spans hold it, a private run's do not.
func TestRun_PrivateKeepsAModelFailureOutOfSpans(t *testing.T) {
	run := func(private bool) string {
		capture := &obsCapture{}
		llm := &mockLLM{callErrors: []error{errors.New("secret refusal")}}
		rt := Runtime(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{}, &mockStore{}, nil, observability.NewBus(capture))
		_, _ = rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hello", Private: private})
		return capture.out.String()
	}

	assert.Contains(t, run(false), "secret refusal")
	private := run(true)
	assert.NotContains(t, private, "secret")
	assert.Contains(t, private, `"name":"llm.chat"`)
}
