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

// SetAiConversationTitle names a conversation that has no title; one named in
// the meantime keeps its name, and nothing else in it changes.
func (s *Store) SetAiConversationTitle(ctx context.Context, id uint64, title string) error {
	query := s.Dialect.GOQU().
		Update(aiConversationTable).
		Set(goqu.Record{"title": title}).
		Where(
			goqu.C("id").Eq(id),
			goqu.Or(goqu.C("title").IsNull(), goqu.C("title").Eq("")),
		)

	return s.Exec(ctx, query)
}
