package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-oauth2/oauth2/v4"
	oauth2errors "github.com/go-oauth2/oauth2/v4/errors"
	oauth2models "github.com/go-oauth2/oauth2/v4/models"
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
