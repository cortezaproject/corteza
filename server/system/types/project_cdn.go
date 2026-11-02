package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectCdnFilter is the hand-written counterpart of the filter.struct
	// block in system/project_cdn.cue.
	ProjectCdnFilter struct {
		ProjectCdnID []uint64 `json:"projectCdnID"`
		TenantID     uint64   `json:"tenantID,string,omitempty"`
		ProjectID    uint64   `json:"projectID,string,omitempty"`
		Status       string   `json:"status,omitempty"`
		Query        string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectCdn) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}

	// ProjectCdnUse is one piece of a project version's own code that names a
	// CDN's host: a custom app, a page (its Custom or Content blocks) or a
	// template.
	ProjectCdnUse struct {
		Kind string `json:"kind"`
		ID   uint64 `json:"id,string"`
		Name string `json:"name"`
	}
)

const (
	CdnStatusAwaiting = "awaiting"
	CdnStatusApproved = "approved"
	CdnStatusDeclined = "declined"

	CdnUseApplication = "application"
	CdnUsePage        = "page"
	CdnUseTemplate    = "template"

	// CdnjsOrigin is the platform's default CDN: every page may load from it
	// unless its project version has switched it off.
	CdnjsOrigin = "https://cdnjs.cloudflare.com"
)

var CdnStatuses = []string{CdnStatusAwaiting, CdnStatusApproved, CdnStatusDeclined}
