package llm

import (
	"encoding/json"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A notice the chat stored about a run that did not finish is for people:
// every provider's request is the same with it as without it.
func TestRequestsLeaveOutNotices(t *testing.T) {
	builders := map[string]struct {
		api   string
		build func(call) any
		prof  Profile
	}{
		"anthropic": {APIAnthropicMessages, func(c call) any { return anthropicRequest(c) }, ResolveProfile("anthropic", "claude-opus-5-5", nil)},
		"responses": {APIOpenAIResponses, func(c call) any { return responsesRequest(c) }, ResolveProfile("openai", "gpt-5.4", nil)},
		"chat":      {"", func(c call) any { return chatRequest(c) }, ResolveProfile("mistral", "mistral-large-latest", nil)},
	}
	for name, b := range builders {
		t.Run(name, func(t *testing.T) {
			plain := sampleCall(b.api, b.prof)
			noted := sampleCall(b.api, b.prof)
			mid := len(noted.history) / 2
			notice := sysTypes.AiConversationMessage{Role: roleNotice, Content: "agent execution timed out", Code: "timeout"}
			noted.history = append(append(append([]sysTypes.AiConversationMessage{}, noted.history[:mid]...), notice), noted.history[mid:]...)

			want, err := json.Marshal(b.build(plain))
			require.NoError(t, err)
			got, err := json.Marshal(b.build(noted))
			require.NoError(t, err)
			assert.NotContains(t, string(got), "agent execution timed out")
			assert.JSONEq(t, string(want), string(got))
		})
	}
}

// A provider's refusal keeps the status it answered with.
func TestProviderErrorKeepsItsStatus(t *testing.T) {
	err := providerError(429, []byte(`{"error":{"message":"slow down"}}`))
	var pe *ProviderError
	require.ErrorAs(t, err, &pe)
	assert.Equal(t, 429, pe.HTTPStatus())
	assert.EqualError(t, err, "slow down (HTTP 429)")
}
