package rdbms

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	automationType "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// SearchAutomationRuns lists the runs of every engine — TAQ executions,
// workflow sessions and Corredor script runs — as one set, newest first, paged
// on (created_at, id)
func (s Store) SearchAutomationRuns(ctx context.Context, f automationType.RunFilter) (_ automationType.RunSet, _ automationType.RunFilter, err error) {
	var (
		cur      = f.PageCursor
		backward = cur != nil && cur.ROrder
		after    *runKey
	)

	f.PrevPage, f.NextPage, f.PageCursor = nil, nil, nil

	if cur != nil {
		if after, err = runKeyFromCursor(cur); err != nil {
			return nil, f, err
		}
	}

	union, err := s.automationRunsUnion(f, after, backward)
	if err != nil || union == nil {
		return automationType.RunSet{}, f, err
	}

	order := []exp.OrderedExpression{goqu.C("created_at").Desc(), goqu.C("id").Desc()}
	if backward {
		order = []exp.OrderedExpression{goqu.C("created_at").Asc(), goqu.C("id").Asc()}
	}

	query := s.Dialect.GOQU().From(union.As("runs")).Order(order...)
	if f.Limit > 0 {
		query = query.Limit(f.Limit + 1)
	}

	set, err := s.scanAutomationRuns(ctx, query)
	if err != nil {
		return nil, f, err
	}

	more := f.Limit > 0 && uint(len(set)) > f.Limit
	if more {
		set = set[:f.Limit]
	}

	if backward {
		for i, j := 0, len(set)-1; i < j; i, j = i+1, j-1 {
			set[i], set[j] = set[j], set[i]
		}
	}

	if len(set) > 0 {
		first, last := set[0], set[len(set)-1]

		// paging back always leaves a page ahead; paging forward leaves one
		// behind once a cursor was used
		if (backward && more) || (!backward && cur != nil) {
			f.PrevPage = runCursor(first, true)
		}
		if backward || more {
			f.NextPage = runCursor(last, false)
		}
	}

	if f.IncTotal {
		if f.Total, err = s.countAutomationRuns(ctx, f); err != nil {
			return nil, f, err
		}
	}

	return set, f, nil
}

// runKey is the position of a run in the newest-first order
type runKey struct {
	at time.Time
	id uint64
}

func runCursor(r *automationType.Run, backward bool) *filter.PagingCursor {
	cur := &filter.PagingCursor{LThen: !backward, ROrder: backward}
	cur.Set("createdAt", r.StartedAt, true)
	cur.Set("id", r.RunID, true)
	return cur
}

// runKeyFromCursor reads a cursor made by runCursor; one decoded from its
// encoded form carries the time as text
func runKeyFromCursor(cur *filter.PagingCursor) (*runKey, error) {
	vv := cur.Values()
	if len(vv) != 2 {
		return nil, filter.ErrInvalidCursor
	}

	k := &runKey{}
	switch v := vv[0].(type) {
	case time.Time:
		k.at = v
	case string:
		at, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			return nil, filter.ErrInvalidCursor
		}
		k.at = at
	default:
		return nil, filter.ErrInvalidCursor
	}

	switch v := vv[1].(type) {
	case uint64:
		k.id = v
	case int64:
		k.id = uint64(v)
	default:
		return nil, filter.ErrInvalidCursor
	}

	k.at = k.at.UTC()
	return k, nil
}

// automationRunsUnion is the filtered runs of each engine the filter asks
// for, unioned; nil when no engine can match
func (s Store) automationRunsUnion(f automationType.RunFilter, after *runKey, backward bool) (*goqu.SelectDataset, error) {
	var branches []*goqu.SelectDataset

	if f.Script == "" && (f.Kind == "" || f.Kind == automationType.RunKindWorkflow) {
		b, err := s.workflowRunsBranch(f, after, backward)
		if err != nil {
			return nil, err
		}
		if b != nil {
			branches = append(branches, b)
		}
	}

	if f.Script == "" && (f.Kind == "" || f.Kind == automationType.RunKindTAQ) {
		b, err := s.taqRunsBranch(f, after, backward)
		if err != nil {
			return nil, err
		}
		if b != nil {
			branches = append(branches, b)
		}
	}

	if f.Kind == "" || f.Kind == automationType.RunKindScript {
		b, err := s.scriptRunsBranch(f, after, backward)
		if err != nil {
			return nil, err
		}
		if b != nil {
			branches = append(branches, b)
		}
	}

	if len(branches) == 0 {
		return nil, nil
	}

	union := branches[0]
	for _, b := range branches[1:] {
		union = union.UnionAll(b)
	}

	return union, nil
}

