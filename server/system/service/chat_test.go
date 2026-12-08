package service

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// chatHeard is one websocket event and the people it went to.
type chatHeard struct {
	kind    string
	payload any
	userIDs []uint64
}

// chatWire keeps what the service pushed instead of sending it.
type chatWire struct{ heard []chatHeard }

func (w *chatWire) Send(kind string, payload interface{}, userIDs ...uint64) error {
	w.heard = append(w.heard, chatHeard{kind: kind, payload: payload, userIDs: slices.Clone(userIDs)})
	return nil
}

func (w *chatWire) last(kind string) *chatHeard {
	for i := len(w.heard) - 1; i >= 0; i-- {
		if w.heard[i].kind == kind {
			return &w.heard[i]
		}
	}
	return nil
}

// chatChangeUser changes person id in the store.
func chatChangeUser(t *testing.T, svc *chat, id uint64, change func(*types.User)) {
	t.Helper()
	u, err := store.LookupUserByID(context.Background(), svc.store, id)
	require.NoError(t, err)
	change(u)
	require.NoError(t, store.UpdateUser(context.Background(), svc.store, u))
}

// newChatTest is a chat service over an empty store, with three people who can
// sign in and one who is suspended.
func newChatTest(t *testing.T) (svc *chat, log *memoryActionlog, wire *chatWire, as func(uint64) context.Context, ana, bor, cene, suspended uint64) {
	t.Helper()
	ctx, s := newScenarioTestStore(t)
	log, wire = &memoryActionlog{}, &chatWire{}
	svc = &chat{actionlog: log, store: s, ws: wire, settings: &types.AppSettings{}, ac: chatMay{rooms: true, direct: true}}

	mk := func(handle string, suspend bool) uint64 {
		id := nextID()
		tag := strconv.FormatUint(id, 10)
		u := &types.User{ID: id, Handle: handle + tag, Email: handle + tag + "@example.test", CreatedAt: *now()}
		if suspend {
			u.SuspendedAt = now()
		}
		require.NoError(t, store.CreateUser(ctx, s, u))
		return u.ID
	}
	ana, bor, cene, suspended = mk("ana", false), mk("bor", false), mk("cene", false), mk("dora", true)
	as = func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }
	return
}

// TL;DR: a message keeps its formatting and loses anything that would run in
// a reader's browser.
// Example: Ana posts a bold word and a script; Bor reads the bold word only.
func TestChat_MessageMarkupIsMadeSafe(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)
	dropChatBells(t, svc)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, `<p><strong>hello</strong><script>alert(1)</script><img src=x onerror="alert(2)"></p>`)
	require.NoError(t, err)

	mm, _, err := svc.Messages(as(bor), types.ChatMessageFilter{RoomID: room.ID})
	require.NoError(t, err)
	require.Len(t, mm, 1)
	require.Contains(t, mm[0].Body, "<strong>hello</strong>")
	require.NotContains(t, mm[0].Body, "script")
	require.NotContains(t, mm[0].Body, "onerror")

	// markup with nothing to read in it is no message
	_, err = svc.Post(as(ana), room.ID, `<script>alert(1)</script>`)
	require.Error(t, err)

	// only a message's own markup stays: no pictures, headings, tables,
	// classes or styles, and a link opens in place, never followed
	msg, err := svc.Post(as(ana), room.ID, `<h1>Plan</h1><p class="x" style="color:red">see <img src="https://x.test/p.png"><a href="https://x.test" target="_blank">this</a></p><table><tr><td>cell</td></tr></table><ul><li>item</li></ul>`)
	require.NoError(t, err)
	require.Equal(t, `Plan<p>see <a href="https://x.test" rel="nofollow noopener">this</a></p>cell<ul><li>item</li></ul>`, msg.Body)
	edited, err := svc.Edit(as(ana), room.ID, msg.ID, `<p><img src="x"><a href="javascript:alert(1)" target="_top">no</a></p>`)
	require.NoError(t, err)
	require.Equal(t, `<p>no</p>`, edited.Body)

	// a mention chip of someone in the room, labelled with their name, stays
	// as the webapp writes it
	chatChangeUser(t, svc, bor, func(u *types.User) { u.Name = "Bor" })
	chip := `<span data-type="mention" class="mention" data-id="` + strconv.FormatUint(bor, 10) + `" data-label="Bor" data-mention-suggestion-char="@">@Bor</span>`
	msg, err = svc.Post(as(ana), room.ID, `<p>`+chip+` hi</p>`)
	require.NoError(t, err)
	require.Equal(t, `<p>`+chip+` hi</p>`, msg.Body)
}

