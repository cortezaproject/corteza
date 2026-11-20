package runtime

import (
	"go.uber.org/zap"

	"context"
	"github.com/crusttech/human/server/pkg/logger"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/crusttech/human/server/system/types"
)

const titlePrompt = "Name this conversation between a person and an assistant in three to six words, " +
	"in the language the person wrote in. Do not answer or carry out the question, only name it. " +
	"Answer with the name only: no quotes, no full stop."

// titleTimeout bounds the title call; nothing waits for it, as the run has
// already ended.
const titleTimeout = 60 * time.Second

// titleOutputTokens bounds the title call's output, reasoning included.
const titleOutputTokens = 2048

// titleRunes is what the title column holds.
const titleRunes = 200

// titleLater names a conversation that has no title yet, from its first
// question and the reply its run wrote, or from the question alone when the run
// wrote none, then tells the person's screens. It runs after the run, which
// never waits for it; a call that fails or answers nothing leaves the
// conversation unnamed.
func (r *runtime) titleLater(ctx context.Context, conversation *types.AiConversation, answer string, config LLMConfig, userID uint64) {
	question := firstQuestion(conversation.Messages)
	writer, ok := r.conversationStore.(TitleWriter)
	if !ok || conversation.Title != "" || strings.TrimSpace(question) == "" {
		return
	}

	// The run's own conversation keeps changing; the title works on a copy.
	conv := *conversation
	ctx = context.WithoutCancel(ctx)
	run := r.background
	if run == nil {
		run = func(f func()) { go f() }
	}
	run(func() {
		title := r.nameConversation(ctx, &conv, question, answer, config)
		if title == "" {
			return
		}
		if err := writer.SetTitle(ctx, conv.ID, title); err != nil {
			logger.Default().Warn("conversation title not stored", zap.Error(err),
				zap.Uint64("conversationID", conv.ID))
			return
		}
		if r.onTitle != nil {
			r.onTitle(userID, conv.ID, title)
		}
	})
}

// nameConversation asks for a few words naming the conversation; empty when the
// call fails or answers nothing.
func (r *runtime) nameConversation(ctx context.Context, conversation *types.AiConversation, question, answer string, config LLMConfig) string {
	ctx, cancel := context.WithTimeout(ctx, titleTimeout)
	defer cancel()

	content := "Question:\n" + clipRunes(question, 2000)
	if strings.TrimSpace(answer) != "" {
		content += "\n\nReply:\n" + clipRunes(answer, 2000)
	}

	// Room for a model that reasons before it answers, whatever its effort
	// setting; the title itself is a few words.
	config.OutputTokens = titleOutputTokens
	config.Effort = "quick"
	resp, err := r.llm.Chat(ctx, ChatRequest{
		System:  titlePrompt,
		History: []types.AiConversationMessage{{Role: "user", Content: content}},
		Config:  config,
	})
	if err != nil {
		logger.Default().Debug("conversation not titled", zap.Error(err), zap.Uint64("conversationID", conversation.ID))
		return ""
	}
	r.recordCall(ctx, conversation, types.LlmUsageKindTitle, resp)
	title := cleanTitle(resp.Text)
	if title == "" {
		logger.Default().Debug("conversation title came back empty", zap.Uint64("conversationID", conversation.ID))
	}
	return title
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
