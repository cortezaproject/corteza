package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	// ChatAdmin is Messaging for whoever may manage every room: every room,
	// private conversation and file, never what a conversation says.
	ChatAdmin struct {
		svc chatAdminService
	}

	chatAdminService interface {
		Overview(ctx context.Context) (*types.ChatOverview, error)
		ManagedRooms(ctx context.Context, f types.ChatManagedFilter) ([]*types.ChatManagedRoom, error)
		ManagedRoom(ctx context.Context, roomID uint64) (*types.ChatManagedRoom, error)
		ManagedHistory(ctx context.Context, roomID uint64) ([]*types.ChatHistoryEntry, error)
		ManageRoom(ctx context.Context, roomID uint64, name, topic, icon, color string) (*types.ChatManagedRoom, error)
		ManageRoomAssistant(ctx context.Context, roomID, agentID uint64, ownContext bool, contextMessages int) (*types.ChatManagedRoom, error)
		ManageAddMember(ctx context.Context, roomID, userID uint64) (*types.ChatManagedRoom, error)
		ManageRemoveMember(ctx context.Context, roomID, userID uint64) (*types.ChatManagedRoom, error)
		ManageMemberRole(ctx context.Context, roomID, userID uint64, role string) (*types.ChatManagedRoom, error)
		DeleteRoom(ctx context.Context, roomID uint64) (*types.ChatManagedRoom, error)
		UndeleteRoom(ctx context.Context, roomID uint64) (*types.ChatManagedRoom, error)
		PurgeRoom(ctx context.Context, roomID uint64) error
		ManagedFiles(ctx context.Context, f types.ChatManagedFileFilter) ([]*types.ChatManagedFile, error)
		RemoveFile(ctx context.Context, attachmentID uint64) error
	}

	chatHistorySetPayload struct {
		Set []*types.ChatHistoryEntry `json:"set"`
	}

	chatManagedRoomSetPayload struct {
		Set []*types.ChatManagedRoom `json:"set"`
	}

	chatManagedFileSetPayload struct {
		Set []*types.ChatManagedFile `json:"set"`
	}
)

func (ChatAdmin) New() *ChatAdmin {
	return &ChatAdmin{svc: service.DefaultChat}
}

func (ctrl *ChatAdmin) Overview(ctx context.Context, _ *request.ChatAdminOverview) (interface{}, error) {
	return ctrl.svc.Overview(ctx)
}

func (ctrl *ChatAdmin) RoomList(ctx context.Context, r *request.ChatAdminRoomList) (interface{}, error) {
	set, err := ctrl.svc.ManagedRooms(ctx, types.ChatManagedFilter{Kind: r.Kind, Status: r.Status, Query: r.Query})
	if err != nil {
		return nil, err
	}
	return &chatManagedRoomSetPayload{Set: set}, nil
}

func (ctrl *ChatAdmin) RoomRead(ctx context.Context, r *request.ChatAdminRoomRead) (interface{}, error) {
	return ctrl.svc.ManagedRoom(ctx, r.RoomID)
}

func (ctrl *ChatAdmin) RoomHistory(ctx context.Context, r *request.ChatAdminRoomHistory) (interface{}, error) {
	set, err := ctrl.svc.ManagedHistory(ctx, r.RoomID)
	if err != nil {
		return nil, err
	}
	return &chatHistorySetPayload{Set: set}, nil
}

func (ctrl *ChatAdmin) RoomUpdate(ctx context.Context, r *request.ChatAdminRoomUpdate) (interface{}, error) {
	return ctrl.svc.ManageRoom(ctx, r.RoomID, r.Name, r.Topic, r.Icon, r.Color)
}

func (ctrl *ChatAdmin) RoomAssistant(ctx context.Context, r *request.ChatAdminRoomAssistant) (interface{}, error) {
	return ctrl.svc.ManageRoomAssistant(ctx, r.RoomID, r.AgentID, r.OwnContext, r.ContextMessages)
}

func (ctrl *ChatAdmin) MemberAdd(ctx context.Context, r *request.ChatAdminMemberAdd) (interface{}, error) {
	return ctrl.svc.ManageAddMember(ctx, r.RoomID, r.UserID)
}

func (ctrl *ChatAdmin) MemberRemove(ctx context.Context, r *request.ChatAdminMemberRemove) (interface{}, error) {
	return ctrl.svc.ManageRemoveMember(ctx, r.RoomID, r.UserID)
}

func (ctrl *ChatAdmin) MemberRole(ctx context.Context, r *request.ChatAdminMemberRole) (interface{}, error) {
	return ctrl.svc.ManageMemberRole(ctx, r.RoomID, r.UserID, r.Role)
}

func (ctrl *ChatAdmin) RoomDelete(ctx context.Context, r *request.ChatAdminRoomDelete) (interface{}, error) {
	return ctrl.svc.DeleteRoom(ctx, r.RoomID)
}

func (ctrl *ChatAdmin) RoomUndelete(ctx context.Context, r *request.ChatAdminRoomUndelete) (interface{}, error) {
	return ctrl.svc.UndeleteRoom(ctx, r.RoomID)
}

func (ctrl *ChatAdmin) RoomPurge(ctx context.Context, r *request.ChatAdminRoomPurge) (interface{}, error) {
	return api.OK(), ctrl.svc.PurgeRoom(ctx, r.RoomID)
}

func (ctrl *ChatAdmin) FileList(ctx context.Context, r *request.ChatAdminFileList) (interface{}, error) {
	set, err := ctrl.svc.ManagedFiles(ctx, types.ChatManagedFileFilter{
		RoomID:  r.RoomID,
		Query:   r.Query,
		MinSize: int64(r.MinSize),
		Unsent:  r.Unsent,
	})
	if err != nil {
		return nil, err
	}
	return &chatManagedFileSetPayload{Set: set}, nil
}

func (ctrl *ChatAdmin) FileDelete(ctx context.Context, r *request.ChatAdminFileDelete) (interface{}, error) {
	return api.OK(), ctrl.svc.RemoveFile(ctx, r.AttachmentID)
}
