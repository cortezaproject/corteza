package service

import (
	"context"
	"io"
	"slices"
	"strconv"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/objstore"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// ChatMaxFileSize is the largest file a message carries, in bytes.
const ChatMaxFileSize int64 = 25 << 20

const (
	// The labels on a chat file's attachment record: the room it was uploaded
	// to, and the message it was sent with once it is.
	chatFileRoomLabel    = "chatRoom"
	chatFileMessageLabel = "chatMessage"
)

// chatPictureTypes are the pictures a message shows; every other file,
// pictures in other formats included, is offered as a download.
var chatPictureTypes = []string{"image/png", "image/jpeg", "image/gif"}

// Upload keeps a file for the caller's next message in a room they are in.
// Until it is sent it is theirs alone: nobody else can fetch or send it.
func (svc *chat) Upload(ctx context.Context, roomID uint64, name string, size int64, fh io.ReadSeeker) (res *types.ChatAttachment, err error) {
	aProps := (&chatActionProps{}).setRoom(chatAskedFor(roomID))

	err = func() error {
		me, err := svc.caller(ctx, scope.CapWrite)
		if err != nil {
			return err
		}
		r, _, err := svc.memberOf(ctx, svc.store, roomID, me)
		if err != nil {
			return err
		}
		aProps.setRoom(r)
		if !svc.ac.CanCreateMessagingMessage(ctx) {
			return ChatErrNotAllowedToSend()
		}
		if size <= 0 {
			return ChatErrFileEmpty()
		}
		if size > ChatMaxFileSize {
			return ChatErrFileTooLarge()
		}

		att := &types.Attachment{
			TenantID: r.TenantID,
			OwnerID:  me,
			Kind:     types.AttachmentKindChat,
			Name:     name,
			Meta: types.AttachmentMeta{Labels: map[string]string{
				chatFileRoomLabel: strconv.FormatUint(r.ID, 10),
			}},
		}
		if err = svc.files.create(ctx, name, size, fh, att); err != nil {
			return err
		}
		aProps.setAttachmentID(att.ID)
		res = chatAttachmentOf(att)
		return nil
	}()
	if err = svc.record(ctx, aProps, ChatActionUploadFile, err); err != nil {
		return nil, err
	}
	return res, nil
}

// Discard takes back a file the caller uploaded to a room and has not sent.
func (svc *chat) Discard(ctx context.Context, roomID, attachmentID uint64) (err error) {
	aProps := (&chatActionProps{}).setRoom(chatAskedFor(roomID))
	aProps.setAttachmentID(attachmentID)

	err = func() error {
		me, err := svc.caller(ctx, scope.CapWrite)
		if err != nil {
			return err
		}
		r, _, err := svc.memberOf(ctx, svc.store, roomID, me)
		if err != nil {
			return err
		}
		aProps.setRoom(r)

		att, err := svc.unsentFile(ctx, svc.store, r.ID, attachmentID, me)
		if err != nil {
			return err
		}
		return svc.removeFiles(ctx, svc.store, att)
	}()
	return svc.record(ctx, aProps, ChatActionDiscardFile, err)
}

// OpenFile serves a file sent in a room the caller is in, or its preview. A
// file is the room's people's while its message stands: someone outside the
// room, someone who left it, or anyone after the message is deleted gets
// nothing. An unsent file is its uploader's alone.
func (svc *chat) OpenFile(ctx context.Context, roomID, attachmentID uint64, preview bool) (*types.ChatAttachment, io.ReadSeekCloser, error) {
	me, err := svc.caller(ctx, scope.CapRead)
	if err != nil {
		return nil, nil, err
	}
	r, _, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return nil, nil, err
	}

	att, err := svc.roomFile(ctx, svc.store, r.ID, attachmentID)
	if err != nil {
		return nil, nil, err
	}
	if sent := att.Meta.Labels[chatFileMessageLabel]; sent == "" {
		if att.OwnerID != me {
			return nil, nil, ChatErrFileNotFound()
		}
	} else {
		messageID, _ := strconv.ParseUint(sent, 10, 64)
		m, err := store.LookupChatMessageByID(ctx, svc.store, messageID)
		if errors.IsNotFound(err) || (err == nil && (m.RoomID != r.ID || m.DeletedAt != nil)) {
			return nil, nil, ChatErrFileNotFound()
		} else if err != nil {
			return nil, nil, err
		}
	}

	url := att.Url
	if preview {
		if att.PreviewUrl == "" {
			return nil, nil, ChatErrFileNotFound()
		}
		url = att.PreviewUrl
	}
	fh, err := objstore.OpenWritten(svc.files.files, url, att.CreatedAt)
	if err != nil {
		return nil, nil, err
	}
	return chatAttachmentOf(att), fh, nil
}

