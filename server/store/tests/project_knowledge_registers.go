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

func testProjectKnowledgeRegisters(t *testing.T, s store.ProjectKnowledgeRegisters) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectKnowledgeRegister {
			return &types.ProjectKnowledgeRegister{
				ID:              id.Next(),
				ProjectID:       projectID,
				Name:            "test entry",
				Status:          "draft",
				IntendedUse:     "decision-support",
				KnowledgeBaseID: id.Next(),
				OwnerID:         id.Next(),
				Meta: types.ProjectKnowledgeRegisterMeta{
					ModuleIDs: []string{"1", "2"},
					Languages: []string{"English"},
					Reviews:   []types.ProjectKnowledgeRegisterReview{{ID: "r1", Title: "Accuracy", Type: "content-accuracy", Status: "open"}},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectKnowledgeRegister) {
			req := require.New(t)
			req.NoError(s.TruncateProjectKnowledgeRegisters(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectKnowledgeRegister(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectKnowledgeRegisters(ctx))
		req.NoError(s.CreateProjectKnowledgeRegister(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectKnowledgeRegisterByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal([]string{"1", "2"}, fetched.Meta.ModuleIDs)
		req.Equal("Accuracy", fetched.Meta.Reviews[0].Title)
	})

	t.Run("search by use and knowledge base", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectKnowledgeRegisters(ctx, types.ProjectKnowledgeRegisterFilter{ProjectID: res.ProjectID, IntendedUse: "decision-support"})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectKnowledgeRegisters(ctx, types.ProjectKnowledgeRegisterFilter{KnowledgeBaseID: res.KnowledgeBaseID})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectKnowledgeRegisters(ctx, types.ProjectKnowledgeRegisterFilter{KnowledgeBaseID: id.Next()})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectKnowledgeRegister(ctx, res))
		fetched, err := s.LookupProjectKnowledgeRegisterByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectKnowledgeRegisterByID(ctx, res.ID))
	})
}
