package types

import (
	"fmt"
	"slices"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	ProjectSubmissionFilter struct {
		ProjectSubmissionID []uint64 `json:"submissionID"`
		TenantID            uint64   `json:"tenantID,string,omitempty"`
		ProjectID           uint64   `json:"projectID,string,omitempty"`
		RevisionID          uint64   `json:"revisionID,string,omitempty"`
		AiSystemID          uint64   `json:"aiSystemID,string,omitempty"`
		Regime              string   `json:"regime,omitempty"`
		Obligation          string   `json:"obligation,omitempty"`
		Status              []string `json:"status,omitempty"`
		RequestID           uint64   `json:"requestID,string,omitempty"`

		Deleted filter.State `json:"deleted"`

		filter.Sorting
		filter.Paging
	}

	// ProjectSubmissionCoverage is how much of a report the project answers:
	// every row, and those answered by the project or by a person who
	// accepted what was written.
	ProjectSubmissionCoverage struct {
		Total  int `json:"total"`
		Filled int `json:"filled"`
	}
)

// The regimes a project reports under.
const (
	ComplyRegimeEuAiAct = "eu_ai_act"
)

// ComplyRegimes are the regimes built, each with the console section it is
// worked in.
var ComplyRegimes = map[string]string{
	ComplyRegimeEuAiAct: "comply.euAiAct",
}

// The statuses of a submission. A generated one starts auto; review is a
// person reading it; submitted and ack are what the regulator was sent and
// confirmed; overdue is one past its due date that was never submitted.
const (
	SubmissionAuto      = "auto"
	SubmissionDraft     = "draft"
	SubmissionReview    = "review"
	SubmissionSubmitted = "submitted"
	SubmissionAck       = "ack"
	SubmissionOverdue   = "overdue"
)

// SubmissionStatuses are the values a status may hold.
var SubmissionStatuses = []string{
	SubmissionAuto, SubmissionDraft, SubmissionReview, SubmissionSubmitted, SubmissionAck, SubmissionOverdue,
}

// Sent tells whether s has gone to the regulator: what was sent is never
// changed afterwards.
func (s *ProjectSubmission) Sent() bool {
	return s.Status == SubmissionSubmitted || s.Status == SubmissionAck
}

// Next is the status advancing s moves it to, empty at the end.
func (s *ProjectSubmission) Next() string {
	switch s.Status {
	case SubmissionAuto, SubmissionDraft, SubmissionOverdue:
		return SubmissionReview
	case SubmissionReview:
		return SubmissionSubmitted
	case SubmissionSubmitted:
		return SubmissionAck
	}
	return ""
}

// Section is the console section s is worked in.
func (s *ProjectSubmission) Section() string {
	return ComplyRegimes[s.Regime]
}

// Ref is how s is shown: its regime's prefix and number ("DRAFT-0003").
func (s *ProjectSubmission) Ref(prefix string) string {
	return fmt.Sprintf("%s-%04d", prefix, s.RefNo)
}

// Filled tells whether the row is answered: read from the project, or
// written by a person who accepted it.
func (r ProjectSubmissionRow) Filled() bool {
	return r.Sourced != "" || (r.Written != "" && r.AcceptedBy != 0)
}

// Coverage counts s's rows and those filled.
func (s *ProjectSubmission) Coverage() (c ProjectSubmissionCoverage) {
	for _, sec := range s.Meta.Sections {
		for _, r := range sec.Rows {
			c.Total++
			if r.Filled() {
				c.Filled++
			}
		}
	}
	return
}

// IsSubmissionStatus tells whether v is a status.
func IsSubmissionStatus(v string) bool {
	return slices.Contains(SubmissionStatuses, v)
}
