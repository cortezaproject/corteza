package rbac

import "strings"

// General permission stuff, types, constants

type (
	Access int

	// CheckAccessFunc function.
	CheckAccessFunc func() Access
)

const (
	// Allow - Operation over a resource is allowed
	Allow Access = 1

	// Deny - Operation over a resource is denied
	Deny Access = 0

	// Inherit - Operation over a resource is not defined, inherit
	Inherit Access = -1
)

func (a Access) String() string {
	switch a {
	case Allow:
		return "allow"
	case Deny:
		return "deny"
	default:
		return "inherit"
	}
}

// UnmarshalJSON reads "allow" or "deny" with or without its quotes; a field
// tagged `,string` hands it over unquoted
func (a *Access) UnmarshalJSON(data []byte) error {
	switch strings.Trim(string(data), `"`) {
	case "allow":
		*a = Allow
	case "deny":
		*a = Deny
	default:
		*a = Inherit
	}
	return nil
}

func (a Access) MarshalJSON() ([]byte, error) {
	return []byte(`"` + a.String() + `"`), nil
}

func Allowed() Access {
	return Allow
}

func Denied() Access {
	return Deny
}
