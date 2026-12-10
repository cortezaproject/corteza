package handlers

import (
	"net/url"
	"testing"

	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a person whose password was accepted and whose second factor is
// still due gets every page that session can open drawn in full, in their own
// text direction, and the code they then post signs them in.
func Test_waitingSessionPagesAreDrawn(t *testing.T) {
	people := []struct {
		name   string
		policy func(*types.User)
		action string
	}{
		{
			name:   "authenticator app",
			policy: func(u *types.User) { u.Meta.SecurityPolicy.MFA.EnforcedTOTP = true },
			action: "verifyTotp",
		},
		{
			name:   "emailed code",
			policy: func(u *types.User) { u.Meta.SecurityPolicy.MFA.EnforcedEmailOTP = true },
			action: "verifyEmailOtp",
		},
	}

	for _, person := range people {
		t.Run(person.name, func(t *testing.T) {
			var (
				l = GetLinks()
				s = &settings.Settings{LocalEnabled: true, PasswordResetEnabled: true}

				user = &types.User{ID: 1, Email: "mockuser@example.tld", Meta: &types.UserMeta{TextDirection: "rtl"}}
			)

			s.MultiFactor.TOTP.Enabled = true
			s.MultiFactor.EmailOTP.Enabled = true
			person.policy(user)

			p := newAuthPages(t, s, user)

			p.sentTo(p.post(l.Login, url.Values{"email": {user.Email}, "password": {"a password"}}), l.Mfa, "the password step")

			p.drawn(p.get(l.Mfa), "the second-factor page", `dir="rtl"`, `value="`+person.action+`"`)
			p.drawn(p.get(l.MfaTotpNewSecret), "the authenticator setup page", `dir="rtl"`, `action="`+l.MfaTotpNewSecret+`"`)
			p.drawn(p.get(l.ResetPassword), "the new password page", `dir="rtl"`, `value="`+user.Email+`"`)

			require.Zero(t, p.refusedReads, "a waiting session's page is not a refused read of the person")
		})
	}

	t.Run("the code from the page signs the person in", func(t *testing.T) {
		var (
			l    = GetLinks()
			s    = &settings.Settings{LocalEnabled: true}
			user = &types.User{ID: 1, Email: "mockuser@example.tld", Meta: &types.UserMeta{}}
		)

		s.MultiFactor.TOTP.Enabled = true
		user.Meta.SecurityPolicy.MFA.EnforcedTOTP = true

		p := newAuthPages(t, s, user)

		p.sentTo(p.post(l.Login, url.Values{"email": {user.Email}, "password": {"a password"}}), l.Mfa, "the password step")
		p.drawn(p.get(l.Mfa), "the second-factor page", `value="verifyTotp"`)
		p.sentTo(p.post(l.Mfa, url.Values{"action": {"verifyTotp"}, "code": {"123456"}}), l.Profile, "the code")
		p.sentTo(p.get(l.Mfa), l.Profile, "the second-factor page once signed in")
	})
}
