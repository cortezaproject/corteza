// Package testdb picks the database a test binary runs against.
//
// With INTEGRATION_DSN unset that is in-memory SQLite. With it naming a
// PostgreSQL or MySQL server, every test binary gets a database of its own on
// that server, named after the server's database and the package's directory
// (human_it → human_it_tests_system), dropped and created empty when the binary
// starts and dropped again by Drop. Rows one package leaves never reach
// another, and a second run starts from nothing. The database INTEGRATION_DSN
// names is only connected to, to create and drop the others.
package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/mysql"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/postgres"
)

// The env var that asks for a real database, and the one that must not be
// mistaken for it.
const (
	IntegrationEnv = "INTEGRATION_DSN"
	AppEnv         = "DB_DSN"
)

// What a test binary gets when it does not ask for anything. cache=shared is
// what makes the pool's connections share one database rather than each
// opening an empty one.
const InMemory = "sqlite3://file::memory:?cache=shared&mode=memory"

// PostgreSQL's limit on an identifier; MySQL's is 64.
const maxNameLen = 63

type server struct {
	cfg   *rdbms.ConnConfig
	quote func(string) string
	drop  string
}

var (
	once    sync.Once
	dsn     string
	created struct {
		srv  *server
		name string
	}
)

// DSN returns the database this test binary runs against, creating it on the
// first call.
//
// The suites truncate whole tables between tests, so a DSN that names the
// app's own database (DB_DSN) is refused rather than obeyed: it would empty
// the instance that variable points at.
func DSN() string {
	once.Do(func() { dsn = resolve() })
	return dsn
}

// IsSQLite says whether DSN is SQLite.
func IsSQLite() bool {
	return strings.HasPrefix(DSN(), "sqlite")
}

// Drop drops the database DSN created; nothing when it created none.
func Drop() {
	if created.srv == nil {
		return
	}

	if err := exec(created.srv, created.srv.drop, created.srv.quote(created.name)); err != nil {
		fmt.Fprintf(os.Stderr, "could not drop test database %s: %v\n", created.name, err)
	}
	created.srv = nil
}

func resolve() string {
	base := os.Getenv(IntegrationEnv)
	if base == "" {
		return InMemory
	}

	if base == os.Getenv(AppEnv) {
		fail("%s names the same database as %s.\n"+
			"These tests truncate whole tables; point %s at a database of its own, or unset it to run in memory.",
			IntegrationEnv, AppEnv, IntegrationEnv)
	}

	srv, err := serverOf(base)
	if err != nil {
		fail("%s: %v", IntegrationEnv, err)
	}
	if srv == nil {
		// SQLite files and SQL Server are used as given, shared by every
		// binary.
		return base
	}

	name := ownName(srv.cfg.DBName, packageDir())
	own, ok := withDBName(base, srv.cfg.DBName, name)
	if !ok {
		fail("%s: cannot find the database name %q in it", IntegrationEnv, srv.cfg.DBName)
	}

	if err = exec(srv, srv.drop, srv.quote(name)); err == nil {
		err = exec(srv, "CREATE DATABASE %s", srv.quote(name))
	}
	if err != nil {
		fail("could not create test database %s: %v", name, err)
	}

	created.srv, created.name = srv, name
	return own
}

func serverOf(dsn string) (*server, error) {
	switch {
	case strings.HasPrefix(dsn, postgres.SCHEMA):
		cfg, err := postgres.NewConfig(dsn)
		if err != nil {
			return nil, err
		}
		return &server{
			cfg:   cfg,
			quote: func(s string) string { return `"` + s + `"` },
			// FORCE ends the connections the binary's own pool still holds
			drop: "DROP DATABASE IF EXISTS %s WITH (FORCE)",
		}, nil

	case strings.HasPrefix(dsn, mysql.SCHEMA):
		cfg, err := mysql.NewConfig(dsn)
		if err != nil {
			return nil, err
		}
		return &server{
			cfg:   cfg,
			quote: func(s string) string { return "`" + s + "`" },
			drop:  "DROP DATABASE IF EXISTS %s",
		}, nil
	}

	return nil, nil
}

func exec(srv *server, stmt, name string) error {
	db, err := sql.Open(srv.cfg.DriverName, srv.cfg.DataSourceName)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err = db.ExecContext(ctx, fmt.Sprintf(stmt, name))
	return err
}

var nonIdent = regexp.MustCompile(`[^a-z0-9_]+`)

// ownName is the base database's name followed by the package's directory
// below the module root; a name past the identifier limit keeps the base and
// a hash of the directory.
func ownName(base, dir string) string {
	suffix := nonIdent.ReplaceAllString(strings.ToLower(dir), "_")
	name := base + "_" + strings.Trim(suffix, "_")
	if len(name) <= maxNameLen {
		return name
	}

	h := fnv.New32a()
	h.Write([]byte(dir))
	hash := fmt.Sprintf("%08x", h.Sum32())
	if len(base) > maxNameLen-len(hash)-1 {
		base = base[:maxNameLen-len(hash)-1]
	}
	return base + "_" + hash
}

// packageDir is the test binary's working directory, which go test sets to
// the package's own, relative to the nearest go.mod above it.
func packageDir() string {
	wd, err := os.Getwd()
	if err != nil {
		fail("could not read the working directory: %v", err)
	}

	for root := wd; ; {
		if _, err = os.Stat(filepath.Join(root, "go.mod")); err == nil {
			rel, _ := filepath.Rel(root, wd)
			return filepath.ToSlash(rel)
		}

		parent := filepath.Dir(root)
		if parent == root {
			return filepath.Base(wd)
		}
		root = parent
	}
}

// withDBName swaps the database name at the end of the DSN's path, before
// its parameters; both the postgres:// URL and MySQL's
// user:pass@tcp(host)/name form keep it there.
func withDBName(dsn, from, to string) (string, bool) {
	path, params, hasParams := strings.Cut(dsn, "?")
	if from == "" || !strings.HasSuffix(path, "/"+from) {
		return "", false
	}

	out := strings.TrimSuffix(path, from) + to
	if hasParams {
		out += "?" + params
	}
	return out, true
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