// TL;DR: a message holds at most 8,000 characters of text and 32,000 bytes of
// markup, written or edited.
// Example: 8,000 letters post; 8,001 are refused, and so is an edit to them;
// 8,000 "é" count as 8,000; 1,100 one-letter links, far under the text
// limit, are refused for their markup.
func TestChat_MessageLength(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)

	msg, err := svc.Post(as(ana), room.ID, strings.Repeat("a", ChatMaxMessageLength))
	r.NoError(err)
	_, err = svc.Post(as(ana), room.ID, strings.Repeat("a", ChatMaxMessageLength+1))
	r.ErrorContains(err, "8,000")
	_, err = svc.Edit(as(ana), room.ID, msg.ID, strings.Repeat("b", ChatMaxMessageLength+1))
	r.ErrorContains(err, "8,000")
	_, err = svc.Post(as(ana), room.ID, strings.Repeat("é", ChatMaxMessageLength))
	r.NoError(err)

	// 1,100 characters of text in 60,000 bytes of links
	links := strings.Repeat(`<a href="https://x.test/">a</a>`, 1100)
	_, err = svc.Post(as(ana), room.ID, "<p>"+links+"</p>")
	r.ErrorContains(err, "8,000")
}

// TL;DR: a private conversation is read and written by the people in it and
// nobody else, and the same people have one conversation, not two.
// Example: Ana writes to Bor; Cene, who knows the conversation's ID, gets
// neither the conversation nor its messages, and cannot post into it.
func TestChat_PrivateConversationIsItsPeoples(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, "the offer is 90k")
	require.NoError(t, err)

	t.Run("both people read it", func(t *testing.T) {
		for _, who := range []uint64{ana, bor} {
			mm, _, err := svc.Messages(as(who), types.ChatMessageFilter{RoomID: room.ID})
			require.NoError(t, err)
			require.Len(t, mm, 1)
			require.Equal(t, "the offer is 90k", mm[0].Body)
		}
	})

	t.Run("someone outside it reads nothing", func(t *testing.T) {
		_, err := svc.Room(as(cene), room.ID)
		require.Error(t, err)
		mm, _, err := svc.Messages(as(cene), types.ChatMessageFilter{RoomID: room.ID})
		require.Error(t, err)
		require.Empty(t, mm)
		_, err = svc.Post(as(cene), room.ID, "hello")
		require.Error(t, err)
		_, err = svc.MarkRead(as(cene), room.ID, 1)
		require.Error(t, err)

		rooms, err := svc.Rooms(as(cene))
		require.NoError(t, err)
		require.Empty(t, rooms)
		unread, err := svc.Unread(as(cene))
		require.NoError(t, err)
		require.Zero(t, unread)
	})

	t.Run("nobody signed in reads nothing", func(t *testing.T) {
		_, _, err := svc.Messages(context.Background(), types.ChatMessageFilter{RoomID: room.ID})
		require.Error(t, err)
	})

	t.Run("its people cannot be changed", func(t *testing.T) {
		_, err := svc.AddMember(as(ana), room.ID, cene)
		require.Error(t, err)
		require.Error(t, svc.RemoveMember(as(ana), room.ID, bor))
		require.Error(t, svc.RemoveMember(as(bor), room.ID, bor))
	})

	t.Run("asking for it again returns the same one, from either side", func(t *testing.T) {
		again, err := svc.CreateRoom(as(bor), types.ChatRoomKindDirect, "", []uint64{ana}, "", "")
		require.NoError(t, err)
		require.Equal(t, room.ID, again.ID)
	})

	t.Run("one person alone has one conversation of their own", func(t *testing.T) {
		alone, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", nil, "", "")
		require.NoError(t, err)
		require.NotEqual(t, room.ID, alone.ID)
		require.Len(t, alone.Members, 1)
		require.Equal(t, ana, alone.Members[0].UserID)

		again, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{ana}, "", "")
		require.NoError(t, err)
		require.Equal(t, alone.ID, again.ID)
	})

	t.Run("it takes only people who can sign in", func(t *testing.T) {
		_, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{nextID()}, "", "")
		require.Error(t, err)
	})
}

// TL;DR: the action log says that a message was posted and where, never what
// it said.
// Example: Ana posts "the offer is 90k"; the log entry names the message and
// the conversation by ID and holds no part of the sentence.
func TestChat_LogNeverHoldsWhatWasSaid(t *testing.T) {
	svc, log, _, as, ana, bor, _, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)
	msg, err := svc.Post(as(ana), room.ID, "the offer is 90k")
	require.NoError(t, err)

	require.NotEmpty(t, log.actions)
	posted := false
	for _, act := range log.actions {
		raw, err := json.Marshal(act)
		require.NoError(t, err)
		require.NotContains(t, string(raw), "90k")
		require.NotContains(t, string(raw), "offer")
		posted = posted || act.Action == "postMessage"
	}
	require.True(t, posted, "the post itself is logged")

	state, err := json.Marshal(actionlog.LoggedState(msg))
	require.NoError(t, err)
	require.NotContains(t, string(state), "90k")

	t.Run("a refused post is logged without its text too", func(t *testing.T) {
		before := len(log.actions)
		_, err := svc.Post(as(nextID()), room.ID, "let me in, the password is hunter2")
		require.Error(t, err)
		for _, act := range log.actions[before:] {
			raw, err := json.Marshal(act)
			require.NoError(t, err)
			require.NotContains(t, string(raw), "hunter2")
		}
	})
}

