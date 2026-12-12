package handlers

import (
	"net/url"
	"testing"

	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/system/types"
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
		p.sentTo(p.get(l.AcceptInvite+"?token=an-invite-token"), l.Login, "GET "+l.AcceptInvite)
	})
}

// TL;DR: an invitation link sets a password, so while password sign-in is off
// the invitation pages answer like the other password-only pages, even to a
// session that is already under way.
func Test_acceptInviteNeedsPasswordSignIn(t *testing.T) {
	var (
		l    = GetLinks()
		s    = &settings.Settings{LocalEnabled: true}
		user = &types.User{ID: 1, Email: "mockuser@example.tld", Meta: &types.UserMeta{}}
	)

	s.MultiFactor.TOTP.Enabled = true
	user.Meta.SecurityPolicy.MFA.EnforcedTOTP = true

	p := newAuthPages(t, s, user)
	p.sentTo(p.post(l.Login, url.Values{"email": {user.Email}, "password": {"a password"}}), l.Mfa, "the password step")

	s.LocalEnabled = false

	p.sentTo(p.get(l.AcceptInvite+"?token=an-invite-token"), l.Profile, "GET "+l.AcceptInvite)
	p.sentTo(p.post(l.AcceptInvite, url.Values{"password": {"a password"}}), l.Profile, "POST "+l.AcceptInvite)
}
