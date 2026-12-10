package rdbms

import (
	"fmt"
	"testing"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/doug-martin/goqu/v9"
	"github.com/stretchr/testify/require"
)

func Test_buildCursorCond(t *testing.T) {
	tests := []struct {
		cursor *filter.PagingCursor
		sql    string
		esql   string
		args   []any
	}{
		{
			func() *filter.PagingCursor {
				c := &filter.PagingCursor{}
				c.Set("f1", 1, false)
				return c
			}(),
			"((f1 IS NOT NULL AND 1=0) OR (f1 > ?))",
			`((("f1" IS NOT NULL) AND 1=0) OR ("f1" > ?))`,
			[]any{1},
		},
		{
			func() *filter.PagingCursor {
				c := &filter.PagingCursor{}
				c.Set("f1", 2, false)
				c.Set("f2", 3, false)
				return c
			}(),
			"(((f1 IS NOT NULL AND 1=0) OR (f1 > ?)) OR (((f1 IS NULL AND 1=0) OR f1 = ?) AND ((f2 IS NOT NULL AND 1=0) OR (f2 > ?))))",
			`(((("f1" IS NOT NULL) AND 1=0) OR ("f1" > ?)) OR (((("f1" IS NULL) AND 1=0) OR ("f1" = ?)) AND ((("f2" IS NOT NULL) AND 1=0) OR ("f2" > ?))))`,
			[]any{2, 2, 3},
		},
		{
			func() *filter.PagingCursor {
				c := &filter.PagingCursor{}
				c.Set("f1", 4, false)
				c.LThen = true
				return c
			}(),
			"((f1 IS NOT NULL AND 1=0) OR (f1 > ?))",
			`((("f1" IS NOT NULL) AND 1=0) OR ("f1" > ?))`,
			[]any{4},
		},
		{
			func() *filter.PagingCursor {
				c := &filter.PagingCursor{}
				c.Set("f1", 5, false)
				c.Set("f2", 6, false)
				c.LThen = true
				return c
			}(),
			"(((f1 IS NOT NULL AND 1=0) OR (f1 > ?)) OR (((f1 IS NULL AND 1=0) OR f1 = ?) AND ((f2 IS NOT NULL AND 1=0) OR (f2 > ?))))",
			`(((("f1" IS NOT NULL) AND 1=0) OR ("f1" > ?)) OR (((("f1" IS NULL) AND 1=0) OR ("f1" = ?)) AND ((("f2" IS NOT NULL) AND 1=0) OR ("f2" > ?))))`,
			[]any{5, 5, 6},
		},
		{
			func() *filter.PagingCursor {
				c := &filter.PagingCursor{}
				c.Set("f1", 7, false)
				c.Set("f2", nil, false)
				return c
			}(),
			"(((f1 IS NOT NULL AND 1=0) OR (f1 > ?)) OR (((f1 IS NULL AND 1=0) OR f1 = ?) AND ((f2 IS NOT NULL AND 1=1) OR (f2 > ?))))",
			`(((("f1" IS NOT NULL) AND 1=0) OR ("f1" > ?)) OR (((("f1" IS NULL) AND 1=0) OR ("f1" = ?)) AND ((("f2" IS NOT NULL) AND 1=1) OR ("f2" > ?))))`,
			[]any{7, 7, nil},
		},
		{
			func() *filter.PagingCursor {
				c := &filter.PagingCursor{}
				c.Set("f1", nil, false)
				c.Set("f2", 8, false)
				return c
			}(),
			"(((f1 IS NOT NULL AND 1=1) OR (f1 > ?)) OR (((f1 IS NULL AND 1=1) OR f1 = ?) AND ((f2 IS NOT NULL AND 1=0) OR (f2 > ?))))",
			`(((("f1" IS NOT NULL) AND 1=1) OR ("f1" > ?)) OR (((("f1" IS NULL) AND 1=1) OR ("f1" = ?)) AND ((("f2" IS NOT NULL) AND 1=0) OR ("f2" > ?))))`,
			[]any{nil, nil, 8},
		},
	}
	for _, tt := range tests {
		t.Run(tt.cursor.String(), func(t *testing.T) {
			var (
				req = require.New(t)

				sql, args, err = CursorCondition(tt.cursor, nil, map[string]string{"f1": "f1", "f2": "f2"}).ToSQL()
			)

			req.NoError(err)
			req.Equal(tt.sql, sql)
			req.Equal(tt.args, args)

			ee, err := CursorExpression(tt.cursor, nil, nil)
			req.NoError(err)
			sql, args, err = goqu.Dialect("sqlite3").Select().Where(ee).ToSQL()
			req.NoError(err)
			req.Equal(tt.esql, sql[15:])
		})
	}
}

