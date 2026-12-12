package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
	"github.com/gorilla/csrf"
)

func (h *AuthHandlers) MountHttpRoutes(r chi.Router) {
	var (
		l = GetLinks()
	)

	if h.Opt.DevelopmentMode {
		r.With(h.framedBy).Get("/auth/dev", h.handle(h.devView))
		r.With(h.framedBy).Get("/auth/dev/scenarios", h.devSceneView)
	}

	r.Handle("/auth/", http.RedirectHandler("/auth", http.StatusSeeOther))
	r.Group(func(r chi.Router) {
		r.Use(h.framedBy)
		r.Use(locale.DetectLanguage(locale.Global()))

		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ctx := actionlog.RequestOriginToContext(r.Context(), actionlog.RequestOrigin_Auth)
				next.ServeHTTP(w, r.WithContext(ctx))
			})
		})

		if h.Opt.RequestRateLimit > 0 {
			r.Use(httprate.LimitByIP(h.Opt.RequestRateLimit, h.Opt.RequestRateWindowLength))
		}

		r.Use(auth.ExtraReqInfoMiddleware)

		r.Group(func(r chi.Router) {
			// all routes protected with CSRF:
			if h.Opt.CsrfEnabled {
				r.Use(csrfProtect(h.Opt))
			}

			r.Get(tbp(l.Profile), h.handle(authOnly(h.profileForm)))
			r.Post(tbp(l.Profile), h.handle(authOnly(h.profileProc)))

			r.HandleFunc(tbp(l.Logout), h.handle(h.logoutProc))

			r.Get(tbp(l.Sessions), h.handle(authOnly(h.sessionsView)))
			r.Post(tbp(l.Sessions), h.handle(authOnly(h.sessionsProc)))

			r.Get(tbp(l.AuthorizedClients), h.handle(authOnly(h.clientsView)))
			r.Post(tbp(l.AuthorizedClients), h.handle(authOnly(h.clientsProc)))

			r.Get(tbp(l.Signup), h.handle(h.onlyIfSignupEnabled(anonyOnly(h.signupForm))))
			r.Post(tbp(l.Signup), h.handle(h.onlyIfSignupEnabled(anonyOnly(h.signupProc))))
			r.Get(tbp(l.PendingEmailConfirmation), h.handle(h.pendingEmailConfirmation))
			r.Get(tbp(l.ConfirmEmail), h.handle(h.confirmEmail))

			r.Get(tbp(l.Login), h.handle(anonyOnly(h.loginForm)))
			r.Post(tbp(l.Login), h.handle(h.onlyIfLocalEnabled(anonyOnly(h.loginProc))))

			r.Get(tbp(l.Mfa), h.handle(partAuthOnly(h.mfaForm)))
			r.Post(tbp(l.Mfa), h.handle(partAuthOnly(h.mfaProc)))

			r.Get(tbp(l.RequestPasswordReset), h.handle(h.onlyIfPasswordResetEnabled(anonyOnly(h.requestPasswordResetForm))))
			r.Post(tbp(l.RequestPasswordReset), h.handle(h.onlyIfPasswordResetEnabled(anonyOnly(h.requestPasswordResetProc))))
			r.Get(tbp(l.PasswordResetRequested), h.handle(h.onlyIfPasswordResetEnabled(anonyOnly(h.passwordResetRequested))))
			r.Get(tbp(l.ResetPassword), h.handle(h.onlyIfPasswordResetEnabled(h.resetPasswordForm)))
			r.Post(tbp(l.ResetPassword), h.handle(h.onlyIfPasswordResetEnabled(authOnly(h.resetPasswordProc))))
			r.Get(tbp(l.AcceptInvite), h.handle(h.onlyIfLocalEnabled(h.acceptInviteForm)))
			r.Post(tbp(l.AcceptInvite), h.handle(h.onlyIfLocalEnabled(partAuthOnly(h.acceptInviteProc))))

			r.Get(tbp(l.Security), h.handle(authOnly(h.securityForm)))
			r.Post(tbp(l.Security), h.handle(authOnly(h.securityProc)))
			r.Get(tbp(l.ChangePassword), h.handle(h.onlyIfLocalEnabled(authOnly(h.changePasswordForm))))
			r.Post(tbp(l.ChangePassword), h.handle(h.onlyIfLocalEnabled(authOnly(h.changePasswordProc))))
			r.Get(tbp(l.CreatePassword), h.handle(h.onlyIfPasswordCreateEnabled(h.createPasswordForm)))
			r.Post(tbp(l.CreatePassword), h.handle(h.onlyIfPasswordCreateEnabled(partAuthOnly(h.createPasswordProc))))

			r.Get(tbp(l.MfaTotpNewSecret), h.handle(partAuthOnly(h.mfaTotpConfigForm)))
			r.Post(tbp(l.MfaTotpNewSecret), h.handle(partAuthOnly(h.mfaTotpConfigProc)))
			r.Get(tbp(l.MfaTotpQRImage), h.handle(partAuthOnly(h.mfaTotpConfigQR)))
			r.Get(tbp(l.MfaTotpDisable), h.handle(authOnly(h.mfaTotpDisableForm)))
			r.Post(tbp(l.MfaTotpDisable), h.handle(authOnly(h.mfaTotpDisableProc)))

		})

		r.Group(func(r chi.Router) {
			// OAuth2 routes
			r.HandleFunc(tbp(l.OAuth2Authorize), h.handle(h.oauth2Authorize))
			r.Get(tbp(l.OAuth2AuthorizeClient), h.handle(authOnly(h.oauth2AuthorizeClient)))
			r.Post(tbp(l.OAuth2AuthorizeClient), h.handle(authOnly(h.oauth2AuthorizeClientProc)))
			r.Get(tbp(l.OAuth2DefaultClient), h.handle(h.oauth2authorizeDefaultClient))
			r.Post(tbp(l.OAuth2DefaultClient), h.handle(h.oauth2authorizeDefaultClientProc))
		})

		// userinfo is authorized with an access token, not with a session; CSRF does not apply
		r.Get(tbp(l.OAuth2UserInfo), h.oauth2Userinfo)
		r.Post(tbp(l.OAuth2UserInfo), h.oauth2Userinfo)

		// Wrapping SAML structs so we assure that fresh ones are always used in case
		// of settings changes.
		//
		// @todo refactor this with a wrapping struct to handle serve HTTPS and pass
		// calls to internal SAML service.
		r.Group(func(r chi.Router) {
			r.HandleFunc(tbp(l.SamlMetadata), func(rw http.ResponseWriter, r *http.Request) {
				if h.SamlSPService == nil || !h.SamlSPService.Enabled {
					rw.WriteHeader(http.StatusServiceUnavailable)
					return
				}

				h.SamlSPService.ServeHTTP(rw, r)
			})
			r.HandleFunc(tbp(l.SamlCallback), func(rw http.ResponseWriter, r *http.Request) {
				if h.SamlSPService == nil || !h.SamlSPService.Enabled {
					rw.WriteHeader(http.StatusServiceUnavailable)
					return
				}

				h.SamlSPService.ServeHTTP(rw, r)
			})
			r.HandleFunc(tbp(l.SamlInit), func(rw http.ResponseWriter, r *http.Request) {
				h.samlInit(rw, r)
			})
		})

		r.Route(tbp(l.External)+"/{provider}", func(r chi.Router) {
			// External provider
			r.Get("/", h.externalInit)
			r.Get("/callback", h.externalCallback)
		})

		// Generic OAuth2 "Connect" for catalog connections. Outside the CSRF group:
		// authorize is guarded by an authenticated session; callback is guarded by
		// the single-use state held in the session.
		r.Route("/auth/oauth2/connection", func(r chi.Router) {
			r.Get("/authorize", h.handle(authOnly(h.connectionOAuth2Authorize)))
			r.Get("/callback", h.handle(h.connectionOAuth2Callback))
		})

		r.HandleFunc("/auth/oauth2/token", h.handle(h.oauth2Token))
		r.HandleFunc("/auth/oauth2/info", h.oauth2Info)
		r.HandleFunc("/auth/oauth2/public-keys", h.oauth2PublicKeys)
	})
}

