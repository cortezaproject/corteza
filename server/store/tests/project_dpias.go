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

func testProjectDpias(t *testing.T, s store.ProjectDpias) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectDpia {
			return &types.ProjectDpia{
				ID:        id.Next(),
				ProjectID: projectID,
				Name:      "Claims triage",
				Basis:     "b",
				Result:    types.DpiaRequired,
				Meta: types.ProjectDpiaMeta{
					Purpose:        "Triage incoming claims",
					Resources:      []string{"corteza::compose:module/12"},
					Classification: &types.ProjectDpiaClassification{PdCats: []string{"identity"}, Mand: []string{"a"}},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectDpia) {
			req := require.New(t)
			req.NoError(s.TruncateProjectDpias(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectDpia(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectDpias(ctx))
		req.NoError(s.CreateProjectDpia(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectDpiaByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal([]string{"corteza::compose:module/12"}, fetched.Meta.Resources)
		req.Equal([]string{"a"}, fetched.Meta.Classification.Mand)
	})

	t.Run("search by result", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectDpias(ctx, types.ProjectDpiaFilter{ProjectID: res.ProjectID, Result: types.DpiaRequired})
		req.NoError(err)
		req.Len(set, 1)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectDpia(ctx, res))
		fetched, err := s.LookupProjectDpiaByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectDpiaByID(ctx, res.ID))
	})
}
