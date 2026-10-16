package objstore

import (
	"errors"
	"io"
	"io/fs"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type openRecorder struct {
	Store
	opened []string
}

func (r *openRecorder) Open(string) (io.ReadSeekCloser, error) {
	r.opened = append(r.opened, "with retry")
	return nil, fs.ErrNotExist
}

func (r *openRecorder) OpenOnce(string) (io.ReadSeekCloser, error) {
	r.opened = append(r.opened, "once")
	return nil, fs.ErrNotExist
}

type retryOnly struct {
	Store
	opened int
}

func (r *retryOnly) Open(string) (io.ReadSeekCloser, error) {
	r.opened++
	return nil, fs.ErrNotExist
}

func TestOpenWritten(t *testing.T) {
	t.Run("a file written moments ago gets the store's time to appear", func(t *testing.T) {
		s := &openRecorder{}
		_, err := OpenWritten(s, "a.png", time.Now().Add(-5*time.Second))

		require.Equal(t, []string{"with retry"}, s.opened)
		require.True(t, errors.Is(err, fs.ErrNotExist))
	})

	t.Run("an older file is opened once, so a missing one is reported at once", func(t *testing.T) {
		s := &openRecorder{}
		_, err := OpenWritten(s, "a.png", time.Now().Add(-2*time.Minute))

		require.Equal(t, []string{"once"}, s.opened)
		require.True(t, errors.Is(err, fs.ErrNotExist))
	})

	t.Run("a store that cannot open once opens as it always does", func(t *testing.T) {
		s := &retryOnly{}
		_, _ = OpenWritten(s, "a.png", time.Now().Add(-2*time.Minute))

		require.Equal(t, 1, s.opened)
	})
}
