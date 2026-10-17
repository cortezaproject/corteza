package runtime

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/system/types"
)

// roleSummary marks a stored summary of the turns before it. Providers are sent
// the conversation from the latest summary on; chat views do not show it.
const roleSummary = "summary"

// compactAt is the share of the model's window a request may fill before the
// conversation is summarised.
const compactAt = 0.75

const compactionPrompt = "You are summarising a conversation between a person and an assistant that " +
	"works in the Human low-code platform, so the conversation can continue within the model's context window. " +
	"Write a summary the assistant can carry on from: what the person wants, what has been done, " +
	"what is still to do, decisions and preferences stated, and every ID, handle, name and value " +
	"the work depends on, exactly as they appeared. Leave out pleasantries and anything already superseded. " +
	"Do not call tools. Answer with the summary only."

// sinceSummary is the part of a conversation a model still sees.
func sinceSummary(history []types.AiConversationMessage) []types.AiConversationMessage {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == roleSummary {
			return history[i:]
		}
	}
	return history
}

// needsCompaction reports whether the last request came close enough to the
// model's window that the next one might not fit. A provider that compacts by
// itself never needs it.
func needsCompaction(caps Capabilities, last Usage) bool {
	return !caps.NativeCompaction && caps.ContextWindow > 0 &&
		float64(last.InputTokens) > compactAt*float64(caps.ContextWindow)
}

// compact asks the model to summarise the conversation and stores the summary
// at its end, so every later request starts from it. The same tools go with
// the request, as some providers refuse a history of tool calls without them;
// a tool call in the answer is ignored.
func (r *runtime) compact(ctx context.Context, conversation *types.AiConversation, tools []Tool, config LLMConfig) (Usage, error) {
	history := append(append([]types.AiConversationMessage(nil), conversation.Messages...), types.AiConversationMessage{
		Role:    roleContext,
		Content: "Summarise the conversation so far, as instructed.",
	})

	resp, err := r.llm.Chat(ctx, ChatRequest{
		System:  compactionPrompt,
		History: history,
		Tools:   tools,
		Config:  config,
	})
	if err != nil {
		return Usage{}, err
	}

	summary := strings.TrimSpace(resp.Text)
	if summary == "" {
		return resp.Usage, nil
	}
	conversation.Messages = append(conversation.Messages, types.AiConversationMessage{
		Role:    roleSummary,
		Content: "Summary of the conversation so far:\n\n" + summary,
	})
	return resp.Usage, nil
}
