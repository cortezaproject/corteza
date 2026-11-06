package types

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A user who has closed nothing carries no onboarding at all; what they closed
// comes back as it was stored, through the meta column's JSON.
func TestUserMetaOnboarding(t *testing.T) {
	raw, err := json.Marshal(UserMeta{})
	require.NoError(t, err)
	require.NotContains(t, string(raw), "onboarding")

	at := time.Date(2026, 11, 6, 9, 0, 0, 0, time.UTC)
	in := UserMeta{Onboarding: &UserOnboarding{WizardClosedAt: &at, SignupDecidedAt: &at}}
	v, err := in.Value()
	require.NoError(t, err)

	var out UserMeta
	require.NoError(t, out.Scan(v))
	require.NotNil(t, out.Onboarding)
	require.True(t, out.Onboarding.WizardClosedAt.Equal(at))
	require.True(t, out.Onboarding.SignupDecidedAt.Equal(at))
	require.Nil(t, out.Onboarding.WelcomeDismissedAt)
	require.Nil(t, out.Onboarding.ChecklistHiddenAt)
}
