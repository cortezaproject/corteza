package agentic

import (
	"context"
	"errors"
	"fmt"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chatWrites records what each Messaging write asked the service for. The
// stand-in service answers as the real one would for a caller in room 5
// alone, who wrote message 11 and not message 12.
type chatWrites struct {
	kind, name, body, emoji string
	userIDs                 []uint64
	roomID, messageID       uint64
	replyTo, userID         uint64
	remove, deleted         bool
}

func chatWriteTools(t *testing.T) (*callRegistrar, *chatWrites) {
	t.Helper()
	origCreate, origAdd, origPost, origEdit, origDelete, origReact, origFind :=
		chatCreateRoom, chatAddMember, chatPost, chatEdit, chatDelete, chatReact, chatFindUser
	t.Cleanup(func() {
		chatCreateRoom, chatAddMember, chatPost, chatEdit, chatDelete, chatReact, chatFindUser =
			origCreate, origAdd, origPost, origEdit, origDelete, origReact, origFind
	})

	w := &chatWrites{}
	notMember := errors.New("not a member of this room")
	notOwn := errors.New("not allowed to edit this message")
	room := func(id uint64) *sysTypes.ChatRoomView {
		return &sysTypes.ChatRoomView{ChatRoom: &sysTypes.ChatRoom{ID: id, Kind: "room", Name: "Launch plan"}}
	}
	own := func(roomID, messageID uint64) error {
		switch {
		case roomID != 5:
			return notMember
		case messageID != 11:
			return notOwn
		}
		return nil
	}

	chatFindUser = func(_ context.Context, ref string) (*sysTypes.User, error) {
		switch ref {
		case "ana@example.com", "ana":
			return &sysTypes.User{ID: 7}, nil
		case "8":
			return &sysTypes.User{ID: 8}, nil
		}
		return nil, errors.New("user not found")
	}
	chatCreateRoom = func(_ context.Context, kind, name string, userIDs []uint64) (*sysTypes.ChatRoomView, error) {
		w.kind, w.name, w.userIDs = kind, name, userIDs
		return room(9), nil
	}
	chatAddMember = func(_ context.Context, roomID, userID uint64) (*sysTypes.ChatRoomView, error) {
		w.roomID, w.userID = roomID, userID
		if roomID != 5 {
			return nil, notMember
		}
		return room(5), nil
	}
	chatPost = func(_ context.Context, roomID, replyTo uint64, body string) (*sysTypes.ChatMessage, error) {
		w.roomID, w.replyTo, w.body = roomID, replyTo, body
		if roomID != 5 {
			return nil, notMember
		}
		return &sysTypes.ChatMessage{ID: 13, RoomID: 5, Body: body}, nil
	}
	chatEdit = func(_ context.Context, roomID, messageID uint64, body string) (*sysTypes.ChatMessage, error) {
		w.roomID, w.messageID, w.body = roomID, messageID, body
		if err := own(roomID, messageID); err != nil {
			return nil, err
		}
		return &sysTypes.ChatMessage{ID: messageID, RoomID: roomID, Body: body}, nil
	}
	chatDelete = func(_ context.Context, roomID, messageID uint64) (*sysTypes.ChatMessage, error) {
		w.roomID, w.messageID = roomID, messageID
		if err := own(roomID, messageID); err != nil {
			return nil, err
		}
		w.deleted = true
		return &sysTypes.ChatMessage{ID: messageID, RoomID: roomID}, nil
	}
	chatReact = func(_ context.Context, roomID, messageID uint64, emoji string, remove bool) ([]*sysTypes.ChatReactionGroup, error) {
		w.roomID, w.messageID, w.emoji, w.remove = roomID, messageID, emoji, remove
		if roomID != 5 {
			return nil, notMember
		}
		if remove {
			return nil, nil
		}
		return []*sysTypes.ChatReactionGroup{{Emoji: emoji, UserIDs: []string{"1"}}}, nil
	}

	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	ChatHandler(reg)
	return reg, w
}

func TestChatRoomCreate_ResolvesThePeople(t *testing.T) {
	for name, people := range map[string]any{
		"comma-separated": "ana@example.com, 8",
		"JSON array text": `["ana", "8"]`,
		"array":           []any{"ana", "8"},
	} {
		t.Run(name, func(t *testing.T) {
			reg, w := chatWriteTools(t)
			out, err := reg.call(t, "system_chat_room_create", map[string]any{"kind": "room", "name": "Launch", "people": people})
			require.NoError(t, err)
			assert.Equal(t, "room", w.kind)
			assert.Equal(t, "Launch", w.name)
			assert.Equal(t, []uint64{7, 8}, w.userIDs)
			assert.Equal(t, "9", out["roomID"])
			assert.Contains(t, out["url"], "/messaging/9")
		})
	}
}

func TestChatRoomCreate_NamesThePersonItCannotFind(t *testing.T) {
	reg, w := chatWriteTools(t)
	_, err := reg.call(t, "system_chat_room_create", map[string]any{"kind": "direct", "people": "ana, nobody@example.com"})
	require.ErrorContains(t, err, `"nobody@example.com"`)
	assert.Empty(t, w.kind, "nothing is started")

	_, err = reg.call(t, "system_chat_room_create", map[string]any{"people": "ana"})
	require.Error(t, err, "kind is required")
}

func TestChatRoomMemberAdd_AddsThePersonNamed(t *testing.T) {
	reg, w := chatWriteTools(t)
	out, err := reg.call(t, "system_chat_room_member_add", map[string]any{"room": "5", "user": "ana@example.com"})
	require.NoError(t, err)
	assert.Equal(t, uint64(5), w.roomID)
	assert.Equal(t, uint64(7), w.userID)
	assert.Equal(t, "5", out["roomID"])

	_, err = reg.call(t, "system_chat_room_member_add", map[string]any{"room": "6", "user": "ana"})
	require.ErrorContains(t, err, "not a member")
}

func TestChatMessageCreate_PostsOrReplies(t *testing.T) {
	reg, w := chatWriteTools(t)

	out, err := reg.call(t, "system_chat_message_create", map[string]any{"room": "5", "body": "Ships Friday."})
	require.NoError(t, err)
	assert.Equal(t, uint64(5), w.roomID)
	assert.Zero(t, w.replyTo)
	assert.Equal(t, "Ships Friday.", w.body)
	assert.Equal(t, "13", out["messageID"])
	assert.Contains(t, out["url"], "/messaging/5?message=13")

	_, err = reg.call(t, "system_chat_message_create", map[string]any{"room": "5", "body": "Yes.", "replyTo": "11"})
	require.NoError(t, err)
	assert.Equal(t, uint64(11), w.replyTo)

	_, err = reg.call(t, "system_chat_message_create", map[string]any{"room": "6", "body": "Hi"})
	require.ErrorContains(t, err, "not a member")
	_, err = reg.call(t, "system_chat_message_create", map[string]any{"room": "5"})
	require.Error(t, err, "body is required")
}

// Only the caller's own message changes; the service's refusal of anyone
// else's comes back as the tool's error.
func TestChatMessageUpdateAndDelete_OnlyTheCallersOwn(t *testing.T) {
	reg, w := chatWriteTools(t)

	out, err := reg.call(t, "system_chat_message_update", map[string]any{"room": "5", "message": "11", "body": "Ships Monday."})
	require.NoError(t, err)
	assert.Equal(t, uint64(11), w.messageID)
	assert.Equal(t, "Ships Monday.", out["body"])

	_, err = reg.call(t, "system_chat_message_update", map[string]any{"room": "5", "message": "12", "body": "x"})
	require.ErrorContains(t, err, "not allowed")

	_, err = reg.call(t, "system_chat_message_delete", map[string]any{"room": "5", "message": "12"})
	require.ErrorContains(t, err, "not allowed")
	assert.False(t, w.deleted)

	out, err = reg.call(t, "system_chat_message_delete", map[string]any{"room": "5", "message": "11"})
	require.NoError(t, err)
	assert.True(t, w.deleted)
	assert.Equal(t, true, out["ok"])
	assert.Contains(t, out["message"], fmt.Sprint(11))
}

func TestChatMessageReact_PutsOnAndTakesOff(t *testing.T) {
	reg, w := chatWriteTools(t)

	out, err := reg.call(t, "system_chat_message_react", map[string]any{"room": "5", "message": "11", "emoji": "👍"})
	require.NoError(t, err)
	assert.Equal(t, "👍", w.emoji)
	assert.False(t, w.remove)
	assert.Equal(t, "👍", out["reactions"].([]any)[0].(map[string]any)["emoji"])

	out, err = reg.call(t, "system_chat_message_react", map[string]any{"room": "5", "message": "11", "emoji": "👍", "remove": true})
	require.NoError(t, err)
	assert.True(t, w.remove)
	assert.Equal(t, []any{}, out["reactions"])

	_, err = reg.call(t, "system_chat_message_react", map[string]any{"room": "6", "message": "11", "emoji": "👍"})
	require.ErrorContains(t, err, "not a member")
}
