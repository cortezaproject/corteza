package agentic

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// The Messaging service answers every read as the caller: their rooms, and a
// room or its messages only to one of its members.
var (
	chatRooms = func(ctx context.Context) ([]*sysTypes.ChatRoomView, error) {
		return sysService.DefaultChat.Rooms(ctx)
	}
	chatRoom = func(ctx context.Context, roomID uint64) (*sysTypes.ChatRoomView, error) {
		return sysService.DefaultChat.Room(ctx, roomID)
	}
	chatMessages = func(ctx context.Context, f sysTypes.ChatMessageFilter) ([]*sysTypes.ChatMessageView, sysTypes.ChatMessageFilter, error) {
		return sysService.DefaultChat.Messages(ctx, f)
	}
)

// Declarations for these handlers are in chat_tools.go, in the same order.
type chatHandler struct {
	reg toolRegistrar
}

func ChatHandler(reg toolRegistrar) *chatHandler {
	h := &chatHandler{reg: reg}
	h.register()
	return h
}

type chatRoomItem struct {
	*sysTypes.ChatRoomView
	URL string `json:"url,omitempty"`
}

func newChatRoomItem(v *sysTypes.ChatRoomView) chatRoomItem {
	item := chatRoomItem{ChatRoomView: v}
	if v != nil && v.ChatRoom != nil {
		item.URL = weburl.MessagingRoom(v.ID)
	}
	return item
}

func (h *chatHandler) rooms(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// The reference param is never Required (§8.1), so an empty ref lists.
	if toolkit.Str(args, "room") != "" {
		id, err := toolkit.ReqID(args, "room")
		if err != nil {
			return nil, err
		}
		v, err := chatRoom(ctx, id)
		if err != nil {
			return nil, toolkit.Errf("room lookup", err)
		}
		return toolkit.JSONResult(newChatRoomItem(v))
	}

	set, err := chatRooms(ctx)
	if err != nil {
		return nil, toolkit.Errf("room search", err)
	}
	limit := int(toolkit.Page(args).Limit)
	truncated := len(set) > limit
	if truncated {
		set = set[:limit]
	}
	items := make([]chatRoomItem, 0, len(set))
	for _, v := range set {
		items = append(items, newChatRoomItem(v))
	}
	return toolkit.JSONResult(map[string]any{"rooms": items, "truncated": truncated})
}

func (h *chatHandler) messages(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	f := sysTypes.ChatMessageFilter{}
	if f.RoomID, err = toolkit.ReqID(args, "room"); err != nil {
		return nil, err
	}
	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := chatMessages(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("message search", err)
	}
	if set == nil {
		set = []*sysTypes.ChatMessageView{}
	}
	return toolkit.JSONResult(map[string]any{
		"messages":       set,
		"nextPageCursor": out.NextPage,
	})
}
