package handlers

import (
	"net/url"
	"testing"

	"github.com/crusttech/human/server/auth/settings"
)

// TL;DR: a caller with no session is sent to sign-in by every route that
// acts on the session's person.
func Test_noSessionGoesToSignIn(t *testing.T) {
	var (
		l    = GetLinks()
		code = url.Values{"action": {"verifyTotp"}, "code": {"123456"}}
		pass = url.Values{"password": {"a password"}}
	)

	t.Run("second factor, invitation and first password", func(t *testing.T) {
		s := &settings.Settings{LocalEnabled: true, PasswordCreateEnabled: true}
		s.MultiFactor.TOTP.Enabled = true

		p := newAuthPages(t, s, nil)

		p.sentTo(p.get(l.Mfa), l.Login, "GET "+l.Mfa)
		p.sentTo(p.post(l.Mfa, code), l.Login, "POST "+l.Mfa)
		p.sentTo(p.post(l.Mfa, url.Values{}), l.Login, "POST "+l.Mfa+" with no action")
		p.sentTo(p.post(l.AcceptInvite, pass), l.Login, "POST "+l.AcceptInvite)
		p.sentTo(p.post(l.CreatePassword, pass), l.Login, "POST "+l.CreatePassword)
	})

	t.Run("password sign-in switched off", func(t *testing.T) {
		p := newAuthPages(t, &settings.Settings{}, nil)

		p.sentTo(p.post(l.Login, url.Values{"email": {"mockuser@example.tld"}, "password": {"a password"}}), l.Login, "POST "+l.Login)
		p.sentTo(p.get(l.ChangePassword), l.Login, "GET "+l.ChangePassword)
	})
}