// TL;DR: unread is what was posted since a person last read, per person; a
// message goes to the people in the room and to nobody else.
// Example: Ana posts twice in a room with Bor. Bor has 2 unread and Ana 0;
// Bor reads, has 0, and a third post makes it 1. Cene, not in the room, is
// never among the people an event is sent to.
func TestChat_UnreadAndWhoHears(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "  Launch  ", []uint64{bor}, "", "")
	require.NoError(t, err)
	require.Equal(t, "Launch", room.Name)
	require.True(t, room.CanManageMembers)

	_, err = svc.Post(as(ana), room.ID, "first")
	require.NoError(t, err)
	second, err := svc.Post(as(ana), room.ID, "second")
	require.NoError(t, err)
	require.Equal(t, 2, second.Seq)

	unread := func(who uint64) int {
		n, err := svc.Unread(as(who))
		require.NoError(t, err)
		return n
	}
	require.Equal(t, 0, unread(ana), "the author has read their own messages")
	require.Equal(t, 2, unread(bor))

	t.Run("a message goes to the room's people only", func(t *testing.T) {
		h := wire.last(chatEventMessage)
		require.NotNil(t, h)
		require.ElementsMatch(t, []uint64{ana, bor}, h.userIDs)
		for _, h := range wire.heard {
			require.NotEmpty(t, h.userIDs, "an event with no recipients would reach everyone")
			require.NotContains(t, h.userIDs, cene)
		}
	})

	t.Run("reading clears it, never moves back, never runs ahead", func(t *testing.T) {
		v, err := svc.MarkRead(as(bor), room.ID, 99)
		require.NoError(t, err)
		require.Equal(t, 2, v.LastReadSeq)
		require.Equal(t, 0, unread(bor))

		v, err = svc.MarkRead(as(bor), room.ID, 1)
		require.NoError(t, err)
		require.Equal(t, 2, v.LastReadSeq)

		h := wire.last(chatEventRead)
		require.NotNil(t, h)
		require.ElementsMatch(t, []uint64{ana, bor}, h.userIDs, "the room hears who read how far")
		require.Equal(t, strconv.FormatUint(bor, 10), h.payload.(map[string]any)["userID"])

		_, err = svc.Post(as(ana), room.ID, "third")
		require.NoError(t, err)
		require.Equal(t, 1, unread(bor))
	})

	t.Run("newest first, a page at a time", func(t *testing.T) {
		mm, f, err := svc.Messages(as(bor), types.ChatMessageFilter{RoomID: room.ID, Paging: filter.Paging{Limit: 2}})
		require.NoError(t, err)
		require.Len(t, mm, 2)
		require.Equal(t, "third", mm[0].Body)
		require.Equal(t, "second", mm[1].Body)
		require.NotNil(t, f.NextPage)

		f2 := types.ChatMessageFilter{RoomID: room.ID, Paging: filter.Paging{Limit: 2}}
		f2.PageCursor = f.NextPage
		mm, _, err = svc.Messages(as(bor), f2)
		require.NoError(t, err)
		require.Len(t, mm, 1)
		require.Equal(t, "first", mm[0].Body)
	})

	t.Run("an empty message is refused", func(t *testing.T) {
		_, err := svc.Post(as(ana), room.ID, "   ")
		require.Error(t, err)
	})
}

// TL;DR: a room's owner decides who is in it; anyone may leave, and a room is
// never left without an owner.
// Example: Bor, a member, cannot add Cene; Ana, the owner, can. Cene starts
// with nothing unread. When Ana leaves, Bor — there longest — owns the room.
func TestChat_RoomPeople(t *testing.T) {
	svc, _, _, as, ana, bor, cene, suspended := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, "before Cene")
	require.NoError(t, err)

	_, err = svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "  ", nil, "", "")
	require.Error(t, err, "a room needs a name")
	_, err = svc.CreateRoom(as(ana), "channel", "x", nil, "", "")
	require.Error(t, err)

	_, err = svc.AddMember(as(bor), room.ID, cene)
	require.Error(t, err, "a member does not add people")
	_, err = svc.UpdateRoom(as(bor), room.ID, "Mine", "", "")
	require.Error(t, err, "a member does not rename")
	_, err = svc.AddMember(as(ana), room.ID, suspended)
	require.Error(t, err, "someone who cannot sign in is not added")

	v, err := svc.AddMember(as(ana), room.ID, cene)
	require.NoError(t, err)
	require.Len(t, v.Members, 3)
	v, err = svc.AddMember(as(ana), room.ID, cene)
	require.NoError(t, err)
	require.Len(t, v.Members, 3, "adding twice changes nothing")

	n, err := svc.Unread(as(cene))
	require.NoError(t, err)
	require.Zero(t, n, "what was said before they came is not unread")
	mm, _, err := svc.Messages(as(cene), types.ChatMessageFilter{RoomID: room.ID})
	require.NoError(t, err)
	require.Len(t, mm, 1, "but they can read it")

	require.Error(t, svc.RemoveMember(as(bor), room.ID, cene), "a member removes nobody else")
	require.NoError(t, svc.RemoveMember(as(ana), room.ID, cene))
	_, _, err = svc.Messages(as(cene), types.ChatMessageFilter{RoomID: room.ID})
	require.Error(t, err, "once removed, they read nothing")

	require.NoError(t, svc.RemoveMember(as(ana), room.ID, ana))
	v, err = svc.Room(as(bor), room.ID)
	require.NoError(t, err)
	require.True(t, v.CanManageMembers, "whoever has been there longest owns it")

	require.NoError(t, svc.RemoveMember(as(bor), room.ID, bor))
	_, err = store.LookupChatRoomByID(context.Background(), svc.store, room.ID)
	if err == nil {
		r, _ := store.LookupChatRoomByID(context.Background(), svc.store, room.ID)
		require.NotNil(t, r.DeletedAt, "a room nobody is in is deleted")
	}
}

