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

func testChatReactions(t *testing.T, s store.ChatReactions) {
	var (
		ctx = context.Background()

		makeNew = func(messageID, userID uint64, emoji string) *types.ChatReaction {
			return &types.ChatReaction{
				MessageID: messageID,
				RoomID:    1,
				UserID:    userID,
				Emoji:     emoji,
				CreatedAt: time.Now().UTC(),
			}
		}
	)

	t.Run("lists the reactions of several messages at once", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatReactions(ctx))

		m1, m2, m3, u := id.Next(), id.Next(), id.Next(), id.Next()
		req.NoError(s.CreateChatReaction(ctx, makeNew(m1, u, "👍"), makeNew(m1, u, "🎉"), makeNew(m2, u, "👍"), makeNew(m3, u, "👀")))

		set, _, err := s.SearchChatReactions(ctx, types.ChatReactionFilter{MessageID: []uint64{m1, m2}})
		req.NoError(err)
		req.Len(set, 3)
	})

	t.Run("one person puts one emoji on a message once", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatReactions(ctx))

		m, u := id.Next(), id.Next()
		req.NoError(s.CreateChatReaction(ctx, makeNew(m, u, "👍")))
		req.Error(s.CreateChatReaction(ctx, makeNew(m, u, "👍")))
	})

	t.Run("takes back one reaction, or all of a message's", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateChatReactions(ctx))

		m1, m2, u1, u2 := id.Next(), id.Next(), id.Next(), id.Next()
		req.NoError(s.CreateChatReaction(ctx, makeNew(m1, u1, "👍"), makeNew(m1, u2, "👍"), makeNew(m2, u1, "👍")))

		req.NoError(s.DeleteChatReactionByMessageIDUserIDEmoji(ctx, m1, u1, "👍"))
		set, _, err := s.SearchChatReactions(ctx, types.ChatReactionFilter{MessageID: []uint64{m1}})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(u2, set[0].UserID)

		req.NoError(s.DeleteChatReactionsByMessageID(ctx, m1))
		set, _, err = s.SearchChatReactions(ctx, types.ChatReactionFilter{MessageID: []uint64{m1, m2}})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(m2, set[0].MessageID)
	})
}
