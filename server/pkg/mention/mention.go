// Package mention reads the @mentions and the text out of a rich-text value.
package mention

import (
	"html"
	"regexp"
	"strconv"
	"strings"

	nethtml "golang.org/x/net/html"
)

var (
	span     = regexp.MustCompile(`<span\b[^>]*\bdata-type="mention"[^>]*>`)
	spanID   = regexp.MustCompile(`\bdata-id="(\d+)"`)
	blockTag = regexp.MustCompile(`(?i)<(/?(p|div|li|ul|ol|h[1-6]|blockquote|tr|td|th|pre)\b[^>]*|br\s*/?)>`)
	htmlTag  = regexp.MustCompile(`<[^>]*>`)
	spaceRun = regexp.MustCompile(`\s+`)
)

// UserIDs are the users a rich-text value mentions, in order of first
// mention.
func UserIDs(content string) (ids []uint64) {
	seen := map[uint64]bool{}
	for _, s := range span.FindAllString(content, -1) {
		m := spanID.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		id, err := strconv.ParseUint(m[1], 10, 64)
		if err != nil || id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return
}

// Everyone is whether a rich-text value mentions everyone it reaches: the
// mention of user 0, written @room.
func Everyone(content string) bool {
	for _, s := range span.FindAllString(content, -1) {
		if m := spanID.FindStringSubmatch(s); m != nil && strings.TrimLeft(m[1], "0") == "" {
			return true
		}
	}
	return false
}

// AssistantID is the data-id of the chip that calls on the assistant,
// written @Human.
const AssistantID = "human"

var spanAssistant = regexp.MustCompile(`\bdata-id="` + AssistantID + `"`)

// Assistant is whether a rich-text value calls on the assistant.
func Assistant(content string) bool {
	for _, s := range span.FindAllString(content, -1) {
		if spanAssistant.MatchString(s) {
			return true
		}
	}
	return false
}

// PlainText is a rich-text value as one line of text.
func PlainText(content string) string {
	text := htmlTag.ReplaceAllString(blockTag.ReplaceAllString(content, " "), "")
	return strings.TrimSpace(spaceRun.ReplaceAllString(html.UnescapeString(text), " "))
}

// PlainTextWithIDs is PlainText with each chip that mentions a person by ID
// followed by that ID: "@Ana (user 12)". Chips for everyone and for the
// assistant read as their text alone.
func PlainTextWithIDs(content string) string {
	var (
		z   = nethtml.NewTokenizer(strings.NewReader(content))
		out strings.Builder
	)
	for {
		tt := z.Next()
		if tt == nethtml.ErrorToken {
			return PlainText(out.String())
		}
		out.Write(z.Raw())
		if tt != nethtml.StartTagToken {
			continue
		}
		id, ok := chipUserID(z.Token())
		if !ok {
			continue
		}

		// the chip, up to the span that closes it
		for depth := 1; depth > 0; {
			switch z.Next() {
			case nethtml.ErrorToken:
				depth = 0
				continue
			case nethtml.StartTagToken:
				if n, _ := z.TagName(); string(n) == "span" {
					depth++
				}
			case nethtml.EndTagToken:
				if n, _ := z.TagName(); string(n) == "span" {
					depth--
				}
			}
			out.Write(z.Raw())
		}
		out.WriteString(" (user " + strconv.FormatUint(id, 10) + ")")
	}
}

// Relabel is a rich-text value with each chip that mentions a person by ID
// made to say who it names: "@" and the name label gives for that ID, in its
// text and its data-label. A chip label has no name for is left as its text
// alone, so it mentions nobody. Chips for everyone (0) and for the assistant
// stay as they are.
func Relabel(content string, label func(id uint64) (string, bool)) string {
	var (
		z   = nethtml.NewTokenizer(strings.NewReader(content))
		out strings.Builder
	)
	for {
		tt := z.Next()
		if tt == nethtml.ErrorToken {
			return out.String()
		}
		raw := string(z.Raw())
		if tt != nethtml.StartTagToken {
			out.WriteString(raw)
			continue
		}
		t := z.Token()
		id, ok := chipUserID(t)
		if !ok {
			out.WriteString(raw)
			continue
		}

		// the chip's text, up to the span that closes it
		var text strings.Builder
		for depth := 1; depth > 0; {
			switch z.Next() {
			case nethtml.ErrorToken:
				depth = 0
			case nethtml.TextToken:
				text.Write(z.Text())
			case nethtml.StartTagToken:
				if n, _ := z.TagName(); string(n) == "span" {
					depth++
				}
			case nethtml.EndTagToken:
				if n, _ := z.TagName(); string(n) == "span" {
					depth--
				}
			}
		}

		name, ok := label(id)
		if !ok {
			out.WriteString(html.EscapeString(text.String()))
			continue
		}
		out.WriteString("<span")
		for _, a := range t.Attr {
			val := a.Val
			if a.Key == "data-label" {
				val = name
			}
			out.WriteString(" " + a.Key + `="` + html.EscapeString(val) + `"`)
		}
		out.WriteString(">" + html.EscapeString("@"+name) + "</span>")
	}
}

// chipUserID is the person a mention chip's start tag names; none for a tag
// that is no chip, or a chip for everyone or for the assistant.
func chipUserID(t nethtml.Token) (uint64, bool) {
	if t.Data != "span" {
		return 0, false
	}
	var chip bool
	var id uint64
	for _, a := range t.Attr {
		switch a.Key {
		case "data-type":
			chip = a.Val == "mention"
		case "data-id":
			id, _ = strconv.ParseUint(a.Val, 10, 64)
		}
	}
	return id, chip && id != 0
}
