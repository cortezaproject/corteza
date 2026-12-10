package rdbms_test

import (
	"testing"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/postgres"
	"github.com/doug-martin/goqu/v9"
	"github.com/stretchr/testify/require"
)

// Both cursor builders hold a key to the list's sortables: the raw-SQL one for
// a list of plain columns, the expression one for a list sorting a name held
// in JSON (agents).
func TestCursorWithSortingRefusesKeysOutsideTheSortables(t *testing.T) {
	var (
		dialect = postgres.Dialect()

		lists = map[string]map[string]string{
			"plain columns": {"id": "id", "createdat": "created_at"},
			"a JSON name":   {"id": "id", "createdat": "created_at", "name": "json:meta.short"},
		}

		cursor = func(keys ...string) *filter.PagingCursor {
			c := &filter.PagingCursor{}
			for i, k := range keys {
				c.Set(k, i+1, false)
			}
			return c
		}
	)

	for list, sortables := range lists {
		t.Run(list, func(t *testing.T) {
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
		})
	}

	t.Run("a JSON name pages on the extracted value", func(t *testing.T) {
		ee, err := rdbms.CursorWithSorting(dialect, cursor("name", "id"), lists["a JSON name"])
		require.NoError(t, err)

		sql, _, err := goqu.Dialect("postgres").Select().From("t").Where(ee...).ToSQL()
		require.NoError(t, err)
		require.Contains(t, sql, `"meta"->>'short'`)
	})
}
