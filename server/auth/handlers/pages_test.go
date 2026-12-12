package handlers

import (
	"context"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/auth/request"
	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type (
	// authPages serves the auth routes as the server mounts them: every
	// request through handle() and the real templates, with the cookies kept
	// between requests the way a browser keeps them.
	authPages struct {
		t       *testing.T
		router  http.Handler
		cookies map[string]*http.Cookie

		// handlers and router behind the pages, for routes a test mounts
		h   *AuthHandlers
		mux chi.Router

		// reads of the person refused because the request carried no identity
		refusedReads int

		// email codes sent to the person
		emailCodes int
	}

	// authSessionRows keeps the auth sessions in memory.
	authSessionRows struct {
		store.AuthSessions
		rows map[string]*types.AuthSession
	}

	// pageTemplates executes the sign-in templates with a request's functions.
	pageTemplates struct {
		base *template.Template
	}
)

func (s *authSessionRows) LookupAuthSessionByID(_ context.Context, id string) (*types.AuthSession, error) {
	if row, has := s.rows[id]; has {
		return row, nil
	}

	return nil, store.ErrNotFound
}

func (s *authSessionRows) UpsertAuthSession(_ context.Context, rr ...*types.AuthSession) error {
	for _, row := range rr {
		s.rows[row.ID] = row
	}

	return nil
}

func (s *authSessionRows) DeleteAuthSessionByID(_ context.Context, id string) error {
	delete(s.rows, id)
	return nil
}

func (tt pageTemplates) ExecuteTemplate(w io.Writer, name string, data interface{}, oo ...func(*template.Template) *template.Template) error {
	tpl := tt.base
	for _, fn := range oo {
		tpl = fn(tpl)
	}

	return tpl.ExecuteTemplate(w, name, data)
}

// newAuthPages mounts the auth routes over the given settings. The password
// step signs user in; the person is read the way the user service reads one:
// by a request that carries an identity, and by no other.
func newAuthPages(t *testing.T, s *settings.Settings, user *types.User) *authPages {
	service.CurrentSettings = &types.AppSettings{}

	var (
		p = &authPages{t: t, cookies: make(map[string]*http.Cookie)}

		opt = options.AuthOpt{
			Secret:            "auth pages under test",
			SessionCookieName: "session",
			SessionCookiePath: "/auth",
			SessionLifetime:   time.Hour,
		}

		h = &AuthHandlers{
			Log:            zap.NewNop(),
			Locale:         locale.Static(),
			Templates:      pageTemplates{base: parseAuthTemplates(t)},
			SessionManager: request.NewSessionManager(&authSessionRows{rows: make(map[string]*types.AuthSession)}, opt, zap.NewNop()),
			Settings:       s,
			Opt:            opt,

			AuthService: &authServiceMocked{
				internalLogin:    func(context.Context, string, string) (*types.User, error) { return user, nil },
				external:         func(context.Context, types.ExternalAuthUser) (*types.User, error) { return user, nil },
				sendEmailOTP:     func(context.Context) error { p.emailCodes++; return nil },
				validateTOTP:     func(context.Context, string) error { return nil },
				validateEmailOTP: func(context.Context, string) error { return nil },
			},

			UserService: userServiceMocked{
				findByAny: func(ctx context.Context, _ interface{}) (*types.User, error) {
					if auth.GetIdentityFromContext(ctx).Identity() == 0 {
						p.refusedReads++
						return nil, service.UserErrNotAllowedToRead()
					}

					return user, nil
				},
			},
		}

		r = chi.NewRouter()
	)

	// A crash answers as the server's panic recovery answers it: 500 and no
	// body, or the status already sent and no body.
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recover() != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		})
	})

	h.MountHttpRoutes(r)
	p.router = r
	p.h = h
	p.mux = r

	return p
}

func (p *authPages) call(method, path string, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}

	r := httptest.NewRequest(method, path, body)
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	for _, c := range p.cookies {
		r.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	p.router.ServeHTTP(rec, r)

	for _, c := range rec.Result().Cookies() {
		p.cookies[c.Name] = c
	}

	return rec
}

func (p *authPages) get(path string) *httptest.ResponseRecorder {
	return p.call(http.MethodGet, path, nil)
}

func (p *authPages) post(path string, form url.Values) *httptest.ResponseRecorder {
	return p.call(http.MethodPost, path, form)
}

// drawn requires a whole page holding every one of the given pieces.
func (p *authPages) drawn(rec *httptest.ResponseRecorder, what string, pieces ...string) {
	p.t.Helper()

	body := rec.Body.String()
	require.Equal(p.t, http.StatusOK, rec.Code, what)
	require.Contains(p.t, body, "<main", "%s: the page is not drawn", what)
	require.True(p.t, strings.HasSuffix(strings.TrimSpace(body), "</html>"), "%s: the page is cut short", what)

	for _, piece := range pieces {
		require.Contains(p.t, body, piece, what)
	}
}

// sentTo requires a redirect to the given page.
func (p *authPages) sentTo(rec *httptest.ResponseRecorder, link, what string) {
	p.t.Helper()

	require.Equal(p.t, http.StatusSeeOther, rec.Code, what)
	require.Equal(p.t, link, rec.Header().Get("Location"), what)
}
