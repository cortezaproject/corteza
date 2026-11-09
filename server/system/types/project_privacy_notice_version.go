package types

import (
	"slices"

	"github.com/crusttech/human/server/pkg/filter"
)

// PrivacyNoticeChecklist are the keys of what a notice tells the people it is
// about (GDPR Art. 13 · 14), in the order the editor lists them.
var PrivacyNoticeChecklist = []string{
	"controller",           // 13(1)(a) · 14(1)(a)
	"dpo",                  // 13(1)(b)
	"purposes",             // 13(1)(c)
	"legitimate_interests", // 13(1)(d)
	"recipients",           // 13(1)(e)
	"transfers",            // 13(1)(f)
	"retention",            // 13(2)(a)
	"rights",               // 13(2)(b)
	"withdraw_consent",     // 13(2)(c)
	"complaint",            // 13(2)(d)
	"requirement",          // 13(2)(e)
	"automated_decisions",  // 13(2)(f)
}

// PrivacyNoticeChecklistOf is keys with what is not a checklist key or is
// repeated dropped, in the checklist's order; never nil.
func PrivacyNoticeChecklistOf(keys []string) []string {
	out := []string{}
	for _, k := range PrivacyNoticeChecklist {
		if slices.Contains(keys, k) {
			out = append(out, k)
		}
	}
	return out
}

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
