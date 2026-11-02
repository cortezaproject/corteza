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

func testProjectCdns(t *testing.T, s store.ProjectCdns) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectCdn {
			return &types.ProjectCdn{
				ID:         id.Next(),
				ProjectID:  projectID,
				Name:       "jsDelivr",
				Status:     types.CdnStatusApproved,
				AiSystemID: id.Next(),
				Meta: types.ProjectCdnMeta{
					Hosts:      []string{"https://cdn.jsdelivr.net"},
					AI:         true,
					Assets:     []types.ProjectCdnAsset{{Name: "chart.js", Version: "4.4.1", Kind: "JavaScript", Pin: "sha384"}},
					ApproverID: "42",
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectCdn) {
			req := require.New(t)
			req.NoError(s.TruncateProjectCdns(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectCdn(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectCdns(ctx))
		req.NoError(s.CreateProjectCdn(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectCdnByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.AiSystemID, fetched.AiSystemID)
		req.Equal([]string{"https://cdn.jsdelivr.net"}, fetched.Meta.Hosts)
		req.Equal("chart.js", fetched.Meta.Assets[0].Name)
		req.Equal("42", fetched.Meta.ApproverID)
		req.True(fetched.Meta.AI)
	})

	t.Run("search by project and status", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectCdns(ctx, types.ProjectCdnFilter{ProjectID: res.ProjectID, Status: types.CdnStatusApproved})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectCdns(ctx, types.ProjectCdnFilter{ProjectID: res.ProjectID, Status: types.CdnStatusDeclined})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectCdn(ctx, res))
		fetched, err := s.LookupProjectCdnByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectCdnByID(ctx, res.ID))
	})
}
