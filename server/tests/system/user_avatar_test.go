package system

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

func avatarPNG(t *testing.T) []byte {
	buf := &bytes.Buffer{}
	if err := png.Encode(buf, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (h helper) setProfileAvatar(enabled bool) {
	was := service.CurrentSettings.Auth.Internal.ProfileAvatar.Enabled
	service.CurrentSettings.Auth.Internal.ProfileAvatar.Enabled = enabled
	h.t.Cleanup(func() { service.CurrentSettings.Auth.Internal.ProfileAvatar.Enabled = was })
}

func (h helper) uploadAvatar(userID uint64) {
	helpers.InitFileUpload(h.t, h.apiInit(), fmt.Sprintf("/users/%d/avatar", userID), nil, avatarPNG(h.t), "me.png", "image/png").
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func (h helper) avatarIDOf(userID uint64) uint64 {
	u, err := store.LookupUserByID(context.Background(), service.DefaultStore, userID)
	h.noError(err)
	return u.Meta.AvatarID
}

// The Profile avatar switch governs a person's own picture upload
func TestUserOwnAvatarUploadFollowsSwitch(t *testing.T) {
	t.Run("off refuses", func(t *testing.T) {
		h := newHelper(t)
		h.clearUsers()
		h.storeCurrentUser()
		h.setProfileAvatar(false)

		helpers.InitFileUpload(t, h.apiInit(), fmt.Sprintf("/users/%d/avatar", h.cUser.ID), nil, avatarPNG(t), "me.png", "image/png").
			Status(http.StatusOK).
			Assert(helpers.AssertError("user.errors.ownAvatarUploadDisabled")).
			End()

		h.a.Zero(h.avatarIDOf(h.cUser.ID))
	})

	t.Run("on stores it", func(t *testing.T) {
		h := newHelper(t)
		h.clearUsers()
		h.storeCurrentUser()
		h.setProfileAvatar(true)

		h.uploadAvatar(h.cUser.ID)

		h.a.NotZero(h.avatarIDOf(h.cUser.ID))
	})

	t.Run("off still lets a user editor set another user's picture", func(t *testing.T) {
		h := newHelper(t)
		h.clearUsers()
		other := h.createUserWithEmail(h.randEmail())
		helpers.AllowMe(h, types.UserRbacResource(0), "update")
		h.setProfileAvatar(false)

		h.uploadAvatar(other.ID)

		h.a.NotZero(h.avatarIDOf(other.ID))
	})
}
