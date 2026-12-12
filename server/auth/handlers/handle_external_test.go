package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/markbates/goth"
)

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
