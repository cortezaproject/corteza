package system

import (
	"net/http"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/service"
)

func Test_chat_upload_refuses_an_oversize_body_unread(t *testing.T) {
	h := newHelper(t)

	h.apiInit().
		Post("/chat/rooms/1/attachments").
		Header("Content-Type", "multipart/form-data; boundary=x").
		Body(strings.Repeat("a", int(service.ChatMaxFileSize)+2<<20)).
		Expect(t).
		Status(http.StatusRequestEntityTooLarge).
		End()
}
