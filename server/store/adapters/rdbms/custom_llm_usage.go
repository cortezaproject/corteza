package rdbms

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/store/adapters/rdbms/ql"
	systemType "github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// llmUsageGroupColumns maps a grouping to the column it groups on; the day is
// computed through the dialect's own date truncation.
var llmUsageGroupColumns = map[string]string{
	systemType.LlmUsageByProvider:     "rel_llm_provider",
	systemType.LlmUsageByModel:        "model",
	systemType.LlmUsageByAgent:        "rel_agent",
	systemType.LlmUsageByConversation: "rel_conversation",
}

// SumLlmUsage sums calls and tokens over a range, grouped by the columns the
// filter names. With no grouping it returns one row of totals.
func (s *Store) SumLlmUsage(ctx context.Context, f systemType.LlmUsageSumFilter) (out []systemType.LlmUsageSum, err error) {
	created := goqu.C("created_at")
	where := []exp.Expression{created.Gte(f.From), created.Lt(f.To)}
	if f.AgentID > 0 {
		where = append(where, goqu.C("rel_agent").Eq(f.AgentID))
	}
	if f.LlmProviderID > 0 {
		where = append(where, goqu.C("rel_llm_provider").Eq(f.LlmProviderID))
	}
	if len(f.LlmProviderIDs) > 0 {
		where = append(where, goqu.C("rel_llm_provider").In(f.LlmProviderIDs))
	}

	// the grouped values are computed in a subquery so the outer GROUP BY
	// names plain columns; grouping by an expression that holds placeholders
	// fails on postgres
	inner := []any{
		goqu.C("input_tokens"), goqu.C("cache_read_tokens"),
		goqu.C("cache_write_tokens"), goqu.C("output_tokens"),
	}
	group := make([]any, 0, len(f.By))
	for _, by := range f.By {
		if by == systemType.LlmUsageByDay {
			day, err := s.Dialect.ExprHandler(&ql.ASTNode{Ref: "date"}, created)
			if err != nil {
				return nil, err
			}
			inner = append(inner, exp.NewAliasExpression(day, "g_day"))
			group = append(group, goqu.C("g_day"))
			continue
		}

		col, ok := llmUsageGroupColumns[by]
		if !ok {
			return nil, fmt.Errorf("unknown token usage grouping %q", by)
		}
		inner = append(inner, goqu.C(col).As("g_"+by))
		group = append(group, goqu.C("g_"+by))
	}

	scoped := s.Dialect.GOQU().From(llmUsageTable).Select(inner...).Where(where...)

	cols := append(append([]any{}, group...),
		goqu.COUNT(goqu.Star()).As("calls"),
		goqu.COALESCE(goqu.SUM("input_tokens"), 0).As("input_tokens"),
		goqu.COALESCE(goqu.SUM("cache_read_tokens"), 0).As("cache_read_tokens"),
		goqu.COALESCE(goqu.SUM("cache_write_tokens"), 0).As("cache_write_tokens"),
		goqu.COALESCE(goqu.SUM("output_tokens"), 0).As("output_tokens"),
	)

	query := s.Dialect.GOQU().From(scoped.As("scoped")).Select(cols...)
	if len(group) > 0 {
		query = query.GroupBy(group...)
	}

	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	out = make([]systemType.LlmUsageSum, 0)
	for rows.Next() {
		var (
			sum  systemType.LlmUsageSum
			keys = make([]any, len(f.By))
			dest = make([]any, 0, len(f.By)+5)
		)

		for i := range keys {
			dest = append(dest, &keys[i])
		}
		dest = append(dest, &sum.Calls, &sum.InputTokens, &sum.CacheReadTokens, &sum.CacheWriteTokens, &sum.OutputTokens)

		if err = rows.Scan(dest...); err != nil {
			return nil, err
		}

		if sum.Calls == 0 {
			continue
		}

		for i, by := range f.By {
			switch by {
			case systemType.LlmUsageByDay:
				sum.Day = statsDay(keys[i])
			case systemType.LlmUsageByProvider:
				sum.LlmProviderID = llmUsageID(keys[i])
			case systemType.LlmUsageByModel:
				sum.Model = statsKey(keys[i])
			case systemType.LlmUsageByAgent:
				sum.AgentID = llmUsageID(keys[i])
			case systemType.LlmUsageByConversation:
				sum.ConversationID = llmUsageID(keys[i])
			}
		}

		out = append(out, sum)
	}

	return out, rows.Err()
}

// llmUsageID reads a grouped ID column whatever type the driver scanned it as.
func llmUsageID(v any) uint64 {
	switch n := v.(type) {
	case int64:
		return uint64(n)
	case uint64:
		return n
	case int:
		return uint64(n)
	}

	var id uint64
	_, _ = fmt.Sscan(statsKey(v), &id)
	return id
}
