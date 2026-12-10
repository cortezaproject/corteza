package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// TL;DR: closing a private conversation takes it out of the closer's list
// and unread count only, until a message arrives or they start it again.
// Example: Bor closes his conversation with Ana; Ana writes; it is back.
func TestChat_ClosingAPrivateConversation(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)
	r := require.New(t)

	listed := func(who, roomID uint64) bool {
		rooms, err := svc.Rooms(as(who))
		r.NoError(err)
		for _, v := range rooms {
			if v.ID == roomID {
				return true
			}
		}
		return false
	}
	unread := func(who uint64) int {
		n, err := svc.Unread(as(who))
		r.NoError(err)
		return n
	}

	dm, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)
	r.True(dm.CanClose)
	r.False(dm.CanLeave)
	_, err = svc.Post(as(ana), dm.ID, "first")
	r.NoError(err)
	r.Equal(1, unread(bor))

	r.NoError(svc.Close(as(bor), dm.ID))
	r.False(listed(bor, dm.ID))
	r.Zero(unread(bor), "a closed conversation leaves nothing unread behind")
	h := wire.last(chatEventRoom)
	r.NotNil(h)
	r.Equal([]uint64{bor}, h.userIDs, "only the closer's screens hear it")

	v, err := svc.Room(as(bor), dm.ID)
	r.NoError(err)
	r.True(v.Closed, "read by its ID, it says it is closed")

	r.True(listed(ana, dm.ID), "the other person sees no change")
	theirs, err := svc.Room(as(ana), dm.ID)
	r.NoError(err)
	r.False(theirs.Closed)

	t.Run("closing it again changes nothing", func(t *testing.T) {
		heard := len(wire.heard)
		require.NoError(t, svc.Close(as(bor), dm.ID))
		require.Len(t, wire.heard, heard)
	})

	t.Run("a message brings it back with what is unread", func(t *testing.T) {
		_, err := svc.Post(as(ana), dm.ID, "second")
		require.NoError(t, err)
		require.True(t, listed(bor, dm.ID))
		require.Equal(t, 2, unread(bor))
	})

	t.Run("writing in it brings it back for the writer too", func(t *testing.T) {
		require.NoError(t, svc.Close(as(bor), dm.ID))
		_, err := svc.Post(as(bor), dm.ID, "still here")
		require.NoError(t, err)
		require.True(t, listed(bor, dm.ID))
	})

	t.Run("starting it again brings it back for the starter only", func(t *testing.T) {
		require.NoError(t, svc.Close(as(bor), dm.ID))
		require.NoError(t, svc.Close(as(ana), dm.ID))
		again, err := svc.CreateRoom(as(bor), types.ChatRoomKindDirect, "", []uint64{ana}, "", "")
		require.NoError(t, err)
		require.Equal(t, dm.ID, again.ID)
		require.False(t, again.Closed)
		require.True(t, listed(bor, dm.ID))
		require.False(t, listed(ana, dm.ID))
	})

	t.Run("a room is left, not closed", func(t *testing.T) {
		room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
		require.NoError(t, err)
		require.False(t, room.CanClose)
		require.ErrorContains(t, svc.Close(as(bor), room.ID), "only a private conversation can be closed")
		require.True(t, listed(bor, room.ID))
	})

	t.Run("an outsider cannot close it", func(t *testing.T) {
		require.Error(t, svc.Close(as(cene), dm.ID))
	})
}
