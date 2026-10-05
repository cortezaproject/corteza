package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

const (
	// PrivacyNoticeMethodSelf is an acceptance the end-user gave in the app.
	PrivacyNoticeMethodSelf = "self"
	// PrivacyNoticeMethodRecorded is an acceptance an admin recorded on the
	// end-user's behalf.
	PrivacyNoticeMethodRecorded = "recorded"
)

type (
	// ProjectPrivacyNoticeVersionFilter is the hand-written counterpart of the
	// filter.struct block in system/project_privacy_notice_version.cue.
	ProjectPrivacyNoticeVersionFilter struct {
		ProjectID uint64 `json:"projectID,string,omitempty"`

		Check func(*ProjectPrivacyNoticeVersion) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}

	// ProjectPrivacyNoticeState is a project's privacy notice: every version,
	// newest first, with the current one (the latest published) and the
	// draft picked out.
	ProjectPrivacyNoticeState struct {
		Current  *ProjectPrivacyNoticeVersion   `json:"current"`
		Draft    *ProjectPrivacyNoticeVersion   `json:"draft"`
		Versions ProjectPrivacyNoticeVersionSet `json:"versions"`
	}

	// ProjectPrivacyNoticeGate is what the caller is asked when they open the
	// project's application: an end-user who has not accepted the current
	// notice version has to before they use it.
	ProjectPrivacyNoticeGate struct {
		EndUser  bool                         `json:"endUser"`
		Required bool                         `json:"required"`
		Notice   *ProjectPrivacyNoticeVersion `json:"notice,omitempty"`
		Accepted *ProjectPrivacyNotice        `json:"accepted,omitempty"`
	}
)

// Published reports whether the version has been published.
func (v *ProjectPrivacyNoticeVersion) Published() bool {
	return v != nil && v.PublishedAt != nil
}
