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

const (
	ExternalFormAccessPublic = "public"
	ExternalFormAccessSignIn = "signin"

	ExternalFormMaintainerAI     = "ai"
	ExternalFormMaintainerPerson = "person"
	ExternalFormMaintainerOrg    = "org"
)

// ExternalFormControls are the security controls an external form can have,
// in the order they are listed, each with the access it is required for:
// "all", or only public or only sign-in forms.
var ExternalFormControls = []struct{ Key, When string }{
	{"https", "all"},
	{"validate", "all"},
	{"nostore", "all"},
	{"csp", "all"},
	{"bot", ExternalFormAccessPublic},
	{"rate", ExternalFormAccessPublic},
	{"scope", ExternalFormAccessPublic},
	{"session", ExternalFormAccessSignIn},
}

type (
	// ProjectExternalFormRequirement is one of the four things a form needs
	// before it can go live, and whether it is met: an auth client it may use
	// ("auth"), every control its access requires ("sec"), its source
	// ("code") and a maintainer ("maint").
	ProjectExternalFormRequirement struct {
		Key string `json:"key"`
		Met bool   `json:"met"`
		// Why an unmet auth client is unmet: "missing", or "machine" for a
		// sign-in form on a client no person signs in through.
		Reason string `json:"reason,omitempty"`
		// The required controls not in place.
		Missing []string `json:"missing,omitempty"`
	}
)

// IsExternalFormControl reports whether key names an external form control.
func IsExternalFormControl(key string) bool {
	for _, c := range ExternalFormControls {
		if c.Key == key {
			return true
		}
	}
	return false
}

// RequiredControls are the controls the form's access requires.
func (f ProjectExternalForm) RequiredControls() []string {
	out := []string{}
	for _, c := range ExternalFormControls {
		if c.When == "all" || c.When == f.Access {
			out = append(out, c.Key)
		}
	}
	return out
}

// Requirements are the form's four go-live requirements, given the auth
// client it links (nil when none, or when the link names no live client).
func (f ProjectExternalForm) Requirements(client *AuthClient) []ProjectExternalFormRequirement {
	auth := ProjectExternalFormRequirement{Key: "auth", Met: true}
	switch {
	case client == nil:
		auth.Met, auth.Reason = false, "missing"
	case f.Access == ExternalFormAccessSignIn && client.ValidGrant != "authorization_code":
		auth.Met, auth.Reason = false, "machine"
	}

	held := map[string]bool{}
	for _, k := range f.Meta.Controls {
		held[k] = true
	}
	sec := ProjectExternalFormRequirement{Key: "sec"}
	for _, k := range f.RequiredControls() {
		if !held[k] {
			sec.Missing = append(sec.Missing, k)
		}
	}
	sec.Met = len(sec.Missing) == 0

	src := f.Meta.Source
	code := ProjectExternalFormRequirement{Key: "code", Met: src.Version != "" && src.Repo != "" && src.Ref != ""}

	m := f.Meta.Maintainer
	maint := ProjectExternalFormRequirement{Key: "maint"}
	switch m.Type {
	case ExternalFormMaintainerPerson:
		maint.Met = m.UserID != 0
	case ExternalFormMaintainerAI, ExternalFormMaintainerOrg:
		maint.Met = m.Name != ""
	}

	return []ProjectExternalFormRequirement{auth, sec, code, maint}
}