func (s Store) workflowRunsBranch(f automationType.RunFilter, after *runKey, backward bool) (*goqu.SelectDataset, error) {
	where := runKeyset("s", after, backward)

	if len(f.Status) > 0 {
		var codes []any
		for _, st := range f.Status {
			for _, c := range automationType.WorkflowRunStatuses(st) {
				codes = append(codes, int(c))
			}
		}
		if len(codes) == 0 {
			return nil, nil
		}
		where = append(where, goqu.I("s.status").In(codes...))
	}

	if f.RunID > 0 {
		where = append(where, goqu.I("s.id").Eq(f.RunID))
	}

	if f.AutomationID > 0 {
		where = append(where, goqu.I("s.rel_workflow").Eq(f.AutomationID))
	}

	if f.Scope != nil {
		scoped, ok := runScopeCondition("s.rel_workflow", "w.id", f.Scope.Workflows, f.Scope.OrphanWorkflows)
		if !ok {
			return nil, nil
		}
		where = append(where, scoped)
	}

	name, err := s.Dialect.JsonExtractUnquote(goqu.I("w.meta"), "name")
	if err != nil {
		return nil, err
	}

	status := goqu.Case().Value(goqu.I("s.status")).
		When(int(automationType.SessionStarted), automationType.RunRunning).
		When(int(automationType.SessionPrompted), automationType.RunWaiting).
		When(int(automationType.SessionSuspended), automationType.RunWaiting).
		When(int(automationType.SessionFailed), automationType.RunFailed).
		When(int(automationType.SessionCompleted), automationType.RunCompleted).
		Else(automationType.RunCancelled)

	return s.Dialect.GOQU().
		From(automationSessionTable.As("s")).
		LeftJoin(automationWorkflowTable.As("w"), goqu.On(goqu.I("w.id").Eq(goqu.I("s.rel_workflow")))).
		Select(
			goqu.I("s.id").As("id"),
			goqu.L("?", automationType.RunKindWorkflow).As("kind"),
			goqu.I("s.rel_workflow").As("automation_id"),
			goqu.COALESCE(goqu.I("w.handle"), "").As("automation_handle"),
			goqu.COALESCE(name, "").As("automation_name"),
			status.As("status"),
			goqu.I("s.event_type").As("event_type"),
			goqu.I("s.resource_type").As("resource_type"),
			goqu.L("''").As("entry_point"),
			goqu.I("s.error").As("error"),
			goqu.I("s.created_by").As("created_by"),
			goqu.I("s.created_at").As("created_at"),
			goqu.I("s.completed_at").As("completed_at"),
		).
		Where(where...), nil
}

