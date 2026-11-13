package types

import (
	"fmt"
	"slices"
	"time"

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

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectSubmission) (bool, error) `json:"-"`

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
	ComplyRegimeEuAiAct   = "eu_ai_act"
	ComplyRegimeIso42001  = "iso_42001"
	ComplyRegimeGdpr      = "gdpr"
	ComplyRegimeNistAiRmf = "nist_ai_rmf"
)

// ComplyRegimes are the regimes built, each with the console section it is
// worked in.
var ComplyRegimes = map[string]string{
	ComplyRegimeEuAiAct:   "comply.euAiAct",
	ComplyRegimeIso42001:  "comply.iso42001",
	ComplyRegimeGdpr:      "comply.gdpr",
	ComplyRegimeNistAiRmf: "comply.nistAiRmf",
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

// Sent tells whether s has been filed — submitted to a regulator, or approved
// as a retained record: what was filed is never changed afterwards.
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

// RevisionRef is the version s reports on; it implements
// actionlog.RevisionResourcer.
func (s ProjectSubmission) RevisionRef() uint64 {
	return s.RevisionID
}

// Section is the console section s is worked in.
func (s *ProjectSubmission) Section() string {
	return ComplyRegimes[s.Regime]
}

// Ref is how s is shown: its regime's prefix and number ("DRAFT-0003").
func (s *ProjectSubmission) Ref(prefix string) string {
	return fmt.Sprintf("%s-%04d", prefix, s.RefNo)
}

// FillOverdue marks s overdue when its due date passed before anyone took it
// into review.
func (s *ProjectSubmission) FillOverdue(at time.Time) {
	if s.DueAt != nil && s.DueAt.Before(at) && (s.Status == SubmissionAuto || s.Status == SubmissionDraft) {
		s.Status = SubmissionOverdue
	}
}

// Row is the row of s answering requirement in section, nil for none.
func (s *ProjectSubmission) Row(section, requirement string) *ProjectSubmissionRow {
	for i := range s.Meta.Sections {
		if s.Meta.Sections[i].Title != section {
			continue
		}
		for j := range s.Meta.Sections[i].Rows {
			if s.Meta.Sections[i].Rows[j].Requirement == requirement {
				return &s.Meta.Sections[i].Rows[j]
			}
		}
	}
	return nil
}

// Filled tells whether the row is answered: read from the project, or
// written by a person who accepted it.
func (r ProjectSubmissionRow) Filled() bool {
	return r.Sourced != "" || (r.Written != "" && r.AcceptedAt != nil)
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
