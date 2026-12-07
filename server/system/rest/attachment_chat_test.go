package rest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// chatFileStub is an attachment service holding one chat file.
type chatFileStub struct {
	service.AttachmentService
	att *types.Attachment
}

func (s chatFileStub) FindByID(_ context.Context, id uint64) (*types.Attachment, error) {
	if id != s.att.ID {
		return nil, service.AttachmentErrNotFound()
	}
	return s.att, nil
}

func (s chatFileStub) OpenOriginal(*types.Attachment) (io.ReadSeekCloser, error) {
	return nopSeekCloser{strings.NewReader("the offer is 90k")}, nil
}

func (s chatFileStub) OpenPreview(*types.Attachment) (io.ReadSeekCloser, error) {
	return s.OpenOriginal(nil)
}

type nopSeekCloser struct{ io.ReadSeeker }

func (nopSeekCloser) Close() error { return nil }

// TL;DR: a file sent in a chat room is served only through the room's own
// address; the general attachment address neither describes it, nor signs a
// link to it, nor serves it, whoever asks and whatever kind the URL names.
// Example: Cene, signed in and outside the room, asks /attachment/chat/<id>
// for the file's details, then for the file with a signature made for him.
func TestAttachment_ChatFilesAreNotServedHere(t *testing.T) {
	prev := auth.DefaultSigner
	auth.DefaultSigner = auth.HmacSigner("test")
	t.Cleanup(func() { auth.DefaultSigner = prev })

	const cene = uint64(42)
	att := &types.Attachment{ID: 7, OwnerID: 1, Kind: types.AttachmentKindChat, Name: "offer.pdf"}
	ctrl := Attachment{attachment: chatFileStub{att: att}}
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(cene))
	sign := auth.DefaultSigner.Sign(cene, att.ID)

	served := func(t *testing.T, h interface{}) int {
		t.Helper()
		fn, ok := h.(func(http.ResponseWriter, *http.Request))
		require.True(t, ok)
		rec := httptest.NewRecorder()
		fn(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		require.NotContains(t, rec.Body.String(), "90k")
		return rec.Code
	}

	for _, kind := range []string{types.AttachmentKindChat, types.AttachmentKindSettings, types.AttachmentKindAvatar, "record"} {
		t.Run("asked as "+kind, func(t *testing.T) {
			p, err := ctrl.Read(ctx, &request.AttachmentRead{Kind: kind, AttachmentID: att.ID})
			require.Error(t, err)
			require.Nil(t, p)

			h, err := ctrl.Original(ctx, &request.AttachmentOriginal{Kind: kind, AttachmentID: att.ID, Name: att.Name, UserID: cene, Sign: sign})
			if err == nil {
				require.Equal(t, http.StatusNotFound, served(t, h))
			}

			h, err = ctrl.Preview(ctx, &request.AttachmentPreview{Kind: kind, AttachmentID: att.ID, Ext: "jpg", UserID: cene, Sign: sign})
			if err == nil {
				require.Equal(t, http.StatusNotFound, served(t, h))
			}

			_, err = ctrl.Delete(ctx, &request.AttachmentDelete{Kind: kind, AttachmentID: att.ID})
			require.Error(t, err)
		})
	}
}

// TL;DR: a file sent to an agent is served only through its conversation;
// the general attachment address gives its own uploader nothing either.
// Example: Ana, who sent the file, asks /attachment/ai-conversation/<id>
// for its details, the file and its deletion.
func TestAttachment_ConversationFilesAreNotServedHere(t *testing.T) {
	prev := auth.DefaultSigner
	auth.DefaultSigner = auth.HmacSigner("test")
	t.Cleanup(func() { auth.DefaultSigner = prev })

	const ana = uint64(1)
	att := &types.Attachment{ID: 7, OwnerID: ana, Kind: types.AttachmentKindAiConversation, Name: "offer.pdf"}
	ctrl := Attachment{attachment: chatFileStub{att: att}}
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(ana))
	sign := auth.DefaultSigner.Sign(ana, att.ID)

	for _, kind := range []string{types.AttachmentKindAiConversation, types.AttachmentKindSettings} {
		t.Run("asked as "+kind, func(t *testing.T) {
			p, err := ctrl.Read(ctx, &request.AttachmentRead{Kind: kind, AttachmentID: att.ID})
			require.Error(t, err)
			require.Nil(t, p)

			h, err := ctrl.Original(ctx, &request.AttachmentOriginal{Kind: kind, AttachmentID: att.ID, Name: att.Name, UserID: ana, Sign: sign})
			if err == nil {
				fn, ok := h.(func(http.ResponseWriter, *http.Request))
				require.True(t, ok)
				rec := httptest.NewRecorder()
				fn(rec, httptest.NewRequest(http.MethodGet, "/", nil))
				require.NotContains(t, rec.Body.String(), "90k")
				require.Equal(t, http.StatusNotFound, rec.Code)
			}

			_, err = ctrl.Delete(ctx, &request.AttachmentDelete{Kind: kind, AttachmentID: att.ID})
			require.Error(t, err)
		})
	}
}
