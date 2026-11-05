package agentic

import (
	"context"
	"fmt"
	"testing"
	"time"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSubmissions stands in for the submission service: submission 600 is of
// the chain rooted at draftProjectID, 601 of otherProjectID's. calls are the
// service calls made, as "<call> <args>".
type fakeSubmissions struct {
	sysService.ProjectSubmissionService
	calls    *[]string
	searched *sysTypes.ProjectSubmissionFilter
}

func (fakeSubmissions) sub(id uint64) *sysTypes.ProjectSubmission {
	s := &sysTypes.ProjectSubmission{
		ID: id, ProjectID: draftProjectID, RevisionID: activeProjectID, Regime: sysTypes.ComplyRegimeEuAiAct,
		Obligation: "annex4", Status: sysTypes.SubmissionAuto, RefNo: 3,
		Meta: sysTypes.ProjectSubmissionMeta{Sections: []sysTypes.ProjectSubmissionSection{{
			Title: "1 · General description",
			Rows: []sysTypes.ProjectSubmissionRow{
				{Requirement: "Intended purpose", Sourced: "Ranks CVs"},
				{Requirement: "Forms placed on the market"},
			},
		}}},
		CreatedAt: time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC),
	}
	if id == 601 {
		s.ProjectID = otherProjectID
	}
	return s
}

func (f fakeSubmissions) FindByID(_ context.Context, id uint64) (*sysTypes.ProjectSubmission, error) {
	return f.sub(id), nil
}

func (fakeSubmissions) RootOf(_ context.Context, projectID uint64) uint64 {
	if projectID == otherProjectID {
		return otherProjectID
	}
	return draftProjectID
}

func (f fakeSubmissions) Search(_ context.Context, flt sysTypes.ProjectSubmissionFilter) (sysTypes.ProjectSubmissionSet, sysTypes.ProjectSubmissionFilter, error) {
	*f.searched = flt
	return sysTypes.ProjectSubmissionSet{f.sub(600)}, flt, nil
}

func (f fakeSubmissions) Catalogue(_ context.Context, projectID uint64, regime string) (*sysService.SubmissionCatalogue, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("catalogue %d %s", projectID, regime))
	return &sysService.SubmissionCatalogue{Regime: regime, RefPrefix: "DRAFT"}, nil
}

func (f fakeSubmissions) Generate(_ context.Context, in sysService.SubmissionGenerate) (*sysTypes.ProjectSubmission, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("generate %d %d %d %s/%s %q", in.ProjectID, in.RevisionID, in.AiSystemID, in.Regime, in.Obligation, in.Scope))
	return f.sub(600), nil
}

func (f fakeSubmissions) Update(_ context.Context, upd *sysTypes.ProjectSubmission) (*sysTypes.ProjectSubmission, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("update %d %q", upd.ID, upd.Meta.Scope))
	return upd, nil
}

func (f fakeSubmissions) Answer(_ context.Context, id uint64, section, requirement, written string, accept bool) (*sysTypes.ProjectSubmission, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("answer %d %s/%s %q %v", id, section, requirement, written, accept))
	return f.sub(id), nil
}

func (f fakeSubmissions) Regenerate(_ context.Context, id uint64) (*sysTypes.ProjectSubmission, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("regenerate %d", id))
	return f.sub(id), nil
}

func (f fakeSubmissions) Advance(_ context.Context, id uint64) (*sysTypes.ProjectSubmission, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("advance %d", id))
	return f.sub(id), nil
}

func withSubmissionFakes(t *testing.T) fakeSubmissions {
	t.Helper()
	f := fakeSubmissions{calls: &[]string{}, searched: &sysTypes.ProjectSubmissionFilter{}}
	orig := submissionService
	t.Cleanup(func() { submissionService = orig })
	submissionService = func() sysService.ProjectSubmissionService { return f }
	return f
}

func TestProjectSubmissionToolContracts(t *testing.T) {
	reg := projectTools(t)
	for name, want := range map[string][]string{
		"system_project_submission_lookup": {"projectID"},
		"system_project_submission_create": {"projectID", "obligation"},
		"system_project_submission_update": {"projectID", "submissionID"},
	} {
		tool, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.ElementsMatch(t, want, tool.InputSchema.Required, name)
	}
	assert.NotContains(t, reg.tools, "system_project_submission_delete", "submissions are not deleted through MCP")
}