func Test_buildCursorCondIsNull(t *testing.T) {
	var (
		req = require.New(t)
		cur = &filter.PagingCursor{}
	)

	cur.SetModifier("deletedAt", 1, false, filter.ISNULL, "deletedAt")
	cur.Set("name", "b", false)

	sql, args, err := CursorCondition(cur, nil, map[string]string{"deletedat": "deleted_at", "name": "name"}).ToSQL()
	req.NoError(err)
	req.Equal("((((CASE WHEN deleted_at IS NULL THEN 0 ELSE 1 END) IS NOT NULL AND 1=0) OR ((CASE WHEN deleted_at IS NULL THEN 0 ELSE 1 END) > ?)) OR ((((CASE WHEN deleted_at IS NULL THEN 0 ELSE 1 END) IS NULL AND 1=0) OR (CASE WHEN deleted_at IS NULL THEN 0 ELSE 1 END) = ?) AND ((name IS NOT NULL AND 1=0) OR (name > ?))))", sql)
	req.Equal([]any{1, 1, "b"}, args)
}

// The expression builder serves resources sorted on a JSON value; it has to
// honour the same modifiers the raw-SQL builder does.
func Test_cursorExpressionModifiers(t *testing.T) {
	var (
		req = require.New(t)
		cur = &filter.PagingCursor{}
	)

	cur.SetModifier("deletedAt", 0, false, filter.ISNULL, "deletedAt")
	cur.SetModifier("", "2026-01-01", true, filter.COALESCE, "deletedAt", "updatedAt")

	ee, err := CursorExpression(cur, nil, nil)
	req.NoError(err)
	sql, args, err := goqu.Dialect("sqlite3").Select().Where(ee).ToSQL()
	req.NoError(err)
	req.Contains(sql, `((CASE WHEN "deletedAt" IS NULL THEN 0 ELSE 1 END) > ?)`)
	req.Contains(sql, `(COALESCE("deletedAt", "updatedAt") < ?)`)
	req.Equal("[0 0 2026-01-01]", fmt.Sprint(args))
}

// listCursor is a cursor as a caller can shape it, lists of any length
type listCursor struct {
	keys, mm []string
	kk       [][]string
	vv       []any
	desc     []bool
}

func (c listCursor) Keys() []string                   { return c.keys }
func (c listCursor) KK() [][]string                   { return c.kk }
func (c listCursor) Modifiers() []string              { return c.mm }
func (c listCursor) Values() []any                    { return c.vv }
func (c listCursor) IsLThen() bool                    { return false }
func (c listCursor) Desc() []bool                     { return c.desc }
func (c listCursor) IsROrder() bool                   { return false }
func (c listCursor) String() string                   { return fmt.Sprint(c.keys) }
func (c listCursor) withKK(kk ...[]string) listCursor { c.kk = kk; return c }