// framedBy tells the browser who may show an auth page inside a frame.
func (h *AuthHandlers) framedBy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.FramePolicy != "" {
			w.Header().Set("Content-Security-Policy", h.FramePolicy)
		}

		next.ServeHTTP(w, r)
	})
}

// csrfProtect protects forms against cross-site request forgery
func csrfProtect(opt options.AuthOpt) func(http.Handler) http.Handler {
	var trustedOrigins []string
	if base, err := url.Parse(opt.BaseURL); err == nil && base.Host != "" {
		// origin of the auth pages when a proxy rewrites the Host header
		trustedOrigins = append(trustedOrigins, base.Host)
	}

	protect := csrf.Protect(
		[]byte(opt.CsrfSecret),
		csrf.SameSite(csrf.SameSiteStrictMode),
		csrf.Secure(opt.SessionCookieSecure),
		csrf.FieldName(opt.CsrfFieldName),
		csrf.CookieName(opt.CsrfCookieName),
		csrf.TrustedOrigins(trustedOrigins),
	)

	return func(next http.Handler) http.Handler {
		next = protect(next)

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.TLS == nil && !opt.SessionCookieSecure:
				// served over plain HTTP, origins are checked as HTTPS otherwise
				r = csrf.PlaintextHTTPRequest(r)

			case r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && r.Method != http.MethodTrace &&
				strings.HasPrefix(strings.ToLower(r.Header.Get("Origin")), "http:"):
				// trusted origins are matched by host only,
				// plain HTTP origins are refused when served over HTTPS
				http.Error(w, "Forbidden - origin invalid", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
