package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectPersonalDataGroupFilter is the hand-written counterpart of the
	// filter.struct block in system/project_personal_data_group.cue.
	ProjectPersonalDataGroupFilter struct {
		ProjectPersonalDataGroupID []uint64 `json:"projectPersonalDataGroupID"`
		TenantID                   uint64   `json:"tenantID,string,omitempty"`
		ProjectID                  uint64   `json:"projectID,string,omitempty"`
		Query                      string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectPersonalDataGroup) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)
