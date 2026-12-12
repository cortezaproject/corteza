package tests

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/mssql"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/mysql"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/postgres"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/crusttech/human/server/tests/testdb"
	_ "github.com/joho/godotenv/autoload"
	"go.uber.org/zap"
)

var (
	now = func() *time.Time {
		n := time.Now().Round(time.Second)
		return &n
	}
)

func init() {
	helpers.RecursiveDotEnvLoad()

	// Every generated store test mints IDs with id.Next(), which panics until
	// the generator is initialized. Nothing else in this package does it, so
	// the suite paniced on its first create. It is idempotent.
	id.Init(context.Background())
}

func TestMain(m *testing.M) {
	code := m.Run()
	testdb.Drop()
	os.Exit(code)
}

// The drivers that run on the test database (testdb) when their own variable
// is unset.
var testdbSchemes = map[string]string{
	"RDBMS_SQLITE_DSN": sqlite.SCHEMA,
	"RDBMS_PGSQL_DSN":  postgres.SCHEMA,
	"RDBMS_MYSQL_DSN":  mysql.SCHEMA,
}

func Test_RDBMS_SQLITE(t *testing.T) {
	testAllGenerated(t, setup(t, sqlite.Connect))
}

func Test_RDBMS_MYSQL(t *testing.T) {
	testAllGenerated(t, setup(t, mysql.Connect))
}

func Test_RDBMS_SQLSERVER_2022(t *testing.T) {
	testAllGenerated(t, setup(t, mssql.Connect))
}

func Test_RDBMS_SQLSERVER_2019(t *testing.T) {
	testAllGenerated(t, setup(t, mssql.Connect))
}

func Test_RDBMS_SQLSERVER_2017(t *testing.T) {
	testAllGenerated(t, setup(t, mssql.Connect))
}

func Test_RDBMS_PGSQL(t *testing.T) {
	testAllGenerated(t, setup(t, postgres.Connect))
}

func Test_RDBMS_COCKROACHDB(t *testing.T) {
	testAllGenerated(t, setup(t, nil))
}

func Test_MEMORY(t *testing.T) {
	testAllGenerated(t, setup(t, nil))
}

func Test_MONGODB(t *testing.T) {
	testAllGenerated(t, setup(t, nil))
}

func Test_ELASTICSEARCH(t *testing.T) {
	testAllGenerated(t, setup(t, nil))
}

func setup(t *testing.T, connect store.ConnectorFn) (s store.Storer) {
	t.Parallel()

	if connect == nil {
		t.Skipf("connection function not set, skipping tests")
		return
	}

	var (
		err      error
		env      = t.Name()[5:] + "_DSN"
		dsn, has = os.LookupEnv(env)
		ctx      = context.Background()
	)

	// without a DSN of its own, a driver runs on the test database when that
	// is one of its kind
	if scheme, ok := testdbSchemes[env]; ok && (!has || dsn == "") && strings.HasPrefix(testdb.DSN(), scheme) {
		dsn, has = testdb.DSN(), true
	}

	if !has || len(dsn) == 0 {
		t.Skipf("no %s found, skipping tests", env)
		return
	}

	s, err = connect(ctx, dsn)
	if err != nil {
		t.Errorf("failed to initialize: %v", err)
		return
	}

	err = store.Upgrade(ctx, zap.NewNop(), s)
	if err != nil {
		t.Fatalf("failed to upgrade : %v", err)
		return
	}

	return s
}