// Generating names the obligation by its catalogue key; one the regime does
// not hold never reaches the service.
func TestProjectSubmissionCreate(t *testing.T) {
	fakes := withSubmissionFakes(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_submission_create", map[string]any{
		"projectID": pid(activeProjectID), "obligation": "annex4", "aiSystemID": "77", "revisionID": pid(activeProjectID), "scope": " Whole system ",
	})
	require.NoError(t, err)
	assert.Equal(t, []string{`generate 2 2 77 eu_ai_act/annex4 "Whole system"`}, *fakes.calls)
	assert.Equal(t, "DRAFT-0003", out["ref"])
	assert.Equal(t, map[string]any{"total": float64(2), "filled": float64(1)}, out["coverage"])

	*fakes.calls = nil
	_, err = reg.call(t, "system_project_submission_create", map[string]any{
		"projectID": pid(activeProjectID), "regime": "iso_42001", "obligation": "iso_soa",
	})
	require.NoError(t, err)
	assert.Equal(t, []string{`generate 2 0 0 iso_42001/iso_soa ""`}, *fakes.calls)

	*fakes.calls = nil
	_, err = reg.call(t, "system_project_submission_create", map[string]any{
		"projectID": pid(activeProjectID), "regime": "gdpr", "obligation": "gdpr_ropa",
	})
	require.NoError(t, err)
	assert.Equal(t, []string{`generate 2 0 0 gdpr/gdpr_ropa ""`}, *fakes.calls)

	for name, args := range map[string]map[string]any{
		"no obligation":           {},
		"an unknown obligation":   {"obligation": "annex99"},
		"an unknown regime":       {"obligation": "annex4", "regime": "gdpr"},
		"another regime's key":    {"obligation": "annex4", "regime": "iso_42001"},
		"a due date that is none": {"obligation": "annex4", "dueAt": "soon"},
	} {
		args["projectID"] = pid(activeProjectID)
		_, err = reg.call(t, "system_project_submission_create", args)
		require.Error(t, err, name)
	}
	assert.Len(t, *fakes.calls, 1, "a refused call reached the service")
}

// An update writes the answers in order, then regenerates, then advances;
// a submission of another chain is refused before any of it.
func TestProjectSubmissionUpdate(t *testing.T) {
	fakes := withSubmissionFakes(t)
	reg := projectTools(t)

	_, err := reg.call(t, "system_project_submission_update", map[string]any{
		"projectID": pid(activeProjectID), "submissionID": pid(600),
		"answers":    `[{"section":"1 · General description","requirement":"Forms placed on the market","written":"Self-hosted","accept":true}]`,
		"regenerate": true, "advance": true,
	})
	require.NoError(t, err)
	assert.Equal(t, []string{
		`answer 600 1 · General description/Forms placed on the market "Self-hosted" true`,
		"regenerate 600",
		"advance 600",
	}, *fakes.calls)

	*fakes.calls = nil
	_, err = reg.call(t, "system_project_submission_update", map[string]any{
		"projectID": pid(activeProjectID), "submissionID": pid(600), "answers": `[{"requirement":"Forms placed on the market","written":"x"}]`,
	})
	require.ErrorContains(t, err, "answers[0] needs its section and requirement")

	_, err = reg.call(t, "system_project_submission_update", map[string]any{"projectID": pid(draftProjectID), "submissionID": pid(601), "advance": true})
	require.ErrorContains(t, err, "submission 601 belongs to project 3")
	assert.Empty(t, *fakes.calls)
}

// The lookup lists a chain's submissions by the filters, newest first, or
// reads the catalogue.
func TestProjectSubmissionLookup(t *testing.T) {
	fakes := withSubmissionFakes(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_submission_lookup", map[string]any{
		"projectID": pid(activeProjectID), "obligation": "art73", "status": "overdue",
	})
	require.NoError(t, err)
	assert.Equal(t, activeProjectID, fakes.searched.ProjectID)
	assert.Equal(t, "art73", fakes.searched.Obligation)
	assert.Equal(t, []string{"overdue"}, fakes.searched.Status)
	assert.Equal(t, "createdAt", fakes.searched.Sort[0].Column)
	assert.True(t, fakes.searched.Sort[0].Descending)
	require.Len(t, out["submissions"], 1)

	_, err = reg.call(t, "system_project_submission_lookup", map[string]any{"projectID": pid(activeProjectID), "status": "sent"})
	require.Error(t, err, "a status that is none")

	_, err = reg.call(t, "system_project_submission_lookup", map[string]any{"projectID": pid(activeProjectID), "catalogue": "true"})
	require.NoError(t, err)
	assert.Equal(t, []string{"catalogue 2 eu_ai_act"}, *fakes.calls)
}
