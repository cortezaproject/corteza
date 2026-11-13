package rest

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each event goes out whole and at once, named and JSON-encoded, on a response
// a browser reads as an event stream.
func TestEventStream(t *testing.T) {
	rec := httptest.NewRecorder()
	out, ok := newEventStream(rec)
	require.True(t, ok)

	out.send("delta", map[string]string{"kind": "text", "text": "Hi"})
	out.send("done", map[string]any{"status": "complete"})

	assert.Equal(t, "text/event-stream", rec.Header().Get("Content-Type"))
	assert.Equal(t, "event: delta\ndata: {\"kind\":\"text\",\"text\":\"Hi\"}\n\nevent: done\ndata: {\"status\":\"complete\"}\n\n", rec.Body.String())
	assert.True(t, rec.Flushed)
}

// A quiet stream sends comment frames until it is stopped.
func TestEventStreamKeepalive(t *testing.T) {
	rec := httptest.NewRecorder()
	out, _ := newEventStream(rec)

	stop := out.keepalive(5 * time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	stop()

	out.mu.Lock()
	body := rec.Body.String()
	out.mu.Unlock()
	assert.Contains(t, body, ":\n\n")
	assert.True(t, strings.HasPrefix(body, ":\n\n"))
}

// Once stop returns, the keepalive has written its last frame: nothing touches
// the response after the handler is done with it.
func TestEventStreamKeepaliveStopsWriting(t *testing.T) {
	rec := httptest.NewRecorder()
	out, _ := newEventStream(rec)

	stop := out.keepalive(time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	stop()

	out.mu.Lock()
	n := rec.Body.Len()
	out.mu.Unlock()
	time.Sleep(10 * time.Millisecond)
	out.mu.Lock()
	defer out.mu.Unlock()
	assert.Equal(t, n, rec.Body.Len())
}

type setupAccess struct{ providers, agents bool }

func (setupAccess) CanGrant(context.Context) bool                       { return false }
func (setupAccess) CanCreateAgent(context.Context) bool                 { return false }
func (setupAccess) CanRunAgent(context.Context, *types.Agent) bool      { return true }
func (a setupAccess) CanUpdateAgent(context.Context, *types.Agent) bool { return a.agents }
func (setupAccess) CanDeleteAgent(context.Context, *types.Agent) bool   { return false }
func (a setupAccess) CanCreateLlmProvider(context.Context) bool         { return a.providers }

// A run that found no provider says which setup is missing and whether the
// person asking can do it, through however many wrappers the runtime added.
func TestStreamErrorNamesTheMissingSetup(t *testing.T) {
	wrapped := func(err error) error {
		return errors.New(errors.KindExternal, "LLM request failed: "+err.Error(), errors.Wrap(err))
	}
	ctx := context.Background()
	agent := &types.Agent{ID: 1}

	admin := &Agent{ac: setupAccess{providers: true, agents: true}}
	got := admin.streamError(ctx, agent, wrapped(llm.ErrNoProvider))
	assert.Equal(t, "no_provider", got["code"])
	assert.Equal(t, true, got["canFix"])

	member := &Agent{ac: setupAccess{}}
	got = member.streamError(ctx, agent, wrapped(fmt.Errorf("%w: a, b", llm.ErrProviderNotChosen)))
	assert.Equal(t, "provider_not_chosen", got["code"])
	assert.Equal(t, false, got["canFix"])

	got = member.streamError(ctx, agent, wrapped(fmt.Errorf("rate limited")))
	assert.Equal(t, "failed", got["code"])
	assert.Contains(t, got["message"], "rate limited")
}

// follow collects a run's events from its start until it ends.
func follow(t *testing.T, live *runtime.LiveRun) []string {
	t.Helper()
	got := make(chan []string)
	go func() {
		var names []string
		live.Follow(context.Background(), func(e runtime.LiveEvent) { names = append(names, e.Event) })
		got <- names
	}()
	select {
	case names := <-got:
		return names
	case <-time.After(2 * time.Second):
		t.Fatal("the run never ended")
		return nil
	}
}

// A run keeps going when the request that started it goes away, and still
// ends with its answer.
func TestStartRun_OutlivesItsRequest(t *testing.T) {
	runs := runtime.NewLiveRuns()
	reqCtx, closeRequest := context.WithCancel(context.Background())
	release := make(chan struct{})
	var runErr error

	live, err := startRun(reqCtx, runs, 1, 2, 7,
		func(ctx context.Context, live *runtime.LiveRun) (any, error) {
			live.Publish("delta", "working")
			<-release
			runErr = ctx.Err()
			return map[string]any{"output": "done"}, nil
		},
		func(context.Context, error) any { return nil },
	)
	require.NoError(t, err)

	closeRequest()
	close(release)

	assert.Equal(t, []string{"delta", "done"}, follow(t, live))
	assert.NoError(t, runErr, "closing the request did not cancel the run")
}

// Stop ends a run, and its stream says so rather than reporting an error.
func TestStartRun_StopEndsIt(t *testing.T) {
	runs := runtime.NewLiveRuns()
	started := make(chan struct{})
	live, err := startRun(context.Background(), runs, 1, 2, 7,
		func(ctx context.Context, _ *runtime.LiveRun) (any, error) {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		},
		func(context.Context, error) any { return map[string]any{"message": "failed"} },
	)
	require.NoError(t, err)
	<-started

	require.True(t, runs.Stop(7, 1))
	assert.Equal(t, []string{"stopped"}, follow(t, live))
}

// A second run on a conversation with one going is refused, and a run that
// panics ends with an error instead of taking the server down.
func TestStartRun_BusyAndPanicking(t *testing.T) {
	runs := runtime.NewLiveRuns()
	release := make(chan struct{})
	first, err := startRun(context.Background(), runs, 1, 2, 7,
		func(context.Context, *runtime.LiveRun) (any, error) { <-release; panic("boom") },
		func(context.Context, error) any { return nil },
	)
	require.NoError(t, err)

	_, err = startRun(context.Background(), runs, 1, 2, 7,
		func(context.Context, *runtime.LiveRun) (any, error) { return nil, nil },
		func(context.Context, error) any { return nil },
	)
	assert.ErrorIs(t, err, runtime.ErrConversationBusy)

	close(release)
	assert.Equal(t, []string{"error"}, follow(t, first))
}
