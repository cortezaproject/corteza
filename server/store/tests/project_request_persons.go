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

func testProjectRequestPersons(t *testing.T, s store.ProjectRequestPersons) {
	var (
		ctx = context.Background()

		makeNew = func(requestID, userID uint64, kind string) *types.ProjectRequestPerson {
			return &types.ProjectRequestPerson{
				RequestID: requestID,
				UserID:    userID,
				ProjectID: 1,
				Kind:      kind,
				CreatedAt: time.Now(),
				CreatedBy: userID,
			}
		}
	)

	t.Run("search by request, person and kind", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectRequestPersons(ctx))
		r1, r2, u1, u2 := id.Next(), id.Next(), id.Next(), id.Next()
		req.NoError(s.CreateProjectRequestPerson(ctx,
			makeNew(r1, u1, types.RequestPersonWatcher),
			makeNew(r1, u2, types.RequestPersonCollaborator),
			makeNew(r2, u1, types.RequestPersonCollaborator),
		))

		set, _, err := s.SearchProjectRequestPersons(ctx, types.ProjectRequestPersonFilter{RequestID: []uint64{r1}})
		req.NoError(err)
		req.Len(set, 2)

		set, _, err = s.SearchProjectRequestPersons(ctx, types.ProjectRequestPersonFilter{UserID: u1, Kind: types.RequestPersonWatcher})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(r1, set[0].RequestID)
	})

	t.Run("one row per person and request", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectRequestPersons(ctx))
		r, u := id.Next(), id.Next()
		req.NoError(s.CreateProjectRequestPerson(ctx, makeNew(r, u, types.RequestPersonWatcher)))
		req.Error(s.CreateProjectRequestPerson(ctx, makeNew(r, u, types.RequestPersonCollaborator)))

		req.NoError(s.UpsertProjectRequestPerson(ctx, makeNew(r, u, types.RequestPersonCollaborator)))
		set, _, err := s.SearchProjectRequestPersons(ctx, types.ProjectRequestPersonFilter{RequestID: []uint64{r}})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(types.RequestPersonCollaborator, set[0].Kind)
	})

	t.Run("delete", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectRequestPersons(ctx))
		r, u := id.Next(), id.Next()
		req.NoError(s.CreateProjectRequestPerson(ctx, makeNew(r, u, types.RequestPersonWatcher)))
		req.NoError(s.DeleteProjectRequestPersonByRequestIDUserID(ctx, r, u))
		set, _, err := s.SearchProjectRequestPersons(ctx, types.ProjectRequestPersonFilter{RequestID: []uint64{r}})
		req.NoError(err)
		req.Empty(set)
	})
}
