package service

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"strconv"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// withChatFiles gives a chat test service an in-memory file store.
func withChatFiles(t *testing.T, svc *chat, log actionlog.Recorder) {
	t.Helper()
	fs, err := plain.NewWithAfero(afero.NewMemMapFs(), "test")
	require.NoError(t, err)
	svc.files = &attachment{actionlog: log, files: fs, store: svc.store, logger: zap.NewNop()}
}

func chatPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for x := 0; x < 40; x++ {
		img.Set(x, x%30, color.RGBA{R: 220, G: 100, B: 80, A: 255})
	}
	buf := &bytes.Buffer{}
	require.NoError(t, png.Encode(buf, img))
	return buf.Bytes()
}

func readAll(t *testing.T, r io.ReadSeekCloser) []byte {
	t.Helper()
	defer r.Close()
	b, err := io.ReadAll(r)
	require.NoError(t, err)
	return b
}

// TL;DR: a file sent in a room is fetched by the room's people and by nobody
// else: not someone outside it, not someone who left it, and not anyone once
// the message is deleted.
// Example: Ana sends Bor the offer as a PDF; Cene, who knows both IDs, gets
// nothing, and neither does Bor after he is removed.
func TestChat_OnlyTheRoomsPeopleFetchItsFiles(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	withChatFiles(t, svc, log)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Deal", []uint64{bor}, "", "")
	require.NoError(t, err)

	pdf := []byte("%PDF-1.4 the offer is 90k")
	up, err := svc.Upload(as(ana), room.ID, "offer.pdf", int64(len(pdf)), bytes.NewReader(pdf))
	require.NoError(t, err)
	attID, _ := strconv.ParseUint(up.AttachmentID, 10, 64)

	msg, err := svc.Post(as(ana), room.ID, "", attID)
	require.NoError(t, err)
	require.Len(t, msg.Meta.Attachments, 1)
	require.Equal(t, "offer.pdf", msg.Meta.Attachments[0].Name)

	t.Run("the room's people fetch it", func(t *testing.T) {
		for _, who := range []uint64{ana, bor} {
			att, fh, err := svc.OpenFile(as(who), room.ID, attID, false)
			require.NoError(t, err)
			require.Equal(t, "offer.pdf", att.Name)
			require.Equal(t, pdf, readAll(t, fh))
		}
	})

	t.Run("someone outside the room cannot fetch it", func(t *testing.T) {
		_, fh, err := svc.OpenFile(as(cene), room.ID, attID, false)
		require.Error(t, err)
		require.Nil(t, fh)
		_, fh, err = svc.OpenFile(as(cene), room.ID, attID, true)
		require.Error(t, err)
		require.Nil(t, fh)

		// nor through a room of their own
		own, err := svc.CreateRoom(as(cene), types.ChatRoomKindRoom, "Mine", nil, "", "")
		require.NoError(t, err)
		_, fh, err = svc.OpenFile(as(cene), own.ID, attID, false)
		require.Error(t, err)
		require.Nil(t, fh)

		// nor by uploading into it or claiming the file for a message of theirs
		_, err = svc.Upload(as(cene), room.ID, "x.txt", 1, bytes.NewReader([]byte("x")))
		require.Error(t, err)
		_, err = svc.Post(as(cene), own.ID, "", attID)
		require.Error(t, err)
	})

	t.Run("nobody signed in fetches it", func(t *testing.T) {
		_, fh, err := svc.OpenFile(as(0), room.ID, attID, false)
		require.Error(t, err)
		require.Nil(t, fh)
	})

	t.Run("someone removed from the room cannot fetch it any more", func(t *testing.T) {
		require.NoError(t, svc.RemoveMember(as(ana), room.ID, bor))
		_, fh, err := svc.OpenFile(as(bor), room.ID, attID, false)
		require.Error(t, err)
		require.Nil(t, fh)
	})

	t.Run("nobody fetches it once the message is deleted", func(t *testing.T) {
		_, err := svc.Delete(as(ana), room.ID, msg.ID)
		require.NoError(t, err)
		_, fh, err := svc.OpenFile(as(ana), room.ID, attID, false)
		require.Error(t, err)
		require.Nil(t, fh)

		a, err := store.LookupAttachmentByID(as(ana), svc.store, attID)
		require.NoError(t, err)
		require.NotNil(t, a.DeletedAt, "the file's record goes with the message")
	})
}

