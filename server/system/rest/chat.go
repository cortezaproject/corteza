package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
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
		AddMember(ctx context.Context, roomID, userID uint64) (*types.ChatRoomView, error)
		RemoveMember(ctx context.Context, roomID, userID uint64) error
		Messages(ctx context.Context, f types.ChatMessageFilter) ([]*types.ChatMessageView, types.ChatMessageFilter, error)
		React(ctx context.Context, roomID, messageID uint64, emoji string) ([]*types.ChatReactionGroup, error)
		Unreact(ctx context.Context, roomID, messageID uint64, emoji string) ([]*types.ChatReactionGroup, error)
		Post(ctx context.Context, roomID uint64, body string) (*types.ChatMessage, error)
		Edit(ctx context.Context, roomID, messageID uint64, body string) (*types.ChatMessage, error)
		Delete(ctx context.Context, roomID, messageID uint64) (*types.ChatMessage, error)
		MarkRead(ctx context.Context, roomID uint64, seq int) (*types.ChatRoomView, error)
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

func (ctrl *Chat) MemberAdd(ctx context.Context, r *request.ChatMemberAdd) (interface{}, error) {
	return ctrl.svc.AddMember(ctx, r.RoomID, r.UserID)
}

func (ctrl *Chat) MemberRemove(ctx context.Context, r *request.ChatMemberRemove) (interface{}, error) {
	return api.OK(), ctrl.svc.RemoveMember(ctx, r.RoomID, r.UserID)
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
	return ctrl.svc.Post(ctx, r.RoomID, r.Body)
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

func (ctrl *Chat) Unread(ctx context.Context, _ *request.ChatUnread) (interface{}, error) {
	n, err := ctrl.svc.Unread(ctx)
	if err != nil {
		return nil, err
	}
	return &chatUnreadPayload{Unread: n}, nil
}
