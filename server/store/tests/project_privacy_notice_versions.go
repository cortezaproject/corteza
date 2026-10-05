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

func testProjectPrivacyNoticeVersions(t *testing.T, s store.ProjectPrivacyNoticeVersions) {
	var (
		ctx = context.Background()

		makeNew = func(projectID uint64, number int) *types.ProjectPrivacyNoticeVersion {
			return &types.ProjectPrivacyNoticeVersion{
				ID:        id.Next(),
				ProjectID: projectID,
				Number:    number,
				Title:     "Privacy notice",
				Body:      "We keep your name and email.",
				CreatedAt: time.Now(),
				CreatedBy: id.Next(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectPrivacyNoticeVersion) {
			req := require.New(t)
			req.NoError(s.TruncateProjectPrivacyNoticeVersions(ctx))
			res := makeNew(id.Next(), 1)
			req.NoError(s.CreateProjectPrivacyNoticeVersion(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		truncAndCreate(t)
	})

	t.Run("lookup by project and number", func(t *testing.T) {
		req, v := truncAndCreate(t)
		got, err := s.LookupProjectPrivacyNoticeVersionByProjectIDNumber(ctx, v.ProjectID, 1)
		req.NoError(err)
		req.Equal(v.ID, got.ID)
		req.Equal(v.Body, got.Body)
		req.Nil(got.PublishedAt)

		_, err = s.LookupProjectPrivacyNoticeVersionByProjectIDNumber(ctx, v.ProjectID, 2)
		req.EqualError(err, store.ErrNotFound.Error())
	})

	t.Run("one version per number and project", func(t *testing.T) {
		req, v := truncAndCreate(t)
		req.Error(s.CreateProjectPrivacyNoticeVersion(ctx, makeNew(v.ProjectID, 1)))
		req.NoError(s.CreateProjectPrivacyNoticeVersion(ctx, makeNew(v.ProjectID, 2)))
		req.NoError(s.CreateProjectPrivacyNoticeVersion(ctx, makeNew(id.Next(), 1)))

		set, _, err := s.SearchProjectPrivacyNoticeVersions(ctx, types.ProjectPrivacyNoticeVersionFilter{ProjectID: v.ProjectID})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("update publishes", func(t *testing.T) {
		req, v := truncAndCreate(t)
		at := time.Now().UTC().Truncate(time.Second)
		v.PublishedAt, v.PublishedBy = &at, id.Next()
		req.NoError(s.UpdateProjectPrivacyNoticeVersion(ctx, v))
		got, err := s.LookupProjectPrivacyNoticeVersionByID(ctx, v.ID)
		req.NoError(err)
		req.True(at.Equal(*got.PublishedAt))
		req.Equal(v.PublishedBy, got.PublishedBy)
	})
}
