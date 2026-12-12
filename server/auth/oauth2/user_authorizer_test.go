package oauth2

import (
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/stretchr/testify/require"
)

// A serialised user ID carries the user, the roles and the identity provider
// the user signed in through, and one written without a provider still parses
func Test_UserIDSerializer(t *testing.T) {
	tcc := []struct {
		name     string
		sub      string
		userID   uint64
		roles    []uint64
		provider string
	}{
		{"password sign-in", UserIDSerializer(1, "", 2, 3), 1, []uint64{2, 3}, ""},
		{"standard provider", UserIDSerializer(1, "github", 2), 1, []uint64{2}, "github"},
		{"OIDC provider", UserIDSerializer(1, "openid-connect.corp sso", 2, 3), 1, []uint64{2, 3}, "openid-connect.corp sso"},
		{"SAML, no roles", UserIDSerializer(1, "saml"), 1, []uint64{}, "saml"},
		{"written before providers were named", "1 2 3", 1, []uint64{2, 3}, ""},
	}

	for _, tc := range tcc {
		t.Run(tc.name, func(t *testing.T) {
			userID, roles := auth.ExtractFromSubClaim(tc.sub)
			require.Equal(t, tc.userID, userID)
			require.Equal(t, tc.roles, roles)
			require.Equal(t, tc.provider, auth.ExtractProviderFromSubClaim(tc.sub))
		})
	}
}
