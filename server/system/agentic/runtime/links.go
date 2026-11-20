package runtime

import (
	"context"
	"slices"

	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/system/types"
)

// linkNames is one run's naming of the links into @Human people wrote: each
// message as the model reads it, by what was typed.
type linkNames map[string]string

// history is msgs as the model reads them: each person's message with its
// links named (weblink.Name), as the caller in ctx sees them. What is stored
// and shown stays as typed.
func (n linkNames) history(ctx context.Context, msgs []types.AiConversationMessage) []types.AiConversationMessage {
	out, copied := msgs, false
	for i, m := range msgs {
		if m.Role != "user" || m.Content == "" {
			continue
		}
		named, ok := n[m.Content]
		if !ok {
			named = weblink.Name(ctx, m.Content)
			n[m.Content] = named
		}
		if named == m.Content {
			continue
		}
		if !copied {
			out, copied = slices.Clone(msgs), true
		}
		out[i].Content = named
	}
	return out
}
