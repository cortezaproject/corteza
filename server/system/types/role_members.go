package types

type (
	RoleMember struct {
		RoleID   uint64
		Resource string
	}

	RoleMemberFilter struct {
		RoleID   uint64
		RoleIDs  []uint64
		Resource string
		Limit    uint
	}

	// RoleMemberCount is how many live users and user groups hold a role
	// directly.
	RoleMemberCount struct {
		Users  uint `json:"users"`
		Groups uint `json:"groups"`
	}
)
