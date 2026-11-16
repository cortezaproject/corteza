package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testProjects(t *testing.T, s store.Projects) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(handle string) *types.Project {
			return &types.Project{
				ID:        id.Next(),
				CreatedAt: time.Now(),
				Handle:    handle,
				Status:    types.ProjectStatusActive,
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.Project) {
			req := require.New(t)
			req.NoError(s.TruncateProjects(ctx))
			res := makeNew(string(rand.Bytes(10)))
			req.NoError(s.CreateProject(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjects(ctx))
		project := makeNew("ProjectCRUD")
		req.NoError(s.CreateProject(ctx, project))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, project := truncAndCreate(t)
		fetched, err := s.LookupProjectByID(ctx, project.ID)
		req.NoError(err)
		req.Equal(project.Handle, fetched.Handle)
		req.Equal(project.ID, fetched.ID)
	})

	t.Run("update", func(t *testing.T) {
		req, project := truncAndCreate(t)
		project.Status = types.ProjectStatusArchived
		req.NoError(s.UpdateProject(ctx, project))
		fetched, err := s.LookupProjectByID(ctx, project.ID)
		req.NoError(err)
		req.Equal(types.ProjectStatusArchived, fetched.Status)
	})

	t.Run("delete", func(t *testing.T) {
		req, project := truncAndCreate(t)
		req.NoError(s.DeleteProjectByID(ctx, project.ID))
	})

	t.Run("live or head", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjects(ctx))

		rev := func(status types.ProjectStatus, root, parent *types.Project) *types.Project {
			p := makeNew("")
			p.Status = status
			if root != nil {
				p.ProjectID = root.ID
			}
			if parent != nil {
				p.ParentRevisionID = parent.ID
			}
			req.NoError(s.CreateProject(ctx, p))
			return p
		}

		// live root with a draft on top
		a1 := rev(types.ProjectStatusActive, nil, nil)
		rev(types.ProjectStatusDraft, a1, a1)

		// no live row: the head
		b1 := rev(types.ProjectStatusDraft, nil, nil)
		b2 := rev(types.ProjectStatusDraft, b1, b1)

		// a deleted draft leaves its parent as the head
		c1 := rev(types.ProjectStatusArchived, nil, nil)
		c2 := rev(types.ProjectStatusDraft, c1, c1)
		now := time.Now()
		c2.DeletedAt = &now
		req.NoError(s.UpdateProject(ctx, c2))

		// live revision in the middle of the chain
		d1 := rev(types.ProjectStatusDeprecated, nil, nil)
		d2 := rev(types.ProjectStatusActive, d1, d1)
		rev(types.ProjectStatusDraft, d1, d2)

		set, _, err := s.SearchProjects(ctx, types.ProjectFilter{LiveOrHead: true})
		req.NoError(err)

		got := make([]uint64, 0, len(set))
		for _, p := range set {
			got = append(got, p.ID)
		}
		req.ElementsMatch([]uint64{a1.ID, b2.ID, c1.ID, d2.ID}, got)
	})
}
