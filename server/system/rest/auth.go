package rest

import (
	"context"
	"time"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/jwtauth"
)

// impersonationLifetime is how long an impersonated session's token is valid
const impersonationLifetime = time.Hour

type (
	Auth struct {
		settings *types.AppSettings
		authSvc  authUserService
	}

	impersonateResponse struct {
		JWT          string           `json:"jwt"`
		ExpiresIn    int              `json:"expiresIn"`
		User         *authUserPayload `json:"user"`
		Impersonator uint64           `json:"impersonatorID,string"`
	}

	authUserPayload struct {
		ID       uint64 `json:"userID,string"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Username string `json:"username"`
		Handle   string `json:"handle"`

		Roles []string `json:"roles"`

		// profile fields as the OAuth2 token response names them
		AvatarID          uint64 `json:"avatarID,string,omitempty"`
		PreferredLanguage string `json:"preferred_language,omitempty"`
		Theme             string `json:"theme,omitempty"`
		TextDirection     string `json:"text_direction,omitempty"`
		LanguageSetting   string `json:"language_setting,omitempty"`
		HomeApplicationID uint64 `json:"home_application_id,string,omitempty"`
	}

	authUserService interface {
		Impersonate(ctx context.Context, userID uint64) (*types.User, error)
		EndImpersonation(ctx context.Context, accessToken string) error
		LoadRoleMemberships(ctx context.Context, user *types.User) error
	}
)

func (Auth) New() *Auth {
	return &Auth{
		settings: service.CurrentSettings,
		authSvc:  service.DefaultAuth,
	}
}

// Impersonate issues a token for acting as another user, marked with the
// user really acting and limited to impersonationLifetime, with no refresh
func (ctrl *Auth) Impersonate(ctx context.Context, r *request.AuthImpersonate) (interface{}, error) {
	u, err := ctrl.authSvc.Impersonate(ctx, r.UserID)
	if err != nil {
		return nil, err
	}

	if err = ctrl.authSvc.LoadRoleMemberships(ctx, u); err != nil {
		return nil, err
	}

	t, err := auth.TokenIssuer.Issue(ctx,
		auth.WithIdentity(u),
		auth.WithImpersonator(auth.GetIdentityFromContext(ctx).Identity()),
		auth.WithExpiration(impersonationLifetime),
	)
	if err != nil {
		return nil, err
	}

	return &impersonateResponse{
		JWT:          string(t),
		ExpiresIn:    int(impersonationLifetime.Seconds()),
		User:         makeAuthUserPayload(u),
		Impersonator: auth.GetIdentityFromContext(ctx).Identity(),
	}, nil
}

// ImpersonateEnd revokes the impersonated session's token
func (ctrl *Auth) ImpersonateEnd(ctx context.Context, r *request.AuthImpersonateEnd) (interface{}, error) {
	token, _, err := jwtauth.FromContext(ctx)
	if err != nil || token == nil {
		return nil, service.AuthErrNotImpersonating()
	}

	return api.OK(), ctrl.authSvc.EndImpersonation(ctx, token.JwtID())
}

func makeAuthUserPayload(user *types.User) *authUserPayload {
	p := &authUserPayload{
		ID:       user.ID,
		Name:     user.Name,
		Handle:   user.Handle,
		Username: user.Username,
		Email:    user.Email,
		Roles:    payload.Uint64stoa(auth.WithAuthenticatedRoles(user.Roles()...)),
	}

	if user.Meta != nil {
		p.AvatarID = user.Meta.AvatarID
		p.PreferredLanguage = user.Meta.PreferredLanguage
		p.Theme = user.Meta.Theme
		p.TextDirection = user.Meta.TextDirection
		p.LanguageSetting = user.Meta.PreferredLanguage
		p.HomeApplicationID = user.Meta.HomeApplicationID
	}

	return p
}
