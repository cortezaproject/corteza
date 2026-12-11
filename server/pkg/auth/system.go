package auth

import (
	"reflect"

	"github.com/crusttech/human/server/system/types"
)

const (
	ProvisionUserHandle  = "human-provisioner"
	ServiceUserHandle    = "human-service"
	FederationUserHandle = "human-federation"

	BypassRoleHandle        = "super-admin"
	AuthenticatedRoleHandle = "authenticated"
	AnonymousRoleHandle     = "anonymous"
)

var (
	provisionUser  *types.User
	serviceUser    *types.User
	federationUser *types.User

	authenticatedRoles []*types.Role
	anonymousRoles     []*types.Role
	bypassRoles        []*types.Role
)

// SetSystemUsers takes list of users and sets/updates appropriate
// provision, service & fed users
//
// These are then accessed via special *User() fn.
func SetSystemUsers(uu types.UserSet, rr types.RoleSet) {
	bpr := rr.FindByHandle(BypassRoleHandle)

	for _, u := range uu {
		switch u.Handle {
		case ProvisionUserHandle:
			provisionUser = u.Clone()
			provisionUser.SetRoles(bpr.ID)
		case ServiceUserHandle:
			serviceUser = u.Clone()
			serviceUser.SetRoles(bpr.ID)
		case FederationUserHandle:
			federationUser = u.Clone()
			federationUser.SetRoles(bpr.ID)
		}
	}
}

// SetSystemRoles replaces the bypass, authenticated and anonymous roles with
// the ones in rr
func SetSystemRoles(rr types.RoleSet) {
	bypassRoles, authenticatedRoles, anonymousRoles = nil, nil, nil
	for _, r := range rr {
		switch r.Handle {
		case BypassRoleHandle:
			bypassRoles = append(bypassRoles, r.Clone())
		case AuthenticatedRoleHandle:
			authenticatedRoles = append(authenticatedRoles, r.Clone())
		case AnonymousRoleHandle:
			anonymousRoles = append(anonymousRoles, r.Clone())
		}
	}
}

// BypassRoles returns all bypass Roles
func BypassRoles() types.RoleSet {
	return bypassRoles
}

// AuthenticatedRoles returns all authenticated Roles
func AuthenticatedRoles() types.RoleSet {
	return authenticatedRoles
}

// WithAuthenticatedRoles returns the roles a signed-in user holds: the given
// ones plus the authenticated roles, each once
func WithAuthenticatedRoles(rr ...uint64) []uint64 {
	all := append(append([]uint64{}, rr...), AuthenticatedRoles().IDs()...)
	out := make([]uint64, 0, len(all))
	seen := make(map[uint64]bool, len(all))
	for _, r := range all {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}

	return out
}

// AnonymousRoles returns all anonymous Roles
func AnonymousRoles() types.RoleSet {
	return anonymousRoles
}

// ProvisionUser returns clone of system provision user
func ProvisionUser() *types.User {
	return provisionUser.Clone()
}

// ServiceUser returns clone of system service user
func ServiceUser() *types.User {
	return serviceUser.Clone()
}

// FederationUser returns clone of system federation user
func FederationUser() *types.User {
	return federationUser.Clone()
}

// IsSystemUser reports whether i is the provision, service or federation user:
// the system acting with the bypass role, nobody who signed in
func IsSystemUser(i Identifiable) bool {
	if i == nil {
		return false
	}
	if v := reflect.ValueOf(i); v.Kind() == reflect.Ptr && v.IsNil() {
		return false
	}

	for _, u := range []*types.User{provisionUser, serviceUser, federationUser} {
		if u != nil && u.ID != 0 && u.ID == i.Identity() {
			return true
		}
	}

	return false
}
