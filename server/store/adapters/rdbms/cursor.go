package rdbms

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

type (
	cursorCondition struct {
		cur          pagingCursor
		keyMapper    cursorKeyMapper
		sortableCols map[string]string

		// NULLs sort after values ascending (Postgres) instead of before them
		nullsLast bool
	}

	pagingCursor interface {
		Keys() []string
		KK() [][]string
		Modifiers() []string
		Values() []interface{}
		IsLThen() bool
		Desc() []bool
		IsROrder() bool
	}

	KeyMap struct {
		FieldCast    string
		TypeCast     string
		TypeCastPtrn string
	}

	// translates field to (store) column
	// this helps us with upper/lower case, underscore/camel-case and
	// when using fields on records
	//
	// @todo extend the return args to provide additional info (like is-nullable)
	//       to avoid IS NULL checks (see sql() fn)
	cursorKeyMapper func(string) (KeyMap, error)

	// sqlCursorValue is a cursor value the database evaluates, NULL-ness included
	sqlCursorValue struct{ exp.LiteralExpression }
)

// SQLCursorValue wraps a typed SQL expression so the cursor condition checks
// its NULL-ness in SQL instead of on the raw Go value
func SQLCursorValue(e exp.Expression) exp.Expression {
	return sqlCursorValue{exp.NewLiteralExpression("?", e)}
}

// checkCursor refuses a cursor whose lists disagree, whose modifier is not
// one a sort can carry, or, given sortable, whose key or columns are not the
// list's sortables. A COALESCE key reads only its columns; its own name is not
// used in SQL.
func checkCursor(cur pagingCursor, sortable func(col string) bool) error {
	var (
		cc = cur.Keys()
		kk = cur.KK()
		mm = cur.Modifiers()
		n  = len(cc)
	)

	if len(kk) != n || len(mm) != n || len(cur.Values()) != n || len(cur.Desc()) != n {
		return filter.ErrInvalidCursor
	}

	for i := range cc {
		cols := kk[i]

		switch strings.ToLower(mm[i]) {
		case "":
			cols = append([]string{cc[i]}, cols...)
		case filter.COALESCE:
			if len(cols) == 0 {
				return filter.ErrInvalidCursor
			}
		case filter.ISNULL:
			if len(cols) != 1 {
				return filter.ErrInvalidCursor
			}
		default:
			return filter.ErrInvalidCursor
		}

		if sortable == nil {
			continue
		}

		for _, col := range cols {
			if !sortable(col) {
				return filter.ErrInvalidCursor
			}
		}
	}

	return nil
}

func cursorWithSorting(dialect drivers.Dialect, cursor *filter.PagingCursor, sortableCols map[string]string) ([]goqu.Expression, error) {
	sortable := func(col string) bool {
		_, ok := sortableCols[strings.ToLower(col)]
		return ok
	}

	if err := checkCursor(cursor, sortable); err != nil {
		return nil, err
	}

	// If any sortable maps to a JSON sentinel (e.g. "json:meta.name"), fall
	// back to the expression-based CursorExpression which can produce
	// dialect-aware identifiers (postgres ->>, mysql JSON_EXTRACT, etc.). The
	// legacy raw-SQL CursorCondition cannot represent that.
	if dialect != nil && hasJSONSortable(sortableCols) {
		identLookup := func(col string) (exp.Expression, error) {
			v, ok := sortableCols[strings.ToLower(col)]
			if !ok {
				return nil, filter.ErrInvalidCursor
			}

			e, err := sortColumnExpr(dialect, v)
			if err != nil {
				return nil, err
			}
			return exp.NewLiteralExpression("?", e), nil
		}
		e, err := CursorExpression(cursor, identLookup, nil)
		if err != nil {
			return nil, err
		}
		if e == nil {
			return nil, nil
		}
		return []goqu.Expression{e}, nil
	}

	cc := CursorCondition(cursor, nil, sortableCols)
	cc.nullsLast = dialect != nil && dialect.Nuances().NullsSortLast

	sql, args, err := cc.ToSQL()
	if err != nil {
		return nil, err
	}

	return []goqu.Expression{goqu.Literal(sql, args...)}, nil
}

