package auth

import (
	"strconv"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/jwt"
	"github.com/stretchr/testify/require"
)

func tokenFor(t *testing.T, userID uint64, issued time.Time, roles ...string) jwt.Token {
	t.Helper()
	tkn := jwt.New()
	require.NoError(t, tkn.Set(jwt.SubjectKey, strconv.FormatUint(userID, 10)))
	require.NoError(t, tkn.Set(jwt.IssuedAtKey, issued.Unix()))
	require.NoError(t, tkn.Set("roles", roles))
	return tkn
}

// A role taken away stops working on tokens issued before; one issued after,
// which carries it only if a sign-in provider forces it, keeps it; holding the
// role again restores it
func TestRoleRevocation(t *testing.T) {
	const user = 7001
	t.Cleanup(func() { RestoreRole(user, 2) })

	before := time.Now().Add(-time.Minute)
	old := tokenFor(t, user, before, "1", "2")
	require.ElementsMatch(t, []uint64{1, 2}, IdentityFromToken(old).Roles())

	RevokeRole(user, 2)
	require.ElementsMatch(t, []uint64{1}, IdentityFromToken(old).Roles(), "removed before the next request")

	later := tokenFor(t, user, time.Now().Add(time.Minute), "1", "2")
	require.ElementsMatch(t, []uint64{1, 2}, IdentityFromToken(later).Roles(), "issued after the removal")

	other := tokenFor(t, user, before, "1", "2")
	require.NoError(t, other.Set(jwt.SubjectKey, "7002"))
	require.ElementsMatch(t, []uint64{1, 2}, IdentityFromToken(other).Roles(), "another person keeps it")

	RestoreRole(user, 2)
	require.ElementsMatch(t, []uint64{1, 2}, IdentityFromToken(old).Roles())
}
