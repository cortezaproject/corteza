package rdbms_test

import (
	"testing"

	"github.com/cortezaproject/corteza/server/pkg/filter"
	"github.com/cortezaproject/corteza/server/store/adapters/rdbms"
	"github.com/cortezaproject/corteza/server/store/adapters/rdbms/drivers/postgres"
	"github.com/stretchr/testify/require"
)

// The cursor builder holds a key to the list's sortables.
func TestCursorWithSortingRefusesKeysOutsideTheSortables(t *testing.T) {
	var (
		dialect   = postgres.Dialect()
		sortables = map[string]string{"id": "id", "createdat": "created_at"}

		cursor = func(keys ...string) *filter.PagingCursor {
			c := &filter.PagingCursor{}
			for i, k := range keys {
				c.Set(k, i+1, false)
			}
			return c
		}
	)

	for name, cur := range map[string]*filter.PagingCursor{
		"a subquery as a key":           cursor("id", "(SELECT count(*) FROM credentials)"),
		"a quoted identifier break-out": cursor("id", `id" IS NOT NULL OR "id`),
		"an unknown column":             cursor("nosuchcolumn"),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := rdbms.CursorWithSorting(dialect, cur, sortables)
			require.ErrorIs(t, err, filter.ErrInvalidCursor)
		})
	}

	t.Run("a cursor the list made", func(t *testing.T) {
		ee, err := rdbms.CursorWithSorting(dialect, cursor("createdAt", "id"), sortables)
		require.NoError(t, err)

		sql, _, err := dialect.GOQU().Select().From("t").Where(ee...).ToSQL()
		require.NoError(t, err)
		require.Contains(t, sql, "created_at")
		require.Contains(t, sql, "id")
		require.NotContains(t, sql, "createdAt")
	})
}