// A cursor key reaches the SQL only as the column of one of the list's
// sortables; anything else in it is refused before any SQL is built.
func Test_cursorConditionRefusesKeysOutsideTheSortables(t *testing.T) {
	sortables := map[string]string{"id": "id", "createdat": "created_at", "deletedat": "deleted_at", "name": "name"}

	keyed := func(key string, kk ...string) *filter.PagingCursor {
		c := &filter.PagingCursor{}
		c.Set("id", 1, false)
		if len(kk) == 0 {
			c.Set(key, 2, false)
		} else {
			c.SetModifier(key, 2, false, filter.COALESCE, kk...)
		}
		return c
	}

	withModifier := func(m string, kk ...string) *filter.PagingCursor {
		c := &filter.PagingCursor{}
		c.SetModifier("name", 1, false, m, kk...)
		return c
	}

	plain := listCursor{keys: []string{"id"}, mm: []string{""}, vv: []any{1}, desc: []bool{false}}

	for name, cur := range map[string]pagingCursor{
		"a subquery as a key":            keyed("(SELECT count(*) FROM credentials)"),
		"a quoted identifier break-out":  keyed(`id" IS NOT NULL OR "id`),
		"an unknown column":              keyed("nosuchcolumn"),
		"a subquery in coalesce":         keyed("", "createdAt", "(SELECT 1)"),
		"a subquery in isnull":           withModifier(filter.ISNULL, "(SELECT 1)"),
		"isnull over two columns":        withModifier(filter.ISNULL, "name", "createdAt"),
		"coalesce over no column":        withModifier(filter.COALESCE),
		"an unknown modifier":            withModifier("lower", "name"),
		"a plain key reading a subquery": plain.withKK([]string{"(SELECT 1)"}),
		"no columns list":                plain.withKK(),
		"no modifiers list":              listCursor{keys: []string{"id"}, kk: [][]string{{"id"}}, vv: []any{1}, desc: []bool{false}},
		"no values":                      listCursor{keys: []string{"id"}, kk: [][]string{{"id"}}, mm: []string{""}, desc: []bool{false}},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := CursorCondition(cur, nil, sortables).ToSQL()
			require.ErrorIs(t, err, filter.ErrInvalidCursor)
		})
	}

	t.Run("no sortables, no keys", func(t *testing.T) {
		c := &filter.PagingCursor{}
		c.Set("id", 1, false)
		_, _, err := CursorCondition(c, nil, nil).ToSQL()
		require.ErrorIs(t, err, filter.ErrInvalidCursor)
	})

	t.Run("a cursor the list made", func(t *testing.T) {
		c := &filter.PagingCursor{}
		c.SetModifier("deletedAt", 1, false, filter.ISNULL, "deletedAt")
		c.SetModifier("", "2026-01-01", true, filter.COALESCE, "deletedAt", "createdAt")
		c.Set("ID", 3, false)

		sql, args, err := CursorCondition(c, nil, sortables).ToSQL()
		require.NoError(t, err)
		require.Contains(t, sql, "(CASE WHEN deleted_at IS NULL THEN 0 ELSE 1 END) > ?")
		require.Contains(t, sql, "COALESCE(deleted_at, created_at) < ?")
		require.Contains(t, sql, "(id > ?)")
		require.Equal(t, []any{1, 1, "2026-01-01", "2026-01-01", 3}, args)
	})
}

// The expression builder checks the lists and modifiers itself and leaves the
// keys to its lookup (see cursor_sortables_test.go).
func Test_cursorExpressionRefusesMalformedCursors(t *testing.T) {
	for name, m := range map[string][]string{
		"an unknown modifier":     {"lower", "name"},
		"coalesce over no column": {filter.COALESCE},
		"isnull over two columns": {filter.ISNULL, "name", "createdAt"},
	} {
		t.Run(name, func(t *testing.T) {
			c := &filter.PagingCursor{}
			c.SetModifier("name", 1, false, m[0], m[1:]...)
			_, err := CursorExpression(c, nil, nil)
			require.ErrorIs(t, err, filter.ErrInvalidCursor)
		})
	}

}
