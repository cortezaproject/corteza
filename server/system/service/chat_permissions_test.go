package service

import (
	"bytes"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: someone whose access leaves out reading messages reaches nothing in
// Messaging and is told nothing from it, yet stays in their conversations.
// Example: Ana may not read; listing her rooms is refused, Bor's message and
// his mention of her neither reach her screens nor ring her bell, and Bor
// still sees her in the room.
func TestChat_ReadingMessagesIsAPermission(t *testing.T) {
	svc, _, wire, as, ana, bor, _, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(bor), types.ChatRoomKindRoom, "Launch", []uint64{ana}, "", "")
	r.NoError(err)

	svc.ac = chatMay{rooms: true, direct: true, noRead: []uint64{ana}}
	_, err = svc.Rooms(as(ana))
	r.ErrorContains(err, "reading messages")
	_, err = svc.Room(as(ana), room.ID)
	r.ErrorContains(err, "reading messages")
	_, _, err = svc.Messages(as(ana), types.ChatMessageFilter{RoomID: room.ID})
	r.ErrorContains(err, "reading messages")

	wire.heard = nil
	_, err = svc.Post(as(bor), room.ID, "<p>"+mentionOf(ana)+" have a look</p>")
	r.NoError(err)
	r.True(wire.heardBy(chatEventMessage, bor), "the writer's own screens hear the message")
	r.False(wire.heardBy(chatEventMessage, ana), "no message reaches her screens")
	r.False(wire.heardBy("notification", ana))
	r.Empty(chatBells(t, svc, ana, room.ID), "no bell, so no email either")

	v, err := svc.Room(as(bor), room.ID)
	r.NoError(err)
	r.NotNil(v.People().FindByUserID(ana), "she stays in the room")

	svc.ac = chatMay{rooms: true, direct: true}
	_, err = svc.Post(as(bor), room.ID, "<p>"+mentionOf(ana)+" again</p>")
	r.NoError(err)
	r.True(wire.heardBy(chatEventMessage, ana), "allowed again, she hears what comes next")
	r.Len(chatBells(t, svc, ana, room.ID), 1)
}

// TL;DR: sending, editing and deleting are each a permission of their own,
// and the room tells the screen which ones the person holds.
// Example: without sending, Ana's post, reply, reaction and upload are
// refused while she still reads; without editing or deleting, her own
// message stays as it is.
func TestChat_WritingIsPermittedPartByPart(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	mine, err := svc.Post(as(ana), room.ID, "<p>first</p>")
	r.NoError(err)

	svc.ac = chatMay{rooms: true, direct: true, deny: []string{"messaging-message.create"}}
	_, err = svc.Post(as(ana), room.ID, "<p>second</p>")
	r.ErrorContains(err, "sending messages")
	_, err = svc.Reply(as(ana), room.ID, mine.ID, "<p>reply</p>")
	r.ErrorContains(err, "sending messages")
	_, err = svc.React(as(ana), room.ID, mine.ID, "👍")
	r.ErrorContains(err, "sending messages")
	_, err = svc.Upload(as(ana), room.ID, "a.txt", 3, bytes.NewReader([]byte("abc")))
	r.ErrorContains(err, "sending messages")
	mm, _, err := svc.Messages(as(ana), types.ChatMessageFilter{RoomID: room.ID})
	r.NoError(err)
	r.Len(mm, 1, "she still reads")
	v, err := svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.False(v.CanSend)
	r.True(v.CanEdit)
	r.True(v.CanDelete)

	svc.ac = chatMay{rooms: true, direct: true, deny: []string{"messaging-message.update", "messaging-message.delete"}}
	_, err = svc.Edit(as(ana), room.ID, mine.ID, "<p>changed</p>")
	r.ErrorContains(err, "editing your messages")
	_, err = svc.Delete(as(ana), room.ID, mine.ID)
	r.ErrorContains(err, "deleting your messages")
	v, err = svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.True(v.CanSend)
	r.False(v.CanEdit)
	r.False(v.CanDelete)

	svc.ac = chatMay{rooms: true, direct: true}
	_, err = svc.Edit(as(ana), room.ID, mine.ID, "<p>changed</p>")
	r.NoError(err)
}

// TL;DR: changing a room takes the permission as well as the room role;
// leaving does not.
// Example: Ana owns Launch but may not change rooms: renaming it, adding
// Cene, removing Bor, making Bor a moderator and choosing its assistant are
// refused, the room offers her none of them, and she can still leave.
func TestChat_ChangingRoomsIsAPermission(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	r := require.New(t)
	svc.settings.Messaging.RoomAssistant = true

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	r.True(room.CanUpdate)

	svc.ac = chatMay{rooms: true, direct: true, deny: []string{"messaging-room.update"}}
	_, err = svc.UpdateRoom(as(ana), room.ID, "Launch 2", "", "")
	r.ErrorContains(err, "changing rooms")
	_, err = svc.AddMember(as(ana), room.ID, cene)
	r.ErrorContains(err, "changing rooms")
	err = svc.RemoveMember(as(ana), room.ID, bor)
	r.ErrorContains(err, "changing rooms")
	_, err = svc.SetMemberRole(as(ana), room.ID, bor, types.ChatMemberModerator)
	r.ErrorContains(err, "changing rooms")
	_, err = svc.SetRoomAssistant(as(ana), room.ID, 0, true, 5)
	r.ErrorContains(err, "changing rooms")

	v, err := svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.False(v.CanUpdate)
	r.False(v.CanManageMembers)
	r.False(v.CanSetRoles)
	r.False(v.CanSetAssistant)
	r.True(v.CanLeave)

	r.NoError(svc.RemoveMember(as(ana), room.ID, ana), "leaving needs no permission")
}
