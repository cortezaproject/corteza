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

func testProjectRequestMessages(t *testing.T, s store.ProjectRequestMessages) {
	var (
		ctx = context.Background()

		makeNew = func(requestID uint64, body string) *types.ProjectRequestMessage {
			return &types.ProjectRequestMessage{
				ID:        id.Next(),
				RequestID: requestID,
				ProjectID: 1,
				Body:      body,
				CreatedAt: time.Now(),
				CreatedBy: 1,
			}
		}
	)

	t.Run("search by request", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectRequestMessages(ctx))
		r1, r2 := id.Next(), id.Next()
		req.NoError(s.CreateProjectRequestMessage(ctx, makeNew(r1, "a"), makeNew(r1, "b"), makeNew(r2, "c")))

		set, _, err := s.SearchProjectRequestMessages(ctx, types.ProjectRequestMessageFilter{RequestID: r1})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("keeps what it mentioned and its earlier bodies", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectRequestMessages(ctx))
		m := makeNew(id.Next(), "<p>first</p>")
		m.Meta.Mentioned = []string{"12"}
		req.NoError(s.CreateProjectRequestMessage(ctx, m))

		at := time.Now().UTC().Truncate(time.Second)
		m.Meta.History = append(m.Meta.History, types.ProjectRequestMessageVersion{Body: m.Body, ReplacedAt: at})
		m.Body = "<p>second</p>"
		m.UpdatedAt = &at
		req.NoError(s.UpdateProjectRequestMessage(ctx, m))

		got, err := s.LookupProjectRequestMessageByID(ctx, m.ID)
		req.NoError(err)
		req.Equal("<p>second</p>", got.Body)
		req.Equal([]string{"12"}, got.Meta.Mentioned)
		req.Len(got.Meta.History, 1)
		req.Equal("<p>first</p>", got.Meta.History[0].Body)
		req.True(at.Equal(got.Meta.History[0].ReplacedAt))
	})
}
