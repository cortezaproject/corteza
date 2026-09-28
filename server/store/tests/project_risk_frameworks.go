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

func testProjectRiskFrameworks(t *testing.T, s store.ProjectRiskFrameworks) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64, handle string) *types.ProjectRiskFramework {
			return &types.ProjectRiskFramework{
				ID:        id.Next(),
				ProjectID: projectID,
				Handle:    handle,
				Name:      "test framework",
				Meta: types.ProjectRiskFrameworkMeta{
					Values: []types.ProjectRiskFrameworkValue{{Chapter: "c1", Label: "Safety"}},
					Labels: map[string]string{"valuesTitle": "Values"},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectRiskFramework) {
			req := require.New(t)
			req.NoError(s.TruncateProjectRiskFrameworks(ctx))
			res := makeNew(id.Next(), "custom")
			req.NoError(s.CreateProjectRiskFramework(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectRiskFrameworks(ctx))
		req.NoError(s.CreateProjectRiskFramework(ctx, makeNew(id.Next(), "custom")))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectRiskFrameworkByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal("Safety", fetched.Meta.Values[0].Label)
		req.Equal("Values", fetched.Meta.Labels["valuesTitle"])
	})

	t.Run("lookup by project and handle", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectRiskFrameworkByProjectIDHandle(ctx, res.ProjectID, "custom")
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
	})

	t.Run("handle unique per project", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.Error(s.CreateProjectRiskFramework(ctx, makeNew(res.ProjectID, "custom")))
		req.NoError(s.CreateProjectRiskFramework(ctx, makeNew(id.Next(), "custom")))
		req.NoError(s.CreateProjectRiskFramework(ctx, makeNew(res.ProjectID, "")))
		req.NoError(s.CreateProjectRiskFramework(ctx, makeNew(res.ProjectID, "")))
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectRiskFramework(ctx, res))
		fetched, err := s.LookupProjectRiskFrameworkByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectRiskFrameworkByID(ctx, res.ID))
	})
}
