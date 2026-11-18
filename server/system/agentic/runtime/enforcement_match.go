package runtime

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/crusttech/human/server/system/types"
)

type (
	// span is a byte range [start, end) of a checked text.
	span struct{ start, end int }

	// word is one word of a checked text, as matched, and where it sits.
	word struct {
		text string
		at   span
	}

	// detector finds one kind of personal data.
	detector struct {
		name string
		find func(text string) []span
	}
)

// redactedMark takes the place of every redacted span.
const redactedMark = "[redacted]"

var (
	emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(?:\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
	// digits with optional spaces, dots, dashes and brackets between them
	phonePattern = regexp.MustCompile(`\+?\(?\d[\d .\-()]{6,}\d`)
	ibanPattern  = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?: ?[A-Z0-9]){11,30}\b`)
	cardPattern  = regexp.MustCompile(`\b\d(?:[ \-]?\d){12,18}\b`)

	detectors = map[string]detector{
		types.RuntimeEnforcementDetectorEmail: {name: types.RuntimeEnforcementDetectorEmail, find: func(t string) []span {
			return spansOf(emailPattern, t, nil)
		}},
		types.RuntimeEnforcementDetectorPhone: {name: types.RuntimeEnforcementDetectorPhone, find: func(t string) []span {
			return spansOf(phonePattern, t, isPhone)
		}},
		types.RuntimeEnforcementDetectorIBAN: {name: types.RuntimeEnforcementDetectorIBAN, find: func(t string) []span {
			return spansOf(ibanPattern, t, ibanValid)
		}},
		types.RuntimeEnforcementDetectorCard: {name: types.RuntimeEnforcementDetectorCard, find: func(t string) []span {
			return spansOf(cardPattern, t, luhnValid)
		}},
	}
)

// KnownDetector says whether name is one of the built-in detectors.
func KnownDetector(name string) bool {
	_, ok := detectors[name]
	return ok
}

func spansOf(re *regexp.Regexp, text string, valid func(string) bool) (out []span) {
	for _, m := range re.FindAllStringIndex(text, -1) {
		if valid == nil || valid(text[m[0]:m[1]]) {
			out = append(out, span{m[0], m[1]})
		}
	}
	return out
}

func digitsOf(s string) []int {
	var d []int
	for _, r := range s {
		if r >= '0' && r <= '9' {
			d = append(d, int(r-'0'))
		}
	}
	return d
}

// isPhone holds a phone number to 9–15 digits, written with a leading + or
// with separators: a bare run of digits is an amount or an ID as often as not.
func isPhone(s string) bool {
	n := len(digitsOf(s))
	if n < 9 || n > 15 {
		return false
	}
	return strings.HasPrefix(s, "+") || strings.ContainsAny(s, " .-()")
}

// luhnValid is the payment card checksum over 13–19 digits.
func luhnValid(s string) bool {
	d := digitsOf(s)
	if len(d) < 13 || len(d) > 19 {
		return false
	}
	sum := 0
	for i := len(d) - 1; i >= 0; i-- {
		v := d[i]
		if (len(d)-1-i)%2 == 1 {
			if v *= 2; v > 9 {
				v -= 9
			}
		}
		sum += v
	}
	return sum%10 == 0
}

// ibanValid is the ISO 13616 mod-97 check.
func ibanValid(s string) bool {
	s = strings.ReplaceAll(s, " ", "")
	if len(s) < 15 || len(s) > 34 {
		return false
	}
	s = s[4:] + s[:4]
	rem := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			rem = (rem*10 + int(r-'0')) % 97
		case r >= 'A' && r <= 'Z':
			rem = (rem*100 + int(r-'A'+10)) % 97
		default:
			return false
		}
	}
	return rem == 1
}

// splitWords cuts text into lowercased words on anything that is not a letter
// or digit, so hyphens and punctuation never separate a match; unless exact,
// each word is reduced to its stem.
func splitWords(text string, exact bool) (out []word) {
	start := -1
	flush := func(end int) {
		if start < 0 {
			return
		}
		w := strings.ToLower(text[start:end])
		if !exact {
			w = stem(w)
		}
		out = append(out, word{text: w, at: span{start, end}})
		start = -1
	}
	for i, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		flush(i)
	}
	flush(len(text))
	return out
}

func wordTexts(ww []word) []string {
	out := make([]string, len(ww))
	for i, w := range ww {
		out[i] = w.text
	}
	return out
}

// runSpans lists where words holds run as consecutive words.
func runSpans(words []word, run []string) (out []span) {
	if len(run) == 0 || len(run) > len(words) {
		return nil
	}
outer:
	for i := 0; i+len(run) <= len(words); i++ {
		for j, w := range run {
			if words[i+j].text != w {
				continue outer
			}
		}
		out = append(out, span{words[i].at.start, words[i+len(run)-1].at.end})
	}
	return out
}

// mask replaces each span of text with the redacted mark; overlapping and
// touching spans become one.
func mask(text string, spans []span) string {
	if len(spans) == 0 {
		return text
	}
	ss := append([]span(nil), spans...)
	sort.Slice(ss, func(i, j int) bool { return ss[i].start < ss[j].start })

	var b strings.Builder
	at := 0
	for i := 0; i < len(ss); {
		cur := ss[i]
		for i++; i < len(ss) && ss[i].start <= cur.end; i++ {
			if ss[i].end > cur.end {
				cur.end = ss[i].end
			}
		}
		if cur.start < at {
			cur.start = at
		}
		b.WriteString(text[at:cur.start])
		b.WriteString(redactedMark)
		at = cur.end
	}
	b.WriteString(text[at:])
	return b.String()
}
