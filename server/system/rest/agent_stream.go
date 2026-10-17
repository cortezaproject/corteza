package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/chi/v5"
)

// agentStreamRequest is the exec body, as the streaming route reads it itself.
type agentStreamRequest struct {
	Input          string         `json:"input"`
	ConversationID string         `json:"conversationID"`
	Context        map[string]any `json:"context"`
	ApprovedTools  []string       `json:"approvedTools"`
}

// agentStreamKeepalive is how often a quiet stream sends a comment frame, so
// proxies do not cut it while a tool or the model is busy.
const agentStreamKeepalive = 15 * time.Second

// ExecStream runs an agent and streams the run back on the same response as
// server-sent events: "delta" (text or reasoning as the model writes it),
// "tool" (a call starting or ending), then "done" with the whole response the
// plain exec route returns, or "error". Closing the connection stops the run.
// Marked raw: true in rest.yaml so codegen skips the api.Send envelope.
func (ctrl *Agent) ExecStream(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	agentID, err := strconv.ParseUint(chi.URLParam(r, "agentID"), 10, 64)
	if err != nil || agentID == 0 {
		http.Error(w, "agent: invalid agentID", http.StatusBadRequest)
		return
	}
	agent, err := ctrl.agent.FindByID(ctx, agentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	var body agentStreamRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		http.Error(w, "agent: unreadable request body", http.StatusBadRequest)
		return
	}
	var conversationID uint64
	if body.ConversationID != "" {
		if conversationID, err = strconv.ParseUint(body.ConversationID, 10, 64); err != nil {
			http.Error(w, "agent: invalid conversationID", http.StatusBadRequest)
			return
		}
	}

	out, ok := newEventStream(w)
	if !ok {
		http.Error(w, "agent: streaming unsupported", http.StatusInternalServerError)
		return
	}
	stop := out.keepalive(agentStreamKeepalive)
	defer stop()

	resp, err := service.DefaultAgenticRuntime.Run(ctx, &runtime.AgentRequest{
		AgentID:        agentID,
		Input:          body.Input,
		ConversationID: conversationID,
		ExecContext:    body.Context,
		ApprovedTools:  body.ApprovedTools,
		OnDelta:        func(d runtime.Delta) { out.send("delta", d) },
		OnTool:         func(e runtime.ToolEvent) { out.send("tool", e) },
		OnConversation: func(id uint64) {
			out.send("conversation", map[string]string{"conversationID": strconv.FormatUint(id, 10)})
		},
	})
	if err != nil {
		out.send("error", ctrl.streamError(ctx, agent, err))
		return
	}
	out.send("done", resp)
}

// streamError is a failed run as the chat shows it. A run that found no
// provider to use carries a code, and whether the person asking can set one
// up: add a provider, or choose this agent's.
func (ctrl *Agent) streamError(ctx context.Context, agent *types.Agent, err error) map[string]any {
	out := map[string]any{"message": err.Error()}
	switch {
	case errors.Is(err, llm.ErrNoProvider):
		out["code"] = "no_provider"
		out["canFix"] = ctrl.ac.CanCreateLlmProvider(ctx)
	case errors.Is(err, llm.ErrProviderNotChosen):
		out["code"] = "provider_not_chosen"
		out["canFix"] = ctrl.ac.CanUpdateAgent(ctx, agent)
	}
	return out
}

// eventStream writes server-sent events to one response; safe for the run and
// the keepalive to write from different goroutines.
type eventStream struct {
	mu sync.Mutex
	w  http.ResponseWriter
	f  http.Flusher
}

func newEventStream(w http.ResponseWriter) (*eventStream, bool) {
	f, ok := w.(http.Flusher)
	if !ok {
		return nil, false
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	f.Flush()
	return &eventStream{w: w, f: f}, true
}

func (s *eventStream) send(event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, data)
	s.f.Flush()
}

// keepalive sends a comment frame every interval until the returned stop is
// called. stop returns only once the sender has finished: the response must not
// be written to after the handler returns.
func (s *eventStream) keepalive(every time.Duration) (stop func()) {
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				s.mu.Lock()
				select {
				case <-done:
				default:
					_, _ = s.w.Write([]byte(":\n\n"))
					s.f.Flush()
				}
				s.mu.Unlock()
			}
		}
	}()
	return func() {
		close(done)
		wg.Wait()
	}
}