// TL;DR: with messaging turned off, nothing is read or written.
func TestChat_TurnedOff(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)
	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)

	svc.settings.Messaging.Disabled = true
	_, err = svc.Rooms(as(ana))
	require.Error(t, err)
	_, err = svc.Post(as(ana), room.ID, "hello")
	require.Error(t, err)
	_, _, err = svc.Messages(as(ana), types.ChatMessageFilter{RoomID: room.ID})
	require.Error(t, err)
}

// TL;DR: removing someone who is not in the room does nothing and logs nothing.
func TestChat_RemovingAStrangerIsNothing(t *testing.T) {
	svc, log, wire, as, ana, bor, cene, _ := newChatTest(t)
	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)

	logged, heard := len(log.actions), len(wire.heard)
	require.NoError(t, svc.RemoveMember(as(ana), room.ID, cene))
	require.Len(t, log.actions, logged)
	require.Len(t, wire.heard, heard)
}

// TL;DR: an event addressed to nobody is not sent, because the socket reads an
// empty list as everyone.
func TestChat_EventForNobodyIsNotSent(t *testing.T) {
	svc, _, wire, _, _, _, _, _ := newChatTest(t)
	svc.send(context.Background(), chatEventMessage, map[string]any{"roomID": "1"})
	svc.tellRoom(context.Background(), nil, 1)
	require.Empty(t, wire.heard)
}

