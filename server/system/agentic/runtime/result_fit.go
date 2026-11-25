package runtime

import (
	"encoding/json"
	"fmt"
	"sort"
	"unicode/utf8"
)

// minToolResultBytes is the most of one tool result a model with a small or
// unknown window reads.
const minToolResultBytes = 32 * 1024

// toolResultShare is the part of the model's window one tool result may
// take, at about four bytes a token.
const toolResultShare = 32

// noteRoom is what the note on a cut result is kept within.
const noteRoom = 512

// resultLimitFor is the most of one tool result a model with this window
// reads: a 32nd of the window, never under 32 KiB.
func resultLimitFor(contextWindow int) int {
	return max(minToolResultBytes, contextWindow*4/toolResultShare)
}

// resultBytes is the most of one tool result this conversation's model reads.
func (ts *toolSet) resultBytes() int {
	if ts.resultLimit <= 0 {
		return minToolResultBytes
	}
	return ts.resultLimit
}

// takesLimit reports whether the tool can be asked for fewer items.
func (ts *toolSet) takesLimit(name string) bool {
	props, _ := ts.all[name].InputSchema["properties"].(map[string]any)
	_, ok := props["limit"]
	return ok
}

// fitToolResult cuts a result too big for the model down to whole items of
// its longest list, or failing that to whole characters, and puts a note in
// front saying what was left out and how to get it.
func fitToolResult(result any, serialized []byte, tool string, limit int, takesLimit bool) string {
	if out, ok := fitList(result, tool, limit, takesLimit); ok {
		return out
	}

	keep := max(limit-noteRoom, 0)
	for keep > 0 && keep < len(serialized) && !utf8.RuneStart(serialized[keep]) {
		keep--
	}
	note := fmt.Sprintf("[PARTIAL DATA: %s returned %d KiB; only the first %d KiB are below, cut mid-way, so the JSON is incomplete. "+
		"Ask for less: a narrower filter, fewer fields or one item at a time.]",
		tool, kib(len(serialized)), kib(keep))
	return note + "\n" + string(serialized[:keep])
}

// fitList keeps the first items of the result's longest list that fit,
// dropping the page cursor, which would page past the items left out.
func fitList(result any, tool string, limit int, takesLimit bool) (string, bool) {
	var (
		list  []any
		field string
		with  func([]any) any
	)

	switch v := result.(type) {
	case []any:
		list, with = v, func(items []any) any { return items }
	case map[string]any:
		field = longestList(v)
		if field == "" {
			return "", false
		}
		list = v[field].([]any)
		rest := make(map[string]any, len(v))
		for k, e := range v {
			if k != "nextPageCursor" {
				rest[k] = e
			}
		}
		with = func(items []any) any {
			rest[field] = items
			return rest
		}
	default:
		return "", false
	}

	fits := func(n int) bool {
		b, _ := json.Marshal(with(list[:n]))
		return len(b) <= limit-noteRoom
	}
	n := sort.Search(len(list)+1, func(n int) bool { return !fits(n) }) - 1
	if n < 1 {
		return "", false
	}
	if n == len(list) {
		// Every item fits: only the margin for a note did not, so nothing
		// is left out and the cursor stays.
		b, _ := json.Marshal(result)
		return string(b), true
	}

	body, _ := json.Marshal(with(list[:n]))
	where := ""
	if field != "" {
		where = fmt.Sprintf(" in %q", field)
	}
	again := "Call it again for fewer at a time"
	if takesLimit {
		again = fmt.Sprintf(`Call it again with "limit": %d or fewer`, n)
	}
	note := fmt.Sprintf("[PARTIAL DATA: %s returned %d items%s; only the first %d are below, to fit this conversation. "+
		"The other %d are not in this result. %s, or narrow it with a filter.]",
		tool, len(list), where, n, len(list)-n, again)
	return note + "\n" + string(body), true
}

// longestList is the field of m holding the biggest list, "" when none does.
func longestList(m map[string]any) string {
	best, size := "", 0
	for k, v := range m {
		items, ok := v.([]any)
		if !ok || len(items) == 0 {
			continue
		}
		b, _ := json.Marshal(items)
		if len(b) > size || len(b) == size && k < best {
			best, size = k, len(b)
		}
	}
	return best
}

func kib(n int) int { return (n + 512) / 1024 }
