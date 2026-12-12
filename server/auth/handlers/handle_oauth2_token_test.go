package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authOauth2 "github.com/crusttech/human/server/auth/oauth2"
	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/payload"
	systemService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-oauth2/oauth2/v4"
	oauth2errors "github.com/go-oauth2/oauth2/v4/errors"
	oauth2models "github.com/go-oauth2/oauth2/v4/models"
	"github.com/lestrrat-go/jwx/jwt"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// A suspended or deleted user gets no token, whatever grant asks for it
func Test_oauth2TokenRefusesInactiveUsers(t *testing.T) {
	past := time.Now().Add(-time.Hour)

	suspended := makeMockUser()
	suspended.SuspendedAt = &past

	deleted := makeMockUser()
	deleted.DeletedAt = &past

	tcc := []struct {
		name string
		gt   oauth2.GrantType
		user *types.User
	}{
		{"suspended, refreshing", oauth2.Refreshing, suspended},
		{"suspended, authorization code", oauth2.AuthorizationCode, suspended},
		{"deleted, authorization code", oauth2.AuthorizationCode, deleted},
		{"suspended, client credentials", oauth2.ClientCredentials, suspended},
	}

	for _, tc := range tcc {
		t.Run(tc.name, func(t *testing.T) {
			var (
				rq      = require.New(t)
				refused error
			)

			h := &AuthHandlers{
				Log:      zap.NewNop(),
				Settings: &settings.Settings{},
				UserService: userServiceMocked{
					findByAny: func(context.Context, interface{}) (*types.User, error) { return tc.user, nil },
				},
				OAuth2: &oauth2ServiceMocked{
					validationTokenRequest: func(*http.Request) (oauth2.GrantType, *oauth2.TokenGenerateRequest, error) {
						return tc.gt, &oauth2.TokenGenerateRequest{}, nil
					},
					getAccessToken: func(context.Context, oauth2.GrantType, *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
						return &oauth2models.Token{UserID: "1"}, nil
					},
					getErrorData: func(err error) (map[string]interface{}, int, http.Header) {
						refused = err
						return map[string]interface{}{"error": err.Error()}, http.StatusBadRequest, http.Header{}
					},
				},
			}

			req := prepareClientAuthReq(h, httptest.NewRequest(http.MethodPost, "/auth/oauth2/token", nil), nil)
			client := &types.AuthClient{ID: 1, Enabled: true, Security: &types.AuthClientSecurity{ImpersonateUser: 1}}

			rq.NoError(h.handleTokenRequest(req, client))
			rq.ErrorIs(refused, oauth2errors.ErrInvalidGrant)
		})
	}
}

