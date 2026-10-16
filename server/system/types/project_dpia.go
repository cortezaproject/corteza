package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectDpiaFilter is the hand-written counterpart of the filter.struct
	// block in system/project_dpia.cue.
	ProjectDpiaFilter struct {
		ProjectDpiaID []uint64 `json:"projectDpiaID"`
		TenantID      uint64   `json:"tenantID,string,omitempty"`
		ProjectID     uint64   `json:"projectID,string,omitempty"`
		Result        string   `json:"result,omitempty"`
		Query         string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectDpia) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)
