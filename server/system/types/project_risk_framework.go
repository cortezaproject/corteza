package types

import (
	"encoding/json"

	"github.com/crusttech/human/server/pkg/filter"
)

// ProjectRiskFrameworkRights is the handle of the built-in fundamental-rights
// framework, which has no row of its own.
const ProjectRiskFrameworkRights = "rights"

type (
	// ProjectRiskFrameworkFilter is the hand-written counterpart of the
	// filter.struct block in system/project_risk_framework.cue.
	ProjectRiskFrameworkFilter struct {
		ProjectRiskFrameworkID []uint64 `json:"projectRiskFrameworkID"`
		TenantID               uint64   `json:"tenantID,string,omitempty"`
		ProjectID              uint64   `json:"projectID,string,omitempty"`
		Handle                 string   `json:"handle,omitempty"`
		Query                  string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectRiskFramework) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

// ParseProjectRiskFrameworkLabels parses the labels REST param, a JSON object
// of UI copy keyed by label name.
func ParseProjectRiskFrameworkLabels(ss []string) (m map[string]string, err error) {
	if len(ss) == 0 || ss[0] == "" {
		return nil, nil
	}

	return m, json.Unmarshal([]byte(ss[0]), &m)
}
