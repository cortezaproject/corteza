package service

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestSearchSnippet(t *testing.T) {
	req := require.New(t)

	req.Equal("", SearchSnippet("Nothing of the kind", "wren"))
	req.Equal("", SearchSnippet("", "wren"))
	req.Equal("", SearchSnippet("Wren counts", ""))
	req.Equal("Wren counts by day", SearchSnippet("  Wren   counts\nby day ", "WREN"))

	long := strings.Repeat("alpha ", 60) + "the wren counts " + strings.Repeat("omega ", 60)
	got := SearchSnippet(long, "wren")
	req.Contains(got, "wren")
	req.True(strings.HasPrefix(got, "…") && strings.HasSuffix(got, "…"), got)
	req.LessOrEqual(utf8.RuneCountInString(got), searchSnippetLength+2)

	req.True(strings.HasPrefix(SearchSnippet("Wren "+strings.Repeat("omega ", 60), "wren"), "Wren"))
	req.True(strings.HasSuffix(SearchSnippet(strings.Repeat("alpha ", 60)+"wren", "wren"), "wren"))

	req.Contains(SearchSnippet(strings.Repeat("žžž ", 60)+"Jože "+strings.Repeat("ččč ", 60), "jože"), "Jože")
}
