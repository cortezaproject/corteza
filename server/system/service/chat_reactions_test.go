package service

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: anyone in a room puts emoji on any message there, each emoji once,
// and takes theirs back; the room sees it live, nobody's unread moves, and
// the log names the emoji but never the message.
// Example: Ana posts "launch at noon" in "Launch" with Bor. Bor reacts 🎉,
// Ana adds 🎉 and 👍 to her own message; the message lists 🎉 by Bor and Ana,
// then 👍 by Ana. Cene, outside the room, cannot react and hears nothing.
func TestChat_Reactions(t *testing.T) {
	svc, log, wire, as, ana, bor, cene, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	msg, err := svc.Post(as(ana), room.ID, "launch at noon")
	require.NoError(t, err)

	str := func(id uint64) string { return strconv.FormatUint(id, 10) }
	listed := func(who uint64, messageID uint64) []*types.ChatReactionGroup {
		mm, _, err := svc.Messages(as(who), types.ChatMessageFilter{RoomID: room.ID})
		require.NoError(t, err)
		for _, m := range mm {
			if m.ID == messageID {
				require.NotNil(t, m.Reactions)
				return m.Reactions
			}
		}
		t.Fatalf("message %d not listed", messageID)
		return nil
	}

	t.Run("people in the room react, their own messages included", func(t *testing.T) {
		_, err := svc.React(as(bor), room.ID, msg.ID, "🎉")
		require.NoError(t, err)
		_, err = svc.React(as(ana), room.ID, msg.ID, "🎉")
		require.NoError(t, err)
		groups, err := svc.React(as(ana), room.ID, msg.ID, "👍")
		require.NoError(t, err)

		want := []*types.ChatReactionGroup{
			{Emoji: "🎉", UserIDs: []string{str(bor), str(ana)}},
			{Emoji: "👍", UserIDs: []string{str(ana)}},
		}
		require.Equal(t, want, groups)
		require.Equal(t, want, listed(bor, msg.ID))
	})

	t.Run("the room's people hear of it, nobody else", func(t *testing.T) {
		h := wire.last(chatEventReactions)
		require.NotNil(t, h)
		require.ElementsMatch(t, []uint64{ana, bor}, h.userIDs)
		p := h.payload.(map[string]any)
		require.Equal(t, str(room.ID), p["roomID"])
		require.Equal(t, str(msg.ID), p["messageID"])
		require.Len(t, p["reactions"], 2)
		for _, h := range wire.heard {
			require.NotContains(t, h.userIDs, cene)
		}
	})

	t.Run("reacting again with the same emoji changes nothing", func(t *testing.T) {
		groups, err := svc.React(as(bor), room.ID, msg.ID, "🎉")
		require.NoError(t, err)
		require.Equal(t, []string{str(bor), str(ana)}, groups[0].UserIDs)
	})

	t.Run("a reaction moves nobody's unread, and is not a message", func(t *testing.T) {
		unread := func() map[uint64]int {
			out := map[uint64]int{}
			for _, who := range []uint64{ana, bor} {
				v, err := svc.Room(as(who), room.ID)
				require.NoError(t, err)
				require.Equal(t, msg.ID, v.LastMessage.ID)
				out[who] = v.Unread
			}
			return out
		}
		before, heard := unread(), len(wire.heard)
		_, err := svc.React(as(bor), room.ID, msg.ID, "👀")
		require.NoError(t, err)
		require.Equal(t, before, unread())
		for _, h := range wire.heard[heard:] {
			require.Equal(t, chatEventReactions, h.kind)
		}
	})

	t.Run("a person takes back their own emoji only", func(t *testing.T) {
		groups, err := svc.Unreact(as(bor), room.ID, msg.ID, "🎉")
		require.NoError(t, err)
		require.Equal(t, "🎉", groups[0].Emoji)
		require.Equal(t, []string{str(ana)}, groups[0].UserIDs)

		// taking back one that is not there changes nothing
		_, err = svc.Unreact(as(bor), room.ID, msg.ID, "🎉")
		require.NoError(t, err)

		h := wire.last(chatEventReactions)
		require.ElementsMatch(t, []uint64{ana, bor}, h.userIDs)
	})

	t.Run("someone outside the room is refused", func(t *testing.T) {
		_, err := svc.React(as(cene), room.ID, msg.ID, "👍")
		require.Error(t, err)
		_, err = svc.Unreact(as(cene), room.ID, msg.ID, "👍")
		require.Error(t, err)
		for _, g := range listed(ana, msg.ID) {
			require.NotContains(t, g.UserIDs, str(cene))
		}
	})

	t.Run("a message is reached through its own room only", func(t *testing.T) {
		other, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Other", []uint64{bor}, "", "")
		require.NoError(t, err)
		_, err = svc.React(as(bor), other.ID, msg.ID, "👍")
		require.ErrorContains(t, err, "message not found")
	})

	t.Run("only one emoji at a time", func(t *testing.T) {
		for _, bad := range []string{"", "ok", "👍👍", "<b>👍</b>"} {
			_, err := svc.React(as(bor), room.ID, msg.ID, bad)
			require.ErrorContains(t, err, "a reaction is one emoji", bad)
		}
	})

	t.Run("a message holds at most 20 different emoji", func(t *testing.T) {
		full, err := svc.Post(as(ana), room.ID, "vote")
		require.NoError(t, err)
		emoji := []rune("😀😁😂🤣😃😄😅😆😉😊😋😎😍😘🥰😗😙🥲😚🙂🤗")
		for i, e := range emoji[:types.ChatMaxReactionEmoji] {
			who := ana
			if i%2 == 1 {
				who = bor
			}
			_, err := svc.React(as(who), room.ID, full.ID, string(e))
			require.NoError(t, err)
		}
		_, err = svc.React(as(bor), room.ID, full.ID, string(emoji[types.ChatMaxReactionEmoji]))
		require.ErrorContains(t, err, "at most 20 different emoji")

		// one already there may still be added by someone else
		_, err = svc.React(as(bor), room.ID, full.ID, string(emoji[0]))
		require.NoError(t, err)
		require.Len(t, listed(ana, full.ID), types.ChatMaxReactionEmoji)
	})

	t.Run("someone who leaves keeps their reactions", func(t *testing.T) {
		kept, err := svc.Post(as(ana), room.ID, "bye")
		require.NoError(t, err)
		_, err = svc.React(as(bor), room.ID, kept.ID, "👋")
		require.NoError(t, err)
		require.NoError(t, svc.RemoveMember(as(bor), room.ID, bor))

		groups := listed(ana, kept.ID)
		require.Len(t, groups, 1)
		require.Equal(t, []string{str(bor)}, groups[0].UserIDs)

		_, err = svc.React(as(bor), room.ID, kept.ID, "👍")
		require.Error(t, err)
		_, err = svc.AddMember(as(ana), room.ID, bor)
		require.NoError(t, err)
	})

	t.Run("deleting a message takes its reactions with it", func(t *testing.T) {
		_, err := svc.Delete(as(ana), room.ID, msg.ID)
		require.NoError(t, err)
		require.Empty(t, listed(bor, msg.ID))

		rr, _, err := store.SearchChatReactions(as(ana), svc.store, types.ChatReactionFilter{MessageID: []uint64{msg.ID}})
		require.NoError(t, err)
		require.Empty(t, rr)

		_, err = svc.React(as(bor), room.ID, msg.ID, "👍")
		require.ErrorContains(t, err, "message not found")
	})

	t.Run("the log names the emoji and the message, never what it says", func(t *testing.T) {
		var first map[string]any
		seen := map[string]bool{}
		for _, act := range log.actions {
			raw, err := json.Marshal(act)
			require.NoError(t, err)
			for _, said := range []string{"launch at noon", "vote", "bye"} {
				require.NotContains(t, string(raw), said)
			}
			if act.Action != "react" && act.Action != "unreact" {
				continue
			}
			seen[act.Action] = true
			if first == nil {
				require.NoError(t, json.Unmarshal(raw, &first))
			}
		}
		require.True(t, seen["react"])
		require.True(t, seen["unreact"])

		// Bor's 🎉 on Ana's first message
		meta, _ := json.Marshal(first["meta"])
		require.Contains(t, string(meta), "🎉")
		require.Contains(t, string(meta), str(msg.ID))
	})
}
