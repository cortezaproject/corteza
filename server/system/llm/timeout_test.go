package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// paced serves a chat-completions stream: a wait before the headers, then one
// word per gap, then [DONE].
func paced(beforeHeaders time.Duration, words []string, gap time.Duration) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(beforeHeaders):
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		for _, word := range words {
			select {
			case <-time.After(gap):
			case <-r.Context().Done():
				return
			}
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", word)
			w.(http.Flusher).Flush()
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func timedCall(url string, timeout time.Duration) call {
	c, _ := streamCall(url, ResolveProfile("mistral", "mistral-large", nil))
	c.timeout = timeout
	return c
}

// A reply that keeps streaming outlasts the provider timeout: the timeout is
// how long the provider may stay silent, not how long a reply may take.
func TestTimeout_StreamingReplyOutlastsIt(t *testing.T) {
	srv := paced(0, []string{"a", "b", "c", "d", "e", "f"}, 100*time.Millisecond)
	defer srv.Close()

	got, err := streamChatCompletions(context.Background(), timedCall(srv.URL, 300*time.Millisecond))
	require.NoError(t, err)
	assert.Equal(t, "abcdef", got.text)
}

func TestTimeout_SilentBeforeReply(t *testing.T) {
	srv := paced(2*time.Second, []string{"a"}, 0)
	defer srv.Close()

	start := time.Now()
	_, err := streamChatCompletions(context.Background(), timedCall(srv.URL, 200*time.Millisecond))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "LLM provider sent nothing for 200ms")
	assert.Less(t, time.Since(start), time.Second)
}

func TestTimeout_SilentMidStream(t *testing.T) {
	srv := paced(0, []string{"a", "b"}, 2*time.Second)
	defer srv.Close()

	_, err := streamChatCompletions(context.Background(), timedCall(srv.URL, 200*time.Millisecond))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "LLM provider sent nothing for 200ms")
}

// The caller's deadline — an agent run's timeout — bounds the whole call,
// however steadily the provider streams.
func TestTimeout_CallerDeadlineBoundsTheCall(t *testing.T) {
	srv := paced(0, []string{"a", "b", "c", "d", "e", "f", "g", "h"}, 100*time.Millisecond)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	_, err := streamChatCompletions(ctx, timedCall(srv.URL, time.Second))
	require.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestNormalise_Timeout(t *testing.T) {
	for _, tc := range []struct {
		in string
		ok bool
	}{
		{"", true},
		{"5m", true},
		{" 90s ", true},
		{"30", false},
		{"abc", false},
		{"0s", false},
		{"-1m", false},
	} {
		p := &sysTypes.LlmProvider{Provider: "mistral", Config: sysTypes.LLMProviderConfig{Timeout: tc.in}}
		err := normalise(p)
		if tc.ok {
			assert.NoError(t, err, tc.in)
		} else {
			assert.Error(t, err, tc.in)
		}
	}
}
