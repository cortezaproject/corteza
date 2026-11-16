package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testChatRooms(t *testing.T, s store.ChatRooms) {
	var (
		ctx = context.Background()

		makeNew = func(kind, name string) *types.ChatRoom {
			return &types.ChatRoom{
				ID:        id.Next(),
				TenantID:  1,
				Kind:      kind,
				Name:      name,
				CreatedAt: time.Now().UTC(),
				CreatedBy: 1,
			}
		}
	)

	t.Run("finds a private conversation by its people", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatRooms(ctx))

		direct := makeNew(types.ChatRoomKindDirect, "")
		direct.DirectKey = "11:12"
		req.NoError(s.CreateChatRoom(ctx, direct, makeNew(types.ChatRoomKindRoom, "Sales")))

		set, _, err := s.SearchChatRooms(ctx, types.ChatRoomFilter{DirectKey: "11:12"})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(direct.ID, set[0].ID)

		set, _, err = s.SearchChatRooms(ctx, types.ChatRoomFilter{DirectKey: "11:13"})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("searches by ID list and leaves deleted rooms out", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatRooms(ctx))

		a, b, c := makeNew(types.ChatRoomKindRoom, "a"), makeNew(types.ChatRoomKindRoom, "b"), makeNew(types.ChatRoomKindRoom, "c")
		now := time.Now().UTC()
		b.DeletedAt = &now
		req.NoError(s.CreateChatRoom(ctx, a, b, c))

		set, _, err := s.SearchChatRooms(ctx, types.ChatRoomFilter{ChatRoomID: []uint64{a.ID, b.ID}})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(a.ID, set[0].ID)

		set, _, err = s.SearchChatRooms(ctx, types.ChatRoomFilter{ChatRoomID: []uint64{a.ID, b.ID}, Deleted: filter.StateInclusive})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("advancing hands out consecutive seqs and records the newest message", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatRooms(ctx))

		room, other := makeNew(types.ChatRoomKindRoom, "a"), makeNew(types.ChatRoomKindRoom, "b")
		req.NoError(s.CreateChatRoom(ctx, room, other))

		for want := 1; want <= 3; want++ {
			seq, err := s.AdvanceChatRoom(ctx, room.ID, uint64(100+want))
			req.NoError(err)
			req.Equal(want, seq)
		}

		got, err := s.LookupChatRoomByID(ctx, room.ID)
		req.NoError(err)
		req.Equal(3, got.LastSeq)
		req.Equal(uint64(103), got.LastMessageID)
		req.NotNil(got.LastMessageAt)

		got, err = s.LookupChatRoomByID(ctx, other.ID)
		req.NoError(err)
		req.Equal(0, got.LastSeq)
		req.Nil(got.LastMessageAt)
	})

	t.Run("advancing a room that is not there fails", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatRooms(ctx))

		_, err := s.AdvanceChatRoom(ctx, id.Next(), 1)
		req.ErrorIs(err, store.ErrNotFound)
	})
}
