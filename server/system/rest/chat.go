package rest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	// Chat is messaging between people: rooms, private conversations and
	// their messages, each open only to the people in it.
	Chat struct {
		svc chatService
	}

	chatService interface {
		Rooms(ctx context.Context) ([]*types.ChatRoomView, error)
		Room(ctx context.Context, roomID uint64) (*types.ChatRoomView, error)
		Unread(ctx context.Context) (int, error)
		CreateRoom(ctx context.Context, kind, name string, userIDs []uint64, icon, color string) (*types.ChatRoomView, error)
		UpdateRoom(ctx context.Context, roomID uint64, name, icon, color string) (*types.ChatRoomView, error)
		SetRoomAssistant(ctx context.Context, roomID, agentID uint64, ownContext bool, contextMessages int) (*types.ChatRoomView, error)
		AddMember(ctx context.Context, roomID, userID uint64) (*types.ChatRoomView, error)
		RemoveMember(ctx context.Context, roomID, userID uint64) error
		SetMemberRole(ctx context.Context, roomID, userID uint64, role string) (*types.ChatRoomView, error)
		Messages(ctx context.Context, f types.ChatMessageFilter) ([]*types.ChatMessageView, types.ChatMessageFilter, error)
		React(ctx context.Context, roomID, messageID uint64, emoji string) ([]*types.ChatReactionGroup, error)
		Unreact(ctx context.Context, roomID, messageID uint64, emoji string) ([]*types.ChatReactionGroup, error)
		Post(ctx context.Context, roomID uint64, body string, attachmentIDs ...uint64) (*types.ChatMessage, error)
		Reply(ctx context.Context, roomID, replyTo uint64, body string, attachmentIDs ...uint64) (*types.ChatMessage, error)
		Upload(ctx context.Context, roomID uint64, name string, size int64, fh io.ReadSeeker) (*types.ChatAttachment, error)
		Discard(ctx context.Context, roomID, attachmentID uint64) error
		OpenFile(ctx context.Context, roomID, attachmentID uint64, preview bool) (*types.ChatAttachment, io.ReadSeekCloser, error)
		Edit(ctx context.Context, roomID, messageID uint64, body string) (*types.ChatMessage, error)
		Delete(ctx context.Context, roomID, messageID uint64) (*types.ChatMessage, error)
		MarkRead(ctx context.Context, roomID uint64, seq int) (*types.ChatRoomView, error)
		SetNotifications(ctx context.Context, roomID uint64, level string, email bool) (*types.ChatRoomView, error)
		MarkUnread(ctx context.Context, roomID uint64) (*types.ChatRoomView, error)
		Close(ctx context.Context, roomID uint64) error
		Links(ctx context.Context, links []string) ([]weblink.Preview, error)
	}

	chatRoomSetPayload struct {
		Set []*types.ChatRoomView `json:"set"`
	}

	chatMessageSetPayload struct {
		Filter types.ChatMessageFilter  `json:"filter"`
		Set    []*types.ChatMessageView `json:"set"`
	}

	chatUnreadPayload struct {
		Unread int `json:"unread"`
	}

	chatLinkSetPayload struct {
		Set []weblink.Preview `json:"set"`
	}
)

func (Chat) New() *Chat {
	return &Chat{svc: service.DefaultChat}
}

func (ctrl *Chat) RoomList(ctx context.Context, _ *request.ChatRoomList) (interface{}, error) {
	set, err := ctrl.svc.Rooms(ctx)
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = []*types.ChatRoomView{}
	}
	return &chatRoomSetPayload{Set: set}, nil
}

func (ctrl *Chat) RoomCreate(ctx context.Context, r *request.ChatRoomCreate) (interface{}, error) {
	return ctrl.svc.CreateRoom(ctx, r.Kind, r.Name, payload.ParseUint64s(r.UserID), r.Icon, r.Color)
}

func (ctrl *Chat) RoomRead(ctx context.Context, r *request.ChatRoomRead) (interface{}, error) {
	return ctrl.svc.Room(ctx, r.RoomID)
}

func (ctrl *Chat) RoomUpdate(ctx context.Context, r *request.ChatRoomUpdate) (interface{}, error) {
	return ctrl.svc.UpdateRoom(ctx, r.RoomID, r.Name, r.Icon, r.Color)
}

func (ctrl *Chat) RoomAssistant(ctx context.Context, r *request.ChatRoomAssistant) (interface{}, error) {
	return ctrl.svc.SetRoomAssistant(ctx, r.RoomID, r.AgentID, r.OwnContext, r.ContextMessages)
}

func (ctrl *Chat) MemberAdd(ctx context.Context, r *request.ChatMemberAdd) (interface{}, error) {
	return ctrl.svc.AddMember(ctx, r.RoomID, r.UserID)
}

func (ctrl *Chat) MemberRemove(ctx context.Context, r *request.ChatMemberRemove) (interface{}, error) {
	return api.OK(), ctrl.svc.RemoveMember(ctx, r.RoomID, r.UserID)
}

func (ctrl *Chat) MemberRole(ctx context.Context, r *request.ChatMemberRole) (interface{}, error) {
	return ctrl.svc.SetMemberRole(ctx, r.RoomID, r.UserID, r.Role)
}

