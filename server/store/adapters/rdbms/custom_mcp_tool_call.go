package rdbms

import (
	"context"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// McpSessionIDsInProject lists the sessions with a call in a project chain,
// newest first: up to limit of them, older than beforeSessionID when given.
func (s *Store) McpSessionIDsInProject(ctx context.Context, rootProjectID, beforeSessionID uint64, limit uint) (out []uint64, err error) {
	where := []exp.Expression{goqu.C("rel_root_project").Eq(rootProjectID)}
	if beforeSessionID > 0 {
		where = append(where, goqu.C("rel_session").Lt(beforeSessionID))
	}

	query := s.Dialect.GOQU().
		From(mcpToolCallTable).
		Select(goqu.C("rel_session")).
		Distinct().
		Where(where...).
		Order(goqu.C("rel_session").Desc())
	if limit > 0 {
		query = query.Limit(limit)
	}

	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out = make([]uint64, 0)
	for rows.Next() {
		var sessionID uint64
		if err = rows.Scan(&sessionID); err != nil {
			return nil, err
		}
		out = append(out, sessionID)
	}
	return out, rows.Err()
}
