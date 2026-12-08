package agentic

import (
	"context"
	"fmt"
	"slices"
	"strings"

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

	// Writes go through the same service, as the caller.
	chatCreateRoom = func(ctx context.Context, kind, name string, userIDs []uint64) (*sysTypes.ChatRoomView, error) {
		return sysService.DefaultChat.CreateRoom(ctx, kind, name, userIDs, "", "")
	}
	chatAddMember = func(ctx context.Context, roomID, userID uint64) (*sysTypes.ChatRoomView, error) {
		return sysService.DefaultChat.AddMember(ctx, roomID, userID)
	}
	chatPost = func(ctx context.Context, roomID, replyTo uint64, body string) (*sysTypes.ChatMessage, error) {
		if replyTo != 0 {
			return sysService.DefaultChat.Reply(ctx, roomID, replyTo, body)
		}
		return sysService.DefaultChat.Post(ctx, roomID, body)
	}
	chatEdit = func(ctx context.Context, roomID, messageID uint64, body string) (*sysTypes.ChatMessage, error) {
		return sysService.DefaultChat.Edit(ctx, roomID, messageID, body)
	}
	chatDelete = func(ctx context.Context, roomID, messageID uint64) (*sysTypes.ChatMessage, error) {
		return sysService.DefaultChat.Delete(ctx, roomID, messageID)
	}
	chatReact = func(ctx context.Context, roomID, messageID uint64, emoji string, remove bool) ([]*sysTypes.ChatReactionGroup, error) {
		if remove {
			return sysService.DefaultChat.Unreact(ctx, roomID, messageID, emoji)
		}
		return sysService.DefaultChat.React(ctx, roomID, messageID, emoji)
	}
	chatFindUser = func(ctx context.Context, ref string) (*sysTypes.User, error) {
		return sysService.DefaultUser.FindByAny(ctx, ref)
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
	if q := strings.ToLower(strings.TrimSpace(toolkit.Str(args, "query"))); q != "" {
		set = slices.DeleteFunc(set, func(v *sysTypes.ChatRoomView) bool {
			return v.ChatRoom == nil || !strings.Contains(strings.ToLower(v.Name), q)
		})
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

func (h *chatHandler) roomCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	kind, err := toolkit.ReqStr(args, "kind")
	if err != nil {
		return nil, err
	}
	refs, err := chatPeopleArg(args["people"])
	if err != nil {
		return nil, err
	}
	userIDs := make([]uint64, 0, len(refs))
	for _, ref := range refs {
		u, err := chatFindUser(ctx, ref)
		if err != nil {
			return nil, toolkit.Errf(fmt.Sprintf("user lookup for %q", ref), err)
		}
		userIDs = append(userIDs, u.ID)
	}

	v, err := chatCreateRoom(ctx, kind, toolkit.Str(args, "name"), userIDs)
	if err != nil {
		return nil, toolkit.Errf("room create", err)
	}
	return toolkit.JSONResult(newChatRoomItem(v))
}

func (h *chatHandler) roomMemberAdd(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	roomID, err := toolkit.ReqID(args, "room")
	if err != nil {
		return nil, err
	}
	ref, err := toolkit.ReqRef(args, "user")
	if err != nil {
		return nil, err
	}
	u, err := chatFindUser(ctx, ref)
	if err != nil {
		return nil, toolkit.Errf("user lookup", err)
	}

	v, err := chatAddMember(ctx, roomID, u.ID)
	if err != nil {
		return nil, toolkit.Errf("member add", err)
	}
	return toolkit.JSONResult(newChatRoomItem(v))
}

// chatMessageItem is a message as a write returns it, with the link that
// opens its room at it.
type chatMessageItem struct {
	*sysTypes.ChatMessage
	URL string `json:"url,omitempty"`
}

func newChatMessageItem(m *sysTypes.ChatMessage) chatMessageItem {
	item := chatMessageItem{ChatMessage: m}
	if m != nil {
		item.URL = weburl.MessagingMessage(m.RoomID, m.ID)
	}
	return item
}

func (h *chatHandler) messageCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	roomID, err := toolkit.ReqID(args, "room")
	if err != nil {
		return nil, err
	}
	body, err := toolkit.ReqStr(args, "body")
	if err != nil {
		return nil, err
	}
	replyTo, err := toolkit.ID(args, "replyTo")
	if err != nil {
		return nil, err
	}

	m, err := chatPost(ctx, roomID, replyTo, body)
	if err != nil {
		return nil, toolkit.Errf("message create", err)
	}
	return toolkit.JSONResult(newChatMessageItem(m))
}

func (h *chatHandler) messageUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	roomID, messageID, err := chatMessageArgs(args)
	if err != nil {
		return nil, err
	}
	body, err := toolkit.ReqStr(args, "body")
	if err != nil {
		return nil, err
	}

	m, err := chatEdit(ctx, roomID, messageID, body)
	if err != nil {
		return nil, toolkit.Errf("message update", err)
	}
	return toolkit.JSONResult(newChatMessageItem(m))
}

func (h *chatHandler) messageDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	roomID, messageID, err := chatMessageArgs(args)
	if err != nil {
		return nil, err
	}

	if _, err = chatDelete(ctx, roomID, messageID); err != nil {
		return nil, toolkit.Errf("message delete", err)
	}
	return toolkit.Done("message %d deleted; it stays in the room as \"Message deleted\" and cannot be brought back", messageID), nil
}

func (h *chatHandler) messageReact(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	roomID, messageID, err := chatMessageArgs(args)
	if err != nil {
		return nil, err
	}
	emoji, err := toolkit.ReqStr(args, "emoji")
	if err != nil {
		return nil, err
	}

	groups, err := chatReact(ctx, roomID, messageID, emoji, toolkit.Bool(args, "remove"))
	if err != nil {
		return nil, toolkit.Errf("reaction", err)
	}
	if groups == nil {
		groups = []*sysTypes.ChatReactionGroup{}
	}
	return toolkit.JSONResult(map[string]any{"reactions": groups})
}

func chatMessageArgs(args map[string]any) (roomID, messageID uint64, err error) {
	if roomID, err = toolkit.ReqID(args, "room"); err != nil {
		return
	}
	messageID, err = toolkit.ReqID(args, "message")
	return
}

// chatPeopleArg reads a list of people given as a JSON array or as a
// comma-separated list.
func chatPeopleArg(raw any) ([]string, error) {
	if s, ok := raw.(string); ok && !strings.HasPrefix(strings.TrimSpace(s), "[") {
		var out []string
		for _, ref := range strings.Split(s, ",") {
			if ref = strings.TrimSpace(ref); ref != "" {
				out = append(out, ref)
			}
		}
		return out, nil
	}
	if raw == nil {
		return nil, nil
	}
	list, err := applicationStringList(raw)
	if err != nil {
		return nil, fmt.Errorf("people: a JSON array or a comma-separated list of user IDs, handles or emails: %w", err)
	}
	return list, nil
}