func hasJSONSortable(sortableCols map[string]string) bool {
	for _, v := range sortableCols {
		if strings.HasPrefix(v, "json:") || strings.HasPrefix(v, exprSortPrefix) {
			return true
		}
	}
	return false
}

// CursorCondition builds a complex condition to filter rows before/after row that
// the paging cursor points to
func CursorCondition(pc pagingCursor, keyMapper cursorKeyMapper, sortableCols map[string]string) *cursorCondition {
	if keyMapper == nil {
		keyMapper = func(s string) (KeyMap, error) {
			return KeyMap{
				FieldCast:    s,
				TypeCast:     s,
				TypeCastPtrn: "%s",
			}, nil
		}
	}

	return &cursorCondition{cur: pc, keyMapper: keyMapper, sortableCols: sortableCols}
}

func (c *cursorCondition) ToSQL() (string, []interface{}, error) {
	sql, err := c.sql()
	if err != nil {
		return "", nil, err
	}

	return sql, c.values(), nil
}

// generates all values that we need for the generated condition SQL
func (c *cursorCondition) values() []interface{} {
	if len(c.cur.Keys()) == 0 {
		return nil
	}

	l := len(c.cur.Values())
	vv := make([]interface{}, 0, l*2-1)
	for i, v := range c.cur.Values() {
		vv = append(vv, v)
		if i < l-1 {
			// for all but 1st, use values 2 times.
			vv = append(vv, v)
		}
	}

	return vv
}

// builds cursor SQL expression
//
// this could be simple (f1, f2, ...) < (v1, v2, ...) but we need  to be a bit careful with NULL values
// So we need (f1 < v1 OR (f1 = v1 AND f2 < v2) pattern, extended to:
// ((f1 IS NULL AND v1 IS NOT NULL) OR f1 < v1 OR (((f1 IS NULL AND v1 IS NULL) OR f1 = v1) AND (f2...)
//
// Due to issues with param biding & types in Postgres (using ? IS NULL results in an error), we need do
// check (on app-side) if value is nil to replace "? IS (NOT) NULL" check with TRUE/FALSE constants.
func (c *cursorCondition) sql() (cnd string, err error) {
	const (
		// we start with this
		baseTpl = "((%s IS %s AND %s) OR (%s %s %s))"

		// and then wrap each iteration with base and this
		wrapTpl = "(%s OR (((%s IS NULL AND %s) OR %s = %s) AND %s))"
	)

	var (
		cc = c.cur.Keys()
		kk = c.cur.KK()
		mm = c.cur.Modifiers()
		vv = c.cur.Values()

		ltOp = map[bool]string{
			true:  "<",
			false: ">",
		}

		notOp = map[bool]string{
			true:  "NOT NULL",
			false: "NULL",
		}

		// Little utility to know for sure if some value is nil or not
		//
		// Interface variables can be a bit tricky here, so this is required.
		nilCheck = func(i interface{}) bool {
			if i == nil {
				return true
			}
			switch reflect.TypeOf(i).Kind() {
			case reflect.Ptr, reflect.Map, reflect.Array, reflect.Chan, reflect.Slice:
				return reflect.ValueOf(i).IsNil()
			}
			return false
		}

		// Modifying this function to use expressions instead of constant boolean
		// values because MSSQL doesn't have those.
		//
		// @todo rethink and redo the whole/all of the filtering logic surrounding paging
		// cursors to make them consistent/reusable
		isNull = func(i int, neg bool) string {
			if (nilCheck(vv[i]) && !neg) || (!nilCheck(vv[i]) && neg) {
				return "1=1"
			}

			return "1=0"
		}
	)

	if len(cc) == 0 {
		return
	}

	// a key reaches the SQL only as the column its sortable names
	column := func(key string) string { return c.sortableCols[strings.ToLower(key)] }

	err = checkCursor(c.cur, func(key string) bool {
		_, ok := c.sortableCols[strings.ToLower(key)]
		return ok
	})
	if err != nil {
		return "", err
	}

	// going from the last key/column to the 1st one
	for i := len(cc) - 1; i >= 0; i-- {
		// Get the key context so we know how to format fields and format typecasts
		var colName string
		switch strings.ToLower(mm[i]) {
		case filter.COALESCE:
			tmp := make([]string, len(kk[i]))
			for p, k := range kk[i] {
				tmp[p] = column(k)
			}
			colName = fmt.Sprintf("COALESCE(%s)", strings.Join(tmp, ", "))

		case filter.ISNULL:
			colName = fmt.Sprintf("(CASE WHEN %s IS NULL THEN 0 ELSE 1 END)", column(kk[i][0]))

		default:
			colName = column(cc[i])
		}

		km, err := c.keyMapper(colName)
		if err != nil {
			return "", err
		}

		// We need to cut off the values that are before the cursor (when ascending)
		// and vice-versa for descending.
		lt := c.cur.Desc()[i]
		if c.cur.IsROrder() {
			lt = !lt
		}
		op := ltOp[lt]

		// where NULLs sort last, a NULL field lies on the other side of every value
		nlt := lt
		if c.nullsLast {
			nlt = !lt
		}

		// Typecast the value so comparasement can work properly
		vc := fmt.Sprintf(km.TypeCastPtrn, "?")

		base := fmt.Sprintf(baseTpl, km.FieldCast, notOp[!nlt], isNull(i, nlt), km.TypeCast, op, vc)

		if cnd == "" {
			cnd = base
		} else {
			// wrap existing conditions (next key) and the generated base for the current key
			cnd = fmt.Sprintf(wrapTpl, base, km.FieldCast, isNull(i, false), km.TypeCast, vc, cnd)
		}
	}

	return
}

