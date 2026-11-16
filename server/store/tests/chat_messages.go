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

func testChatMessages(t *testing.T, s store.ChatMessages) {
	var (
		ctx = context.Background()

		makeNew = func(roomID uint64, seq int, body string) *types.ChatMessage {
			return &types.ChatMessage{
				ID:        id.Next(),
				TenantID:  1,
				RoomID:    roomID,
				Seq:       seq,
				Body:      body,
				CreatedAt: time.Now().UTC(),
				CreatedBy: 1,
			}
		}
	)

	t.Run("search stays inside one room and leaves deleted messages out", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatMessages(ctx))

		r1, r2 := id.Next(), id.Next()
		gone := makeNew(r1, 2, "b")
		now := time.Now().UTC()
		gone.DeletedAt = &now
		req.NoError(s.CreateChatMessage(ctx, makeNew(r1, 1, "a"), gone, makeNew(r2, 1, "c")))

		set, _, err := s.SearchChatMessages(ctx, types.ChatMessageFilter{RoomID: r1})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal("a", set[0].Body)

		set, _, err = s.SearchChatMessages(ctx, types.ChatMessageFilter{RoomID: r1, Deleted: filter.StateInclusive})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("newest first, and a cursor walk matches one page", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatMessages(ctx))

		room := id.Next()
		for i := 1; i <= 7; i++ {
			req.NoError(s.CreateChatMessage(ctx, makeNew(room, i, "m")))
		}
		req.NoError(s.CreateChatMessage(ctx, makeNew(id.Next(), 1, "elsewhere")))

		all := types.ChatMessageFilter{RoomID: room}
		all.Sorting, _ = filter.NewSorting("id DESC")
		want, _, err := s.SearchChatMessages(ctx, all)
		req.NoError(err)
		req.Len(want, 7)
		req.Equal(7, want[0].Seq)
		req.Equal(1, want[6].Seq)

		var got []int
		f := types.ChatMessageFilter{RoomID: room}
		f.Limit = 3
		f.Sorting = all.Sorting
		for i := 0; i < 7; i++ {
			var set types.ChatMessageSet
			set, f, err = s.SearchChatMessages(ctx, f)
			req.NoError(err)
			for _, m := range set {
				got = append(got, m.Seq)
			}
			if f.NextPage == nil {
				break
			}
			f.PageCursor, f.Sort = f.NextPage, nil
		}

		req.Equal([]int{7, 6, 5, 4, 3, 2, 1}, got)
	})

	t.Run("keeps who it mentioned", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatMessages(ctx))

		m := makeNew(id.Next(), 1, "<p>hi</p>")
		m.Meta.Mentioned = []string{"12"}
		req.NoError(s.CreateChatMessage(ctx, m))

		got, err := s.LookupChatMessageByID(ctx, m.ID)
		req.NoError(err)
		req.Equal([]string{"12"}, got.Meta.Mentioned)
	})
}
