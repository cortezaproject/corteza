package types

import (
	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/projectaccess"
)

type (
	ProjectFilter struct {
		ProjectID     []string      `json:"projectID"`
		RootProjectID uint64        `json:"rootProjectID,string,omitempty"`
		TenantID      uint64        `json:"tenantID,string,omitempty"`
		Handle        string        `json:"handle"`
		Status        ProjectStatus `json:"status"`
		Query         string        `json:"query"`

		// HeadsOnly returns one row per revision chain: the row no other row
		// points at via ParentRevisionID. See the rdbms f.Project override.
		HeadsOnly bool `json:"headsOnly"`

		// LiveOrHead returns one row per revision chain: its live (active)
		// row, or its head when no row of the chain is live.
		LiveOrHead bool `json:"liveOrHead"`

		// IncMembers and IncLastAction add each chain's members and when an
		// action was last logged on it to every listed project.
		IncMembers    bool `json:"incMembers,omitempty"`
		IncLastAction bool `json:"incLastAction,omitempty"`

		// IncViewer adds what the caller may do from each project's menu:
		// which delete applies and which sections they read.
		IncViewer bool `json:"incViewer,omitempty"`

		Deleted filter.State `json:"deleted"`
		// Archived is a shelf state, independent of the lifecycle Status: an
		// archived project keeps whatever status it had. Defaults to
		// StateExcluded, so a plain listing shows the working set.
		Archived filter.State `json:"archived"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		Check func(*Project) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

// RootProjectID returns the ID of the root project in the revision chain:
// ProjectID when set (revisions), otherwise the project's own ID (originals).
func (r Project) RootProjectID() uint64 {
	if r.ProjectID != 0 {
		return r.ProjectID
	}
	return r.ID
}

// Dict exposes who works on the project to the contextual project-member and
// project-builder roles (pkg/projectaccess).
func (r Project) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ID, map[string]interface{}{
		"ID":     r.ID,
		"handle": r.Handle,
		"status": r.Status,
	})
}

// ProjectRef is the version an action on this project is recorded against:
// the project row itself, since every version is its own row.
func (r Project) ProjectRef() uint64 { return r.ID }

// GdprRoles are the parts a project can play under the GDPR, as
// ProjectPrivacy.GdprRole stores them.
var GdprRoles = []string{"controller", "processor", "controller-processor", "joint-controller", "none"}

func IsGdprRole(v string) bool {
	for _, r := range GdprRoles {
		if r == v {
			return true
		}
	}
	return false
}
