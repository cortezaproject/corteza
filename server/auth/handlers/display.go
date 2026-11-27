package handlers

import (
	"strings"
	"unicode"
)

// Initials is what an avatar shows for a name: the first letter of its first
// two words.
func Initials(name string) string {
	out := make([]rune, 0, 2)
	for _, word := range strings.Fields(name) {
		first := []rune(word)[0]
		if !unicode.IsLetter(first) && !unicode.IsDigit(first) {
			continue
		}

		out = append(out, unicode.ToUpper(first))
		if len(out) == 2 {
			break
		}
	}

	return string(out)
}

// The first marker found names the browser, so a browser that also carries
// another's marker (Edge and Opera carry Chrome's, Chrome carries Safari's)
// comes before it.
var browserMarkers = [][2]string{
	{"Edg/", "Edge"},
	{"EdgA/", "Edge"},
	{"EdgiOS/", "Edge"},
	{"OPR/", "Opera"},
	{"Opera", "Opera"},
	{"Firefox/", "Firefox"},
	{"FxiOS/", "Firefox"},
	{"Chrome/", "Chrome"},
	{"CriOS/", "Chrome"},
	{"Safari/", "Safari"},
}

// iPhone and iPad user agents say "like Mac OS X" and Android ones say
// "Linux", so the phones come first.
var systemMarkers = [][2]string{
	{"iPhone", "iOS"},
	{"iPad", "iOS"},
	{"Android", "Android"},
	{"Windows", "Windows"},
	{"CrOS", "ChromeOS"},
	{"Mac OS X", "macOS"},
	{"Macintosh", "macOS"},
	{"Linux", "Linux"},
}

// BrowserName names the browser a user agent string belongs to, "" when it is
// none of the common ones.
func BrowserName(userAgent string) string {
	return firstMarker(userAgent, browserMarkers)
}

// BrowserSystem names the operating system in a user agent string, "" when it
// is none of the common ones.
func BrowserSystem(userAgent string) string {
	return firstMarker(userAgent, systemMarkers)
}

func firstMarker(s string, markers [][2]string) string {
	for _, m := range markers {
		if strings.Contains(s, m[0]) {
			return m[1]
		}
	}

	return ""
}
