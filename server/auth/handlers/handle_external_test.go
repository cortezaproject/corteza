package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/markbates/goth"
	"github.com/stretchr/testify/require"
)

type (
	// credentialRows keeps the person's stored credentials in memory.
	credentialRows struct {
		rows types.CredentialSet
	}
)

func (c *credentialRows) List(_ context.Context, userID uint64) (types.CredentialSet, error) {
	return c.rows, nil
}

func (c *credentialRows) Create(_ context.Context, cred *types.Credential) (*types.Credential, error) {
	c.rows = append(c.rows, cred)
	return cred, nil
}

func (c *credentialRows) Update(_ context.Context, cred *types.Credential) (*types.Credential, error) {
	return cred, nil
}

func (c *credentialRows) Delete(context.Context, uint64, uint64) error {
	return nil
}

// externalCallbackPath answers as a provider's callback that accepted the
// person: the provider is the last part of the path.
const externalCallbackPath = "/auth/test/external/"

// mountExternalCallback mounts a callback past the provider's own handshake.
func (p *authPages) mountExternalCallback() {
	p.mux.Get(externalCallbackPath+"{provider}", func(w http.ResponseWriter, r *http.Request) {
		provider := r.URL.Path[len(externalCallbackPath):]
		p.h.handleSuccessfulExternalAuth(w, r, types.ExternalAuthUser{User: goth.User{Provider: provider, AccessToken: "provider token"}})
	})
}

// TL;DR: a sign-in through an identity provider asks for the same second
// factor a password sign-in asks for, whether it is enforced for everyone or
// switched on by the person.
func Test_externalSignInAsksForTheSecondFactor(t *testing.T) {
	policies := []struct {
		name   string
		policy func(*settings.Settings, *types.User)

		// where the sign-in sends the person, and where the profile then does
		first, then string

		// what the second-factor page offers, when it is the first stop
		action string

		emailCodes int
	}{
		{
			name: "emailed code enforced for everyone",
			policy: func(s *settings.Settings, _ *types.User) {
				s.MultiFactor.EmailOTP.Enforced = true
			},
			first:      GetLinks().Mfa,
			then:       GetLinks().Mfa,
			action:     "verifyEmailOtp",
			emailCodes: 1,
		},
		{
			name: "emailed code switched on by the person",
			policy: func(_ *settings.Settings, u *types.User) {
				u.Meta.SecurityPolicy.MFA.EnforcedEmailOTP = true
			},
			first:      GetLinks().Mfa,
			then:       GetLinks().Mfa,
			action:     "verifyEmailOtp",
			emailCodes: 1,
		},
		{
			name: "authenticator app enforced for everyone",
			policy: func(s *settings.Settings, _ *types.User) {
				s.MultiFactor.TOTP.Enforced = true
			},
			first: GetLinks().Profile,
			then:  GetLinks().MfaTotpNewSecret,
		},
		{
			name: "authenticator app switched on by the person",
			policy: func(_ *settings.Settings, u *types.User) {
				u.Meta.SecurityPolicy.MFA.EnforcedTOTP = true
			},
			first:  GetLinks().Mfa,
			then:   GetLinks().Mfa,
			action: "verifyTotp",
		},
	}

	providers := []struct {
		name, handle string
	}{
		{name: "SAML", handle: "saml"},
		{name: "OpenID Connect", handle: "test-idp"},
	}

	for _, provider := range providers {
		for _, pol := range policies {
			t.Run(provider.name+", "+pol.name, func(t *testing.T) {
				var (
					l = GetLinks()
					s = &settings.Settings{
						LocalEnabled: true,
						Providers: []settings.Provider{
							{Handle: "test-idp", Usage: []string{types.ExternalProviderUsageIdentity}},
						},
					}

					user = &types.User{ID: 1, Email: "mockuser@example.tld", Meta: &types.UserMeta{}}
				)

				s.MultiFactor.TOTP.Enabled = true
				s.MultiFactor.EmailOTP.Enabled = true
				pol.policy(s, user)

				p := newAuthPages(t, s, user)
				p.mountExternalCallback()

				p.sentTo(p.get(externalCallbackPath+provider.handle), pol.first, "the provider's sign-in")
				p.sentTo(p.get(l.Profile), pol.then, "the profile before the second factor")
				require.Equal(t, pol.emailCodes, p.emailCodes, "emailed codes")

				if pol.action != "" {
					p.drawn(p.get(l.Mfa), "the second-factor page", `value="`+pol.action+`"`)
				}
			})
		}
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
		p.mountExternalCallback()

		p.sentTo(p.get(externalCallbackPath+"saml"), l.Mfa, "the provider's sign-in")
		p.sentTo(p.post(l.Mfa, url.Values{"action": {"verifyTotp"}, "code": {"123456"}}), l.Profile, "the code")
		p.sentTo(p.get(l.Mfa), l.Profile, "the second-factor page once signed in")
	})

	t.Run("no second factor on, nothing is asked", func(t *testing.T) {
		var (
			l    = GetLinks()
			s    = &settings.Settings{LocalEnabled: true}
			user = &types.User{ID: 1, Email: "mockuser@example.tld", Meta: &types.UserMeta{}}
		)

		s.MultiFactor.TOTP.Enabled = true
		s.MultiFactor.EmailOTP.Enabled = true

		p := newAuthPages(t, s, user)
		p.mountExternalCallback()

		p.sentTo(p.get(externalCallbackPath+"saml"), l.Profile, "the provider's sign-in")
		p.sentTo(p.get(l.Mfa), l.Profile, "the second-factor page once signed in")
		require.Zero(t, p.emailCodes, "emailed codes")
	})
}

