package system

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/rest"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/go-chi/chi/v5"
	"github.com/lestrrat-go/jwx/jwt"
	"github.com/steinfletcher/apitest"
)

type impersonateResponse struct {
	Response struct {
		JWT          string `json:"jwt"`
		ExpiresIn    int    `json:"expiresIn"`
		Impersonator string `json:"impersonatorID"`
	} `json:"response"`
}

// impersonate starts impersonating a fresh user that holds the helper's role,
// so whatever the test allows the helper is allowed to the impersonated user too
func (h helper) impersonate(t *testing.T) (*types.User, []byte) {
	target := h.createUserWithEmail(h.randEmail())
	if _, err := store.LookupRoleByID(context.Background(), service.DefaultStore, h.roleID); err != nil {
		h.createRole(&types.Role{ID: h.roleID, Handle: "impersonate_" + rs()})
	}
	h.createRoleMember(target.ID, h.roleID)
	helpers.AllowMe(h, types.UserRbacResource(target.ID), "impersonate")

	var res impersonateResponse
	h.apiAs(h.token).
		Post("/auth/impersonate").
		JSON(fmt.Sprintf(`{"userID": "%d"}`, target.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&res)

	return target, []byte(res.Response.JWT)
}

func (h helper) apiAs(token []byte) *apitest.APITest {
	InitTestApp()
	return apitest.New().Handler(r).Intercept(func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+string(token))
		req.Header.Set("Accept", "application/json")
	})
}

func TestAuthImpersonateToken(t *testing.T) {
	h := newHelper(t)
	target, signed := h.impersonate(t)

	token, err := jwt.Parse(signed)
	h.a.NoError(err)
	h.a.Equal(strconv.FormatUint(target.ID, 10), token.Subject())

	act, _ := token.Get("act")
	h.a.Equal(map[string]interface{}{"sub": strconv.FormatUint(h.cUser.ID, 10)}, act)

	at, err := store.LookupAuthOa2tokenByAccess(context.Background(), service.DefaultStore, token.JwtID())
	h.a.NoError(err)
	h.a.WithinDuration(time.Now().Add(time.Hour), at.ExpiresAt, time.Minute)
}

func TestAuthImpersonateRecordsImpersonator(t *testing.T) {
	h := newHelper(t)
	target, signed := h.impersonate(t)

	h.apiAs(signed).
		Post("/auth/impersonate/end").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	// what the impersonated session did is the target's, done by the impersonator
	aa, _, err := store.SearchActionlogs(context.Background(), service.DefaultStore, actionlog.Filter{
		ActorID: []string{strconv.FormatUint(target.ID, 10)},
		Action:  "impersonateEnd",
	})
	h.a.NoError(err)
	h.a.Len(aa, 1)
	h.a.Equal(strconv.FormatUint(h.cUser.ID, 10), aa[0].Meta[actionlog.MetaImpersonatorID])

	// the start of the impersonation names whom
	aa, _, err = store.SearchActionlogs(context.Background(), service.DefaultStore, actionlog.Filter{
		ActorID: []string{strconv.FormatUint(h.cUser.ID, 10)},
		Action:  "impersonate",
	})
	h.a.NoError(err)
	h.a.Len(aa, 1)
	h.a.Equal(strconv.FormatUint(target.ID, 10), aa[0].Meta["user.ID"])
}

func TestAuthImpersonateRefused(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "impersonate")

	now := time.Now()
	cases := map[string]struct {
		user *types.User
		err  string
	}{
		"self":      {h.cUser, "auth.errors.notAllowedToImpersonate"},
		"suspended": {&types.User{SuspendedAt: &now}, "auth.errors.notAllowedToImpersonateInactive"},
		"deleted":   {&types.User{DeletedAt: &now}, "auth.errors.notAllowedToImpersonateInactive"},
		"system":    {&types.User{Kind: types.SystemUser}, "auth.errors.notAllowedToImpersonateInactive"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			c.user.Email = h.randEmail()
			if c.user.ID == 0 || c.user == h.cUser {
				h.createUser(c.user)
			}

			h.apiAs(h.token).
				Post("/auth/impersonate").
				JSON(fmt.Sprintf(`{"userID": "%d"}`, c.user.ID)).
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertError(c.err)).
				End()
		})
	}
}

// The routes mounted as the API server mounts them: the token is verified on
// every route and checked only where a group asks for it
func mountedAsServed() http.Handler {
	InitTestApp()
	served := chi.NewRouter()
	served.Use(auth.HttpTokenVerifier)
	served.Group(rest.MountRoutes())
	return served
}

