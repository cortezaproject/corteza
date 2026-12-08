package llm

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var pageImages = []Image{
	{MediaType: "image/jpeg", Data: []byte("page one")},
	{MediaType: "image/png", Data: []byte("page two")},
}

// lastMessage is the final message an API is sent, decoded.
func lastMessage(t *testing.T, req map[string]any, key string) map[string]any {
	t.Helper()
	raw, err := json.Marshal(req[key])
	require.NoError(t, err)
	var msgs []map[string]any
	require.NoError(t, json.Unmarshal(raw, &msgs))
	require.NotEmpty(t, msgs)
	return msgs[len(msgs)-1]
}

func imagesCall(api string, p Profile) call {
	c := sampleCall(api, p)
	c.history = []sysTypes.AiConversationMessage{{Role: roleUser, Content: "Transcribe these pages."}}
	c.images = pageImages
	c.profile.Caching = "" // as Transcribe sends it
	return c
}

func TestAnthropicSendsImageBlocks(t *testing.T) {
	c := imagesCall(APIAnthropicMessages, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	msg := lastMessage(t, anthropicRequest(c), "messages")
	assert.Equal(t, "user", msg["role"])

	blocks := msg["content"].([]any)
	require.Len(t, blocks, 3, "two images, then the text")
	for i, img := range pageImages {
		b := blocks[i].(map[string]any)
		assert.Equal(t, "image", b["type"])
		assert.Equal(t, map[string]any{
			"type":       "base64",
			"media_type": img.MediaType,
			"data":       base64.StdEncoding.EncodeToString(img.Data),
		}, b["source"])
	}
	assert.Equal(t, map[string]any{"type": "text", "text": "Transcribe these pages."}, blocks[2])
}

func TestResponsesSendsInputImages(t *testing.T) {
	c := imagesCall(APIOpenAIResponses, ResolveProfile("openai", "gpt-5.4", nil))
	msg := lastMessage(t, responsesRequest(c), "input")
	assert.Equal(t, "user", msg["role"])

	content := msg["content"].([]any)
	require.Len(t, content, 3)
	assert.Equal(t, map[string]any{"type": "input_image", "image_url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte("page one"))}, content[0])
	assert.Equal(t, map[string]any{"type": "input_image", "image_url": "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("page two"))}, content[1])
	assert.Equal(t, map[string]any{"type": "input_text", "text": "Transcribe these pages."}, content[2])
}

func TestChatCompletionsSendsImageURLParts(t *testing.T) {
	c := imagesCall("", ResolveProfile("mistral", "mistral-large", nil))
	msg := lastMessage(t, chatRequest(c), "messages")
	assert.Equal(t, "user", msg["role"])

	parts := msg["content"].([]any)
	require.Len(t, parts, 3)
	assert.Equal(t, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte("page one"))}}, parts[0])
	assert.Equal(t, "image_url", parts[1].(map[string]any)["type"])
	assert.Equal(t, map[string]any{"type": "text", "text": "Transcribe these pages."}, parts[2])
}

// A call without images sends a person's message as plain text, as before.
func TestNoImagesKeepsPlainText(t *testing.T) {
	c := imagesCall("", ResolveProfile("mistral", "mistral-large", nil))
	c.images = nil
	msg := lastMessage(t, chatRequest(c), "messages")
	assert.Equal(t, "Transcribe these pages.", msg["content"])
}

// Images go only with the last message, never with an earlier one.
func TestImagesOnlyOnLastMessage(t *testing.T) {
	c := imagesCall(APIAnthropicMessages, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	c.history = append([]sysTypes.AiConversationMessage{
		{Role: roleUser, Content: "Earlier question"},
		{Role: roleAssistant, Content: "Earlier answer"},
	}, c.history...)
	raw, err := json.Marshal(anthropicRequest(c)["messages"])
	require.NoError(t, err)
	var msgs []map[string]any
	require.NoError(t, json.Unmarshal(raw, &msgs))
	require.Len(t, msgs, 3)
	assert.Len(t, msgs[0]["content"].([]any), 1, "the earlier question carries no images")
	assert.Len(t, msgs[2]["content"].([]any), 3)
}
