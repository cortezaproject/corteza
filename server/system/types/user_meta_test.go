package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserMetaKeepUnsent(t *testing.T) {
	stored := &UserMeta{Theme: "light", AvatarColor: "#123456", MentionEmailsOff: true, PreferredLanguage: "de", TextDirection: "rtl"}
	stored.SecurityPolicy.MFA.EnforcedTOTP = true

	t.Run("a decoded request keeps what it left out", func(t *testing.T) {
		upd := &UserMeta{}
		require.NoError(t, json.Unmarshal([]byte(`{"theme":"dark","mentionEmailsOff":false}`), upd))
		upd.KeepUnsent(stored)

		require.Equal(t, "dark", upd.Theme)
		require.False(t, upd.MentionEmailsOff)
		require.Equal(t, "#123456", upd.AvatarColor)
		require.Equal(t, "de", upd.PreferredLanguage)
		require.Equal(t, "rtl", upd.TextDirection)
		require.True(t, upd.SecurityPolicy.MFA.EnforcedTOTP)
	})

	t.Run("a sent empty setting goes back to the system's", func(t *testing.T) {
		upd := &UserMeta{}
		require.NoError(t, json.Unmarshal([]byte(`{"textDirection":"","preferredLanguage":"","theme":""}`), upd))
		upd.KeepUnsent(stored)

		require.Empty(t, upd.TextDirection)
		require.Empty(t, upd.PreferredLanguage)
		require.Empty(t, upd.Theme)
	})

	t.Run("meta built in code is applied whole", func(t *testing.T) {
		upd := &UserMeta{Theme: "dark"}
		upd.KeepUnsent(stored)
		require.Empty(t, upd.AvatarColor)
		require.False(t, upd.SecurityPolicy.MFA.EnforcedTOTP)
	})

	t.Run("meta read from the database carries no request keys", func(t *testing.T) {
		read := &UserMeta{}
		require.NoError(t, read.Scan([]byte(`{"theme":"dark"}`)))
		require.Equal(t, &UserMeta{Theme: "dark"}, read)
	})
}
