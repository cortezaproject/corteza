package service

import (
	"testing"
	"time"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A self-save from the topbar or the app list sends only the meta the session
// carries; the onboarding moments stored before it stay.
func TestKeepOnboarding(t *testing.T) {
	var (
		earlier = time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
		now     = time.Date(2026, 11, 6, 9, 0, 0, 0, time.UTC)
	)

	t.Run("an update without onboarding keeps the stored moments", func(t *testing.T) {
		upd := &types.UserMeta{Theme: "dark"}
		keepOnboarding(upd, &types.UserMeta{Onboarding: &types.UserOnboarding{WizardClosedAt: &earlier}})

		require.NotNil(t, upd.Onboarding)
		require.Equal(t, &earlier, upd.Onboarding.WizardClosedAt)
		require.Equal(t, "dark", upd.Theme)
	})

	t.Run("an update adds a moment and keeps the ones it left out", func(t *testing.T) {
		upd := &types.UserMeta{Onboarding: &types.UserOnboarding{WelcomeDismissedAt: &now}}
		keepOnboarding(upd, &types.UserMeta{Onboarding: &types.UserOnboarding{WizardClosedAt: &earlier}})

		require.Equal(t, &now, upd.Onboarding.WelcomeDismissedAt)
		require.Equal(t, &earlier, upd.Onboarding.WizardClosedAt)
	})

	t.Run("bringing the checklist back keeps the time it was hidden", func(t *testing.T) {
		upd := &types.UserMeta{Onboarding: &types.UserOnboarding{ChecklistShownAt: &now}}
		keepOnboarding(upd, &types.UserMeta{Onboarding: &types.UserOnboarding{ChecklistHiddenAt: &earlier}})

		require.Equal(t, &now, upd.Onboarding.ChecklistShownAt)
		require.Equal(t, &earlier, upd.Onboarding.ChecklistHiddenAt)
	})

	t.Run("nothing stored leaves the update as sent", func(t *testing.T) {
		upd := &types.UserMeta{}
		keepOnboarding(upd, nil)
		require.Nil(t, upd.Onboarding)

		keepOnboarding(upd, &types.UserMeta{})
		require.Nil(t, upd.Onboarding)
	})
}
