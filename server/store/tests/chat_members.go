package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testChatMembers(t *testing.T, s store.ChatMembers) {
	var (
		ctx = context.Background()

		makeNew = func(roomID, userID uint64) *types.ChatMember {
			return &types.ChatMember{
				RoomID:    roomID,
				UserID:    userID,
				Role:      types.ChatMemberMember,
				CreatedAt: time.Now().UTC(),
			}
		}
	)

	t.Run("lists a person's rooms and a room's people", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatMembers(ctx))

		r1, r2 := id.Next(), id.Next()
		u1, u2 := id.Next(), id.Next()
		req.NoError(s.CreateChatMember(ctx, makeNew(r1, u1), makeNew(r1, u2), makeNew(r2, u1)))

		set, _, err := s.SearchChatMembers(ctx, types.ChatMemberFilter{UserID: u1})
		req.NoError(err)
		req.Len(set, 2)

		set, _, err = s.SearchChatMembers(ctx, types.ChatMemberFilter{RoomID: []uint64{r1}})
		req.NoError(err)
		req.Len(set, 2)

		set, _, err = s.SearchChatMembers(ctx, types.ChatMemberFilter{RoomID: []uint64{r2}, UserID: u2})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("keeps how far each person has read, per room", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatMembers(ctx))

		r1, r2, u := id.Next(), id.Next(), id.Next()
		a, b := makeNew(r1, u), makeNew(r2, u)
		req.NoError(s.CreateChatMember(ctx, a, b))

		a.LastReadSeq = 7
		req.NoError(s.UpdateChatMember(ctx, a))

		set, _, err := s.SearchChatMembers(ctx, types.ChatMemberFilter{UserID: u})
		req.NoError(err)
		req.Len(set, 2)
		for _, m := range set {
			if m.RoomID == r1 {
				req.Equal(7, m.LastReadSeq)
			} else {
				req.Equal(0, m.LastReadSeq)
			}
		}
	})

	t.Run("leaving removes that one row", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatMembers(ctx))

		r, u1, u2 := id.Next(), id.Next(), id.Next()
		req.NoError(s.CreateChatMember(ctx, makeNew(r, u1), makeNew(r, u2)))
		req.NoError(s.DeleteChatMemberByRoomIDUserID(ctx, r, u1))

		set, _, err := s.SearchChatMembers(ctx, types.ChatMemberFilter{RoomID: []uint64{r}})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(u2, set[0].UserID)
	})
}
