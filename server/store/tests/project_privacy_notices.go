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

func testProjectPrivacyNotices(t *testing.T, s store.ProjectPrivacyNotices) {
	var (
		ctx = context.Background()

		makeNew = func(projectID, userID, versionID uint64) *types.ProjectPrivacyNotice {
			at := time.Now().UTC().Truncate(time.Second)
			return &types.ProjectPrivacyNotice{
				ID:         id.Next(),
				ProjectID:  projectID,
				UserID:     userID,
				VersionID:  versionID,
				AcceptedAt: &at,
				RecordedBy: id.Next(),
				Method:     types.PrivacyNoticeMethodRecorded,
				Note:       "signed paper copy",
				CreatedAt:  time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectPrivacyNotice) {
			req := require.New(t)
			req.NoError(s.TruncateProjectPrivacyNotices(ctx))
			res := makeNew(id.Next(), id.Next(), id.Next())
			req.NoError(s.CreateProjectPrivacyNotice(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		truncAndCreate(t)
	})

	t.Run("lookup by project, user and version", func(t *testing.T) {
		req, n := truncAndCreate(t)
		got, err := s.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, n.ProjectID, n.UserID, n.VersionID)
		req.NoError(err)
		req.Equal(n.ID, got.ID)
		req.Equal(n.RecordedBy, got.RecordedBy)
		req.Equal(types.PrivacyNoticeMethodRecorded, got.Method)
		req.Equal("signed paper copy", got.Note)
		req.True(n.AcceptedAt.Equal(*got.AcceptedAt))

		_, err = s.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, n.ProjectID, n.UserID, id.Next())
		req.EqualError(err, store.ErrNotFound.Error())
	})

	t.Run("one record per user, project and version", func(t *testing.T) {
		req, n := truncAndCreate(t)
		req.Error(s.CreateProjectPrivacyNotice(ctx, makeNew(n.ProjectID, n.UserID, n.VersionID)))
		req.NoError(s.CreateProjectPrivacyNotice(ctx, makeNew(n.ProjectID, n.UserID, id.Next())))
		req.NoError(s.CreateProjectPrivacyNotice(ctx, makeNew(n.ProjectID, id.Next(), n.VersionID)))
		req.NoError(s.CreateProjectPrivacyNotice(ctx, makeNew(id.Next(), n.UserID, n.VersionID)))

		set, _, err := s.SearchProjectPrivacyNotices(ctx, types.ProjectPrivacyNoticeFilter{ProjectID: n.ProjectID})
		req.NoError(err)
		req.Len(set, 3)

		set, _, err = s.SearchProjectPrivacyNotices(ctx, types.ProjectPrivacyNoticeFilter{ProjectID: n.ProjectID, UserID: n.UserID})
		req.NoError(err)
		req.Len(set, 2)

		set, _, err = s.SearchProjectPrivacyNotices(ctx, types.ProjectPrivacyNoticeFilter{ProjectID: n.ProjectID, VersionID: n.VersionID})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("update clears the acceptance", func(t *testing.T) {
		req, n := truncAndCreate(t)
		n.AcceptedAt = nil
		req.NoError(s.UpdateProjectPrivacyNotice(ctx, n))
		got, err := s.LookupProjectPrivacyNoticeByID(ctx, n.ID)
		req.NoError(err)
		req.Nil(got.AcceptedAt)
	})

	t.Run("delete", func(t *testing.T) {
		req, n := truncAndCreate(t)
		req.NoError(s.DeleteProjectPrivacyNoticeByID(ctx, n.ID))
		_, err := s.LookupProjectPrivacyNoticeByID(ctx, n.ID)
		req.EqualError(err, store.ErrNotFound.Error())
	})
}
