package runtime

import "strings"

// screenDeltas passes streamed text on to fn without ever letting the canary
// token through. Text that could be the start of the token is held until the
// next piece shows it is not; once the token appears nothing more of that call
// is passed on, and the final reply is blocked as a whole by screenCanary.
func screenDeltas(fn func(Delta), token string) func(Delta) {
	if fn == nil {
		return nil
	}
	if token == "" {
		return func(d Delta) {
			if d.Kind != deltaFlush {
				fn(d)
			}
		}
	}
	held := map[string]string{}
	blocked := map[string]bool{}

	return func(d Delta) {
		if d.Kind == deltaFlush {
			for kind, text := range held {
				if text != "" && !blocked[kind] {
					fn(Delta{Kind: kind, Text: text})
				}
			}
			held, blocked = map[string]string{}, map[string]bool{}
			return
		}
		if blocked[d.Kind] {
			return
		}

		text := held[d.Kind] + d.Text
		if strings.Contains(text, token) {
			blocked[d.Kind] = true
			held[d.Kind] = ""
			return
		}

		keep := partialSuffix(text, token)
		held[d.Kind] = text[len(text)-keep:]
		if out := text[:len(text)-keep]; out != "" {
			fn(Delta{Kind: d.Kind, Text: out})
		}
	}
}

// deltaFlush ends one model call's stream: text held back is let through.
const deltaFlush = "flush"

// partialSuffix is the length of the longest end of text that is a start of
// token.
func partialSuffix(text, token string) int {
	n := len(token) - 1
	if n > len(text) {
		n = len(text)
	}
	for ; n > 0; n-- {
		if strings.HasSuffix(text, token[:n]) {
			return n
		}
	}
	return 0
}