// TL;DR: an uploaded file belongs to its uploader and its room until it is
// sent; nobody else can send it, and it cannot be sent twice or elsewhere.
// Example: Bor tries to send Ana's unsent upload; Ana tries to send her
// upload into another room, then twice.
func TestChat_AnUploadIsSentOnceByItsUploaderInItsRoom(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	withChatFiles(t, svc, log)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	require.NoError(t, err)
	other, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Other", []uint64{bor}, "", "")
	require.NoError(t, err)

	up, err := svc.Upload(as(ana), room.ID, "notes.txt", 5, bytes.NewReader([]byte("notes")))
	require.NoError(t, err)
	attID, _ := strconv.ParseUint(up.AttachmentID, 10, 64)

	t.Run("an unsent upload is its uploader's alone", func(t *testing.T) {
		_, _, err := svc.OpenFile(as(bor), room.ID, attID, false)
		require.Error(t, err)
		_, err = svc.Post(as(bor), room.ID, "mine now", attID)
		require.Error(t, err)
		require.Error(t, svc.Discard(as(bor), room.ID, attID))
	})

	t.Run("it is sent only in the room it was uploaded to", func(t *testing.T) {
		_, err := svc.Post(as(ana), other.ID, "", attID)
		require.Error(t, err)
	})

	t.Run("it is sent once", func(t *testing.T) {
		_, err := svc.Post(as(ana), room.ID, "", attID)
		require.NoError(t, err)
		_, err = svc.Post(as(ana), room.ID, "again", attID)
		require.Error(t, err)
		require.Error(t, svc.Discard(as(ana), room.ID, attID), "a sent file goes with its message, not on its own")
	})

	t.Run("a discarded upload is gone", func(t *testing.T) {
		up, err := svc.Upload(as(ana), room.ID, "draft.txt", 5, bytes.NewReader([]byte("draft")))
		require.NoError(t, err)
		id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
		require.NoError(t, svc.Discard(as(ana), room.ID, id))
		_, err = svc.Post(as(ana), room.ID, "", id)
		require.Error(t, err)
	})
}

// TL;DR: a message carries at most ten files of at most 25 MB each, and files
// alone make a message.
func TestChat_FileLimits(t *testing.T) {
	svc, log, _, as, ana, bor, _, _ := newChatTest(t)
	withChatFiles(t, svc, log)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)

	_, err = svc.Upload(as(ana), room.ID, "huge.bin", ChatMaxFileSize+1, bytes.NewReader([]byte("x")))
	require.Error(t, err)
	_, err = svc.Upload(as(ana), room.ID, "empty.txt", 0, bytes.NewReader(nil))
	require.Error(t, err)

	ids := make([]uint64, 0, types.ChatMaxAttachments+1)
	for i := 0; i <= types.ChatMaxAttachments; i++ {
		up, err := svc.Upload(as(ana), room.ID, "f.txt", 1, bytes.NewReader([]byte("f")))
		require.NoError(t, err)
		id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
		ids = append(ids, id)
	}
	_, err = svc.Post(as(ana), room.ID, "", ids...)
	require.Error(t, err, "eleven files are one too many")

	msg, err := svc.Post(as(ana), room.ID, "", ids[:types.ChatMaxAttachments]...)
	require.NoError(t, err)
	require.Len(t, msg.Meta.Attachments, types.ChatMaxAttachments)

	_, err = svc.Post(as(ana), room.ID, "")
	require.Error(t, err, "no text and no files is no message")

	t.Run("a files-only message keeps its files when its text is edited away", func(t *testing.T) {
		up, err := svc.Upload(as(ana), room.ID, "g.txt", 1, bytes.NewReader([]byte("g")))
		require.NoError(t, err)
		id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
		m, err := svc.Post(as(ana), room.ID, "caption", id)
		require.NoError(t, err)
		m, err = svc.Edit(as(ana), room.ID, m.ID, "")
		require.NoError(t, err)
		require.Len(t, m.Meta.Attachments, 1)
	})
}

