package rest

import (
	"net/http"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/service"
)

// chatMaxBodyBytes is the largest chat request: one file at the size limit,
// with room for the multipart envelope.
const chatMaxBodyBytes = service.ChatMaxFileSize + 1<<20

// capChatBody answers 413 to a chat request larger than chatMaxBodyBytes
// before any of it is read, and stops reading one that grows past it.
func capChatBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > chatMaxBodyBytes {
			errors.ServeHTTPWithCode(w, r, http.StatusRequestEntityTooLarge, service.ChatErrFileTooLarge(), true)
			return
		}

		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, chatMaxBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}
