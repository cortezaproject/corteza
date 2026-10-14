package llm

import (
	"context"
	"testing"
	"time"

	pkgHttp "github.com/crusttech/human/server/pkg/http"
	"github.com/stretchr/testify/require"
)

// Provider URLs are user-controlled, so every call goes through the restricted client.
func TestProviderCallsHonourNetworkRestriction(t *testing.T) {
	var captured int
	anth := mockAnthropicServer(t, &captured)
	defer anth.Close()
	oai := mockOpenAIServer(t, &captured)
	defer oai.Close()

	pkgHttp.SetupRestricted(10*time.Second, false, pkgHttp.RestrictPrivate)
	t.Cleanup(func() { pkgHttp.SetupRestricted(0, false, pkgHttp.RestrictLinkLocal) })

	ctx := context.Background()

	p, cred := anthropicProvider(anth.URL)
	_, err := promptAnthropic(ctx, p, cred, "", nil, 0, nil, nil, "2023-06-01")
	require.ErrorIs(t, err, pkgHttp.ErrRestrictedNetwork)
	_, err = fetchAnthropicModels(ctx, p, cred, "2023-06-01")
	require.ErrorIs(t, err, pkgHttp.ErrRestrictedNetwork)

	p, cred = openaiProvider(oai.URL)
	_, err = promptOpenAI(ctx, p, cred, "", nil, 0, nil, nil)
	require.ErrorIs(t, err, pkgHttp.ErrRestrictedNetwork)
	_, err = fetchOpenAIModels(ctx, p, cred)
	require.ErrorIs(t, err, pkgHttp.ErrRestrictedNetwork)
}
