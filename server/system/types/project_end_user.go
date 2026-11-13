package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectEndUserFilter is the hand-written counterpart of the
	// filter.struct block in system/project_end_user.cue.
	ProjectEndUserFilter struct {
		ProjectID uint64 `json:"projectID,string,omitempty"`
		UserID    uint64 `json:"userID,string,omitempty"`

		Check func(*ProjectEndUser) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)
