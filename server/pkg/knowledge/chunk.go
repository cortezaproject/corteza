package knowledge

import (
	"strings"
)

// Passage is a piece of a document small enough to hand a model as one
// search hit.
type Passage struct {
	Ref     string
	Heading string
	Text    string
}

const (
	// PassageWords is roughly how many words a passage holds.
	PassageWords = 300
	// overlapWords is how many words of a passage open the next one, so a
	// sentence cut at the boundary is whole in one of them.
	overlapWords = 40
)

// Chunk splits a document into passages of about size words. A passage never
// crosses a section, so its Ref and Heading hold for all of its text; inside a
// section it breaks at paragraph ends, and a paragraph longer than a passage
// breaks between words. Each passage after the first in a section opens with
// the last words of the one before.
func Chunk(doc Document, size int) []Passage {
	if size <= 0 {
		size = PassageWords
	}
	overlap := min(overlapWords, size/4)

	var out []Passage
	for _, s := range doc.Sections {
		var (
			lines [][]string // the passage being built, one slice per paragraph
			count int        // words in lines
			fresh int        // words in lines that no earlier passage holds
		)
		emit := func() {
			if fresh == 0 {
				return
			}
			parts := make([]string, 0, len(lines))
			for _, l := range lines {
				if len(l) > 0 {
					parts = append(parts, strings.Join(l, " "))
				}
			}
			out = append(out, Passage{Ref: s.Ref, Heading: s.Heading, Text: strings.Join(parts, "\n")})

			// carry the last words over as the next passage's opening
			var carried []string
			for i := len(lines) - 1; i >= 0 && len(carried) < overlap; i-- {
				need := overlap - len(carried)
				l := lines[i]
				if len(l) > need {
					l = l[len(l)-need:]
				}
				carried = append(append([]string(nil), l...), carried...)
			}
			lines, count, fresh = nil, len(carried), 0
			if len(carried) > 0 {
				lines = [][]string{carried}
			}
		}

		for _, para := range paragraphs(s.Text) {
			words := strings.Fields(para)
			if fresh > 0 && count+len(words) > size {
				emit()
			}
			lines = append(lines, nil)
			for len(words) > 0 {
				if count >= size {
					emit()
					lines = append(lines, nil)
				}
				n := min(size-count, len(words))
				lines[len(lines)-1] = append(lines[len(lines)-1], words[:n]...)
				words = words[n:]
				count += n
				fresh += n
			}
		}
		emit()
	}
	return out
}

// paragraphs splits text at blank lines; a single line break inside a
// paragraph is a space.
func paragraphs(text string) []string {
	var out []string
	for _, p := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
