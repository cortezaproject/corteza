package service

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAttachmentMimetypeOfAShortFile(t *testing.T) {
	for name, tc := range map[string]struct {
		data string
		want string
	}{
		"a short note":     {"hello, a short note\n", "text/plain; charset=utf-8"},
		"a long note":      {strings.Repeat("hello, a longer note\n", 40), "text/plain; charset=utf-8"},
		"a short png head": {"\x89PNG\r\n\x1a\n", "image/png"},
		"one byte":         {"a", "text/plain; charset=utf-8"},
	} {
		t.Run(name, func(t *testing.T) {
			r := bytes.NewReader([]byte(tc.data))
			got, err := attachment{}.extractMimetype(r)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			rest, _ := io.ReadAll(r)
			require.Equal(t, tc.data, string(rest), "the reader is left at its start")
		})
	}
}
