package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectPolicyFilter is the hand-written counterpart of the filter.struct
	// block in system/project_policy.cue.
	ProjectPolicyFilter struct {
		ProjectPolicyID []uint64 `json:"projectPolicyID"`
		TenantID        uint64   `json:"tenantID,string,omitempty"`
		ProjectID       uint64   `json:"projectID,string,omitempty"`
		// narrows to items of any of these projects
		ProjectIDs []uint64 `json:"-"`
		Category   string   `json:"category,omitempty"`
		Status     string   `json:"status,omitempty"`
		Kind       string   `json:"kind,omitempty"`
		OwnerID    uint64   `json:"ownerID,string,omitempty"`
		Query      string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectPolicy) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)
