package google

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWrapperRequestURL(t *testing.T) {
	w := NewWrapper("https://www.googleapis.com/drive/v3", 1)

	cases := map[string]string{
		"/files":       "https://www.googleapis.com/drive/v3/files",
		"files/f-1":    "https://www.googleapis.com/drive/v3/files/f-1",
		":batchUpdate": "https://www.googleapis.com/drive/v3:batchUpdate",
		"https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart": "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart",
	}
	for path, want := range cases {
		got, err := w.requestURL(path)
		require.NoError(t, err, path)
		require.Equal(t, want, got, path)
	}

	for _, path := range []string{
		"https://evil.example.com/drive/v3/files",
		"http://www.googleapis.com/upload/drive/v3/files",
		"https://www.googleapis.com.evil.example.com/files",
	} {
		_, err := w.requestURL(path)
		require.ErrorContains(t, err, "is not on the connection's host", path)
	}
}