func (ctrl *Chat) MessageList(ctx context.Context, r *request.ChatMessageList) (interface{}, error) {
	var (
		err error
		f   = types.ChatMessageFilter{RoomID: r.RoomID}
	)
	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return nil, err
	}

	set, f, err := ctrl.svc.Messages(ctx, f)
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = []*types.ChatMessageView{}
	}
	return &chatMessageSetPayload{Filter: f, Set: set}, nil
}

func (ctrl *Chat) MessageCreate(ctx context.Context, r *request.ChatMessageCreate) (interface{}, error) {
	if r.ReplyTo != 0 {
		return ctrl.svc.Reply(ctx, r.RoomID, r.ReplyTo, r.Body, payload.ParseUint64s(r.AttachmentID)...)
	}
	return ctrl.svc.Post(ctx, r.RoomID, r.Body, payload.ParseUint64s(r.AttachmentID)...)
}

func (ctrl *Chat) AttachmentUpload(ctx context.Context, r *request.ChatAttachmentUpload) (interface{}, error) {
	if r.Upload == nil {
		return nil, fmt.Errorf("no file uploaded")
	}
	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return ctrl.svc.Upload(ctx, r.RoomID, r.Upload.Filename, r.Upload.Size, file)
}

func (ctrl *Chat) AttachmentDiscard(ctx context.Context, r *request.ChatAttachmentDiscard) (interface{}, error) {
	return api.OK(), ctrl.svc.Discard(ctx, r.RoomID, r.AttachmentID)
}

func (ctrl *Chat) AttachmentOriginal(ctx context.Context, r *request.ChatAttachmentOriginal) (interface{}, error) {
	return ctrl.serveFile(ctx, r.RoomID, r.AttachmentID, false, r.Download)
}

func (ctrl *Chat) AttachmentPreview(ctx context.Context, r *request.ChatAttachmentPreview) (interface{}, error) {
	return ctrl.serveFile(ctx, r.RoomID, r.AttachmentID, true, false)
}

// serveFile writes a room's file to a caller in the room. Only a picture is
// ever shown in place; everything else is a download, so nothing sent in a
// room runs in a reader's browser.
func (ctrl *Chat) serveFile(ctx context.Context, roomID, attachmentID uint64, preview, download bool) (interface{}, error) {
	att, fh, err := ctrl.svc.OpenFile(ctx, roomID, attachmentID, preview)
	if err != nil {
		return nil, err
	}

	return func(w http.ResponseWriter, req *http.Request) {
		defer fh.Close()

		name := url.PathEscape(att.Name)
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
		h.Set("Cache-Control", "private, no-store")
		if att.Preview && (preview || !download) {
			if preview {
				h.Set("Content-Type", "image/jpeg")
				if strings.HasSuffix(att.Mimetype, "gif") {
					h.Set("Content-Type", "image/gif")
				}
			} else {
				h.Set("Content-Type", att.Mimetype)
			}
			h.Set("Content-Disposition", "inline; filename*=UTF-8''"+name)
		} else {
			h.Set("Content-Type", "application/octet-stream")
			h.Set("Content-Disposition", "attachment; filename*=UTF-8''"+name)
		}
		http.ServeContent(w, req, "", time.Time{}, fh)
	}, nil
}

func (ctrl *Chat) MessageUpdate(ctx context.Context, r *request.ChatMessageUpdate) (interface{}, error) {
	return ctrl.svc.Edit(ctx, r.RoomID, r.MessageID, r.Body)
}

func (ctrl *Chat) MessageDelete(ctx context.Context, r *request.ChatMessageDelete) (interface{}, error) {
	return ctrl.svc.Delete(ctx, r.RoomID, r.MessageID)
}

func (ctrl *Chat) ReactionAdd(ctx context.Context, r *request.ChatReactionAdd) (interface{}, error) {
	return ctrl.svc.React(ctx, r.RoomID, r.MessageID, r.Emoji)
}

func (ctrl *Chat) ReactionRemove(ctx context.Context, r *request.ChatReactionRemove) (interface{}, error) {
	return ctrl.svc.Unreact(ctx, r.RoomID, r.MessageID, r.Emoji)
}

func (ctrl *Chat) Read(ctx context.Context, r *request.ChatRead) (interface{}, error) {
	return ctrl.svc.MarkRead(ctx, r.RoomID, r.Seq)
}

func (ctrl *Chat) Notifications(ctx context.Context, r *request.ChatNotifications) (interface{}, error) {
	return ctrl.svc.SetNotifications(ctx, r.RoomID, r.Level, r.Email)
}

func (ctrl *Chat) MarkUnread(ctx context.Context, r *request.ChatMarkUnread) (interface{}, error) {
	return ctrl.svc.MarkUnread(ctx, r.RoomID)
}

func (ctrl *Chat) Close(ctx context.Context, r *request.ChatClose) (interface{}, error) {
	return api.OK(), ctrl.svc.Close(ctx, r.RoomID)
}

func (ctrl *Chat) Unread(ctx context.Context, _ *request.ChatUnread) (interface{}, error) {
	n, err := ctrl.svc.Unread(ctx)
	if err != nil {
		return nil, err
	}
	return &chatUnreadPayload{Unread: n}, nil
}

func (ctrl *Chat) Links(ctx context.Context, r *request.ChatLinks) (interface{}, error) {
	set, err := ctrl.svc.Links(ctx, r.Links)
	if err != nil {
		return nil, err
	}
	return &chatLinkSetPayload{Set: set}, nil
}
