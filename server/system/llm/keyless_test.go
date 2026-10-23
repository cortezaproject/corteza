package llm

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// recorder is an OpenAI-compatible endpoint answering with a fixed status and
// keeping the Authorization header of every request.
type recorder struct {
	mu    sync.Mutex
	auth  []string
	calls int
}

func (r *recorder) server(t *testing.T, status int) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		r.calls++
		r.auth = append(r.auth, req.Header.Get("Authorization"))
		r.mu.Unlock()
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		if req.URL.Path == "/models" {
			w.Write([]byte(`{"data":[{"id":"stub-model"}]}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(`data: {"choices":[{"index":0,"delta":{"content":"Paris."},"finish_reason":"stop"}]}` + "\n\n" + "data: [DONE]\n\n"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func closedURL(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return "http://" + addr
}

// TL;DR: only a 401/403 reads as unauthorized; a server that cannot be reached
// is unreachable, and an "other" provider is checked without a key.
// Example: a self-hosted Ollama with no key showed "unauthorized" and was never
// contacted, so agents refused it as "not active".
func TestCheck_Status(t *testing.T) {
	ctx := context.Background()
	svc := &Service{}

	for _, tc := range []struct {
		name   string
		kind   string
		key    string
		status int // 0: nothing listens
		want   string
		calls  int
	}{
		{"keyless other lists its models", "other", "", http.StatusOK, StatusActive, 1},
		{"401 is unauthorized", "other", "", http.StatusUnauthorized, StatusUnauthorized, 1},
		{"403 is unauthorized", "mistral", "k", http.StatusForbidden, StatusUnauthorized, 1},
		{"500 is unreachable", "other", "", http.StatusInternalServerError, StatusUnreachable, 1},
		{"refused connection is unreachable", "other", "", 0, StatusUnreachable, 0},
		{"hosted kind without a key is not called", "mistral", "", http.StatusOK, StatusUnauthorized, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := &recorder{}
			url := closedURL(t)
			if tc.status != 0 {
				url = rec.server(t, tc.status).URL
			}
			p := &sysTypes.LlmProvider{Provider: tc.kind, Config: sysTypes.LLMProviderConfig{PromptURL: url}}

			got, _ := svc.check(ctx, p, tc.key)
			require.Equal(t, tc.want, got)
			require.Equal(t, tc.calls, rec.calls)
			if tc.key == "" {
				for _, a := range rec.auth {
					require.Empty(t, a, "no Authorization header without a key")
				}
			}
		})
	}
}

// TL;DR: a chat turn to a provider with no key sends no Authorization header;
// one with a key sends its bearer token.
func TestChat_AuthorizationHeader(t *testing.T) {
	ctx := context.Background()
	stream, err := adapterFor(APIOpenAIChat)
	require.NoError(t, err)

	for _, tc := range []struct{ key, want string }{
		{"", ""},
		{"k", "Bearer k"},
	} {
		rec := &recorder{}
		srv := rec.server(t, http.StatusOK)
		_, err := stream(ctx, call{baseURL: srv.URL, apiKey: tc.key, model: "stub-model", profile: Profile{API: APIOpenAIChat}, timeout: 5 * time.Second})
		require.NoError(t, err)
		require.Equal(t, []string{tc.want}, rec.auth)
	}
}

// TL;DR: a dedicated guard provider is not a chat provider, so it neither
// counts toward "the sole active provider" nor stands in for one.
// Example: once Llama Guard read active, every agent naming no provider failed
// with "several to choose from".
func TestChatProviders_SkipDedicatedGuard(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	guard := &sysTypes.LLMProviderGuardConfig{Enabled: true, Provider: "llama-guard", Model: "llama-guard3:8b"}
	for i, p := range []*sysTypes.LlmProvider{
		{Handle: "mistral", Provider: "mistral", Status: StatusActive, Config: sysTypes.LLMProviderConfig{Model: "mistral-small-latest", Guard: guard}},
		{Handle: "llama_guard", Provider: "other", Status: StatusActive, Config: sysTypes.LLMProviderConfig{Model: "llama-guard3:8b", Guard: guard}},
	} {
		p.ID = uint64(i + 1)
		p.CreatedAt = time.Now()
		require.NoError(t, store.CreateLlmProvider(ctx, s, p))
	}

	set, err := ChatProviders(ctx, s)
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, "mistral", set[0].Handle)

	got, err := (&Service{store: s}).soleActiveProvider(ctx)
	require.NoError(t, err)
	require.Equal(t, "mistral", got.Handle)
}
