package rest

import (
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestMakeAuthUserPayloadDisplaySettings(t *testing.T) {
	t.Run("carries the user's own theme, language and direction", func(t *testing.T) {
		p := makeAuthUserPayload(&types.User{Meta: &types.UserMeta{
			Theme:             "dark",
			PreferredLanguage: "sl",
			TextDirection:     "rtl",
		}})

		require.Equal(t, "dark", p.Theme)
		require.Equal(t, "sl", p.LanguageSetting)
		require.Equal(t, "rtl", p.TextDirection)
	})

	t.Run("leaves each empty when it is the system's", func(t *testing.T) {
		p := makeAuthUserPayload(&types.User{Meta: &types.UserMeta{}})

		require.Empty(t, p.Theme)
		require.Empty(t, p.LanguageSetting)
		require.Empty(t, p.TextDirection)
	})
}

func TestMakeAuthUserPayloadRoles(t *testing.T) {
	t.Cleanup(func() { auth.SetSystemRoles(nil) })
	auth.SetSystemRoles(types.RoleSet{{ID: 7, Handle: auth.AuthenticatedRoleHandle}})

	user := &types.User{}
	user.SetRoles(2)

	require.Equal(t, []string{"2", "7"}, makeAuthUserPayload(user).Roles)
}
