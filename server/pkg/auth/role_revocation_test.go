package auth

import (
	"context"
	"testing"

	"github.com/lestrrat-go/jwx/jwt"
	"github.com/stretchr/testify/require"
)

// A stored token's data records a removed role beside what the OAuth library
// keeps there, and forgets it once the role is given back
func TestSetRoleRevoked(t *testing.T) {
	data := []byte(`{"ClientID":"7","Scope":"api"}`)

	data, changed := SetRoleRevoked(data, 2, true)
	require.True(t, changed)
	require.JSONEq(t, `{"ClientID":"7","Scope":"api","rbacRevokedRoles":["2"]}`, string(data))
	require.Equal(t, []uint64{2}, RevokedRoles(data))

	_, changed = SetRoleRevoked(data, 2, true)
	require.False(t, changed, "already recorded")

	data, changed = SetRoleRevoked(data, 2, false)
	require.True(t, changed)
	require.JSONEq(t, `{"ClientID":"7","Scope":"api"}`, string(data))

	data, changed = SetRoleRevoked(nil, 3, true)
	require.True(t, changed)
	require.Equal(t, []uint64{3}, RevokedRoles(data))
}

// A validated token leaves out the roles its stored record says were taken
// away, whatever the bearer sent in its place
func TestValidateDropsRevokedRoles(t *testing.T) {
	var revoked []uint64
	ti, err := NewTokenIssuer(WithLookup(func(context.Context, string) ([]uint64, error) { return revoked, nil }))
	require.NoError(t, err)

	tkn := jwt.New()
	require.NoError(t, tkn.Set(jwt.SubjectKey, "7001"))
	require.NoError(t, tkn.Set("roles", []string{"1", "2"}))
	require.NoError(t, tkn.Set(revokedRolesClaim, []string{"1"}))

	require.NoError(t, ti.Validate(context.Background(), tkn))
	require.ElementsMatch(t, []uint64{1, 2}, IdentityFromToken(tkn).Roles(), "the bearer's claim is replaced")

	revoked = []uint64{2}
	require.NoError(t, ti.Validate(context.Background(), tkn))
	require.ElementsMatch(t, []uint64{1}, IdentityFromToken(tkn).Roles())
}
