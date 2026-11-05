package llm

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/store"
	rt "github.com/crusttech/human/server/system/agentic/runtime"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a call carries the agent's temperature and nothing else; a provider's
// stored temperature is never sent in its place.
// Example: the provider form saved a temperature of 0.7 nobody chose, and an
// agent with Temperature off sent it to Opus 5.5, which refused the request.
func TestPrepare_TemperatureIsTheAgents(t *testing.T) {
	ctx := context.Background()
	s := memStore(t)
	svc := &Service{store: s}

	stored := 0.7
	for i, kind := range []string{"other", "anthropic"} {
		p := &sysTypes.LlmProvider{
			ID: uint64(i + 1), Provider: kind, Status: StatusActive, CreatedAt: time.Now(),
			Meta:   sysTypes.LLMProviderMeta{Short: kind},
			Config: sysTypes.LLMProviderConfig{Temperature: &stored},
		}
		require.NoError(t, store.CreateLlmProvider(ctx, s, p))
	}

	chosen := 0.3
	for _, tc := range []struct {
		name     string
		provider uint64
		model    string
		agent    *float64
		want     any
	}{
		{"off on an OpenAI-compatible provider sends none", 1, "claude-opus-5-5", nil, nil},
		{"off on an unrecognised Claude ID sends none", 2, "us.anthropic.claude-opus-5-5-v1:0", nil, nil},
		{"a chosen temperature is sent", 1, "claude-opus-5-5", &chosen, 0.3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := svc.prepare(ctx, rt.LLMConfig{ProviderID: tc.provider, Model: tc.model, Temperature: tc.agent})
			require.NoError(t, err)
			require.True(t, c.profile.SendTemperature, "the profile takes a temperature, so only the agent's choice decides")

			var req map[string]any
			if c.profile.API == APIAnthropicMessages {
				req = anthropicRequest(c)
			} else {
				req = chatRequest(c)
			}
			require.Equal(t, tc.want, req["temperature"])
		})
	}
}
