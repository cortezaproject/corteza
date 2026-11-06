package runtime

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/crusttech/human/server/system/types"
)

const titlePrompt = "Name this conversation between a person and an assistant in three to six words, " +
	"in the language the person wrote in. Answer with the name only: no quotes, no full stop."

// titleTimeout bounds the title call; the reply has already been written.
const titleTimeout = 15 * time.Second

// titleRunes is what the title column holds.
const titleRunes = 200

// writeTitle names a conversation that has no title yet, from its first
// question and the reply the run wrote. A call that fails or answers nothing
// leaves it without one.
func (r *runtime) writeTitle(ctx context.Context, conversation *types.AiConversation, answer string, config LLMConfig) {
	question := firstQuestion(conversation.Messages)
	if conversation.Title != "" || strings.TrimSpace(question) == "" || strings.TrimSpace(answer) == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), titleTimeout)
	defer cancel()

	config.OutputTokens = 256
	config.Effort = "quick"
	resp, err := r.llm.Chat(ctx, ChatRequest{
		System: titlePrompt,
		History: []types.AiConversationMessage{{
			Role:    "user",
			Content: "Question:\n" + clipRunes(question, 2000) + "\n\nReply:\n" + clipRunes(answer, 2000),
		}},
		Config: config,
	})
	if err != nil {
		return
	}
	r.recordCall(ctx, conversation, types.LlmUsageKindTitle, resp)
	conversation.Title = cleanTitle(resp.Text)
}

// firstQuestion is the first thing the person asked in a conversation.
func firstQuestion(msgs []types.AiConversationMessage) string {
	for _, m := range msgs {
		if m.Role == "user" {
			return m.Content
		}
	}
	return ""
}

// cleanTitle is the model's answer as a title: its first line, without
// quotes, markup or a closing full stop.
func cleanTitle(text string) string {
	line := strings.TrimSpace(text)
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	line = strings.Trim(strings.TrimSpace(line), "\"'`*#“”‘’ ")
	line = strings.TrimSuffix(line, ".")
	line = strings.Join(strings.Fields(line), " ")
	return clipRunes(line, titleRunes)
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
