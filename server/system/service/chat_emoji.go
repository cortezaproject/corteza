package service

import "unicode/utf8"

// isOneEmoji is whether s is a single emoji as people pick them: one
// pictograph with its skin tone, variation selector and zero-width-joined
// parts, a flag (two regional indicators), or a keycap.
func isOneEmoji(s string) bool {
	if s == "" || len(s) > 32 || !utf8.ValidString(s) {
		return false
	}

	var (
		bases    int
		regional int
		keycap   bool
		joined   bool
		keyBase  bool
	)
	for _, r := range s {
		switch {
		case r == 0x200D: // zero-width joiner
			joined = true
			continue
		case r == 0xFE0F || r == 0xFE0E: // variation selectors
			continue
		case r >= 0x1F3FB && r <= 0x1F3FF: // skin tones
			continue
		case r >= 0xE0020 && r <= 0xE007F: // tag characters (subdivision flags)
			continue
		case r == 0x20E3: // combining keycap
			keycap = true
			continue
		case r >= 0x1F1E6 && r <= 0x1F1FF: // regional indicators
			regional++
			if regional%2 == 1 {
				bases++
			}
		case r == '#' || r == '*' || (r >= '0' && r <= '9'):
			keyBase = true
			bases++
		case isPictograph(r):
			if !joined {
				bases++
			}
		default:
			return false
		}
		joined = false
	}

	if keyBase && !keycap {
		return false
	}
	return bases == 1 && regional%2 == 0
}

// isPictograph is whether r is in the Unicode blocks emoji are drawn from.
func isPictograph(r rune) bool {
	switch {
	case r >= 0x1F000 && r <= 0x1FAFF,
		r >= 0x2600 && r <= 0x27BF,
		r >= 0x2300 && r <= 0x23FF,
		r >= 0x2B00 && r <= 0x2BFF,
		r >= 0x2190 && r <= 0x21FF,
		r >= 0x25A0 && r <= 0x25FF,
		r >= 0x2900 && r <= 0x297F,
		r == 0x00A9, r == 0x00AE, r == 0x203C, r == 0x2049, r == 0x2122, r == 0x2139,
		r == 0x24C2, r == 0x3030, r == 0x303D, r == 0x3297, r == 0x3299:
		return true
	}
	return false
}
