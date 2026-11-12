package types

import (
	"regexp"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	ConfiguredConnectionFilter struct {
		ConnectionID uint64   `json:"connectionID,string"`
		ProjectID    uint64   `json:"projectID,string"`
		Status       []string `json:"status"`
		Query        string   `json:"query"`

		Deleted filter.State `json:"deleted"`

		LabeledIDs []uint64 `json:"-"`

		Check func(*ConfiguredConnection) (bool, error) `json:"-"`

		filter.Paging
		filter.Sorting
	}
)

// credentialPlaceholder is a {{name}} placeholder in a connection template.
var credentialPlaceholder = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)

// maskedCredential stands in for a credential's value in the action log.
const maskedCredential = "********"

// CredentialParams names the params that hold a credential: every placeholder
// a sign-in method of its connector takes, and any param declared a password
// or secret.
func (r ConfiguredConnection) CredentialParams() map[string]bool {
	out := make(map[string]bool)

	secretType := func(t string) bool {
		t = strings.ToLower(t)
		return t == "password" || t == "secret"
	}

	svc := r.Connection.Service
	for _, a := range append([]ConnectionAuth{svc.Auth}, svc.AuthOptions...) {
		for _, tpl := range a.Params {
			for _, m := range credentialPlaceholder.FindAllStringSubmatch(tpl.Value, -1) {
				out[m[1]] = true
			}
		}
	}

	for _, p := range svc.Params {
		if secretType(p.Type) {
			out[p.Name] = true
		}
	}

	for _, p := range r.Connection.DerivedParams {
		if secretType(p.Type) {
			out[p.Name] = true
		}
	}

	return out
}

// WithCredentialsMasked is a copy whose credential params carry no value, and
// the names of those that had one.
func (r ConfiguredConnection) WithCredentialsMasked() (*ConfiguredConnection, []string) {
	return r.withCredentials("")
}

func (r ConfiguredConnection) withCredentials(mask string) (*ConfiguredConnection, []string) {
	dup := r.Clone()
	creds := r.CredentialParams()

	var masked []string
	dup.Config.Params = make([]ConfiguredConnectionParam, len(r.Config.Params))
	for i, p := range r.Config.Params {
		if creds[p.Name] && p.Value != "" {
			p.Value = mask
			masked = append(masked, p.Name)
		}
		dup.Config.Params[i] = p
	}

	return dup, masked
}

// KeepUnsentCredentials gives each credential param sent blank, or not sent
// at all, the value it has in stored, so a credential the reader never saw
// survives a save.
func (r *ConfiguredConnection) KeepUnsentCredentials(stored []ConfiguredConnectionParam) {
	creds := r.CredentialParams()

	sent := make(map[string]int, len(r.Config.Params))
	for i, p := range r.Config.Params {
		sent[p.Name] = i
	}

	for _, s := range stored {
		if !creds[s.Name] || s.Value == "" {
			continue
		}
		if i, ok := sent[s.Name]; !ok {
			r.Config.Params = append(r.Config.Params, s)
		} else if r.Config.Params[i].Value == "" {
			r.Config.Params[i].Value = s.Value
		}
	}
}

// DiffState is the connection as the action log keeps it: credentials masked.
func (r ConfiguredConnection) DiffState() any {
	type plain ConfiguredConnection
	dup, _ := r.withCredentials(maskedCredential)
	return (*plain)(dup)
}
