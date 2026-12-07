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

	"github.com/crusttech/human/server/pkg/auth"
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
	Files          []string       `json:"files"`
}

// agentStreamKeepalive is how often a quiet stream sends a comment frame, so
// proxies do not cut it while a tool or the model is busy.
const agentStreamKeepalive = 15 * time.Second

// ExecStream runs an agent and streams the run back on the same response as
// server-sent events: "conversation" (its ID, as soon as it has one), "delta"
// (text or reasoning as the model writes it), "tool" (a call starting or
// ending), then "done" with the whole response the plain exec route returns,
// "error", or "stopped". The run does not depend on the response: closing it
// leaves the run going, other screens follow it through the conversation's
// stream route, and only its stop route ends it. A conversation runs one run
// at a time; asking for a second answers 409.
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
		if err = service.DefaultAiConversation.Continuable(ctx, conversationID); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
	}
	files, err := agentFiles(ctx, agentID, body.Files)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	claim := claimFiles(ctx, files)
	if _, ok := w.(http.Flusher); !ok {
		http.Error(w, "agent: streaming unsupported", http.StatusInternalServerError)
		return
	}

	runs := service.DefaultAgentRuns
	live, err := startRun(ctx, runs, auth.GetIdentityFromContext(ctx).Identity(), agentID, conversationID,
		func(runCtx context.Context, live *runtime.LiveRun) (any, error) {
			return service.DefaultAgenticRuntime.Run(runCtx, &runtime.AgentRequest{
				AgentID:        agentID,
				Input:          body.Input,
				Files:          files,
				ConversationID: conversationID,
				ExecContext:    body.Context,
				ApprovedTools:  body.ApprovedTools,
				Webapp:         true,
				Titled:         true,
				OnDelta:        func(d runtime.Delta) { live.Publish("delta", d) },
				OnTool:         func(e runtime.ToolEvent) { live.Publish("tool", e) },
				OnConversation: func(id uint64) {
					claim(id)
					runs.Bind(live, id)
					live.Publish("conversation", map[string]string{"conversationID": strconv.FormatUint(id, 10)})
				},
			})
		},
		func(runCtx context.Context, err error) any { return ctrl.streamError(runCtx, agent, err) },
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	out, _ := newEventStream(w)
	followRun(ctx, out, live)
}

// startRun registers a run and starts it on a context of its own: the request
// that asked for it may go away, and only Stop ends it. Its last event is
// "done" with exec's response, "stopped", or "error" with what failed says.
func startRun(
	ctx context.Context,
	runs *runtime.LiveRuns,
	userID, agentID, conversationID uint64,
	exec func(context.Context, *runtime.LiveRun) (any, error),
	failed func(context.Context, error) any,
) (*runtime.LiveRun, error) {
	runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	live, err := runs.Begin(userID, agentID, conversationID, cancel)
	if err != nil {
		cancel()
		return nil, err
	}

	go func() {
		defer cancel()
		defer runs.Finish(live)
		defer func() {
			// No request is left to recover a panic for the server.
			if p := recover(); p != nil {
				live.Publish("error", map[string]any{"message": fmt.Sprintf("the run failed: %v", p)})
			}
		}()

		resp, err := exec(runCtx, live)
		switch {
		case live.Stopped():
			live.Publish("stopped", map[string]any{})
		case err != nil:
			live.Publish("error", failed(runCtx, err))
		default:
			live.Publish("done", resp)
		}
	}()

	return live, nil
}

// followRun streams a run to one response, from its first event, until the run
// ends or the response goes away.
func followRun(ctx context.Context, out *eventStream, live *runtime.LiveRun) {
	stop := out.keepalive(agentStreamKeepalive)
	defer stop()
	live.Follow(ctx, func(e runtime.LiveEvent) { out.send(e.Event, e.Data) })
}

// streamError is a failed run as the chat shows it: the notice code and its
// details, and whether the person asking can fix it in settings — add a
// provider, or change this agent.
func (ctrl *Agent) streamError(ctx context.Context, agent *types.Agent, err error) map[string]any {
	code, detail := runtime.Notice(err)
	out := map[string]any{"message": err.Error(), "code": code}
	if len(detail) > 0 {
		out["detail"] = detail
	}
	if errors.Is(err, llm.ErrNoProvider) {
		out["canFix"] = ctrl.ac.CanCreateLlmProvider(ctx)
	} else {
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
