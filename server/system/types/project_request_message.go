package types

import "github.com/crusttech/human/server/pkg/filter"

type (
	ProjectRequestMessageFilter struct {
		ProjectRequestMessageID []uint64 `json:"messageID"`
		TenantID                uint64   `json:"tenantID,string,omitempty"`
		RequestID               uint64   `json:"requestID,string,omitempty"`

		filter.Sorting
		filter.Paging
	}
)