func (s Store) taqRunsBranch(f automationType.RunFilter, after *runKey, backward bool) (*goqu.SelectDataset, error) {
	where := runKeyset("e", after, backward)

	if len(f.Status) > 0 {
		var raw []any
		for _, st := range f.Status {
			for _, r := range automationType.TaqRunStatuses(st) {
				raw = append(raw, r)
			}
		}
		if len(raw) == 0 {
			return nil, nil
		}
		where = append(where, goqu.I("e.status").In(raw...))
	}

	if f.RunID > 0 {
		where = append(where, goqu.I("e.id").Eq(f.RunID))
	}

	if f.AutomationID > 0 {
		where = append(where, goqu.I("e.rel_automation").Eq(f.AutomationID))
	}

	if f.Scope != nil {
		scoped, ok := runScopeCondition("e.rel_automation", "a.id", f.Scope.NgAutomations, f.Scope.OrphanTAQs)
		if !ok {
			return nil, nil
		}
		where = append(where, scoped)
	}

	name, err := s.Dialect.JsonExtractUnquote(goqu.I("a.meta"), "short")
	if err != nil {
		return nil, err
	}

	status := goqu.Case().Value(goqu.I("e.status")).
		When("created", automationType.RunRunning).
		When("running", automationType.RunRunning).
		When("paused", automationType.RunWaiting).
		Else(goqu.I("e.status"))

	return s.Dialect.GOQU().
		From(automationNgExecutionTable.As("e")).
		LeftJoin(automationNgAutomationTable.As("a"), goqu.On(goqu.I("a.id").Eq(goqu.I("e.rel_automation")))).
		Select(
			goqu.I("e.id").As("id"),
			goqu.L("?", automationType.RunKindTAQ).As("kind"),
			goqu.I("e.rel_automation").As("automation_id"),
			goqu.COALESCE(goqu.I("a.handle"), "").As("automation_handle"),
			goqu.COALESCE(name, "").As("automation_name"),
			status.As("status"),
			goqu.I("e.event_type").As("event_type"),
			goqu.I("e.resource_type").As("resource_type"),
			goqu.I("e.entry_point").As("entry_point"),
			goqu.I("e.error").As("error"),
			goqu.I("e.created_by").As("created_by"),
			goqu.I("e.created_at").As("created_at"),
			goqu.I("e.completed_at").As("completed_at"),
		).
		Where(where...), nil
}

// runScopeCondition lets through the runs of the listed automations, and
// those whose automation (joined as joinedID) no longer exists when orphans is
// set; false when it lets nothing through
func runScopeCondition(rel, joinedID string, ids []uint64, orphans bool) (exp.Expression, bool) {
	var or []exp.Expression

	if len(ids) > 0 {
		in := make([]any, len(ids))
		for i, id := range ids {
			in[i] = id
		}
		or = append(or, goqu.I(rel).In(in...))
	}

	if orphans {
		or = append(or, goqu.I(joinedID).IsNull())
	}

	if len(or) == 0 {
		return nil, false
	}

	return goqu.Or(or...), true
}

// runKeyset is the condition for the runs past k in the newest-first order,
// or before it when paging backward
func runKeyset(alias string, k *runKey, backward bool) []exp.Expression {
	if k == nil {
		return nil
	}

	var (
		at = goqu.I(alias + ".created_at")
		id = goqu.I(alias + ".id")
	)

	if backward {
		return []exp.Expression{goqu.Or(at.Gt(k.at), goqu.And(at.Eq(k.at), id.Gt(k.id)))}
	}

	return []exp.Expression{goqu.Or(at.Lt(k.at), goqu.And(at.Eq(k.at), id.Lt(k.id)))}
}

func (s Store) countAutomationRuns(ctx context.Context, f automationType.RunFilter) (uint, error) {
	union, err := s.automationRunsUnion(f, nil, false)
	if err != nil || union == nil {
		return 0, err
	}

	aux := struct {
		Count uint `db:"count"`
	}{}

	query := s.Dialect.GOQU().From(union.As("runs")).Select(goqu.COUNT(goqu.Star()).As("count"))
	return aux.Count, s.QueryOne(ctx, query, &aux)
}

func (s Store) scanAutomationRuns(ctx context.Context, query *goqu.SelectDataset) (automationType.RunSet, error) {
	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("could not query automation runs: %w", err)
	}

	defer rows.Close()

	set := make(automationType.RunSet, 0)
	for rows.Next() {
		var (
			r       = &automationType.Run{}
			errText sql.NullString
		)

		err = rows.Scan(
			&r.RunID, &r.Kind, &r.AutomationID, &r.AutomationHandle, &r.AutomationName, &r.Status,
			&r.EventType, &r.ResourceType, &r.EntryPoint, &errText, &r.StartedBy, &r.StartedAt, &r.CompletedAt,
		)
		if err != nil {
			return nil, err
		}

		r.Error = errText.String
		set = append(set, r)
	}

	return set, rows.Err()
}
