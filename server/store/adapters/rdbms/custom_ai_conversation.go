package rdbms

import (
	"context"

	"github.com/doug-martin/goqu/v9"
)

// AiConversationStarters are the people who started the agent's conversations
// still kept, each once.
func (s *Store) AiConversationStarters(ctx context.Context, agentID uint64) ([]uint64, error) {
	query := s.Dialect.GOQU().
		From(aiConversationTable).
		Select(goqu.C("created_by")).
		Distinct().
		Where(
			goqu.C("rel_agent").Eq(agentID),
			goqu.C("deleted_at").IsNull(),
			goqu.C("created_by").Gt(0),
		).
		Order(goqu.C("created_by").Asc())

	return s.scanUint64s(ctx, query)
}
