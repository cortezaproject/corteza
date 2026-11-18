package rest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCapChatBody(t *testing.T) {
	var reached bool
	var readErr error
	h := capChatBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		_, readErr = io.Copy(io.Discard, r.Body)
	}))

	serve := func(size, declared int64) int {
		reached, readErr = false, nil
		req := httptest.NewRequest(http.MethodPost, "/chat/rooms/1/attachments", io.LimitReader(zeros{}, size))
		req.ContentLength = declared
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	require.Equal(t, http.StatusOK, serve(chatMaxBodyBytes, chatMaxBodyBytes))
	require.True(t, reached)
	require.NoError(t, readErr, "a body at the cap is read whole")

	require.Equal(t, http.StatusRequestEntityTooLarge, serve(chatMaxBodyBytes+1, chatMaxBodyBytes+1))
	require.False(t, reached, "a declared oversize body never reaches the handler")

	serve(chatMaxBodyBytes+1, -1)
	require.True(t, reached)
	var tooLarge *http.MaxBytesError
	require.ErrorAs(t, readErr, &tooLarge, "an undeclared oversize body stops at the cap")
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}
