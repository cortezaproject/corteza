package rdbms

import (
	"context"
	"time"

	automationType "github.com/crusttech/human/server/automation/types"
	"github.com/doug-martin/goqu/v9"
)

func (s Store) DeleteExpiredAutomationScriptRuns(ctx context.Context) error {
	return s.Exec(ctx, automationScriptRunDeleteQuery(s.Dialect.GOQU(), goqu.C("purge_at").Lt(time.Now())))
}

// scriptRunsBranch is the Corredor script runs as runs; a script has no ID, so
// its name stands in for the handle and its label for the name
func (s Store) scriptRunsBranch(f automationType.RunFilter, after *runKey, backward bool) (*goqu.SelectDataset, error) {
	if f.AutomationID > 0 || (f.Scope != nil && !f.Scope.Scripts) {
		return nil, nil
	}

	where := runKeyset("r", after, backward)

	if len(f.Status) > 0 {
		var raw []any
		for _, st := range f.Status {
			for _, r := range automationType.ScriptRunStatuses(st) {
				raw = append(raw, r)
			}
		}
		if len(raw) == 0 {
			return nil, nil
		}
		where = append(where, goqu.I("r.status").In(raw...))
	}

	if f.RunID > 0 {
		where = append(where, goqu.I("r.id").Eq(f.RunID))
	}

	if f.Script != "" {
		where = append(where, goqu.I("r.script").Eq(f.Script))
	}

	status := goqu.Case().Value(goqu.I("r.status")).
		When(automationType.ScriptRunAborted, automationType.RunCancelled).
		Else(goqu.I("r.status"))

	return s.Dialect.GOQU().
		From(automationScriptRunTable.As("r")).
		Select(
			goqu.I("r.id").As("id"),
			goqu.L("?", automationType.RunKindScript).As("kind"),
			goqu.L("0").As("automation_id"),
			goqu.I("r.script").As("automation_handle"),
			goqu.I("r.label").As("automation_name"),
			status.As("status"),
			goqu.I("r.event_type").As("event_type"),
			goqu.I("r.resource_type").As("resource_type"),
			goqu.L("''").As("entry_point"),
			goqu.I("r.error").As("error"),
			goqu.I("r.created_by").As("created_by"),
			goqu.I("r.created_at").As("created_at"),
			goqu.I("r.completed_at").As("completed_at"),
		).
		Where(where...), nil
}