// TL;DR: only the person who wrote a message edits or deletes it, while they
// are in its room; everyone in the room sees the change, and a deleted
// message keeps its place without its text.
// Example: Ana edits "90k" to "95k" and Bor reads "95k", marked edited. Bor
// cannot edit or delete Ana's message, Cene cannot reach it, and once Ana
// deletes it Bor sees an empty row in its place and as the room's last message.
func TestChat_EditAndDeleteOwnMessages(t *testing.T) {
	svc, log, wire, as, ana, bor, cene, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	msg, err := svc.Post(as(ana), room.ID, "the offer is 90k")
	require.NoError(t, err)
	other, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Other", []uint64{bor}, "", "")
	require.NoError(t, err)

	read := func(who uint64) *types.ChatMessage {
		mm, _, err := svc.Messages(as(who), types.ChatMessageFilter{RoomID: room.ID})
		require.NoError(t, err)
		for _, m := range mm {
			if m.ID == msg.ID {
				return m.ChatMessage
			}
		}
		t.Fatalf("message %d not listed", msg.ID)
		return nil
	}

	t.Run("the author edits it, and the room sees it edited", func(t *testing.T) {
		before := len(wire.heard)
		edited, err := svc.Edit(as(ana), room.ID, msg.ID, `<p>the offer is <strong>95k</strong><script>alert(1)</script></p>`)
		require.NoError(t, err)
		require.NotNil(t, edited.UpdatedAt)
		require.Equal(t, msg.Seq, edited.Seq, "an edit keeps the message's place")

		got := read(bor)
		require.Contains(t, got.Body, "<strong>95k</strong>")
		require.NotContains(t, got.Body, "script")
		require.NotNil(t, got.UpdatedAt)

		require.Greater(t, len(wire.heard), before)
		h := wire.last(chatEventChanged)
		require.NotNil(t, h)
		require.ElementsMatch(t, []uint64{ana, bor}, h.userIDs)
		require.Equal(t, edited, h.payload.(map[string]any)["message"])
	})

	t.Run("an edit to nothing is refused", func(t *testing.T) {
		_, err := svc.Edit(as(ana), room.ID, msg.ID, "  <script>x</script> ")
		require.ErrorContains(t, err, "needs some text")
		require.Contains(t, read(ana).Body, "95k")
	})

	t.Run("nobody else edits or deletes it", func(t *testing.T) {
		_, err := svc.Edit(as(bor), room.ID, msg.ID, "the offer is 1k")
		require.ErrorContains(t, err, "only the person who wrote")
		_, err = svc.Delete(as(bor), room.ID, msg.ID)
		require.ErrorContains(t, err, "only the person who wrote")

		_, err = svc.Edit(as(cene), room.ID, msg.ID, "the offer is 1k")
		require.Error(t, err)
		_, err = svc.Delete(as(cene), room.ID, msg.ID)
		require.Error(t, err)

		_, err = svc.Edit(context.Background(), room.ID, msg.ID, "the offer is 1k")
		require.Error(t, err)

		require.Contains(t, read(ana).Body, "95k")
	})

	t.Run("a message is reached through its own room only", func(t *testing.T) {
		_, err := svc.Edit(as(ana), other.ID, msg.ID, "moved")
		require.ErrorContains(t, err, "message not found")
		_, err = svc.Delete(as(ana), other.ID, msg.ID)
		require.ErrorContains(t, err, "message not found")
		_, err = svc.Edit(as(ana), room.ID, nextID(), "nothing")
		require.ErrorContains(t, err, "message not found")
	})

	t.Run("someone who left the room no longer edits what they wrote there", func(t *testing.T) {
		hers, err := svc.Post(as(bor), room.ID, "bor was here")
		require.NoError(t, err)
		require.NoError(t, svc.RemoveMember(as(bor), room.ID, bor))
		_, err = svc.Edit(as(bor), room.ID, hers.ID, "gone")
		require.Error(t, err)
		_, err = svc.Delete(as(bor), room.ID, hers.ID)
		require.Error(t, err)
		_, err = svc.AddMember(as(ana), room.ID, bor)
		require.NoError(t, err)
		// back in the room, they may again
		_, err = svc.Delete(as(bor), room.ID, hers.ID)
		require.NoError(t, err)
	})

	t.Run("the author deletes it; its place stays, its text is gone", func(t *testing.T) {
		gone, err := svc.Delete(as(ana), room.ID, msg.ID)
		require.NoError(t, err)
		require.NotNil(t, gone.DeletedAt)
		require.Empty(t, gone.Body)

		got := read(bor)
		require.NotNil(t, got.DeletedAt)
		require.Empty(t, got.Body)
		require.Empty(t, got.Meta.Mentioned)

		h := wire.last(chatEventChanged)
		require.NotNil(t, h)
		require.ElementsMatch(t, []uint64{ana, bor}, h.userIDs)
		require.Equal(t, gone, h.payload.(map[string]any)["message"])

		for _, h := range wire.heard {
			require.NotContains(t, h.userIDs, cene)
		}
	})

	t.Run("a deleted message cannot be edited or deleted again", func(t *testing.T) {
		_, err := svc.Edit(as(ana), room.ID, msg.ID, "back")
		require.ErrorContains(t, err, "message not found")
		_, err = svc.Delete(as(ana), room.ID, msg.ID)
		require.ErrorContains(t, err, "message not found")
	})

	t.Run("a deleted last message is still the room's last, without text", func(t *testing.T) {
		last, err := svc.Post(as(ana), room.ID, "last words")
		require.NoError(t, err)
		_, err = svc.Delete(as(ana), room.ID, last.ID)
		require.NoError(t, err)

		v, err := svc.Room(as(bor), room.ID)
		require.NoError(t, err)
		require.NotNil(t, v.LastMessage)
		require.Equal(t, last.ID, v.LastMessage.ID)
		require.NotNil(t, v.LastMessage.DeletedAt)
		require.Empty(t, v.LastMessage.Body)
	})

	t.Run("the log names the edit and the delete, never the text", func(t *testing.T) {
		seen := map[string]bool{}
		for _, act := range log.actions {
			raw, err := json.Marshal(act)
			require.NoError(t, err)
			for _, said := range []string{"90k", "95k", "1k", "offer", "last words", "bor was here"} {
				require.NotContains(t, string(raw), said)
			}
			seen[act.Action] = true
		}
		require.True(t, seen["editMessage"])
		require.True(t, seen["deleteMessage"])
	})
}

