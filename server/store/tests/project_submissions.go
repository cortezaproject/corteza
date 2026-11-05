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

func testProjectSubmissions(t *testing.T, s store.ProjectSubmissions) {
	var (
		ctx = context.Background()

		makeNew = func(projectID uint64, obligation, status string) *types.ProjectSubmission {
			return &types.ProjectSubmission{
				ID:         id.Next(),
				ProjectID:  projectID,
				RevisionID: projectID,
				Regime:     "eu_ai_act",
				Obligation: obligation,
				Status:     status,
				CreatedAt:  time.Now(),
				CreatedBy:  1,
			}
		}
	)

	t.Run("search by project, obligation and status", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectSubmissions(ctx))
		p1, p2 := id.Next(), id.Next()
		req.NoError(s.CreateProjectSubmission(ctx,
			makeNew(p1, "annex4", "auto"),
			makeNew(p1, "annex4", "submitted"),
			makeNew(p1, "art73", "auto"),
			makeNew(p2, "annex4", "auto"),
		))

		set, _, err := s.SearchProjectSubmissions(ctx, types.ProjectSubmissionFilter{ProjectID: p1, Obligation: "annex4"})
		req.NoError(err)
		req.Len(set, 2)

		set, _, err = s.SearchProjectSubmissions(ctx, types.ProjectSubmissionFilter{ProjectID: p1, Status: []string{"auto"}})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("keeps its generated report and leaves deleted ones out", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateProjectSubmissions(ctx))
		sub := makeNew(id.Next(), "annex4", "auto")
		at := time.Now().UTC().Truncate(time.Second)
		sub.Meta.Scope = "Whole system"
		sub.Meta.GeneratedAt = &at
		sub.Meta.Sections = []types.ProjectSubmissionSection{{
			Title:    "1 · General description",
			LegalRef: "Annex IV(1)",
			Rows: []types.ProjectSubmissionRow{
				{Requirement: "Intended purpose", Where: "Govern › AI Systems", Area: "govern.aiSystems", Sourced: "Screens applications"},
				{Requirement: "Forms placed on the market", Written: "Self-hosted", AcceptedBy: 7, AcceptedAt: &at},
			},
		}}
		req.NoError(s.CreateProjectSubmission(ctx, sub))

		got, err := s.LookupProjectSubmissionByID(ctx, sub.ID)
		req.NoError(err)
		req.Equal("Whole system", got.Meta.Scope)
		req.Len(got.Meta.Sections, 1)
		req.Equal("Screens applications", got.Meta.Sections[0].Rows[0].Sourced)
		req.Equal(uint64(7), got.Meta.Sections[0].Rows[1].AcceptedBy)

		got.DeletedAt = &at
		req.NoError(s.UpdateProjectSubmission(ctx, got))
		set, _, err := s.SearchProjectSubmissions(ctx, types.ProjectSubmissionFilter{ProjectID: sub.ProjectID})
		req.NoError(err)
		req.Empty(set, "deleted ones are left out by default")
		set, _, err = s.SearchProjectSubmissions(ctx, types.ProjectSubmissionFilter{ProjectID: sub.ProjectID, Deleted: filter.StateInclusive})
		req.NoError(err)
		req.Len(set, 1)
	})
}
