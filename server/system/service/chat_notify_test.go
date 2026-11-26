package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// TL;DR: each person chooses how loudly a room reaches them, and the choice
// is theirs alone.
// Example: Ana, Bor and Cene share Launch. Bor mutes it: Ana's mention rings
// nothing for him and the room leaves his unread count. Cene asks for all
// messages: Ana's plain message rings his bell, marked as a message, and a
// mention rings it once. Cene turns the room's emails off: his next bell has
// no email due. Ana's view of the room shows neither choice.
func TestChat_NotificationsFollowEachPersonsChoice(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	r.NoError(err)
	r.Empty(room.Notify)
	r.True(room.Email)

	t.Run("a level the room does not have is refused", func(t *testing.T) {
		_, err := svc.SetNotifications(as(bor), room.ID, "loud", true)
		require.Error(t, err)
	})

	t.Run("muted, a mention rings nothing and the room is not counted", func(t *testing.T) {
		v, err := svc.SetNotifications(as(bor), room.ID, types.ChatNotifyMuted, true)
		r.NoError(err)
		r.Equal(types.ChatNotifyMuted, v.Notify)

		_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" first</p>")
		r.NoError(err)
		r.Empty(chatBells(t, svc, bor, room.ID))

		v, err = svc.Room(as(bor), room.ID)
		r.NoError(err)
		r.Equal(1, v.Unread, "the room itself still knows")
		n, err := svc.Unread(as(bor))
		r.NoError(err)
		r.Zero(n)
	})

	t.Run("unmuted, a mention rings again", func(t *testing.T) {
		v, err := svc.SetNotifications(as(bor), room.ID, "mentions", true)
		r.NoError(err)
		r.Empty(v.Notify)
		_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" second</p>")
		r.NoError(err)
		r.Len(chatBells(t, svc, bor, room.ID), 1)
		r.Empty(chatBells(t, svc, cene, room.ID), "a plain member hears only mentions")
	})

	t.Run("all messages, a plain message rings and a mention rings once", func(t *testing.T) {
		_, err := svc.SetNotifications(as(cene), room.ID, types.ChatNotifyAll, true)
		r.NoError(err)

		_, err = svc.Post(as(ana), room.ID, "<p>plain words</p>")
		r.NoError(err)
		bells := chatBells(t, svc, cene, room.ID)
		r.Len(bells, 1)
		r.True(bells[0].Config.Chat.Message)
		r.Contains(bells[0].Config.Simple.Title, "wrote in Launch")
		r.Equal(types.NotificationSourceChat, bells[0].Source)
		r.NotNil(bells[0].EmailDueAt)
		r.Len(chatBells(t, svc, bor, room.ID), 1, "nobody else hears it")

		_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(cene)+" named</p>")
		r.NoError(err)
		bells = chatBells(t, svc, cene, room.ID)
		r.Len(bells, 2)
		r.False(bells[1].Config.Chat.Message)

		_, err = svc.Post(as(cene), room.ID, "<p>my own</p>")
		r.NoError(err)
		r.Len(chatBells(t, svc, cene, room.ID), 2, "one's own message rings nothing")
	})

	t.Run("emails off, the bell has no email due", func(t *testing.T) {
		v, err := svc.SetNotifications(as(cene), room.ID, types.ChatNotifyAll, false)
		r.NoError(err)
		r.False(v.Email)
		_, err = svc.Post(as(ana), room.ID, "<p>more words</p>")
		r.NoError(err)
		bells := chatBells(t, svc, cene, room.ID)
		r.Nil(bells[len(bells)-1].EmailDueAt)
	})

	t.Run("the choice is not shown to the others", func(t *testing.T) {
		v, err := svc.Room(as(ana), room.ID)
		r.NoError(err)
		r.Empty(v.Notify)
		r.True(v.Email)
		for _, m := range v.Members {
			r.Empty(m.Notify)
			r.False(m.EmailOff)
		}
	})
}

// TL;DR: the instance can keep conversations from ringing the bell at all.
// Example: with mention bells off, Ana's mention of Bor writes no bell and
// his view says bells and emails are off; the room's unread count still
// grows.
func TestChat_MentionBellsFollowTheInstance(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	r.True(room.BellsOn)
	r.True(room.EmailsOn)

	svc.settings.Messaging.MentionBellsDisabled = true
	_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" quiet</p>")
	r.NoError(err)
	r.Empty(chatBells(t, svc, bor, room.ID))

	v, err := svc.Room(as(bor), room.ID)
	r.NoError(err)
	r.False(v.BellsOn)
	r.False(v.EmailsOn)
	r.Equal(1, v.Unread)
}

// TL;DR: a person can mark a room unread until they open it again, and the
// mark is theirs alone.
// Example: Bor marks Launch unread after reading it: it counts as one unread
// and his place does not move. Reading it again clears the mark. Ana does
// not see it.
func TestChat_MarkedUnreadIsOnesOwn(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	_, err = svc.Post(as(ana), room.ID, "first")
	r.NoError(err)
	_, err = svc.MarkRead(as(bor), room.ID, 1)
	r.NoError(err)

	v, err := svc.MarkUnread(as(bor), room.ID)
	r.NoError(err)
	r.True(v.MarkedUnread)
	r.Zero(v.Unread)
	r.Equal(1, v.LastReadSeq, "his place stays")
	n, err := svc.Unread(as(bor))
	r.NoError(err)
	r.Equal(1, n)

	theirs, err := svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.False(theirs.MarkedUnread)
	for _, m := range theirs.Members {
		r.False(m.MarkedUnread)
	}

	v, err = svc.MarkRead(as(bor), room.ID, 1)
	r.NoError(err)
	r.False(v.MarkedUnread)
	n, err = svc.Unread(as(bor))
	r.NoError(err)
	r.Zero(n)
}