// CursorExpression builds cursor SQL expression using goqu/exp package
//
// this could be simple (f1, f2, ...) < (v1, v2, ...) but we need  to be a bit careful with NULL values
// So we need (f1 < v1 OR (f1 = v1 AND f2 < v2) pattern, extended to:
// ((f1 IS NULL AND v1 IS NOT NULL) OR f1 < v1 OR (((f1 IS NULL AND v1 IS NULL) OR f1 = v1) AND (f2...)
//
// Due to issues with param biding & types in Postgres (using ? IS NULL results in an error), we need do
// check (on app-side) if value is nil to replace "? IS (NOT) NULL" check with TRUE/FALSE constants.
func CursorExpression(
	cur *filter.PagingCursor,
	identLookup func(i string) (exp.Expression, error),
	castFn func(i string, val any) (exp.Expression, error),
) (e exp.Expression, err error) {
	var (
		cc = cur.Keys()
		vv = cur.Values()
		kk = cur.KK()
		mm = cur.Modifiers()

		value any

		ident exp.Expression

		ltOp = map[bool]exp.BooleanOperation{
			true:  exp.LtOp,
			false: exp.GtOp,
		}

		notOp = map[bool]exp.LiteralExpression{
			true:  exp.NewLiteralExpression("NOT NULL"),
			false: exp.NewLiteralExpression("NULL"),
		}

		// Little utility to know for sure if some value is nil or not
		//
		// Interface variables can be a bit tricky here, so this is required.
		nilCheck = func(i interface{}) bool {
			if i == nil {
				return true
			}
			switch reflect.TypeOf(i).Kind() {
			case reflect.Ptr, reflect.Map, reflect.Array, reflect.Chan, reflect.Slice:
				return reflect.ValueOf(i).IsNil()
			}
			return false
		}

		// Modifying this function to use expressions instead of constant boolean
		// values because MSSQL doesn't have those.
		//
		// @todo rethink and redo the whole/all of the filtering logic surrounding paging
		// cursors to make them consistent/reusable
		isValueNull = func(i int, neg bool) exp.Expression {
			if v, ok := value.(sqlCursorValue); ok {
				return exp.NewLiteralExpression(`(? IS ?)`, v.LiteralExpression, notOp[neg])
			}

			if (nilCheck(vv[i]) && !neg) || (!nilCheck(vv[i]) && neg) {
				return exp.NewLiteralExpression("1=1")
			}

			return exp.NewLiteralExpression("1=0")
		}

		curCond exp.ExpressionList
	)

	if len(cc) == 0 {
		return
	}

	// which keys and columns exist is identLookup's to answer
	if err = checkCursor(cur, nil); err != nil {
		return
	}

	// ((($1 IS NOT NULL AND FALSE) OR ($2 > $3)) OR (((? IS NULL AND FALSE) OR ? = ?) AND (("test_tbl"."id" IS NOT NULL AND FALSE) OR ("test_tbl"."id" > ?))))

	lookup := func(col string) (exp.Expression, error) {
		if identLookup != nil {
			return identLookup(col)
		}
		return exp.NewLiteralExpression("?", exp.NewIdentifierExpression("", "", col)), nil
	}

	// going from the last key/column to the 1st one
	for i := len(cc) - 1; i >= 0; i-- {
		modifier := ""
		if i < len(mm) && i < len(kk) {
			modifier = strings.ToLower(mm[i])
		}

		switch {
		case modifier == filter.COALESCE && len(kk[i]) > 0:
			parts := make([]interface{}, len(kk[i]))
			for p, col := range kk[i] {
				if parts[p], err = lookup(col); err != nil {
					return
				}
			}
			ident = exp.NewLiteralExpression("COALESCE("+strings.TrimSuffix(strings.Repeat("?, ", len(parts)), ", ")+")", parts...)

		case modifier == filter.ISNULL && len(kk[i]) == 1:
			var col exp.Expression
			if col, err = lookup(kk[i][0]); err != nil {
				return
			}
			ident = exp.NewLiteralExpression("(CASE WHEN ? IS NULL THEN 0 ELSE 1 END)", col)

		default:
			// Get the key context so we know how to format fields and format typecasts
			if ident, err = lookup(cc[i]); err != nil {
				return
			}
		}

		if castFn == nil || modifier == filter.ISNULL {
			value = vv[i]
		} else {
			value, err = castFn(cc[i], vv[i])
			if err != nil {
				return
			}
		}

		// We need to cut off the values that are before the cursor (when ascending)
		// and vice-versa for descending.
		lt := cur.Desc()[i]
		if cur.IsROrder() {
			lt = !lt
		}

		op := ltOp[lt]

		// // Typecast the value so comparison can work properly

		// Either BOTH (field and value) are NULL or field is grater-then value
		base := exp.NewExpressionList(
			exp.OrType,
			// both NULL
			exp.NewExpressionList(
				exp.AndType,
				exp.NewLiteralExpression(`(? IS ?)`, ident, notOp[!lt]),
				isValueNull(i, lt),
			),
			// or GT/LT value
			exp.NewBooleanExpression(op, ident, value),
		)

		if curCond == nil {
			curCond = base
		} else {
			curCond = exp.NewExpressionList(
				exp.OrType,
				base,
				exp.NewExpressionList(
					exp.AndType,
					exp.NewExpressionList(
						exp.OrType,
						// both NULL
						exp.NewExpressionList(
							exp.AndType,
							exp.NewLiteralExpression(`(? IS NULL)`, ident),
							isValueNull(i, false),
						),
						exp.NewBooleanExpression(exp.EqOp, ident, value),
					),
					curCond,
				),
			)
		}
	}

	return curCond.Expression(), nil
}