// Only a live token with the api scope starts impersonating; an expired one
// carries no identity and no roles
func TestAuthImpersonateNeedsLiveApiToken(t *testing.T) {
	h := newHelper(t)
	target := h.createUserWithEmail(h.randEmail())
	if _, err := store.LookupRoleByID(context.Background(), service.DefaultStore, h.roleID); err != nil {
		h.createRole(&types.Role{ID: h.roleID, Handle: "impersonate_" + rs()})
	}
	h.createRoleMember(target.ID, h.roleID)
	helpers.AllowMe(h, types.UserRbacResource(target.ID), "impersonate")

	issue := func(oo ...auth.IssueOptFn) []byte {
		signed, err := auth.TokenIssuer.Issue(context.Background(), append([]auth.IssueOptFn{auth.WithIdentity(h.cUser)}, oo...)...)
		h.a.NoError(err)
		return signed
	}

	post := func(token []byte) *apitest.Response {
		return apitest.New().
			Handler(mountedAsServed()).
			Intercept(helpers.ReqHeaderRawAuthBearer(token)).
			Post("/auth/impersonate").
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"userID": "%d"}`, target.ID)).
			Expect(t)
	}

	post(h.token).Status(http.StatusOK).Assert(helpers.AssertNoErrors).End()
	post(issue(auth.WithExpiration(-time.Hour))).Status(http.StatusUnauthorized).End()
	post(issue(auth.WithScope("profile"))).Status(http.StatusUnauthorized).End()
	post(nil).Status(http.StatusUnauthorized).End()
}

func TestAuthImpersonateForbidden(t *testing.T) {
	h := newHelper(t)
	target := h.createUserWithEmail(h.randEmail())

	h.apiAs(h.token).
		Post("/auth/impersonate").
		JSON(fmt.Sprintf(`{"userID": "%d"}`, target.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("auth.errors.notAllowedToImpersonate")).
		End()
}

// An impersonated session can act as the user, but not take over their account
func TestAuthImpersonateGuards(t *testing.T) {
	h := newHelper(t)
	target, signed := h.impersonate(t)
	client := h.repoMakeAuthClient()

	helpers.AllowMe(h, types.UserRbacResource(0), "read", "update", "credentials.manage", "impersonate")
	helpers.AllowMe(h, types.AuthClientRbacResource(0), "read", "update")

	other := h.createUserWithEmail(h.randEmail())

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"set password", http.MethodPost, fmt.Sprintf("/users/%d/password", target.ID), ""},
		{"remove sessions", http.MethodDelete, fmt.Sprintf("/users/%d/sessions", target.ID), ""},
		{"delete credentials", http.MethodDelete, fmt.Sprintf("/users/%d/credentials/%d", target.ID, id.Next()), ""},
		{"expose client secret", http.MethodGet, fmt.Sprintf("/auth/clients/%d/secret", client.ID), ""},
		{"regenerate client secret", http.MethodPost, fmt.Sprintf("/auth/clients/%d/secret", client.ID), ""},
		{"impersonate again", http.MethodPost, "/auth/impersonate", fmt.Sprintf(`{"userID": "%d"}`, other.ID)},
		{"accept a privacy notice", http.MethodPost, fmt.Sprintf("/projects/%d/privacy-notice/self/accept", id.Next()), `{"versionID": "1"}`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := h.apiAs(signed).Method(c.method).URL(c.path)
			if c.method == http.MethodPost && c.body == "" {
				req = req.FormData("password", "newPassword-123!")
			}
			if c.body != "" {
				req = req.JSON(c.body)
			}

			req.Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertError("auth.errors.notAllowedWhileImpersonating")).
				End()
		})
	}
}

func TestAuthImpersonateEnd(t *testing.T) {
	h := newHelper(t)
	target, signed := h.impersonate(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	h.apiAs(signed).
		Post("/auth/impersonate/end").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.apiAs(signed).
		Get(fmt.Sprintf("/users/%d", target.ID)).
		Expect(t).
		Status(http.StatusUnauthorized).
		End()

	// the impersonator's own session is untouched
	h.apiAs(h.token).
		Get(fmt.Sprintf("/users/%d", target.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestAuthImpersonateEndNotImpersonating(t *testing.T) {
	h := newHelper(t)

	h.apiAs(h.token).
		Post("/auth/impersonate/end").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("auth.errors.notImpersonating")).
		End()
}
