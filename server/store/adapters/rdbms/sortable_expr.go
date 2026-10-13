package rdbms

import (
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers"
	"github.com/doug-martin/goqu/v9"
)

// exprSortPrefix marks a sortable computed by a SQL expression from the
// sortableExprs registry rather than read from a column.
const exprSortPrefix = "expr:"

// sortableExprs are the SQL expressions a "expr:<key>" sortable orders by,
// keyed by the sortableExpr.expr of the model attribute that declares it.
// Each gets the filter of the query it sorts, for parameters the database
// does not hold.
var sortableExprs = map[string]func(d drivers.Dialect, filter any) (goqu.Expression, error){
	"roleMemberCount":      roleMemberCountExpr,
	"userGroupMemberCount": userGroupMemberCountExpr,
}

// userGroupMemberCountExpr is the live users of the outer query's group, as
// a correlated subquery to sort groups by.
func userGroupMemberCountExpr(d drivers.Dialect, _ any) (goqu.Expression, error) {
	return d.GOQU().
		From(userTable.As("u")).
		Select(goqu.COUNT(goqu.Star())).
		Where(
			goqu.I("u.rel_user_group").Eq(goqu.I("user_groups.id")),
			goqu.I("u.deleted_at").IsNull(),
		), nil
}

// sortParamsDialect is a dialect carrying the filter of the query being
// built, which the shared sort and cursor helpers pass through untouched.
type sortParamsDialect struct {
	drivers.Dialect
	filter any
}

// withSortParams hands the query's filter to its sortable expressions.
func withSortParams(d drivers.Dialect, filter any) drivers.Dialect {
	return sortParamsDialect{Dialect: d, filter: filter}
}

func sortableExpr(dialect drivers.Dialect, key string) (goqu.Expression, error) {
	fn, ok := sortableExprs[key]
	if !ok {
		return nil, fmt.Errorf("unknown sortable expression: %s", key)
	}

	if dialect == nil {
		return nil, fmt.Errorf("cannot build sortable expression without dialect: %s", key)
	}

	var filter any
	if d, ok := dialect.(sortParamsDialect); ok {
		filter = d.filter
	}

	return fn(dialect, filter)
}

// usesSortableExpr tells whether any of the sort's columns is computed by a
// SQL expression.
func usesSortableExpr(sort filter.SortExprSet, sortables map[string]string) bool {
	for _, s := range sort {
		for _, col := range s.Columns() {
			if strings.HasPrefix(sortables[strings.ToLower(col)], exprSortPrefix) {
				return true
			}
		}
	}

	return false
}