// claimFiles marks the caller's unsent uploads to a room as sent with a
// message and returns them as the message carries them.
func (svc *chat) claimFiles(ctx context.Context, s store.Storer, roomID, messageID, me uint64, ids []uint64) ([]types.ChatAttachment, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if len(ids) > types.ChatMaxAttachments {
		return nil, ChatErrTooManyFiles()
	}

	out := make([]types.ChatAttachment, 0, len(ids))
	seen := map[uint64]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true

		att, err := svc.unsentFile(ctx, s, roomID, id, me)
		if err != nil {
			return nil, err
		}
		att.Meta.Labels[chatFileMessageLabel] = strconv.FormatUint(messageID, 10)
		att.UpdatedAt = now()
		if err = store.UpdateAttachment(ctx, s, att); err != nil {
			return nil, err
		}
		out = append(out, *chatAttachmentOf(att))
	}
	return out, nil
}

// dropFiles removes the files a message was sent with.
func (svc *chat) dropFiles(ctx context.Context, s store.Storer, roomID uint64, files []types.ChatAttachment) error {
	for _, f := range files {
		id, _ := strconv.ParseUint(f.AttachmentID, 10, 64)
		att, found, err := svc.lookupRoomFile(ctx, s, roomID, id)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		if err = svc.removeFiles(ctx, s, att); err != nil {
			return err
		}
	}
	return nil
}

// roomFile loads a chat file uploaded to a room; anything else, a deleted
// file included, is not found.
func (svc *chat) roomFile(ctx context.Context, s store.Storer, roomID, attachmentID uint64) (*types.Attachment, error) {
	att, found, err := svc.lookupRoomFile(ctx, s, roomID, attachmentID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ChatErrFileNotFound()
	}
	return att, nil
}

func (svc *chat) lookupRoomFile(ctx context.Context, s store.Storer, roomID, attachmentID uint64) (*types.Attachment, bool, error) {
	if attachmentID == 0 {
		return nil, false, nil
	}
	att, err := store.LookupAttachmentByID(ctx, s, attachmentID)
	if errors.IsNotFound(err) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	if att.Kind != types.AttachmentKindChat || att.DeletedAt != nil ||
		att.Meta.Labels[chatFileRoomLabel] != strconv.FormatUint(roomID, 10) {
		return nil, false, nil
	}
	return att, true, nil
}

// unsentFile loads a file me uploaded to a room and has not sent.
func (svc *chat) unsentFile(ctx context.Context, s store.Storer, roomID, attachmentID, me uint64) (*types.Attachment, error) {
	att, err := svc.roomFile(ctx, s, roomID, attachmentID)
	if err != nil {
		return nil, err
	}
	if att.OwnerID != me || att.Meta.Labels[chatFileMessageLabel] != "" {
		return nil, ChatErrFileNotFound()
	}
	return att, nil
}

// removeFiles deletes a file's record and what is stored for it.
func (svc *chat) removeFiles(ctx context.Context, s store.Storer, att *types.Attachment) error {
	att.DeletedAt = now()
	if err := store.UpdateAttachment(ctx, s, att); err != nil {
		return err
	}
	for _, url := range []string{att.Url, att.PreviewUrl} {
		if url != "" {
			// a file already missing from the store is gone either way
			_ = svc.files.files.Remove(url)
		}
	}
	return nil
}

// chatAttachmentOf is a stored chat file as a message carries it.
func chatAttachmentOf(att *types.Attachment) *types.ChatAttachment {
	out := &types.ChatAttachment{
		AttachmentID: strconv.FormatUint(att.ID, 10),
		Name:         att.Name,
		Size:         att.Meta.Original.Size,
		Mimetype:     att.Meta.Original.Mimetype,
	}
	if img := att.Meta.Original.Image; img != nil && att.PreviewUrl != "" && slices.Contains(chatPictureTypes, out.Mimetype) {
		out.Width, out.Height, out.Preview = img.Width, img.Height, true
	}
	return out
}
