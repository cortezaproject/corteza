package service

import (
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestPickGuardProvider(t *testing.T) {
	provider := func(handle, model string, guard *types.LLMProviderGuardConfig) *types.LlmProvider {
		return &types.LlmProvider{Handle: handle, Config: types.LLMProviderConfig{Model: model, Guard: guard}}
	}
	llamaGuard := func() *types.LLMProviderGuardConfig {
		return &types.LLMProviderGuardConfig{Enabled: true, Provider: "llama-guard", Model: "llama-guard3:8b"}
	}
	handles := func(set types.LlmProviderSet) []string {
		out := []string{}
		for _, p := range set {
			out = append(out, p.Handle)
		}
		return out
	}

	tests := []struct {
		name    string
		set     types.LlmProviderSet
		want    string
		ignored []string
	}{
		{
			name: "dedicated guard provider wins over a chat provider listed first",
			set: types.LlmProviderSet{
				provider("mistral", "mistral-small-latest", llamaGuard()),
				provider("claude", "", nil),
				provider("llama-guard", "llama-guard3:8b", llamaGuard()),
			},
			want:    "llama-guard",
			ignored: []string{"mistral"},
		},
		{
			name:    "a single guard provider is used whatever its model",
			set:     types.LlmProviderSet{provider("guard", "", llamaGuard())},
			want:    "guard",
			ignored: []string{},
		},
		{
			name: "no dedicated provider falls back to the first",
			set: types.LlmProviderSet{
				provider("a", "x", llamaGuard()),
				provider("b", "y", llamaGuard()),
			},
			want:    "a",
			ignored: []string{"b"},
		},
		{
			name: "disabled and other guard kinds do not count",
			set: types.LlmProviderSet{
				provider("off", "llama-guard3:8b", &types.LLMProviderGuardConfig{Provider: "llama-guard", Model: "llama-guard3:8b"}),
				provider("other", "m", &types.LLMProviderGuardConfig{Enabled: true, Provider: "other"}),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ignored := pickGuardProvider(tt.set)
			if tt.want == "" {
				require.Nil(t, got)
				require.Empty(t, ignored)
				return
			}
			require.NotNil(t, got)
			require.Equal(t, tt.want, got.Handle)
			require.Equal(t, tt.ignored, handles(ignored))
		})
	}
}
