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

func testProjectRequests(t *testing.T, s store.ProjectRequests) {
	var (
		ctx = context.Background()

		makeNew = func(projectID, revisionID uint64, typ string, refNo int, status string) *types.ProjectRequest {
			return &types.ProjectRequest{
				ID:         id.Next(),
				ProjectID:  projectID,
				RevisionID: revisionID,
				Type:       typ,
				RefNo:      refNo,
				Title:      "request",
				Status:     status,
				Priority:   "medium",
				Source:     "portal",
				Meta: types.ProjectRequestMeta{
					Tags:   []string{"a"},
					Fields: map[string]string{"impact": "widespread"},
				},
				CreatedAt: time.Now(),
			}
		}
	)

	t.Run("create, lookup and update", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectRequests(ctx))

		res := makeNew(id.Next(), id.Next(), types.ProjectRequestIncident, 1, "new")
		req.NoError(s.CreateProjectRequest(ctx, res))

		fetched, err := s.LookupProjectRequestByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.RevisionID, fetched.RevisionID)
		req.Equal(map[string]string{"impact": "widespread"}, fetched.Meta.Fields)
		req.Equal([]string{"a"}, fetched.Meta.Tags)

		fetched.Status = "resolved"
		fetched.Meta.Resolution = "fixed"
		req.NoError(s.UpdateProjectRequest(ctx, fetched))
		fetched, err = s.LookupProjectRequestByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("resolved", fetched.Status)
		req.Equal("fixed", fetched.Meta.Resolution)
	})

	t.Run("search by chain, version, type, status and priority", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectRequests(ctx))

		root, v1, v2 := id.Next(), id.Next(), id.Next()
		req.NoError(s.CreateProjectRequest(ctx,
			makeNew(root, v1, types.ProjectRequestIncident, 1, "new"),
			makeNew(root, v2, types.ProjectRequestIncident, 2, "resolved"),
			makeNew(root, v2, types.ProjectRequestTask, 1, "new"),
			makeNew(id.Next(), v1, types.ProjectRequestIncident, 1, "new"),
		))

		set, _, err := s.SearchProjectRequests(ctx, types.ProjectRequestFilter{ProjectID: root})
		req.NoError(err)
		req.Len(set, 3)

		set, _, err = s.SearchProjectRequests(ctx, types.ProjectRequestFilter{ProjectID: root, RevisionID: v2, Type: types.ProjectRequestIncident})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(2, set[0].RefNo)

		set, _, err = s.SearchProjectRequests(ctx, types.ProjectRequestFilter{ProjectID: root, Status: types.ProjectRequestOpenStatuses})
		req.NoError(err)
		req.Len(set, 2)

		req.NoError(s.UpdateProjectRequest(ctx, func() *types.ProjectRequest {
			r := set[0].Clone()
			r.Priority = "critical"
			return r
		}()))
		set, _, err = s.SearchProjectRequests(ctx, types.ProjectRequestFilter{ProjectID: root, Priority: []string{"critical"}})
		req.NoError(err)
		req.Len(set, 1)

		f := types.ProjectRequestFilter{ProjectID: root, Type: types.ProjectRequestIncident}
		f.Sort = filter.SortExprSet{{Column: "refNo", Descending: true}}
		f.Limit = 1
		set, _, err = s.SearchProjectRequests(ctx, f)
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(2, set[0].RefNo)
	})
}
