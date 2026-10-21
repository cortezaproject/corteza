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

func testProjectRuntimeEnforcements(t *testing.T, s store.ProjectRuntimeEnforcements) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectRuntimeEnforcement {
			return &types.ProjectRuntimeEnforcement{
				ID:             id.Next(),
				ProjectID:      projectID,
				Title:          "Personal data in agent replies",
				Status:         "active",
				Action:         "block",
				Matching:       "stem",
				AiSystemID:     id.Next(),
				RiskScenarioID: id.Next(),
				ResourceRef:    "corteza::system:agent/42",
				OwnerID:        id.Next(),
				Meta: types.ProjectRuntimeEnforcementMeta{
					Terms:      []string{"date of birth", "home address"},
					RevealTerm: true,
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectRuntimeEnforcement) {
			req := require.New(t)
			req.NoError(s.TruncateProjectRuntimeEnforcements(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectRuntimeEnforcement(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectRuntimeEnforcements(ctx))
		req.NoError(s.CreateProjectRuntimeEnforcement(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectRuntimeEnforcementByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal([]string{"date of birth", "home address"}, fetched.Meta.Terms)
		req.True(fetched.Meta.RevealTerm)
	})

	t.Run("search by state, scenario and checked agent", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectRuntimeEnforcements(ctx, types.ProjectRuntimeEnforcementFilter{ProjectID: res.ProjectID, Status: "active"})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectRuntimeEnforcements(ctx, types.ProjectRuntimeEnforcementFilter{RiskScenarioID: res.RiskScenarioID})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectRuntimeEnforcements(ctx, types.ProjectRuntimeEnforcementFilter{ResourceRef: "corteza::system:agent/42"})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectRuntimeEnforcements(ctx, types.ProjectRuntimeEnforcementFilter{ProjectID: res.ProjectID, Status: "paused"})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Title = "updated"
		req.NoError(s.UpdateProjectRuntimeEnforcement(ctx, res))
		fetched, err := s.LookupProjectRuntimeEnforcementByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Title)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectRuntimeEnforcementByID(ctx, res.ID))
	})
}
