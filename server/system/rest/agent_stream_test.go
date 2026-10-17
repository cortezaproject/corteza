package rest

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
