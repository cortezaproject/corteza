package system

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// silentProvider is a chat-completions endpoint that answers its first
// calls as answers says, then takes every later call and sends nothing.
// An answer is the stream's chunks; a chunk of "" stands for falling silent
// with the stream open.
func silentProvider(t *testing.T, answers ...[]string) *httptest.Server {
	quit := make(chan struct{})
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hush := func() {
			select {
			case <-r.Context().Done():
			case <-quit:
			}
		}
		n := int(calls.Add(1)) - 1
		if n >= len(answers) {
			hush()
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		for _, chunk := range answers[n] {
			if chunk == "" {
				w.(http.Flusher).Flush()
				hush()
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", chunk)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(func() {
		close(quit)
		srv.Close()
	})
	return srv
}

// silentAgent is an agent that the helper's user may run, answering through
// a provider at url that may stay silent for providerTimeout.
func silentAgent(h helper, url, providerTimeout, runLimit string) *types.Agent {
	ctx := context.Background()
	p := &types.LlmProvider{
		ID:        id.Next(),
		Handle:    fmt.Sprintf("silent_%d", id.Next()),
		Status:    "active",
		Provider:  "mistral",
		Meta:      types.LLMProviderMeta{Short: "Silent provider"},
		Config:    types.LLMProviderConfig{PromptURL: url, Model: "mistral-large-latest", Timeout: providerTimeout},
		CreatedAt: time.Now(),
	}
	h.noError(store.CreateLlmProvider(ctx, service.DefaultStore, p))

	ag := &types.Agent{
		ID:        id.Next(),
		Handle:    fmt.Sprintf("silent_agent_%d", id.Next()),
		Status:    "active",
		CreatedAt: time.Now(),
		Meta:      types.AgentMeta{Short: "Silent model"},
		Access:    types.AgentAccess{Tools: []types.AgentAccessTool{{Name: "system_user_lookup"}}},
		Execution: types.AgentExecution{
			Model:  types.AgentExecutionModel{LLMProviderID: p.ID, Model: "mistral-large-latest"},
			Limits: types.AgentExecutionLimits{Timeout: runLimit},
		},
	}
	h.noError(store.CreateAgent(ctx, service.DefaultStore, ag))
	helpers.AllowMe(h, ag.RbacResource(), "read", "run")
	helpers.AllowMe(h, types.ComponentRbacResource(), "ai-conversation.create")
	return ag
}

type streamEvent struct {
	name string
	data map[string]any
}

// streamEvents reads a whole server-sent event stream.
func streamEvents(body string) (out []streamEvent) {
	for _, block := range strings.Split(body, "\n\n") {
		var ev streamEvent
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "event: "):
				ev.name = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				_ = json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev.data)
			}
		}
		if ev.name != "" {
			out = append(out, ev)
		}
	}
	return out
}

const (
	toolCallChunk = `{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call1","type":"function","function":{"name":"system_user_lookup","arguments":"{}"}}]}}]}`
	toolCallEnd   = `{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`
	textChunk     = `{"choices":[{"index":0,"delta":{"content":"Let me "}}]}`
	emptyAnswer   = `{"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`
)

// TL;DR: a chat turn whose model goes silent ends at the limit with a notice
// the chat words, wherever in the turn the model stops sending; the run is
// taken off the person's running list and the conversation keeps the notice.
// Example: a tool result comes back, the model is asked again and never
// answers; the chat must not stay on "Working".
func TestAgentTurnEndsWhenTheModelGoesSilent(t *testing.T) {
	cases := []struct {
		name            string
		answers         [][]string
		providerTimeout string
		runLimit        string
		code            string
		message         string
	}{
		{
			name:            "silent from the start",
			providerTimeout: "300ms",
			code:            "provider_failed",
			message:         "LLM provider sent nothing for 300ms",
		},
		{
			name:            "silent in the middle of its answer",
			answers:         [][]string{{textChunk, ""}},
			providerTimeout: "300ms",
			code:            "provider_failed",
			message:         "LLM provider sent nothing for 300ms",
		},
		{
			name:            "silent on the call after a tool result",
			answers:         [][]string{{toolCallChunk, toolCallEnd}},
			providerTimeout: "300ms",
			code:            "provider_failed",
			message:         "LLM provider sent nothing for 300ms",
		},
		{
			name:     "silent past the agent's own time limit",
			answers:  [][]string{{toolCallChunk, toolCallEnd}},
			runLimit: "500ms",
			code:     "timeout",
			message:  "agent execution timed out",
		},
		{
			name:     "silent on the request to sum up, past the agent's own time limit",
			answers:  [][]string{{emptyAnswer}},
			runLimit: "500ms",
			code:     "timeout",
			message:  "agent execution timed out",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHelper(t)
			srv := silentProvider(t, tc.answers...)
			ag := silentAgent(h, srv.URL, tc.providerTimeout, tc.runLimit)

			start := time.Now()
			ended := make(chan *http.Response, 1)
			go func() {
				ended <- h.apiInit().
					Post(fmt.Sprintf("/agents/%d/exec-stream", ag.ID)).
					JSON(`{"input":"Who am I?"}`).
					Expect(t).
					Status(http.StatusOK).
					End().Response
			}()
			var rsp *http.Response
			select {
			case rsp = <-ended:
			case <-time.After(10 * time.Second):
				t.Fatal("the turn was still working 10s after the model fell silent")
			}
			took := time.Since(start)
			raw, err := io.ReadAll(rsp.Body)
			h.noError(err)

			events := streamEvents(string(raw))
			h.a.NotEmpty(events, "the stream sends events")
			last := events[len(events)-1]
			h.a.Equal("error", last.name, "the stream ends with the run's failure: %s", raw)
			h.a.Equal(tc.code, last.data["code"])
			h.a.Contains(last.data["message"], tc.message)
			h.a.Less(took, 5*time.Second, "the run ends at the limit, not at the 10-minute default")
			if tc.runLimit != "" {
				h.a.Equal(map[string]any{"limit": tc.runLimit}, last.data["detail"])
			}
			if len(tc.answers) > 0 && strings.Contains(tc.answers[0][0], "tool_calls") {
				h.a.Contains(string(raw), `"phase":"end"`, "the tool ran before the model fell silent")
			}

			var convID string
			for _, e := range events {
				if e.name == "conversation" {
					convID, _ = e.data["conversationID"].(string)
				}
			}
			h.a.NotEmpty(convID, "the run had a conversation")

			conv := struct {
				Response struct {
					Messages []types.AiConversationMessage `json:"messages"`
				} `json:"response"`
			}{}
			h.apiInit().
				Get("/ai-conversations/" + convID).
				Expect(t).
				Status(http.StatusOK).
				End().
				JSON(&conv)
			msgs := conv.Response.Messages
			h.a.NotEmpty(msgs)
			stored := msgs[len(msgs)-1]
			h.a.Equal("notice", stored.Role, "the conversation ends with the notice the chat shows")
			h.a.Equal(tc.code, stored.Code)

			running := struct {
				Response struct {
					Set []map[string]any `json:"set"`
				} `json:"response"`
			}{}
			h.apiInit().
				Get("/ai-conversations/running").
				Expect(t).
				Status(http.StatusOK).
				End().
				JSON(&running)
			for _, r := range running.Response.Set {
				h.a.NotEqual(convID, r["conversationID"], "the run is no longer listed as working")
			}
		})
	}
}