// TL;DR: a room may carry an icon and a colour from the console's presets,
// set by its owner when it is made or later; a private conversation takes
// none, since it shows its people.
// Example: Ana makes "Launch" with a briefcase in emerald; Bor, a member, cannot
// change it; Ana swaps it for a bell, then takes it away. An icon the console
// does not offer, or one on a private conversation, is refused.
func TestChat_RoomTile(t *testing.T) {
	svc, _, wire, as, ana, bor, _, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "pi pi-briefcase", "emerald")
	require.NoError(t, err)
	require.Equal(t, "pi pi-briefcase", room.Meta.Icon)
	require.Equal(t, "emerald", room.Meta.Color)

	seen, err := svc.Room(as(bor), room.ID)
	require.NoError(t, err)
	require.Equal(t, "pi pi-briefcase", seen.Meta.Icon, "the room's people see its icon")

	t.Run("only the owner changes it", func(t *testing.T) {
		_, err := svc.UpdateRoom(as(bor), room.ID, "Launch", "pi pi-bell", "")
		require.Error(t, err)
		v, err := svc.Room(as(ana), room.ID)
		require.NoError(t, err)
		require.Equal(t, "pi pi-briefcase", v.Meta.Icon)
	})

	t.Run("the owner changes it, the room's people hear of it", func(t *testing.T) {
		before := len(wire.heard)
		v, err := svc.UpdateRoom(as(ana), room.ID, "Launch", "pi pi-bell", "amber")
		require.NoError(t, err)
		require.Equal(t, "pi pi-bell", v.Meta.Icon)
		require.Equal(t, "amber", v.Meta.Color)
		require.Greater(t, len(wire.heard), before)
		h := wire.last(chatEventRoom)
		require.NotNil(t, h)
		require.ElementsMatch(t, []uint64{ana, bor}, h.userIDs)

		v, err = svc.UpdateRoom(as(ana), room.ID, "Launch", "", "")
		require.NoError(t, err)
		require.Empty(t, v.Meta.Icon)
		require.Empty(t, v.Meta.Color)
	})

	t.Run("only the console's icons and colours", func(t *testing.T) {
		_, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Odd", nil, "pi pi-rocket-launcher", "")
		require.ErrorContains(t, err, "preset icons")
		_, err = svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Odd", nil, "pi pi-bell", "#ff0000")
		require.ErrorContains(t, err, "preset icons")
		_, err = svc.UpdateRoom(as(ana), room.ID, "Launch", "<script>", "")
		require.ErrorContains(t, err, "preset icons")
	})

	t.Run("a private conversation takes none", func(t *testing.T) {
		_, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "pi pi-bell", "")
		require.ErrorContains(t, err, "takes no icon")
		_, err = svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "amber")
		require.ErrorContains(t, err, "takes no icon")
	})
}

// chatMay answers what the caller may do in Messaging and whether they may
// impersonate people: rooms and direct say whether they start either, manage
// whether they manage every room, deny
// names the other Messaging operations nobody holds, and noRead the people
// who may not read messages. Everyone may run agents but the people in noRun.
type chatMay struct {
	rooms, direct, impersonate, manage bool
	noRun, noRead                      []uint64
	deny                               []string
}

func (m chatMay) holds(op string) bool { return !slices.Contains(m.deny, op) }
func (m chatMay) CanReadMessagingMessages(ctx context.Context) bool {
	return !slices.Contains(m.noRead, a.GetIdentityFromContext(ctx).Identity())
}
func (m chatMay) CanCreateMessagingMessage(context.Context) bool {
	return m.holds("messaging-message.create")
}
func (m chatMay) CanUpdateMessagingMessage(context.Context) bool {
	return m.holds("messaging-message.update")
}
func (m chatMay) CanDeleteMessagingMessage(context.Context) bool {
	return m.holds("messaging-message.delete")
}
func (m chatMay) CanUpdateMessagingRoom(context.Context) bool {
	return m.holds("messaging-room.update")
}
func (m chatMay) CanCreateMessagingRoom(context.Context) bool   { return m.rooms }
func (m chatMay) CanCreateMessagingDirect(context.Context) bool { return m.direct }
func (m chatMay) CanManageMessagingRooms(context.Context) bool  { return m.manage }
func (m chatMay) CanImpersonateUser(context.Context, *types.User) bool {
	return m.impersonate
}
func (m chatMay) CanRunAgent(ctx context.Context, _ *types.Agent) bool {
	return !slices.Contains(m.noRun, a.GetIdentityFromContext(ctx).Identity())
}

// TL;DR: starting a room and starting a private conversation are each
// permitted on their own; reopening a private conversation that exists is not
// starting one.
// Example: Ana may not create rooms but starts a private conversation with
// Bor; later she may not start private conversations, yet the one with Bor
// still opens and one with Cene is refused.
func TestChat_WhoMayStartConversations(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	r := require.New(t)

	svc.ac = chatMay{rooms: false, direct: true}
	_, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.ErrorContains(err, "creating rooms")
	withBor, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)

	svc.ac = chatMay{rooms: true, direct: false}
	again, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)
	r.Equal(withBor.ID, again.ID)
	_, err = svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{cene}, "", "")
	r.ErrorContains(err, "starting private conversations")
	_, err = svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)

	rooms, err := svc.Rooms(as(ana))
	r.NoError(err)
	r.Len(rooms, 2, "a refused start leaves nothing behind")
}

