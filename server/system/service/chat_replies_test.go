package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// Replies: a reply names the message it answers, in the same room and not
// deleted; the room sees it with that message as it is now, and its author is
// told it was a reply.
func TestChat_Replies(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	require.NoError(t, err)
	other, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Elsewhere", []uint64{bor}, "", "")
	require.NoError(t, err)

	original, err := svc.Post(as(bor), room.ID, "<p>Draft is up</p>")
	require.NoError(t, err)
	elsewhere, err := svc.Post(as(bor), other.ID, "<p>Not here</p>")
	require.NoError(t, err)

	quoteOf := func(who, messageID uint64) *types.ChatQuote {
		t.Helper()
		mm, _, err := svc.Messages(as(who), types.ChatMessageFilter{RoomID: room.ID})
		require.NoError(t, err)
		for _, m := range mm {
			if m.ID == messageID {
				return m.Quote
			}
		}
		t.Fatalf("message %d is not in the room", messageID)
		return nil
	}

	t.Run("a reply names what it answers and tells its author", func(t *testing.T) {
		reply, err := svc.Reply(as(ana), room.ID, original.ID, "<p>Read it</p>")
		require.NoError(t, err)
		require.Equal(t, strconv.FormatUint(original.ID, 10), reply.Meta.ReplyTo)
		require.Contains(t, reply.Meta.Mentioned, strconv.FormatUint(bor, 10))

		h := wire.last(chatEventMessage)
		require.NotNil(t, h)
		q := h.payload.(map[string]any)["quote"].(*types.ChatQuote)
		require.Equal(t, original.ID, q.MessageID)
		require.Equal(t, "<p>Draft is up</p>", q.Body)

		bells := chatBells(t, svc, bor, room.ID)
		require.Len(t, bells, 1)
		require.Contains(t, bells[0].Config.Simple.Title, "replied to you in Launch")
		require.Empty(t, chatBells(t, svc, cene, room.ID))
	})

	t.Run("the quote is the original as it is now", func(t *testing.T) {
		reply, err := svc.Reply(as(cene), room.ID, original.ID, "<p>Same</p>")
		require.NoError(t, err)
		require.Equal(t, bor, quoteOf(ana, reply.ID).CreatedBy)

		_, err = svc.Edit(as(bor), room.ID, original.ID, "<p>Draft v2 is up</p>")
		require.NoError(t, err)
		require.Equal(t, "<p>Draft v2 is up</p>", quoteOf(ana, reply.ID).Body)

		_, err = svc.Delete(as(bor), room.ID, original.ID)
		require.NoError(t, err)
		q := quoteOf(ana, reply.ID)
		require.True(t, q.Deleted)
		require.Empty(t, q.Body)
	})

	t.Run("no reply to a deleted message, one in another room, or none", func(t *testing.T) {
		_, err := svc.Reply(as(ana), room.ID, original.ID, "<p>Too late</p>")
		require.ErrorContains(t, err, "the message replied to is not in this room")
		_, err = svc.Reply(as(ana), room.ID, elsewhere.ID, "<p>Wrong room</p>")
		require.ErrorContains(t, err, "the message replied to is not in this room")
		_, err = svc.Reply(as(ana), room.ID, 0, "<p>Nothing</p>")
		require.ErrorContains(t, err, "the message replied to is not in this room")
	})

	t.Run("a reply to oneself or to the assistant tells nobody", func(t *testing.T) {
		mine, err := svc.Post(as(cene), room.ID, "<p>Note to self</p>")
		require.NoError(t, err)
		before := len(chatBells(t, svc, cene, room.ID))
		_, err = svc.Reply(as(cene), room.ID, mine.ID, "<p>Still true</p>")
		require.NoError(t, err)
		require.Len(t, chatBells(t, svc, cene, room.ID), before)

		// an answer's author is whoever asked
		answer := &types.ChatMessage{
			ID: nextID(), TenantID: room.TenantID, RoomID: room.ID, Body: "Here is the plan",
			CreatedBy: cene, CreatedAt: *now(), Seq: 99,
			Meta: types.ChatMessageMeta{Assistant: &types.ChatAssistantReply{Name: "@Human Assistant", Status: "done"}},
		}
		require.NoError(t, store.CreateChatMessage(context.Background(), svc.store, answer))
		_, err = svc.Reply(as(ana), room.ID, answer.ID, "<p>Thanks</p>")
		require.NoError(t, err)
		require.Len(t, chatBells(t, svc, cene, room.ID), before)
	})
}
