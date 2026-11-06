package agentic

import (
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func storedProvider() *sysTypes.LlmProvider {
	temp := 0.7
	return &sysTypes.LlmProvider{
		Handle:       "mistral",
		Provider:     "mistral",
		CredentialID: 42,
		Meta:         sysTypes.LLMProviderMeta{Short: "Mistral", Description: "EU models"},
		Config: sysTypes.LLMProviderConfig{
			PromptURL:   "https://api.mistral.ai/v1",
			Model:       "mistral-large-latest",
			Temperature: &temp,
			Timeout:     "30s",
			Default:     true,
		},
	}
}

func TestApplyLlmProviderArgsChangesOnlyWhatIsNamed(t *testing.T) {
	p := storedProvider()

	require.NoError(t, applyLlmProviderArgs(p, map[string]any{"timeout": "5m"}))

	want := storedProvider()
	want.Config.Timeout = "5m"
	require.Equal(t, want, p)
}

func TestApplyLlmProviderArgsSetsEveryField(t *testing.T) {
	p := storedProvider()

	require.NoError(t, applyLlmProviderArgs(p, map[string]any{
		"name":        "Mistral EU",
		"handle":      "",
		"description": "",
		"model":       "mistral-medium-latest",
		"promptURL":   "https://proxy.example.com/v1",
		"timeout":     "",
		"default":     false,
	}))

	require.Equal(t, "Mistral EU", p.Meta.Short)
	require.Empty(t, p.Handle)
	require.Empty(t, p.Meta.Description)
	require.Equal(t, "mistral-medium-latest", p.Config.Model)
	require.Equal(t, "https://proxy.example.com/v1", p.Config.PromptURL)
	require.Empty(t, p.Config.Timeout)
	require.False(t, p.Config.Default)
	require.Equal(t, "mistral", p.Provider, "the kind is not on the tool")
	require.Equal(t, uint64(42), p.CredentialID, "the key is not on the tool")
}

func TestApplyLlmProviderArgsSetsTheTile(t *testing.T) {
	p := storedProvider()

	require.NoError(t, applyLlmProviderArgs(p, map[string]any{"icon": "pi pi-sparkles", "color": "violet"}))
	require.Equal(t, "pi pi-sparkles", p.Meta.Icon)
	require.Equal(t, "violet", p.Meta.Color)

	require.NoError(t, applyLlmProviderArgs(p, map[string]any{"color": ""}))
	require.Equal(t, "pi pi-sparkles", p.Meta.Icon, "an icon not given stays")
	require.Empty(t, p.Meta.Color)

	require.Error(t, applyLlmProviderArgs(p, map[string]any{"icon": "pi pi-not-a-preset"}))
}
