package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/revisions"
	"reflect"
	"time"
)

type (
	ProjectMonitoringRuleMatch struct {
		ID         uint64                           `json:"projectMonitoringRuleMatchID,string"`
		RuleID     uint64                           `json:"ruleID,string"`
		Step       int                              `json:"step"`
		ActionID   uint64                           `json:"actionID,string"`
		OccurredAt time.Time                        `json:"occurredAt,omitempty"`
		Snapshot   ProjectMonitoringRuleFiringMatch `json:"snapshot"`
	}
)

func (r ProjectMonitoringRuleMatch) Clone() *ProjectMonitoringRuleMatch {
	dup := r
	return &dup
}

func (r ProjectMonitoringRuleMatch) Diff(cmp *ProjectMonitoringRuleMatch) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRuleMatch{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectMonitoringRuleMatchID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.RuleID != cmp.RuleID {
		out = append(out, &revisions.Change{Key: "ruleID", Old: []any{cmp.RuleID}, New: []any{r.RuleID}})
	}

	if r.Step != cmp.Step {
		out = append(out, &revisions.Change{Key: "step", Old: []any{cmp.Step}, New: []any{r.Step}})
	}

	if r.ActionID != cmp.ActionID {
		out = append(out, &revisions.Change{Key: "actionID", Old: []any{cmp.ActionID}, New: []any{r.ActionID}})
	}

	if !reflect.DeepEqual(r.OccurredAt, cmp.OccurredAt) {
		out = append(out, &revisions.Change{Key: "occurredAt", Old: []any{cmp.OccurredAt}, New: []any{r.OccurredAt}})
	}

	if !reflect.DeepEqual(r.Snapshot, cmp.Snapshot) {
		out = append(out, &revisions.Change{Key: "snapshot", Old: []any{cmp.Snapshot}, New: []any{r.Snapshot}})
	}

	return out
}
