package system

import (
	"context"
	"embed"
	"errors"
	"io"
	"io/ioutil"
	"os"
	"path"
	"testing"

	"github.com/crusttech/human/server/app"
	"github.com/crusttech/human/server/auth/handlers"
	"github.com/crusttech/human/server/auth/request"
	"github.com/crusttech/human/server/auth/saml"
	"github.com/crusttech/human/server/pkg/api/server"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	ltype "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/rest"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/go-chi/chi/v5"
	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/afero"
	"github.com/steinfletcher/apitest"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/text/language"
)

//go:embed static
var mockData embed.FS

type (
	helper struct {
		t  *testing.T
		a  *require.Assertions
		sp *saml.SamlSPService

		cUser  *types.User
		roleID uint64
		token  []byte
		data   embed.FS
	}
)

var (
	testApp        *app.HumanApp
	sessionManager *request.SessionManager
	r              chi.Router
	hh             *handlers.AuthHandlers
)

func init() {
	helpers.RecursiveDotEnvLoad()
}

// random string, 10 chars long by default
func rs(a ...int) string {
	var l = 10
	if len(a) > 0 {
		l = a[0]
	}

	return string(rand.Bytes(l))
}

func InitTestApp() {
	if testApp == nil {
		ctx := cli.Context()

		testApp = helpers.NewIntegrationTestApp(ctx, func(app *app.HumanApp) (err error) {
			service.CurrentSettings.Auth.External.Enabled = true
			service.DefaultObjectStore, err = plain.NewWithAfero(afero.NewMemMapFs(), "test")
			if err != nil {
				return err
			}

			service.DefaultStore, err = sqlite.ConnectInMemory(ctx)
			if err != nil {
				return err
			}

			// Tests should be executed w/o any locales
			locale.SetGlobal(locale.Static(&locale.Language{Tag: language.Und}))

			return nil
		})

		// Sessions go to the store the app ended up with, which is the one
		// the tests read.
		sessionManager = request.NewSessionManager(service.DefaultStore, testApp.Opt.Auth, service.DefaultLogger)
	}

	sp, _ := loadSAMLService()

	hh = &handlers.AuthHandlers{
		SamlSPService:  sp,
		Log:            zap.NewNop(),
		AuthService:    service.DefaultAuth,
		SessionManager: sessionManager,
	}

	if r == nil {
		r = chi.NewRouter()
		r.Use(server.BaseMiddleware(false, logger.Default(), nil)...)

		helpers.BindAuthMiddleware(r)
		r.Group(rest.MountRoutes())
		hh.MountHttpRoutes(r)
	}
}

func TestMain(m *testing.M) {
	InitTestApp()
	os.Exit(helpers.RunSuite(m))
}

func newHelper(t *testing.T) helper {
	h := helper{
		t:      t,
		a:      require.New(t),
		roleID: id.Next(),
		cUser: &types.User{
			ID: id.Next(),
		},
		data: mockData,
	}

	h.cUser.SetRoles(h.roleID)
	helpers.UpdateRBAC(h.roleID)
	h.mockPermissionsWithAccess()

	var err error
	ctx := context.Background()
	h.token, err = auth.TokenIssuer.Issue(ctx, auth.WithIdentity(h.cUser))
	if err != nil {
		panic(err)
	}

	return h
}

func (h helper) MyRole() uint64 {
	return h.roleID
}

// Returns context w/ security details
func (h helper) secCtx() context.Context {
	return auth.SetIdentityToContext(context.Background(), h.cUser)
}

// apitest basics, initialize, set handler, add auth
func (h helper) apiInit() *apitest.APITest {
	InitTestApp()

	return apitest.
		New().
		Handler(r).
		Intercept(helpers.ReqHeaderRawAuthBearer(h.token))
}

func (h helper) mockPermissions(rules ...*rbac.Rule) {
	h.a.NoError(rbac.Global().Grant(
		// TestService we use does not have any backend storage,
		context.Background(),
		rules...,
	))
}

// Prepends allow access rule for system service for everyone
func (h helper) mockPermissionsWithAccess(rules ...*rbac.Rule) {
	h.mockPermissions(rules...)
}

// Unwraps error before it passes it to the tester
func (h helper) noError(err error) {
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}

	h.a.NoError(err)
}

func (h helper) setLabel(res label.LabeledResource, name, value string) {
	h.a.NoError(store.UpsertLabel(h.secCtx(), service.DefaultStore, &ltype.Label{
		Kind:       res.LabelResourceKind(),
		ResourceID: res.LabelResourceID(),
		Name:       name,
		Value:      ltype.LabelValue{Val: value},
	}))
}

func (h helper) assertBody(e string, s io.ReadCloser) {
	b, err := io.ReadAll(s)
	h.a.NoError(err)
	h.a.Equal(e, string(b))
}

func (h helper) clearTemplates() {
	h.noError(store.TruncateTemplates(context.Background(), service.DefaultStore))
}

func readStaticFile(f string) []byte {
	c, _ := mockData.ReadFile(f)
	return c
}

func loadScenarioRequest(t *testing.T, req string) string {
	f, err := os.Open(path.Join("testdata", t.Name()[5:], req))
	require.NoError(t, err)
	defer f.Close()

	bb, err := ioutil.ReadAll(f)
	require.NoError(t, err)

	return string(bb)
}
