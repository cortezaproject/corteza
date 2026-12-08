package agentic

import (
	"context"
	"errors"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chatTools stands in for the Messaging service: the caller is in room 5
// alone, and every other room is refused the way the service refuses it.
func chatTools(t *testing.T) (*callRegistrar, *sysTypes.ChatMessageFilter) {
	t.Helper()
	origRooms, origRoom, origMessages := chatRooms, chatRoom, chatMessages
	t.Cleanup(func() { chatRooms, chatRoom, chatMessages = origRooms, origRoom, origMessages })

	notMember := errors.New("not a member of this room")
	room := &sysTypes.ChatRoomView{ChatRoom: &sysTypes.ChatRoom{ID: 5, Kind: "room", Name: "Launch plan"}, Unread: 2}
	asked := &sysTypes.ChatMessageFilter{}

	chatRooms = func(context.Context) ([]*sysTypes.ChatRoomView, error) {
		return []*sysTypes.ChatRoomView{room}, nil
	}
	chatRoom = func(_ context.Context, id uint64) (*sysTypes.ChatRoomView, error) {
		if id != 5 {
			return nil, notMember
		}
		return room, nil
	}
	chatMessages = func(_ context.Context, f sysTypes.ChatMessageFilter) ([]*sysTypes.ChatMessageView, sysTypes.ChatMessageFilter, error) {
		*asked = f
		if f.RoomID != 5 {
			return nil, f, notMember
		}
		answer := &sysTypes.ChatMessage{ID: 11, RoomID: 5, Seq: 2, Body: "Ships Friday.", Meta: sysTypes.ChatMessageMeta{
			Assistant: &sysTypes.ChatAssistantReply{AgentID: "42", Name: "Assistant", Status: "done",
				Steps: []sysTypes.ChatAssistantStep{{Tool: "compose_record_lookup", Status: "done"}}},
		}}
		return []*sysTypes.ChatMessageView{{ChatMessage: answer}}, f, nil
	}

	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	ChatHandler(reg)
	return reg, asked
}

func TestChatRoomLookup_ListsTheCallersRooms(t *testing.T) {
	reg, _ := chatTools(t)

	out, err := reg.call(t, "system_chat_room_lookup", map[string]any{})
	require.NoError(t, err)

	rooms := out["rooms"].([]any)
	require.Len(t, rooms, 1)
	room := rooms[0].(map[string]any)
	assert.Equal(t, "5", room["roomID"])
	assert.Equal(t, "Launch plan", room["name"])
	assert.Equal(t, float64(2), room["unread"])
	assert.Contains(t, room["url"], "/messaging/5")
	assert.Equal(t, false, out["truncated"])
}

// TL;DR: listing rooms with a query keeps those whose name holds it, case
// ignored.
// Example: "launch" finds Launch plan; "budget" finds nothing.
func TestChatRoomLookup_FindsARoomByName(t *testing.T) {
	reg, _ := chatTools(t)

	out, err := reg.call(t, "system_chat_room_lookup", map[string]any{"query": "launch"})
	require.NoError(t, err)
	rooms := out["rooms"].([]any)
	require.Len(t, rooms, 1)
	assert.Equal(t, "Launch plan", rooms[0].(map[string]any)["name"])

	out, err = reg.call(t, "system_chat_room_lookup", map[string]any{"query": "budget"})
	require.NoError(t, err)
	assert.Empty(t, out["rooms"])
}

func TestChatMessageLookup_ShowsWhatTheAssistantDid(t *testing.T) {
	reg, asked := chatTools(t)

	out, err := reg.call(t, "system_chat_message_lookup", map[string]any{"room": "5", "limit": float64(20)})
	require.NoError(t, err)

	assert.Equal(t, uint(20), asked.Limit)
	msgs := out["messages"].([]any)
	require.Len(t, msgs, 1)
	card := msgs[0].(map[string]any)["meta"].(map[string]any)["assistant"].(map[string]any)
	assert.Equal(t, "done", card["status"])
	assert.Equal(t, "compose_record_lookup", card["steps"].([]any)[0].(map[string]any)["tool"])
}

// A room the caller is not in is refused, as a room and for its messages.
func TestChat_RefusedForARoomTheCallerIsNotIn(t *testing.T) {
	reg, _ := chatTools(t)

	_, err := reg.call(t, "system_chat_room_lookup", map[string]any{"room": "6"})
	require.ErrorContains(t, err, "not a member")
	_, err = reg.call(t, "system_chat_message_lookup", map[string]any{"room": "6"})
	require.ErrorContains(t, err, "not a member")
	_, err = reg.call(t, "system_chat_message_lookup", map[string]any{})
	require.Error(t, err)
}
