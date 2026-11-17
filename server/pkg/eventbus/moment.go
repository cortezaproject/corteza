package eventbus

import (
	"fmt"
	"strings"
)

// Moment describes when a before or after trigger fires, as in
// " before a record was created"; empty for other triggers
func Moment(eventType, resourceType string) string {
	var when, verb string

	switch {
	case strings.HasPrefix(eventType, "before"):
		when, verb = "before", eventType[len("before"):]
	case strings.HasPrefix(eventType, "after"):
		when, verb = "after", eventType[len("after"):]
	default:
		return ""
	}

	done, ok := map[string]string{
		"Create":   "created",
		"Update":   "updated",
		"Delete":   "deleted",
		"Undelete": "restored",
		"Organize": "reordered",
	}[verb]
	if !ok {
		return ""
	}

	noun := resourceType
	if i := strings.LastIndex(noun, ":"); i >= 0 {
		noun = noun[i+1:]
	}
	noun = strings.ReplaceAll(noun, "-", " ")

	article := "a"
	if noun != "" && strings.ContainsRune("aeio", rune(noun[0])) {
		article = "an"
	}

	return fmt.Sprintf(" %s %s %s was %s", when, article, noun, done)
}
