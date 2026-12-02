package auth

import (
	"encoding/json"
	"strconv"

	"github.com/crusttech/human/server/pkg/payload"
	"github.com/lestrrat-go/jwx/jwt"
	"github.com/spf13/cast"
)

const (
	// revokedRolesClaim carries, on a validated token, the roles its holder
	// was removed from after it was issued
	revokedRolesClaim = "revokedRoles"

	// revokedRolesKey is where a stored token's data records them
	revokedRolesKey = "rbacRevokedRoles"
)

// RevokedRoles reads the roles a stored token's data says were taken away
func RevokedRoles(data []byte) []uint64 {
	var m struct {
		Roles []string `json:"rbacRevokedRoles"`
	}
	if len(data) == 0 || json.Unmarshal(data, &m) != nil {
		return nil
	}

	return payload.ParseUint64s(m.Roles)
}

// SetRoleRevoked records in a stored token's data that its holder no longer
// holds the role (revoked) or holds it again; the rest of the data is kept as
// it was. It reports whether anything changed.
func SetRoleRevoked(data []byte, roleID uint64, revoked bool) ([]byte, bool) {
	m := map[string]json.RawMessage{}
	if len(data) > 0 && string(data) != "null" {
		if err := json.Unmarshal(data, &m); err != nil {
			return data, false
		}
	}

	var (
		had = RevokedRoles(data)
		out = make([]string, 0, len(had)+1)
		was bool
	)
	for _, r := range had {
		if r == roleID {
			was = true
			if !revoked {
				continue
			}
		}
		out = append(out, strconv.FormatUint(r, 10))
	}
	if was == revoked {
		return data, false
	}
	if revoked {
		out = append(out, strconv.FormatUint(roleID, 10))
	}

	if len(out) == 0 {
		delete(m, revokedRolesKey)
	} else {
		m[revokedRolesKey], _ = json.Marshal(out)
	}

	b, err := json.Marshal(m)
	if err != nil {
		return data, false
	}
	return b, true
}

// heldRoles drops from a token's roles those its stored record says were
// taken away
func heldRoles(roles []uint64, token jwt.Token) []uint64 {
	v, ok := token.Get(revokedRolesClaim)
	if !ok {
		return roles
	}

	gone := map[uint64]bool{}
	for _, r := range payload.ParseUint64s(cast.ToStringSlice(v)) {
		gone[r] = true
	}
	if len(gone) == 0 {
		return roles
	}

	out := make([]uint64, 0, len(roles))
	for _, r := range roles {
		if !gone[r] {
			out = append(out, r)
		}
	}
	return out
}
