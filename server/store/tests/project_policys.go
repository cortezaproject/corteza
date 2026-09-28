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

func testProjectPolicys(t *testing.T, s store.ProjectPolicys) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectPolicy {
			return &types.ProjectPolicy{
				ID:        id.Next(),
				ProjectID: projectID,
				Title:     "test policy",
				Category:  "data",
				Status:    "draft",
				Kind:      "text",
				OwnerID:   id.Next(),
				Version:   "0.1",
				Body:      "policy body",
				Meta: types.ProjectPolicyMeta{
					Clauses: []string{"one", "two"},
					History: []types.ProjectPolicyHistoryEntry{{Version: "0.1", By: 42}},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectPolicy) {
			req := require.New(t)
			req.NoError(s.TruncateProjectPolicys(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectPolicy(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectPolicys(ctx))
		req.NoError(s.CreateProjectPolicy(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectPolicyByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal(res.OwnerID, fetched.OwnerID)
		req.Equal([]string{"one", "two"}, fetched.Meta.Clauses)
		req.Equal(uint64(42), fetched.Meta.History[0].By)
	})

	t.Run("search by owner", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectPolicys(ctx, types.ProjectPolicyFilter{OwnerID: res.OwnerID})
		req.NoError(err)
		req.Len(set, 1)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Title = "updated"
		req.NoError(s.UpdateProjectPolicy(ctx, res))
		fetched, err := s.LookupProjectPolicyByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Title)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectPolicyByID(ctx, res.ID))
	})
}
