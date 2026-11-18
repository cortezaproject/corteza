// Package mention reads the @mentions and the text out of a rich-text value.
package mention

import (
	"html"
	"regexp"
	"strconv"
	"strings"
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
