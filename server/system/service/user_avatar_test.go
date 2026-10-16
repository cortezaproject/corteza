package service

import (
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// An update carries whatever meta the client sends; the avatar picture in it is
// the stored one, so an update can neither drop nor swap it.
func TestKeepAvatar(t *testing.T) {
	t.Run("an update without the avatar keeps the stored picture", func(t *testing.T) {
		upd := &types.UserMeta{AvatarColor: "#fff"}
		keepAvatar(upd, &types.UserMeta{AvatarID: 42, AvatarKind: types.AttachmentKindAvatar})

		require.Equal(t, uint64(42), upd.AvatarID)
		require.Equal(t, types.AttachmentKindAvatar, upd.AvatarKind)
		require.Equal(t, "#fff", upd.AvatarColor)
	})

	t.Run("an update naming another attachment keeps the stored picture", func(t *testing.T) {
		upd := &types.UserMeta{AvatarID: 7, AvatarKind: types.AttachmentKindAvatar}
		keepAvatar(upd, &types.UserMeta{})

		require.Zero(t, upd.AvatarID)
		require.Empty(t, upd.AvatarKind)
	})

	t.Run("a user stored without meta has no picture", func(t *testing.T) {
		upd := &types.UserMeta{AvatarID: 7, AvatarKind: types.AttachmentKindAvatar}
		keepAvatar(upd, nil)

		require.Zero(t, upd.AvatarID)
		require.Empty(t, upd.AvatarKind)
	})
}
