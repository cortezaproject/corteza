package helpers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/crusttech/human/server/app"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"

	// Explicitly register SQLite (not done in the app as for testing only)
	_ "github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
)

// The env var that asks for a real database, and the one that must not be
// mistaken for it.
const (
	integrationDSNEnv = "INTEGRATION_DSN"
	appDSNEnv         = "DB_DSN"
)

// What an integration suite gets when it does not ask for anything: the
// in-memory SQLite that is also the app's own default DSN. cache=shared is
// what makes the pool's connections share one database rather than each
// opening an empty one.
const inMemoryDSN = "sqlite3://file::memory:?cache=shared&mode=memory"

// The database the suites run against, which is never the one the app is
// configured with.
//
// Every suite here truncates whole tables between tests — compose empties the
// namespace, module, page and record tables outright — so a suite that
// inherits DB_DSN destroys the instance that variable points at, completely
// and without a word. The DSN therefore does not come from the app's own
// environment: it is in-memory unless INTEGRATION_DSN names something else,
// and naming the app's database there is refused rather than obeyed.
func integrationDSN() string {
	dsn := os.Getenv(integrationDSNEnv)
	if dsn == "" {
		return inMemoryDSN
	}

	if dsn == os.Getenv(appDSNEnv) {
		fmt.Fprintf(os.Stderr,
			"%s names the same database as %s.\n"+
				"These tests truncate whole tables; point %s at a database of its own, or unset it to run in memory.\n",
			integrationDSNEnv, appDSNEnv, integrationDSNEnv)
		os.Exit(1)
	}

	return dsn
}

func NewIntegrationTestApp(ctx context.Context, initTestServices func(*app.HumanApp) error) *app.HumanApp {
	// Enforce debug logger for tests
	logger.SetDefault(logger.MakeDebugLogger())

	var (
		a = app.New()
	)

	a.Opt = options.Init()
	a.Opt.DB.DSN = integrationDSN()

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
