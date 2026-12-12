package tests

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/postgres"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/testdb"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// A list whose check fn rejects a run of rows longer than one page's refills
// can cross still reaches every row it keeps, following its cursors either
// way: the page that runs out of refills hands back a cursor from the last row
// it scanned.
//
// It runs on in-memory SQLite, and on PostgreSQL when the test database
// (testdb) is one.
func TestMain(m *testing.M) {
	code := m.Run()
	testdb.Drop()
	os.Exit(code)
}

func TestSearchCrossesARunOfRowsTheCheckRejects(t *testing.T) {
	ctx := context.Background()

	t.Run("sqlite", func(t *testing.T) {
		s, closeFn, err := sqlite.ConnectScratch(ctx, "refill")
		require.NoError(t, err)
		defer closeFn()
		require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

		testRefillCrossesRejectedRun(t, s.(*rdbms.Store),
			"WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM n WHERE i < ?3) "+insertUsers+
				"SELECT ?1 + i, '', false, 0, '', '', '', '', '{}', ?2, 0, 0 FROM n")
	})

	t.Run("postgres", func(t *testing.T) {
		dsn := testdb.DSN()
		if !strings.HasPrefix(dsn, postgres.SCHEMA) {
			t.Skip("INTEGRATION_DSN names no PostgreSQL database")
		}

		s, err := postgres.Connect(ctx, dsn)
		require.NoError(t, err)
		require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

		testRefillCrossesRejectedRun(t, s.(*rdbms.Store), insertUsers+
			"SELECT $1::numeric + i, '', false, 0, '', '', '', '', '{}', $2, 0, 0 FROM generate_series(0, $3::bigint) i")
	})
}

const insertUsers = "INSERT INTO users (id, email, email_confirmed, rel_user_group, username, name, handle, kind, meta, created_at, rel_tenant, rel_project) "

// fill inserts users from ID $1 to $1 + $3, created at $2
func testRefillCrossesRejectedRun(t *testing.T, s *rdbms.Store, fill string) {
	const (
		base   = uint64(9_000_000_000_000_000)
		before = 3
		after  = 4
	)

	var (
		ctx = context.Background()
		req = require.New(t)

		// more rows than one page's refills cross, at the widest window
		rejected = uint64(rdbms.MaxRefetches * rdbms.MaxEnsureFetchLimit * 2)

		kept []uint64
	)

	for i := uint64(0); i < before; i++ {
		kept = append(kept, base+i)
	}
	for i := uint64(0); i < after; i++ {
		kept = append(kept, base+before+rejected+i)
	}

	// users the database already holds are read, and rejected, too
	var existing int
	req.NoError(s.DB.QueryRowxContext(ctx, "SELECT COUNT(*) FROM users").Scan(&existing))

	total := before + rejected + after
	_, err := s.DB.ExecContext(ctx, fill, base, time.Now().UTC(), total-1)
	req.NoError(err)

	defer func() {
		_, err := s.DB.ExecContext(context.Background(), "DELETE FROM users WHERE id >= 9000000000000000")
		require.NoError(t, err)
	}()

	var checked int
	check := func(u *types.User) (bool, error) {
		checked++
		return slices.Contains(kept, u.ID), nil
	}

	page := func(limit uint, cur *filter.PagingCursor) (ids []uint64, out types.UserFilter) {
		f := types.UserFilter{Check: check}
		f.Limit = limit
		f.PageCursor = cur

		set, out, err := s.SearchUsers(ctx, f)
		req.NoError(err)
		for _, u := range set {
			ids = append(ids, u.ID)
		}
		return
	}

	// a walk reads each row about once: a page goes on from where the one
	// before it stopped, so no page crosses the run again
	readOnce := func(msg string) {
		req.LessOrEqual(checked, int(total)+existing+50, msg)
		checked = 0
	}

	// forward, following next-page cursors to the end
	forward := func(limit uint) (seen, last []uint64, out types.UserFilter) {
		for pages := 0; pages == 0 || out.NextPage != nil; pages++ {
			req.Less(pages, 20, "the forward walk does not end")
			last, out = page(limit, out.NextPage)
			seen = append(seen, last...)
		}
		return
	}

	// the first page holds the three rows before the run, and runs out of
	// refills in it
	seen, _, _ := forward(10)
	req.Equal(kept, seen, "a walk forward reaches every kept row once")
	readOnce("a walk forward reads the run once")

	// the first page runs out of refills holding three rows, and still counts
	// every kept row
	first := types.UserFilter{Check: check}
	first.Limit = 10
	first.IncTotal = true
	_, first, err = s.SearchUsers(ctx, first)
	req.NoError(err)
	req.NotNil(first.NextPage)
	req.Equal(uint(len(kept)), first.Total, "the total of a page that ran out of refills counts every kept row")
	checked = 0

	// pages of three end on a page holding the last row alone; the page
	// before it holds the other three after the run, and runs out of refills
	// in it when read backwards
	seen, last, out := forward(3)
	req.Equal(kept, seen, "a walk forward in pages of three reaches every kept row once")
	req.Len(last, 1)
	checked = 0

	back := last
	for pages := 0; out.PrevPage != nil; pages++ {
		req.Less(pages, 20, "the backward walk does not end")

		var ids []uint64
		ids, out = page(10, out.PrevPage)
		back = append(ids, back...)
	}

	req.Equal(kept, back, "a walk back reaches every kept row once")
	readOnce("a walk back reads the run once")
}
