package types

import (
	"net/url"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	DalConnectionFilter struct {
		DalConnectionID []string `json:"connectionID"`
		Handle          string   `json:"handle"`
		Type            string   `json:"type"`
		Query           string   `json:"query"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*DalConnection) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Paging
		filter.Sorting
	}
)

var (
	// Used to identify the primary DAL connection instead of an extra flag
	DalPrimaryConnectionResourceType = "corteza::system:primary-dal-connection"
	DalPrimaryConnectionHandle       = "primary-database"
)

func (c DalConnection) HasIssues() bool {
	return len(c.Issues) > 0
}

// DiffState is the connection as the action log keeps it: the DSN's password
// masked.
func (r DalConnection) DiffState() any {
	type plain DalConnection
	dup := r.Clone()
	if dup.Config.DAL != nil {
		if dsn, ok := dup.Config.DAL.Params["dsn"].(string); ok {
			dup.Config.DAL.Params["dsn"] = maskDSN(dsn)
		}
	}
	return (*plain)(dup)
}

// maskDSN hides the password of a URL-shaped DSN and the whole of any other
// DSN that could carry a credential.
func maskDSN(dsn string) string {
	if dsn == "" {
		return dsn
	}

	u, err := url.Parse(dsn)
	switch {
	case err != nil:
		return maskedCredential
	case strings.Contains(strings.ToLower(u.RawQuery), "password"):
		return maskedCredential
	case u.User != nil:
		if _, set := u.User.Password(); !set {
			return dsn
		}
		return u.Redacted()
	case strings.Contains(dsn, "@"):
		return maskedCredential
	}
	return dsn
}
