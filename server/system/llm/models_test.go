package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// serveModels answers every request with the named testdata file and records
// the request URL.
func serveModels(t *testing.T, file string, url *string) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile("testdata/" + file)
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*url = r.URL.String()
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func listModels(t *testing.T, provider, file string) ([]Model, string) {
	t.Helper()

	var url string
	srv := serveModels(t, file, &url)
	p := &sysTypes.LlmProvider{Provider: provider, Config: sysTypes.LLMProviderConfig{PromptURL: srv.URL}}

	models, err := fetchModels(context.Background(), p, "key", "2023-06-01")
	require.NoError(t, err)
	return models, url
}

func TestModels_Anthropic(t *testing.T) {
	models, url := listModels(t, "anthropic", "models_anthropic.json")

	assert.Equal(t, "/v1/models?limit=1000", url, "one page holds every model")
	assert.Equal(t, []Model{
		{ID: "claude-fable-5-2", Label: "Claude Fable 5.2", Tier: "fable", ContextWindow: 1000000, MaxOutput: 128000,
			Capabilities: []string{CapabilityVision, CapabilityReasoning}},
		{ID: "claude-haiku-5-5", Label: "Claude Haiku 5.5", Tier: "haiku", ContextWindow: 1000000, MaxOutput: 128000,
			Capabilities: []string{CapabilityVision}},
		{ID: "claude-sonnet-4-5-20250929", Label: "Claude Sonnet 4.5", Tier: "sonnet", ContextWindow: 200000, MaxOutput: 64000,
			Deprecated: true},
	}, models, "a retired model is left out")
}

func TestModels_Mistral(t *testing.T) {
	models, _ := listModels(t, "mistral", "models_mistral.json")

	assert.Equal(t, []Model{
		{ID: "codestral-2508", Description: "Our cutting-edge language model for coding released August 2025.",
			ContextWindow: 256000, Capabilities: []string{CapabilityTools},
			Aliases: []string{"codestral-latest", "mistral-code-latest", "mistral-code-fim-latest"}},
		{ID: "mistral-large-2411", Description: "Top-tier large model.", ContextWindow: 131072,
			Capabilities: []string{CapabilityTools, CapabilityVision},
			Aliases:      []string{"mistral-large-latest"}, Deprecated: true, Replacement: "mistral-large-2512"},
		{ID: "mistral-embed", Description: "Embedding model.", ContextWindow: 8192, NotForAgents: true},
		{ID: "mistral-moderation-latest", Description: "Moderation.", ContextWindow: 8192, NotForAgents: true},
		{ID: "voxtral-small-2507", Description: "A small audio understanding model released in July 2025",
			ContextWindow: 32768, Capabilities: []string{CapabilityTools}, Aliases: []string{"voxtral-small-latest"}},
	}, models, "aliases are one model, named alike or not; models that cannot chat with tools stay listed, flagged")

	assert.True(t, models[0].Serves("mistral-code-fim-latest"))
	assert.False(t, models[0].Serves("mistral-large-latest"))
}

func TestModels_OpenAI(t *testing.T) {
	models, url := listModels(t, "openai", "models_openai.json")

	assert.Equal(t, "/models", url)
	assert.Equal(t, []Model{{ID: "gpt-5.4"}, {ID: "gpt-5.4-mini"}}, models, "OpenAI lists ids only")
}

// Azure's listing flags a model that cannot chat, reads one whose inference
// support ends within 90 days as deprecated and one whose support has ended
// as not for agents; a field of another shape flags nothing.
func TestModels_Azure(t *testing.T) {
	at := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	was := now
	now = func() time.Time { return at }
	t.Cleanup(func() { now = was })

	models, url := listModels(t, "azure", "models_azure.json")

	assert.Equal(t, "/models", url)
	assert.Equal(t, []Model{
		{ID: "gpt-4o"},
		{ID: "gpt-4o-mini", Deprecated: true},
		{ID: "gpt-35-turbo", NotForAgents: true},
		{ID: "text-embedding-3-small", NotForAgents: true},
		{ID: "odd-model"},
	}, models)
}

// A Mistral model that chats but calls no tools can still run an agent
// without tools, so only a model that cannot chat is not for agents.
func TestModels_MistralChatWithoutTools(t *testing.T) {
	body := []byte(`{"data":[
		{"id":"chat-only","capabilities":{"completion_chat":true,"function_calling":false}},
		{"id":"embed","capabilities":{"completion_chat":false,"embedding":true}}
	]}`)
	models, err := parseMistralModels(body)
	require.NoError(t, err)

	assert.Equal(t, []Model{{ID: "chat-only"}, {ID: "embed", NotForAgents: true}}, models)
}

// A model answers to its id, its aliases, and the undated name of a dated
// release, but not to a name its id merely starts with.
func TestModel_Serves(t *testing.T) {
	m := Model{ID: "claude-sonnet-4-5-20250929", Aliases: []string{"claude-sonnet-latest"}}

	assert.True(t, m.Serves("claude-sonnet-4-5-20250929"))
	assert.True(t, m.Serves("claude-sonnet-latest"))
	assert.True(t, m.Serves("claude-sonnet-4-5"))
	assert.False(t, m.Serves("claude-sonnet"))
	assert.False(t, m.Serves("claude"))
}

// A Mistral field of an unexpected shape is skipped, and a capability the
// listing does not state flags nothing.
func TestModels_MistralOddShapes(t *testing.T) {
	models, _ := listModels(t, "mistral", "models_mistral_odd.json")

	assert.Equal(t, []Model{{ID: "mistral-odd", Description: "Odd shapes.", ContextWindow: 65536, Deprecated: true}}, models)
}

// Anthropic's listing is read page by page until it says none follows.
func TestModels_AnthropicPages(t *testing.T) {
	var urls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urls = append(urls, r.URL.String())
		if r.URL.Query().Get("after_id") == "" {
			_, _ = w.Write([]byte(`{"data":[{"id":"claude-a","display_name":"A","lifecycle":"active"}],"has_more":true,"last_id":"claude-a"}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-b","display_name":"B","lifecycle":"active"}],"has_more":false,"last_id":"claude-b"}`))
	}))
	t.Cleanup(srv.Close)

	p := &sysTypes.LlmProvider{Provider: "anthropic", Config: sysTypes.LLMProviderConfig{PromptURL: srv.URL}}
	models, err := fetchModels(context.Background(), p, "key", "2023-06-01")
	require.NoError(t, err)

	assert.Equal(t, []Model{{ID: "claude-a", Label: "A"}, {ID: "claude-b", Label: "B"}}, models)
	assert.Equal(t, []string{"/v1/models?limit=1000", "/v1/models?limit=1000&after_id=claude-a"}, urls)
}

// An entry naming ids of two groups joins the first, and an id already in
// the other group stays there alone.
func TestModels_MistralAliasInOneGroup(t *testing.T) {
	body := []byte(`{"data":[
		{"id":"m-1","name":"m-1","aliases":["m-latest"]},
		{"id":"n-1","name":"n-1","aliases":["n-latest"]},
		{"id":"m-latest","name":"m-latest","aliases":["m-1","n-latest"]}
	]}`)
	models, err := parseMistralModels(body)
	require.NoError(t, err)

	assert.Equal(t, []Model{{ID: "m-1", Aliases: []string{"m-latest"}}, {ID: "n-1", Aliases: []string{"n-latest"}}}, models)
}
