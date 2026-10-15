package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testProjectFieldClassifications(t *testing.T, s store.ProjectFieldClassifications) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID, moduleID uint64, field string) *types.ProjectFieldClassification {
			return &types.ProjectFieldClassification{
				ID:        id.Next(),
				ProjectID: projectID,
				ModuleID:  moduleID,
				FieldName: field,
				Level:     "confidential",
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectFieldClassification) {
			req := require.New(t)
			req.NoError(s.TruncateProjectFieldClassifications(ctx))
			res := makeNew(id.Next(), id.Next(), "email")
			req.NoError(s.CreateProjectFieldClassification(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectFieldClassifications(ctx))
		req.NoError(s.CreateProjectFieldClassification(ctx, makeNew(id.Next(), id.Next(), "email")))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectFieldClassificationByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal(res.ModuleID, fetched.ModuleID)
		req.Equal("email", fetched.FieldName)
		req.Equal("confidential", fetched.Level)
	})

	t.Run("search by project, module, field and level", func(t *testing.T) {
		req, res := truncAndCreate(t)
		other := makeNew(res.ProjectID, res.ModuleID, "phone")
		other.Level = "internal"
		req.NoError(s.CreateProjectFieldClassification(ctx, other))

		set, _, err := s.SearchProjectFieldClassifications(ctx, types.ProjectFieldClassificationFilter{ProjectID: res.ProjectID})
		req.NoError(err)
		req.Len(set, 2)
		set, _, err = s.SearchProjectFieldClassifications(ctx, types.ProjectFieldClassificationFilter{ProjectID: res.ProjectID, ModuleID: res.ModuleID, FieldName: "email"})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(res.ID, set[0].ID)
		set, _, err = s.SearchProjectFieldClassifications(ctx, types.ProjectFieldClassificationFilter{ProjectID: res.ProjectID, Level: "internal"})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(other.ID, set[0].ID)
		set, _, err = s.SearchProjectFieldClassifications(ctx, types.ProjectFieldClassificationFilter{ProjectID: res.ProjectID, ModuleID: id.Next()})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("search leaves deleted rows out by default", func(t *testing.T) {
		req, res := truncAndCreate(t)
		now := time.Now()
		res.DeletedAt = &now
		req.NoError(s.UpdateProjectFieldClassification(ctx, res))

		set, _, err := s.SearchProjectFieldClassifications(ctx, types.ProjectFieldClassificationFilter{ProjectID: res.ProjectID})
		req.NoError(err)
		req.Empty(set)
		set, _, err = s.SearchProjectFieldClassifications(ctx, types.ProjectFieldClassificationFilter{ProjectID: res.ProjectID, Deleted: filter.StateInclusive})
		req.NoError(err)
		req.Len(set, 1)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Level = "restricted"
		req.NoError(s.UpdateProjectFieldClassification(ctx, res))
		fetched, err := s.LookupProjectFieldClassificationByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("restricted", fetched.Level)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectFieldClassificationByID(ctx, res.ID))
		_, err := s.LookupProjectFieldClassificationByID(ctx, res.ID)
		req.Error(err)
	})
}
