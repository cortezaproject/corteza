package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectPrivacyNoticeFilter is the hand-written counterpart of the
	// filter.struct block in system/project_privacy_notice.cue.
	ProjectPrivacyNoticeFilter struct {
		ProjectID uint64 `json:"projectID,string,omitempty"`
		UserID    uint64 `json:"userID,string,omitempty"`
		VersionID uint64 `json:"versionID,string,omitempty"`

		Check func(*ProjectPrivacyNotice) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)