// TL;DR: a room whose only owner is deleted or suspended passes to whoever of
// the people who can still sign in has been there longest; the one who left
// stays a plain member.
// Example: Ana owns Launch with Bor and Cene, Bor there first. Ana is deleted:
// Bor owns Launch and renames it, Ana is a member. Bor is then suspended:
// Cene owns it. A room with another owner who can sign in is left alone.
func TestChat_AnOwnerWhoLeavesHandsTheRoomOver(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)
	r := require.New(t)
	ctx := context.Background()

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	_, err = svc.AddMember(as(ana), room.ID, cene)
	r.NoError(err)
	// Cene came later, whatever the clock's resolution
	late, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{room.ID}, UserID: cene})
	r.NoError(err)
	late[0].CreatedAt = late[0].CreatedAt.Add(time.Minute)
	r.NoError(store.UpdateChatMember(ctx, svc.store, late[0]))
	shared, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Shared", []uint64{bor}, "", "")
	r.NoError(err)
	_, err = svc.UpdateRoom(as(bor), room.ID, "Taken", "", "")
	r.Error(err, "Bor does not own Launch yet")

	// Shared has a second owner who can sign in
	owners := func(roomID uint64) (out []uint64) {
		mm, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{roomID}})
		r.NoError(err)
		for _, m := range mm {
			if m.Role == types.ChatMemberOwner {
				out = append(out, m.UserID)
			}
		}
		return
	}
	cm, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{shared.ID}, UserID: bor})
	r.NoError(err)
	cm[0].Role = types.ChatMemberOwner
	r.NoError(store.UpdateChatMember(ctx, svc.store, cm[0]))

	gone := func(id uint64, deleted bool) {
		u, err := store.LookupUserByID(ctx, svc.store, id)
		r.NoError(err)
		if deleted {
			u.DeletedAt = now()
		} else {
			u.SuspendedAt = now()
		}
		r.NoError(store.UpdateUser(ctx, svc.store, u))
		r.NoError(svc.HandOver(ctx, id))
	}

	gone(ana, true)
	r.Equal([]uint64{bor}, owners(room.ID))
	r.ElementsMatch([]uint64{ana, bor}, owners(shared.ID), "Shared is left alone")
	v, err := svc.UpdateRoom(as(bor), room.ID, "Taken", "", "")
	r.NoError(err)
	r.Equal("Taken", v.Name)
	r.True(wire.heardBy(chatEventRoom, cene), "the room hears of it")

	gone(bor, false)
	r.Equal([]uint64{cene}, owners(room.ID))
	_, err = svc.UpdateRoom(as(cene), room.ID, "Kept", "", "")
	r.NoError(err)
}

// TL;DR: someone outside a conversation cannot tell it from one that does not
// exist: every call answers "not found" for both.
// Example: Cene asks for Ana and Bor's room and for a made-up ID; reading,
// posting, editing, reacting, renaming, adding, leaving and uploading each
// answer the same for both.
func TestChat_AnOutsiderCannotTellARoomExists(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	withChatFiles(t, svc, log)
	svc.ac = chatMay{rooms: true, direct: true}
	svc.settings.Messaging.RoomAssistant = true

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	msg, err := svc.Post(as(ana), room.ID, "hello")
	require.NoError(t, err)

	calls := map[string]func(roomID uint64) error{
		"room": func(id uint64) error { _, err := svc.Room(as(cene), id); return err },
		"messages": func(id uint64) error {
			_, _, err := svc.Messages(as(cene), types.ChatMessageFilter{RoomID: id})
			return err
		},
		"post":     func(id uint64) error { _, err := svc.Post(as(cene), id, "hi"); return err },
		"edit":     func(id uint64) error { _, err := svc.Edit(as(cene), id, msg.ID, "hi"); return err },
		"delete":   func(id uint64) error { _, err := svc.Delete(as(cene), id, msg.ID); return err },
		"react":    func(id uint64) error { _, err := svc.React(as(cene), id, msg.ID, "👍"); return err },
		"unreact":  func(id uint64) error { _, err := svc.Unreact(as(cene), id, msg.ID, "👍"); return err },
		"markRead": func(id uint64) error { _, err := svc.MarkRead(as(cene), id, 1); return err },
		"rename":   func(id uint64) error { _, err := svc.UpdateRoom(as(cene), id, "Mine", "", ""); return err },
		"add":      func(id uint64) error { _, err := svc.AddMember(as(cene), id, cene); return err },
		"remove":   func(id uint64) error { return svc.RemoveMember(as(cene), id, cene) },
		"agent":    func(id uint64) error { _, err := svc.SetRoomAssistant(as(cene), id, 0, false, 0); return err },
		"upload": func(id uint64) error {
			_, err := svc.Upload(as(cene), id, "a.txt", 1, bytes.NewReader([]byte("a")))
			return err
		},
		"discard":  func(id uint64) error { return svc.Discard(as(cene), id, 1) },
		"openFile": func(id uint64) error { _, _, err := svc.OpenFile(as(cene), id, 1, false); return err },
	}
	for name, call := range calls {
		there, nowhere := call(room.ID), call(nextID())
		require.Error(t, there, name)
		require.Error(t, nowhere, name)
		require.Equal(t, nowhere.Error(), there.Error(), name)
		require.ErrorContains(t, there, "conversation not found", name)
	}
}

// TL;DR: a room's name holds at most 200 characters, made or renamed.
// Example: 200 "é" make a room; 201 are refused, and so is renaming to them.
func TestChat_ARoomNameIsAtMost200Characters(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)

	name := strings.Repeat("é", ChatMaxRoomName)
	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, name, []uint64{bor}, "", "")
	require.NoError(t, err)
	require.Equal(t, name, room.Name)

	_, err = svc.CreateRoom(as(ana), types.ChatRoomKindRoom, name+"é", []uint64{bor}, "", "")
	require.ErrorContains(t, err, "at most 200 characters")
	_, err = svc.UpdateRoom(as(ana), room.ID, name+"é", "", "")
	require.ErrorContains(t, err, "at most 200 characters")
	v, err := svc.Room(as(ana), room.ID)
	require.NoError(t, err)
	require.Equal(t, name, v.Name)
}

