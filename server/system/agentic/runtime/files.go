package runtime

import (
	"context"
	"slices"
	"unicode/utf8"

	"github.com/crusttech/human/server/pkg/inputguard"

	"github.com/crusttech/human/server/system/types"
)

// fileShare is the part of the model's window a message's files may fill,
// together: a quarter.
const fileShare = 4

// fitFiles cuts each file's text to what the model reads of it: no more than
// one tool result, and the files of one message within a quarter of the
// window between them. A cut file says so, and the model is told.
func fitFiles(files []types.AiConversationFile, contextWindow int) []types.AiConversationFile {
	if len(files) == 0 {
		return files
	}
	limit := resultLimitFor(contextWindow)
	if contextWindow > 0 {
		limit = min(limit, max(minToolResultBytes/len(files), contextWindow*4/fileShare/len(files)))
	}
	out := slices.Clone(files)
	for i := range out {
		if len(out[i].Text) <= limit {
			continue
		}
		keep := limit
		for keep > 0 && !utf8.RuneStart(out[i].Text[keep]) {
			keep--
		}
		out[i].Text, out[i].Cut = out[i].Text[:keep], true
	}
	return out
}

// knowledgeFor is the knowledge context for a question; a message of files
// alone asks nothing to search for.
func (r *runtime) knowledgeFor(ctx context.Context, agent *types.Agent, kbs types.KnowledgeBaseSet, input string, cite *citations) (types.AiConversationMessage, bool) {
	if input == "" {
		return types.AiConversationMessage{}, false
	}
	return r.knowledgeContextMessage(ctx, agent, kbs, input, cite)
}

// A file is screened in parts the built-in guard reads whole, each reaching
// back over the end of the one before, so a phrase split between two is
// whole in one of them.
const (
	guardChunkBytes   = inputguard.DefaultMaxLength - 2000
	guardChunkOverlap = 1000
)

// guardChunks is text in the parts the guard reads, cut on whole characters.
func guardChunks(text string) []string {
	if text == "" {
		return nil
	}
	var out []string
	for start := 0; ; {
		end := min(start+guardChunkBytes, len(text))
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end--
		}
		out = append(out, text[start:end])
		if end == len(text) {
			return out
		}
		next := end - guardChunkOverlap
		for next > start && !utf8.RuneStart(text[next]) {
			next--
		}
		start = max(next, start+1)
	}
}