// TL;DR: a picture gets a preview and its size; other files are served as
// they are.
func TestChat_PicturesHaveAPreview(t *testing.T) {
	svc, log, _, as, ana, bor, _, _ := newChatTest(t)
	withChatFiles(t, svc, log)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)

	pic := chatPNG(t)
	up, err := svc.Upload(as(ana), room.ID, "banner.png", int64(len(pic)), bytes.NewReader(pic))
	require.NoError(t, err)
	require.True(t, up.Preview)
	require.Equal(t, 40, up.Width)
	require.Equal(t, 30, up.Height)

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	upSvg, err := svc.Upload(as(ana), room.ID, "logo.svg", int64(len(svg)), bytes.NewReader(svg))
	require.NoError(t, err, "a file the server cannot preview is still a file")
	require.False(t, upSvg.Preview)

	id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
	idSvg, _ := strconv.ParseUint(upSvg.AttachmentID, 10, 64)
	_, err = svc.Post(as(ana), room.ID, "", id, idSvg)
	require.NoError(t, err)

	_, fh, err := svc.OpenFile(as(bor), room.ID, id, true)
	require.NoError(t, err)
	require.NotEmpty(t, readAll(t, fh))

	_, fh, err = svc.OpenFile(as(bor), room.ID, idSvg, true)
	require.Error(t, err, "no preview of a file that has none")
	require.Nil(t, fh)
}

// TL;DR: a large picture's preview is made big enough to stay sharp in a
// message, and keeps the picture's shape.
// Example: a 2400 × 1200 picture gets a 960 × 480 preview; the message still
// reports the picture's own 2400 × 1200.
func TestChat_ALargePictureKeepsASharpPreview(t *testing.T) {
	svc, log, _, as, ana, bor, _, _ := newChatTest(t)
	withChatFiles(t, svc, log)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)

	buf := &bytes.Buffer{}
	require.NoError(t, png.Encode(buf, image.NewRGBA(image.Rect(0, 0, 2400, 1200))))
	up, err := svc.Upload(as(ana), room.ID, "wide.png", int64(buf.Len()), bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	require.Equal(t, 2400, up.Width)
	require.Equal(t, 1200, up.Height)

	id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
	_, err = svc.Post(as(ana), room.ID, "", id)
	require.NoError(t, err)
	_, fh, err := svc.OpenFile(as(bor), room.ID, id, true)
	require.NoError(t, err)
	cfg, _, err := image.DecodeConfig(bytes.NewReader(readAll(t, fh)))
	require.NoError(t, err)
	require.Equal(t, 960, cfg.Width)
	require.Equal(t, 480, cfg.Height)
}

// TL;DR: the action log records that a file was uploaded, sent or deleted,
// never what it is called or holds.
func TestChat_ActionLogHoldsNoFileNames(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	withChatFiles(t, svc, log)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)

	body := []byte("salary-review contents")
	up, err := svc.Upload(as(ana), room.ID, "salary-review-2026.xlsx", int64(len(body)), bytes.NewReader(body))
	require.NoError(t, err)
	id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
	msg, err := svc.Post(as(ana), room.ID, "", id)
	require.NoError(t, err)
	_, _, err = svc.OpenFile(as(cene), room.ID, id, false)
	require.Error(t, err)
	_, err = svc.Delete(as(ana), room.ID, msg.ID)
	require.NoError(t, err)

	uploaded := false
	for _, act := range log.actions {
		raw, err := json.Marshal(act)
		require.NoError(t, err)
		require.NotContains(t, string(raw), "salary")
		uploaded = uploaded || act.Action == "uploadFile"
	}
	require.True(t, uploaded, "the upload itself is logged")

	state, err := json.Marshal(actionlog.LoggedState(msg))
	require.NoError(t, err)
	require.NotContains(t, string(state), "salary")
}
