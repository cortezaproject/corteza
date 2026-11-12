package rdbms

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// McpSessionIDs lists the sessions q picks, newest first.
//
// A session is a group of its calls: with a root project, the calls into that
// chain and those naming no project, kept when at least one went into the
// chain; without one, all of them. Its status is that group's: applied when a
// call wrote, else denied when one was refused, else failed when one failed,
// else read only.
func (s *Store) McpSessionIDs(ctx context.Context, q types.McpSessionQuery) (out []uint64, err error) {
	where, having := mcpSessionScope(q)
	if q.BeforeSessionID > 0 {
		where = append(where, goqu.I("c.rel_session").Lt(q.BeforeSessionID))
	}
	if st := mcpStatusPredicate(q.Statuses); st != nil {
		having = append(having, st)
	}

	query := s.Dialect.GOQU().
		From(goqu.T(mcpToolCallTable.GetTable()).As("c")).
		Join(goqu.T(mcpSessionTable.GetTable()).As("s"), goqu.On(goqu.I("s.id").Eq(goqu.I("c.rel_session")))).
		Select(goqu.I("c.rel_session")).
		Where(where...).
		GroupBy(goqu.I("c.rel_session")).
		Order(goqu.I("c.rel_session").Desc())
	if len(having) > 0 {
		query = query.Having(having...)
	}
	if q.Limit > 0 {
		query = query.Limit(q.Limit)
	}

	return s.scanUint64s(ctx, query)
}

// McpSessionFacets are the people, MCP clients and chain roots of the sessions
// in q's scope; its own filters, page and statuses are not applied.
func (s *Store) McpSessionFacets(ctx context.Context, q types.McpSessionQuery) (*types.McpSessionFacets, error) {
	scope := types.McpSessionQuery{RootProjectID: q.RootProjectID}
	ids, err := s.McpSessionIDs(ctx, scope)
	if err != nil {
		return nil, err
	}
	out := &types.McpSessionFacets{UserIDs: []uint64{}, ClientNames: []string{}, RootProjectIDs: []uint64{}}
	if len(ids) == 0 {
		return out, nil
	}

	people := s.Dialect.GOQU().
		From(mcpSessionTable).
		Select(goqu.C("rel_user")).
		Distinct().
		Where(goqu.C("id").In(ids)).
		Order(goqu.C("rel_user").Asc())
	if out.UserIDs, err = s.scanUint64s(ctx, people); err != nil {
		return nil, err
	}

	clients := s.Dialect.GOQU().
		From(mcpSessionTable).
		Select(goqu.C("client_name")).
		Distinct().
		Where(goqu.C("id").In(ids), goqu.C("client_name").Neq("")).
		Order(goqu.C("client_name").Asc())
	rows, err := s.Query(ctx, clients)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return nil, err
		}
		out.ClientNames = append(out.ClientNames, name)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	if q.RootProjectID == 0 {
		roots := s.Dialect.GOQU().
			From(mcpToolCallTable).
			Select(goqu.C("rel_root_project")).
			Distinct().
			Where(goqu.C("rel_session").In(ids)).
			Order(goqu.C("rel_root_project").Asc())
		if out.RootProjectIDs, err = s.scanUint64s(ctx, roots); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// mcpSessionScope is what keeps a session in q's scope: conditions on its
// calls and its row, and on its group of calls.
func mcpSessionScope(q types.McpSessionQuery) (where, having []exp.Expression) {
	if q.RootProjectID > 0 {
		where = append(where, goqu.I("c.rel_root_project").In(q.RootProjectID, 0))
		having = append(having, goqu.SUM(callWhen(goqu.I("c.rel_root_project").Eq(q.RootProjectID))).Gt(0))
	}
	if len(q.ProjectIDs) > 0 {
		having = append(having, goqu.SUM(callWhen(goqu.I("c.rel_root_project").In(q.ProjectIDs))).Gt(0))
	}
	if len(q.UserIDs) > 0 {
		where = append(where, goqu.I("s.rel_user").In(q.UserIDs))
	}
	if len(q.ClientNames) > 0 {
		where = append(where, goqu.I("s.client_name").In(q.ClientNames))
	}
	if q.From != nil {
		where = append(where, goqu.I("s.created_at").Gte(*q.From))
	}
	if search := strings.TrimSpace(q.Search); search != "" {
		like := "%" + search + "%"
		match := []exp.Expression{goqu.I("c.tool").ILike(like), goqu.I("s.client_name").ILike(like)}
		if len(q.SearchUserIDs) > 0 {
			match = append(match, goqu.I("s.rel_user").In(q.SearchUserIDs))
		}
		having = append(having, goqu.SUM(callWhen(goqu.Or(match...))).Gt(0))
	}
	return where, having
}

// mcpStatusPredicate keeps the groups whose status is one of statuses; nil
// when none is asked for.
func mcpStatusPredicate(statuses []string) exp.Expression {
	count := func(outcome string) exp.SQLFunctionExpression {
		return goqu.SUM(callWhen(goqu.I("c.outcome").Eq(outcome)))
	}
	writes, denials, failures := count(types.McpCallWrite), count(types.McpCallDenied), count(types.McpCallFailed)

	var any []exp.Expression
	for _, st := range statuses {
		switch st {
		case types.McpSessionApplied:
			any = append(any, writes.Gt(0))
		case types.McpSessionDenied:
			any = append(any, goqu.And(writes.Eq(0), denials.Gt(0)))
		case types.McpSessionFailed:
			any = append(any, goqu.And(writes.Eq(0), denials.Eq(0), failures.Gt(0)))
		case types.McpSessionReadOnly:
			any = append(any, goqu.And(writes.Eq(0), denials.Eq(0), failures.Eq(0)))
		}
	}
	if len(any) == 0 {
		return nil
	}
	return goqu.Or(any...)
}

// callWhen counts 1 for a call that meets cond. The counts are literals: as
// bound parameters Postgres takes them for text, which it cannot sum.
func callWhen(cond exp.Expression) exp.CaseExpression {
	return goqu.Case().When(cond, goqu.L("1")).Else(goqu.L("0"))
}

func (s *Store) scanUint64s(ctx context.Context, query *goqu.SelectDataset) ([]uint64, error) {
	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]uint64, 0)
	for rows.Next() {
		var v uint64
		if err = rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
