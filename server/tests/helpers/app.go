package helpers

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/crusttech/human/server/app"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/testdb"

	// Explicitly register SQLite (not done in the app as for testing only)
	_ "github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
)

func NewIntegrationTestApp(ctx context.Context, initTestServices func(*app.HumanApp) error) *app.HumanApp {
	// Enforce debug logger for tests
	logger.SetDefault(logger.MakeDebugLogger())

	var (
		a = app.New()
	)

	a.Opt = options.Init()
	a.Opt.DB.DSN = testdb.DSN()

	// The repository's own translations, unless LOCALE_PATH names others: the
	// suites assert English messages, and a clean checkout embeds none.
	if os.Getenv("LOCALE_PATH") == "" {
		a.Opt.Locale.Path = repoLocale()
	}

	// When running integration tests, we want to upgrade the db. Always.
	a.Opt.Upgrade.Always = true

	// Create a new JWT secret (to prevent any security weirdness)
	a.Opt.Auth.Secret = string(rand.Bytes(32))
	a.Opt.Auth.DefaultClient = ""

	a.Log = logger.Default()

	a.DefaultAuthClient = &types.AuthClient{ID: 1, Handle: "test-auth-client", Secret: "integration-tests"}

	cli.HandleError(a.InitStore(ctx))
	cli.HandleError(initTestServices(a))
	cli.HandleError(a.InitServices(ctx))

	// The server loads the org tree on activation, which tests skip; an empty
	// one stands in so placing a new user in a group has a tree to land in.
	cli.HandleError(rbac.Global().UpdateUserGroups())
	return a
}

// RunSuite runs an integration suite and drops the database it ran in.
func RunSuite(m *testing.M) int {
	code := m.Run()
	testdb.Drop()
	return code
}

// repoLocale is the repository's locale directory, found from the suite's own
// directory, where go test runs it.
func repoLocale() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for {
		if fi, err := os.Stat(filepath.Join(dir, "locale", "en")); err == nil && fi.IsDir() {
			return filepath.Join(dir, "locale")
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
