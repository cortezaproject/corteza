package service

import "testing"

// TL;DR: a reaction is exactly one emoji, however many code points it takes.
func TestChat_IsOneEmoji(t *testing.T) {
	for in, want := range map[string]bool{
		"👍":       true,
		"👍🏽":      true,
		"❤️":      true,
		"🎉":       true,
		"👨‍👩‍👧‍👦": true,
		"🏳️‍🌈":    true,
		"🇸🇮":      true,
		"🏴󠁧󠁢󠁳󠁣󠁴󠁿": true,
		"1️⃣":     true,
		"©️":      true,

		"":          false,
		"👍👍":        false,
		"🇸":         false,
		"🇸🇮🇸":       false,
		"a":         false,
		"1":         false,
		"👍 ":        false,
		"<b>👍</b>":  false,
		"ok":        false,
		"‍":         false,
		"🎉🎉🎉🎉🎉🎉🎉🎉🎉": false,
	} {
		if got := isOneEmoji(in); got != want {
			t.Errorf("isOneEmoji(%q) = %v, want %v", in, got, want)
		}
	}
}