// A token's roles follow the role lists of the identity provider its user
// signed in through, as the lists and the user's roles stand at each issue
func Test_oauth2TokenAppliesProviderRoleSecurity(t *testing.T) {
	const (
		kept       uint64 = 2
		prohibited uint64 = 3
		forced     uint64 = 4
		added      uint64 = 5
	)

	original := auth.TokenIssuer
	t.Cleanup(func() { auth.TokenIssuer = original })
	issuer, err := auth.NewTokenIssuer(
		auth.WithSecretSigner("correct horse battery stable"),
		auth.WithLookup(func(context.Context, string) ([]uint64, error) { return nil, nil }),
	)
	require.NoError(t, err)
	auth.TokenIssuer = issuer

	was := systemService.CurrentSettings
	t.Cleanup(func() { systemService.CurrentSettings = was })

	var (
		stored []uint64

		ids = func(rr ...uint64) []string { return payload.Uint64stoa(rr) }

		// the roles of a token issued at the grant for the user ID serialised at sign-in
		tokenRoles = func(t *testing.T, gt oauth2.GrantType, userID string, client *types.AuthClient) []string {
			rec := httptest.NewRecorder()
			h := &AuthHandlers{
				Log:      zap.NewNop(),
				Locale:   locale.Static(),
				Settings: &settings.Settings{},
				UserService: userServiceMocked{
					findByAny: func(context.Context, interface{}) (*types.User, error) {
						u := makeMockUser()
						u.SetRoles(stored...)
						return u, nil
					},
				},
				OAuth2: &oauth2ServiceMocked{
					validationTokenRequest: func(*http.Request) (oauth2.GrantType, *oauth2.TokenGenerateRequest, error) {
						return gt, &oauth2.TokenGenerateRequest{}, nil
					},
					getAccessToken: func(context.Context, oauth2.GrantType, *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
						return &oauth2models.Token{UserID: userID}, nil
					},
					getTokenData: func(ti oauth2.TokenInfo) map[string]interface{} {
						return map[string]interface{}{"access_token": ti.GetAccess()}
					},
					getErrorData: func(err error) (map[string]interface{}, int, http.Header) {
						t.Fatalf("token refused: %v", err)
						return nil, 0, nil
					},
				},
			}

			req := prepareClientAuthReq(h, httptest.NewRequest(http.MethodPost, "/auth/oauth2/token", nil), nil)
			req.Response = rec
			require.NoError(t, h.handleTokenRequest(req, client))

			response := struct {
				AccessToken string   `json:"access_token"`
				Roles       []string `json:"roles"`
			}{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

			signed, err := jwt.ParseString(response.AccessToken)
			require.NoError(t, err)
			claim, _ := signed.Get("roles")
			require.ElementsMatch(t, response.Roles, cast.ToStringSlice(claim), "the response names the signed roles")

			return response.Roles
		}

		settingsWith = func(sec types.ExternalAuthProviderSecurity) *types.AppSettings {
			s := &types.AppSettings{}
			s.Auth.External.Saml.Security = sec
			s.Auth.External.Providers = types.ExternalAuthProviderSet{
				{Handle: "github", Security: sec},
				{Handle: "openid-connect.corp", Security: sec},
			}
			return s
		}

		lists = types.ExternalAuthProviderSecurity{
			ProhibitedRoles: ids(prohibited),
			ForcedRoles:     ids(forced),
		}

		client = &types.AuthClient{ID: 1, Enabled: true}
	)

	for _, provider := range []string{"saml", "github", "openid-connect.corp"} {
		t.Run(provider, func(t *testing.T) {
			systemService.CurrentSettings = settingsWith(lists)
			stored = []uint64{kept, prohibited}
			code := authOauth2.UserIDSerializer(1, provider, kept, forced)

			roles := tokenRoles(t, oauth2.AuthorizationCode, code, client)
			require.ElementsMatch(t, ids(kept, forced), roles, "a prohibited role is removed, a forced one added")

			stored = []uint64{kept, prohibited, added}
			roles = tokenRoles(t, oauth2.Refreshing, code, client)
			require.ElementsMatch(t, ids(kept, forced, added), roles, "a refresh takes the stored roles as they are now")

			systemService.CurrentSettings = settingsWith(types.ExternalAuthProviderSecurity{PermittedRoles: ids(added)})
			roles = tokenRoles(t, oauth2.Refreshing, code, client)
			require.ElementsMatch(t, ids(added), roles, "a refresh takes the lists as they are now: only permitted roles remain")
		})
	}

	t.Run("password sign-in", func(t *testing.T) {
		systemService.CurrentSettings = settingsWith(lists)
		stored = []uint64{kept, prohibited}

		// as serialised now, and as serialised before a provider was named
		for _, userID := range []string{authOauth2.UserIDSerializer(1, "", kept, prohibited), "1 2 3"} {
			require.ElementsMatch(t, ids(kept, prohibited), tokenRoles(t, oauth2.AuthorizationCode, userID, client))
			require.ElementsMatch(t, ids(kept, prohibited), tokenRoles(t, oauth2.Refreshing, userID, client))
		}
	})

	t.Run("provider without lists", func(t *testing.T) {
		systemService.CurrentSettings = settingsWith(types.ExternalAuthProviderSecurity{})
		stored = []uint64{kept, prohibited}

		require.ElementsMatch(t, ids(kept, prohibited), tokenRoles(t, oauth2.AuthorizationCode, authOauth2.UserIDSerializer(1, "saml"), client))
	})

	t.Run("auth client's lists apply on top", func(t *testing.T) {
		systemService.CurrentSettings = settingsWith(lists)
		stored = []uint64{kept, prohibited, added}

		restricted := &types.AuthClient{ID: 1, Enabled: true, Security: &types.AuthClientSecurity{ProhibitedRoles: ids(added)}}
		require.ElementsMatch(t, ids(kept, forced), tokenRoles(t, oauth2.AuthorizationCode, authOauth2.UserIDSerializer(1, "saml"), restricted))
	})
}
