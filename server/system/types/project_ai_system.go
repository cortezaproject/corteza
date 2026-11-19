package types

import (
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
)

type (
	ProjectAiSystemFilter struct {
		ProjectAiSystemID id.Uint64s `json:"projectAiSystemID"`
		TenantID          uint64     `json:"tenantID,string,omitempty"`
		ProjectID         uint64     `json:"projectID,string,omitempty"`
		// narrows to items of any of these projects
		ProjectIDs []uint64     `json:"-"`
		Handle     string       `json:"handle,omitempty"`
		RiskClass  string       `json:"riskClass,omitempty"`
		Query      string       `json:"query,omitempty"`
		Deleted    filter.State `json:"deleted"`

		LabeledIDs []uint64 `json:"-"`

		Check func(*ProjectAiSystem) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}

	ProjectAiSystemEntryFilter struct {
		ProjectAiSystemID uint64 `json:"projectAiSystemID,string,omitempty"`
		ResourceRef       string `json:"resourceRef,omitempty"`
		Limit             uint   `json:"-"`
	}
)