// TL;DR: a call refused to someone outside a room is logged with the room it
// was aimed at, by ID only.
// Example: Cene posts, edits, deletes, reacts, renames, adds, removes,
// uploads and discards in "Secret plans"; each refusal names the room's ID
// and never its name or kind.
func TestChat_ARefusedCallLogsTheRoomAskedFor(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	withChatFiles(t, svc, log)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Secret plans", []uint64{bor}, "", "")
	require.NoError(t, err)
	msg, err := svc.Post(as(ana), room.ID, "hello")
	require.NoError(t, err)

	before := len(log.actions)
	_, _ = svc.Post(as(cene), room.ID, "hi")
	_, _ = svc.Edit(as(cene), room.ID, msg.ID, "hi")
	_, _ = svc.Delete(as(cene), room.ID, msg.ID)
	_, _ = svc.React(as(cene), room.ID, msg.ID, "👍")
	_, _ = svc.Unreact(as(cene), room.ID, msg.ID, "👍")
	_, _ = svc.UpdateRoom(as(cene), room.ID, "Mine", "", "")
	_, _ = svc.AddMember(as(cene), room.ID, cene)
	_ = svc.RemoveMember(as(cene), room.ID, bor)
	_, _ = svc.SetRoomAssistant(as(cene), room.ID, 0, false, 0)
	_, _ = svc.Upload(as(cene), room.ID, "a.txt", 1, bytes.NewReader([]byte("a")))
	_ = svc.Discard(as(cene), room.ID, 1)

	refused := log.actions[before:]
	require.Len(t, refused, 11)
	id := strconv.FormatUint(room.ID, 10)
	for _, act := range refused {
		require.Equal(t, id, act.Meta["room.ID"], act.Action)
		require.NotContains(t, act.Meta, "room.kind", act.Action)
		require.Contains(t, act.Description, "room "+id, act.Action)
		raw, err := json.Marshal(act)
		require.NoError(t, err)
		require.NotContains(t, string(raw), "Secret plans", act.Action)
	}
}

// TL;DR: a person who is deleted or suspended stays in their conversations as
// someone who can no longer be reached: the others read the history and post,
// and nothing reaches them.
// Example: Bor is suspended. Ana still reads and writes in their private
// conversation, its view marks Bor inactive, and her mention of Bor rings no
// bell and reaches none of his screens; Cene, deleted, reads as inactive in
// Launch.
func TestChat_ADeactivatedPersonIsReadAboutNotReached(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	dm, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)
	_, err = svc.Post(as(ana), dm.ID, "before")
	r.NoError(err)
	launch, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	r.NoError(err)

	chatChangeUser(t, svc, bor, func(u *types.User) { u.SuspendedAt = now() })
	chatChangeUser(t, svc, cene, func(u *types.User) { u.DeletedAt = now() })
	heard := len(wire.heard)

	msg, err := svc.Post(as(ana), dm.ID, "<p>"+mentionOf(bor)+" are you there?</p>")
	r.NoError(err, "the other person still posts")
	r.Equal([]string{strconv.FormatUint(bor, 10)}, msg.Meta.Mentioned)
	r.Empty(chatBells(t, svc, bor, dm.ID), "no bell for someone suspended")
	_, err = svc.Post(as(ana), launch.ID, "<p>"+roomMention+" go</p>")
	r.NoError(err)
	r.Empty(chatBells(t, svc, cene, launch.ID), "no bell for someone deleted")
	for _, h := range wire.heard[heard:] {
		r.NotContains(h.userIDs, bor)
		r.NotContains(h.userIDs, cene)
	}
	r.True(wire.heardBy(chatEventMessage, ana))

	mm, _, err := svc.Messages(as(ana), types.ChatMessageFilter{RoomID: dm.ID})
	r.NoError(err)
	r.Len(mm, 2, "the history stays readable")

	v0, err := svc.Room(as(ana), dm.ID)
	r.NoError(err)
	for _, m := range v0.Members {
		r.Equal(m.Inactive, m.Name != "", "only someone inactive is named by the room")
	}

	inactive := func(v *types.ChatRoomView) map[uint64]bool {
		out := map[uint64]bool{}
		for _, m := range v.Members {
			out[m.UserID] = m.Inactive
		}
		return out
	}
	v, err := svc.Room(as(ana), dm.ID)
	r.NoError(err)
	r.Equal(map[uint64]bool{ana: false, bor: true}, inactive(v))
	raw, err := json.Marshal(v)
	r.NoError(err)
	r.Equal(1, strings.Count(string(raw), `"inactive":true`))
	v, err = svc.Room(as(ana), launch.ID)
	r.NoError(err)
	r.Equal(map[uint64]bool{ana: false, bor: true, cene: true}, inactive(v))
}
