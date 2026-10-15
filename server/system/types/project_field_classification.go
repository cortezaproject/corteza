package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

// The sensitivity levels a field may be classified at; a field with no
// classification is unclassified.
var ProjectFieldClassificationLevels = []string{"public", "internal", "confidential", "restricted"}

type (
	// ProjectFieldClassificationFilter is the hand-written counterpart of the
	// filter.struct block in system/project_field_classification.cue.
	ProjectFieldClassificationFilter struct {
		ProjectFieldClassificationID []uint64 `json:"projectFieldClassificationID"`
		TenantID                     uint64   `json:"tenantID,string,omitempty"`
		ProjectID                    uint64   `json:"projectID,string,omitempty"`
		ModuleID                     uint64   `json:"moduleID,string,omitempty"`
		FieldName                    string   `json:"fieldName,omitempty"`
		Level                        string   `json:"level,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectFieldClassification) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)
