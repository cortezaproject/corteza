package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectExternalFormFilter is the hand-written counterpart of the
	// filter.struct block in system/project_external_form.cue.
	ProjectExternalFormFilter struct {
		ProjectExternalFormID []uint64 `json:"projectExternalFormID"`
		TenantID              uint64   `json:"tenantID,string,omitempty"`
		ProjectID             uint64   `json:"projectID,string,omitempty"`
		Access                string   `json:"access,omitempty"`
		Query                 string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectExternalForm) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

// ExternalFormControls are the security controls an external form can have,
// in the order they are listed.
var ExternalFormControls = []ExternalControl{
	{"https", "all"},
	{"validate", "all"},
	{"nostore", "all"},
	{"csp", "all"},
	{"bot", ExternalAccessPublic},
	{"rate", ExternalAccessPublic},
	{"scope", ExternalAccessPublic},
	{"session", ExternalAccessSignIn},
}

// IsExternalFormControl reports whether key names an external form control.
func IsExternalFormControl(key string) bool { return isControl(ExternalFormControls, key) }

// RequiredControls are the controls the form's access requires.
func (f ProjectExternalForm) RequiredControls() []string {
	return requiredControls(ExternalFormControls, f.Access)
}

// Requirements are the form's four go-live requirements, given the auth
// client it links (nil when none, or when the link names no live client). A
// public form may submit through any client; a sign-in form needs one people
// sign in through.
func (f ProjectExternalForm) Requirements(client *AuthClient) []ProjectExternalRequirement {
	sec := ProjectExternalRequirement{Key: "sec", Missing: missingControls(f.RequiredControls(), f.Meta.Controls)}
	sec.Met = len(sec.Missing) == 0

	return []ProjectExternalRequirement{
		authRequirement(client, f.Access == ExternalAccessSignIn),
		sec,
		codeRequirement(f.Meta.Source),
		maintRequirement(f.Meta.Maintainer),
	}
}
