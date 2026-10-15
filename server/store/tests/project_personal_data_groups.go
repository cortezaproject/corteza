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

func testProjectPersonalDataGroups(t *testing.T, s store.ProjectPersonalDataGroups) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectPersonalDataGroup {
			return &types.ProjectPersonalDataGroup{
				ID:        id.Next(),
				ProjectID: projectID,
				Name:      "test group",
				Meta: types.ProjectPersonalDataGroupMeta{
					Picks:    []types.ProjectPersonalDataGroupPick{{ModuleID: "1", Fields: []string{"email", "phone"}}},
					Purposes: []types.ProjectPersonalDataGroupPurpose{{ID: "p1", Purpose: "Contact", Basis: "consent", Retention: "2 years"}},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectPersonalDataGroup) {
			req := require.New(t)
			req.NoError(s.TruncateProjectPersonalDataGroups(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectPersonalDataGroup(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectPersonalDataGroups(ctx))
		req.NoError(s.CreateProjectPersonalDataGroup(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectPersonalDataGroupByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal([]string{"email", "phone"}, fetched.Meta.Picks[0].Fields)
		req.Equal("consent", fetched.Meta.Purposes[0].Basis)
	})

	t.Run("search by project and query", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectPersonalDataGroups(ctx, types.ProjectPersonalDataGroupFilter{ProjectID: res.ProjectID})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectPersonalDataGroups(ctx, types.ProjectPersonalDataGroupFilter{ProjectID: res.ProjectID, Query: "test"})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectPersonalDataGroups(ctx, types.ProjectPersonalDataGroupFilter{ProjectID: id.Next()})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectPersonalDataGroup(ctx, res))
		fetched, err := s.LookupProjectPersonalDataGroupByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectPersonalDataGroupByID(ctx, res.ID))
	})
}
