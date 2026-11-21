package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// Read receipts: while shown, every member's place in a room reaches the
// others and a read is heard by the room; hidden, a person's place is theirs.
func TestChat_ReadReceipts(t *testing.T) {
	svc, _, wire, as, ana, bor, _, _ := newChatTest(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, "first")
	require.NoError(t, err)
	_, err = svc.MarkRead(as(bor), room.ID, 1)
	require.NoError(t, err)

	placeOf := func(v *types.ChatRoomView, who uint64) int {
		for _, m := range v.Members {
			if m.UserID == who {
				return m.LastReadSeq
			}
		}
		t.Fatalf("%d is not in the room", who)
		return 0
	}

	whenOf := func(v *types.ChatRoomView, who uint64) *time.Time {
		for _, m := range v.Members {
			if m.UserID == who {
				return m.LastReadAt
			}
		}
		t.Fatalf("%d is not in the room", who)
		return nil
	}

	t.Run("shown, the others' places are sent", func(t *testing.T) {
		v, err := svc.Room(as(ana), room.ID)
		require.NoError(t, err)
		require.True(t, v.ReadReceipts)
		require.Equal(t, 1, placeOf(v, bor))
		require.NotNil(t, whenOf(v, bor), "with when he read")
		require.NotNil(t, whenOf(v, ana), "posting reads one's own message")
	})

	svc.settings.Messaging.ReadReceiptsHidden = true

	t.Run("hidden, only the viewer's own place is sent", func(t *testing.T) {
		v, err := svc.Room(as(ana), room.ID)
		require.NoError(t, err)
		require.False(t, v.ReadReceipts)
		require.Equal(t, 0, placeOf(v, bor))
		require.Nil(t, whenOf(v, bor))
		require.Equal(t, 1, placeOf(v, ana), "the author has read their own message")
		require.Equal(t, 1, v.LastReadSeq)

		mine, err := svc.Room(as(bor), room.ID)
		require.NoError(t, err)
		require.Equal(t, 1, placeOf(mine, bor))
	})

	t.Run("hidden, a read is heard by the reader alone", func(t *testing.T) {
		_, err = svc.Post(as(ana), room.ID, "second")
		require.NoError(t, err)
		_, err = svc.MarkRead(as(bor), room.ID, 2)
		require.NoError(t, err)
		h := wire.last(chatEventRead)
		require.NotNil(t, h)
		require.Equal(t, []uint64{bor}, h.userIDs)
		require.NotNil(t, h.payload.(map[string]any)["lastReadAt"], "a read says when")
	})

	t.Run("hidden in the view, never in the store", func(t *testing.T) {
		v, err := svc.Room(as(bor), room.ID)
		require.NoError(t, err)
		require.Equal(t, 2, placeOf(v, bor))
		require.Equal(t, 0, placeOf(v, ana))
		_, err = svc.Room(as(ana), room.ID)
		require.NoError(t, err)
		svc.settings.Messaging.ReadReceiptsHidden = false
		v, err = svc.Room(as(ana), room.ID)
		require.NoError(t, err)
		require.Equal(t, 2, placeOf(v, bor))
	})
}
