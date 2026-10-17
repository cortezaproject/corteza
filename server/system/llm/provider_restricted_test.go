package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	pkgHttp "github.com/crusttech/human/server/pkg/http"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// Provider URLs are user-controlled, so every call goes through the restricted client.
func TestProviderCallsHonourNetworkRestriction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	pkgHttp.SetupRestricted(10*time.Second, false, pkgHttp.RestrictPrivate)
	t.Cleanup(func() { pkgHttp.SetupRestricted(0, false, pkgHttp.RestrictLinkLocal) })

	ctx := context.Background()
	for _, api := range []string{APIAnthropicMessages, APIOpenAIResponses, APIOpenAIChat} {
		stream, err := adapterFor(api)
		require.NoError(t, err)
		_, err = stream(ctx, call{baseURL: srv.URL, model: "m", profile: Profile{API: api}, timeout: time.Second})
		require.ErrorIs(t, err, pkgHttp.ErrRestrictedNetwork, api)
	}

	p := &sysTypes.LlmProvider{Provider: "anthropic", Config: sysTypes.LLMProviderConfig{PromptURL: srv.URL}}
	cred := &sysTypes.Credential{Credentials: "k"}
	_, err := fetchAnthropicModels(ctx, p, cred, "2023-06-01")
	require.ErrorIs(t, err, pkgHttp.ErrRestrictedNetwork)
	_, err = fetchOpenAIModels(ctx, p, cred)
	require.ErrorIs(t, err, pkgHttp.ErrRestrictedNetwork)
}
