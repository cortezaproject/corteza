package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectSensitiveDataFilter is the hand-written counterpart of the
	// filter.struct block in system/project_sensitive_data.cue.
	ProjectSensitiveDataFilter struct {
		ProjectSensitiveDataID []uint64 `json:"projectSensitiveDataID"`
		TenantID               uint64   `json:"tenantID,string,omitempty"`
		ProjectID              uint64   `json:"projectID,string,omitempty"`
		Category               string   `json:"category,omitempty"`
		Level                  string   `json:"level,omitempty"`
		Status                 string   `json:"status,omitempty"`
		OwnerID                uint64   `json:"ownerID,string,omitempty"`
		Query                  string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectSensitiveData) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)
