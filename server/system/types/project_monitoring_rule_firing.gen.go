package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"database/sql/driver"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/sql"
	"reflect"
	"time"
)

type (
	ProjectMonitoringRuleFiring struct {
		ID      uint64                          `json:"firingID,string"`
		RuleID  uint64                          `json:"ruleID,string"`
		FiredAt time.Time                       `json:"firedAt,omitempty"`
		Events  int                             `json:"events"`
		Meta    ProjectMonitoringRuleFiringMeta `json:"meta"`
	}

	ProjectMonitoringRuleFiringMeta struct {
		Matches []ProjectMonitoringRuleFiringMatch `json:"matches"`
	}

	ProjectMonitoringRuleFiringMatch struct {
		Step        int       `json:"step"`
		ActionID    uint64    `json:"actionID,string"`
		At          time.Time `json:"at"`
		Event       string    `json:"event"`
		Resource    string    `json:"resource,omitempty"`
		Description string    `json:"description,omitempty"`
		Severity    string    `json:"severity,omitempty"`
		ActorID     uint64    `json:"actorID,string,omitempty"`
		AgentID     uint64    `json:"agentID,string,omitempty"`
		TraceID     string    `json:"traceID,omitempty"`
	}
)

func (r ProjectMonitoringRuleFiring) Clone() *ProjectMonitoringRuleFiring {
	dup := r
	dup.Meta = *r.Meta.Clone()

	return &dup
}

func (r ProjectMonitoringRuleFiring) Diff(cmp *ProjectMonitoringRuleFiring) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRuleFiring{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "firingID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.RuleID != cmp.RuleID {
		out = append(out, &revisions.Change{Key: "ruleID", Old: []any{cmp.RuleID}, New: []any{r.RuleID}})
	}

	if !reflect.DeepEqual(r.FiredAt, cmp.FiredAt) {
		out = append(out, &revisions.Change{Key: "firedAt", Old: []any{cmp.FiredAt}, New: []any{r.FiredAt}})
	}

	if r.Events != cmp.Events {
		out = append(out, &revisions.Change{Key: "events", Old: []any{cmp.Events}, New: []any{r.Events}})
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
		out = append(out, c)
	}

	return out
}

func (r ProjectMonitoringRuleFiringMeta) Clone() *ProjectMonitoringRuleFiringMeta {
	dup := r
	if r.Matches != nil {
		dup.Matches = make([]ProjectMonitoringRuleFiringMatch, len(r.Matches))
		for i := range r.Matches {
			dup.Matches[i] = *r.Matches[i].Clone()
		}
	}

	return &dup
}

func (r ProjectMonitoringRuleFiringMeta) Diff(cmp *ProjectMonitoringRuleFiringMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRuleFiringMeta{}
	}
	if !reflect.DeepEqual(r.Matches, cmp.Matches) {
		out = append(out, &revisions.Change{Key: "matches", Old: []any{cmp.Matches}, New: []any{r.Matches}})
	}

	return out
}

func (r *ProjectMonitoringRuleFiringMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectMonitoringRuleFiringMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectMonitoringRuleFiringMatch) Clone() *ProjectMonitoringRuleFiringMatch {
	dup := r
	return &dup
}

func (r ProjectMonitoringRuleFiringMatch) Diff(cmp *ProjectMonitoringRuleFiringMatch) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRuleFiringMatch{}
	}
	if r.Step != cmp.Step {
		out = append(out, &revisions.Change{Key: "step", Old: []any{cmp.Step}, New: []any{r.Step}})
	}

	if r.ActionID != cmp.ActionID {
		out = append(out, &revisions.Change{Key: "actionID", Old: []any{cmp.ActionID}, New: []any{r.ActionID}})
	}

	if !reflect.DeepEqual(r.At, cmp.At) {
		out = append(out, &revisions.Change{Key: "at", Old: []any{cmp.At}, New: []any{r.At}})
	}

	if r.Event != cmp.Event {
		out = append(out, &revisions.Change{Key: "event", Old: []any{cmp.Event}, New: []any{r.Event}})
	}

	if r.Resource != cmp.Resource {
		out = append(out, &revisions.Change{Key: "resource", Old: []any{cmp.Resource}, New: []any{r.Resource}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.Severity != cmp.Severity {
		out = append(out, &revisions.Change{Key: "severity", Old: []any{cmp.Severity}, New: []any{r.Severity}})
	}

	if r.ActorID != cmp.ActorID {
		out = append(out, &revisions.Change{Key: "actorID", Old: []any{cmp.ActorID}, New: []any{r.ActorID}})
	}

	if r.AgentID != cmp.AgentID {
		out = append(out, &revisions.Change{Key: "agentID", Old: []any{cmp.AgentID}, New: []any{r.AgentID}})
	}

	if r.TraceID != cmp.TraceID {
		out = append(out, &revisions.Change{Key: "traceID", Old: []any{cmp.TraceID}, New: []any{r.TraceID}})
	}

	return out
}

func (r *ProjectMonitoringRuleFiringMatch) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectMonitoringRuleFiringMatch) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectMonitoringRuleFiringMeta(ss []string) (p ProjectMonitoringRuleFiringMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
