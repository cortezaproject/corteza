package testdb

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOwnNameIsPerPackage(t *testing.T) {
	req := require.New(t)

	req.Equal("human_it_tests_system", ownName("human_it", "tests/system"))
	req.Equal("human_it_store_adapters_rdbms_dal", ownName("human_it", "store/adapters/rdbms/dal"))

	// two packages called dal never share a database
	req.NotEqual(ownName("human_it", "tests/dal"), ownName("human_it", "store/adapters/rdbms/dal"))

	long := ownName(strings.Repeat("b", 60), "store/adapters/rdbms/drivers/tests")
	req.LessOrEqual(len(long), maxNameLen)
	req.NotEqual(long, ownName(strings.Repeat("b", 60), "store/adapters/rdbms/tests"))
}

func TestWithDBName(t *testing.T) {
	req := require.New(t)

	out, ok := withDBName("postgres://u:p@localhost:5432/human_it?sslmode=disable", "human_it", "human_it_tests_dal")
	req.True(ok)
	req.Equal("postgres://u:p@localhost:5432/human_it_tests_dal?sslmode=disable", out)

	out, ok = withDBName("mysql://root:pw@tcp(127.0.0.1:3306)/human_it", "human_it", "human_it_tests_dal")
	req.True(ok)
	req.Equal("mysql://root:pw@tcp(127.0.0.1:3306)/human_it_tests_dal", out)

	_, ok = withDBName("postgres://u:p@localhost:5432/other", "human_it", "x")
	req.False(ok)
}

// With INTEGRATION_DSN on a server, this binary runs in a database of its
// own.
func TestDSNIsTheBinarysOwn(t *testing.T) {
	base := os.Getenv(IntegrationEnv)
	if srv, _ := serverOf(base); srv == nil {
		t.Skip("INTEGRATION_DSN names no PostgreSQL or MySQL database")
	}

	req := require.New(t)
	req.NotEqual(base, DSN())
	req.Contains(DSN(), "_tests_testdb")
}

func TestMain(m *testing.M) {
	code := m.Run()
	Drop()
	os.Exit(code)
}