// TL;DR: a signed-in person who connects a provider used for its API is not
// asked for a second factor again and lands where a sign-in lands, with the
// provider's token kept.
func Test_externalAPIConnectionKeepsTheSession(t *testing.T) {
	var (
		l = GetLinks()
		s = &settings.Settings{
			LocalEnabled: true,
			Providers: []settings.Provider{
				{Handle: "test-api", Usage: []string{types.ExternalProviderUsageAPI}},
			},
		}

		user  = &types.User{ID: 1, Email: "mockuser@example.tld", Meta: &types.UserMeta{}}
		creds = &credentialRows{}
	)

	s.MultiFactor.EmailOTP.Enabled = true
	s.MultiFactor.EmailOTP.Enforced = true

	p := newAuthPages(t, s, user)
	p.h.CredentialsService = creds
	p.mountExternalCallback()

	p.sentTo(p.post(l.Login, url.Values{"email": {user.Email}, "password": {"a password"}}), l.Mfa, "the password step")
	p.sentTo(p.post(l.Mfa, url.Values{"action": {"verifyEmailOtp"}, "code": {"123456"}}), l.Profile, "the code")
	require.Equal(t, 1, p.emailCodes, "emailed codes at sign-in")

	p.sentTo(p.get(externalCallbackPath+"test-api"), l.Profile, "the provider's connection")
	p.sentTo(p.get(l.Mfa), l.Profile, "the second-factor page after the connection")
	require.Equal(t, 1, p.emailCodes, "emailed codes after the connection")

	require.Len(t, creds.rows, 1)
	require.Equal(t, "access-test-api", creds.rows[0].Kind)
	require.Equal(t, user.ID, creds.rows[0].OwnerID)
}

// externalSignIn completes a provider sign-in the way the callback does once
// the provider has answered, with the cookies kept between requests.
func (p *authPages) externalSignIn(cred types.ExternalAuthUser) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, GetLinks().External+"/"+cred.Provider+"/callback", nil)
	for _, c := range p.cookies {
		r.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	p.h.handleSuccessfulExternalAuth(rec, r, cred)

	for _, c := range rec.Result().Cookies() {
		p.cookies[c.Name] = c
	}

	return rec
}

// TL;DR: a first sign-in through a provider while sign-up is off ends on the
// sign-in page with the sign-up-disabled alert, through SAML and through any
// other provider alike.
func Test_externalSignupDisabledEndsOnSignIn(t *testing.T) {
	for _, provider := range []string{"saml", "google"} {
		t.Run(provider, func(t *testing.T) {
			var (
				l = GetLinks()
				s = &settings.Settings{ExternalEnabled: true, Providers: []settings.Provider{{Handle: "google"}}}
				p = newAuthPages(t, s, nil)
			)

			p.h.AuthService.(*authServiceMocked).external = func(context.Context, types.ExternalAuthUser) (*types.User, error) {
				return nil, service.AuthErrExternalSignupDisabledByConfig()
			}

			cred := types.ExternalAuthUser{User: goth.User{Provider: provider, UserID: "profile", Email: "fresh@signup-off.example.com"}}

			p.sentTo(p.externalSignIn(cred), l.Login, "the refused sign-in")
			p.drawn(p.get(l.Login), "the sign-in page", "signup.alerts.signup-disabled")
		})
	}
}
