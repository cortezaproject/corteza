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

func testProjectSensitiveDatas(t *testing.T, s store.ProjectSensitiveDatas) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectSensitiveData {
			return &types.ProjectSensitiveData{
				ID:        id.Next(),
				ProjectID: projectID,
				Name:      "test entry",
				Category:  "personal",
				Level:     "confidential",
				Status:    "draft",
				OwnerID:   id.Next(),
				Meta: types.ProjectSensitiveDataMeta{
					Locations: []types.ProjectSensitiveDataLocation{{ID: "l1", Kind: "db", Region: "eu"}},
					Countries: []string{"SI"},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectSensitiveData) {
			req := require.New(t)
			req.NoError(s.TruncateProjectSensitiveDatas(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectSensitiveData(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectSensitiveDatas(ctx))
		req.NoError(s.CreateProjectSensitiveData(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectSensitiveDataByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal("eu", fetched.Meta.Locations[0].Region)
		req.Equal([]string{"SI"}, fetched.Meta.Countries)
	})

	t.Run("search by level", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectSensitiveDatas(ctx, types.ProjectSensitiveDataFilter{ProjectID: res.ProjectID, Level: "confidential"})
		req.NoError(err)
		req.Len(set, 1)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectSensitiveData(ctx, res))
		fetched, err := s.LookupProjectSensitiveDataByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectSensitiveDataByID(ctx, res.ID))
	})
}
