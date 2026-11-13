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

func testProjectEndUsers(t *testing.T, s store.ProjectEndUsers) {
	var (
		ctx = context.Background()

		makeNew = func(projectID, userID uint64) *types.ProjectEndUser {
			return &types.ProjectEndUser{
				ID:        id.Next(),
				ProjectID: projectID,
				UserID:    userID,
				AddedBy:   id.Next(),
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectEndUser) {
			req := require.New(t)
			req.NoError(s.TruncateProjectEndUsers(ctx))
			res := makeNew(id.Next(), id.Next())
			req.NoError(s.CreateProjectEndUser(ctx, res))
			return req, res
		}
	)

	t.Run("lookup by project and user", func(t *testing.T) {
		req, eu := truncAndCreate(t)
		fetched, err := s.LookupProjectEndUserByProjectIDUserID(ctx, eu.ProjectID, eu.UserID)
		req.NoError(err)
		req.Equal(eu.ID, fetched.ID)
		req.Equal(eu.AddedBy, fetched.AddedBy)

		_, err = s.LookupProjectEndUserByProjectIDUserID(ctx, eu.ProjectID, id.Next())
		req.EqualError(err, store.ErrNotFound.Error())
	})

	t.Run("one record per person per project", func(t *testing.T) {
		req, eu := truncAndCreate(t)
		req.Error(s.CreateProjectEndUser(ctx, makeNew(eu.ProjectID, eu.UserID)))

		req.NoError(s.CreateProjectEndUser(ctx, makeNew(eu.ProjectID, id.Next())))
		set, _, err := s.SearchProjectEndUsers(ctx, types.ProjectEndUserFilter{ProjectID: eu.ProjectID})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("delete", func(t *testing.T) {
		req, eu := truncAndCreate(t)
		req.NoError(s.DeleteProjectEndUserByID(ctx, eu.ID))
		_, err := s.LookupProjectEndUserByID(ctx, eu.ID)
		req.EqualError(err, store.ErrNotFound.Error())
	})
}
