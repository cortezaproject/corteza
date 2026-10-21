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
	ProjectMonitoringRule struct {
		ID             uint64                    `json:"projectMonitoringRuleID,string"`
		TenantID       uint64                    `json:"tenantID,string,omitempty"`
		ProjectID      uint64                    `json:"projectID,string"`
		Name           string                    `json:"name"`
		Status         string                    `json:"status"`
		Pattern        string                    `json:"pattern"`
		RiskScenarioID uint64                    `json:"riskScenarioID,string"`
		OwnerID        uint64                    `json:"ownerID,string"`
		Meta           ProjectMonitoringRuleMeta `json:"meta"`
		CreatedAt      time.Time                 `json:"createdAt,omitempty"`
		UpdatedAt      *time.Time                `json:"updatedAt,omitempty"`
		DeletedAt      *time.Time                `json:"deletedAt,omitempty"`
		CreatedBy      uint64                    `json:"createdBy,string"`
		UpdatedBy      uint64                    `json:"updatedBy,string,omitempty"`
		DeletedBy      uint64                    `json:"deletedBy,string,omitempty"`
	}

	ProjectMonitoringRuleMeta struct {
		WindowN    int                         `json:"windowN,omitempty"`
		WindowUnit string                      `json:"windowUnit,omitempty"`
		Count      int                         `json:"count,omitempty"`
		Steps      []ProjectMonitoringRuleStep `json:"steps,omitempty"`
		Notes      string                      `json:"notes,omitempty"`
	}

	ProjectMonitoringRuleStep struct {
		Event  string `json:"event"`
		Target string `json:"target,omitempty"`
		Scope  string `json:"scope,omitempty"`
	}
)

func (r ProjectMonitoringRule) Clone() *ProjectMonitoringRule {
	dup := r
	dup.Meta = *r.Meta.Clone()

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	if r.DeletedAt != nil {
		v := *r.DeletedAt
		dup.DeletedAt = &v
	}

	return &dup
}

func (r ProjectMonitoringRule) Diff(cmp *ProjectMonitoringRule) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRule{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectMonitoringRuleID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Pattern != cmp.Pattern {
		out = append(out, &revisions.Change{Key: "pattern", Old: []any{cmp.Pattern}, New: []any{r.Pattern}})
	}

	if r.RiskScenarioID != cmp.RiskScenarioID {
		out = append(out, &revisions.Change{Key: "riskScenarioID", Old: []any{cmp.RiskScenarioID}, New: []any{r.RiskScenarioID}})
	}

	if r.OwnerID != cmp.OwnerID {
		out = append(out, &revisions.Change{Key: "ownerID", Old: []any{cmp.OwnerID}, New: []any{r.OwnerID}})
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
		out = append(out, c)
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.UpdatedAt, cmp.UpdatedAt) {
		out = append(out, &revisions.Change{Key: "updatedAt", Old: []any{cmp.UpdatedAt}, New: []any{r.UpdatedAt}})
	}

	if !reflect.DeepEqual(r.DeletedAt, cmp.DeletedAt) {
		out = append(out, &revisions.Change{Key: "deletedAt", Old: []any{cmp.DeletedAt}, New: []any{r.DeletedAt}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	if r.UpdatedBy != cmp.UpdatedBy {
		out = append(out, &revisions.Change{Key: "updatedBy", Old: []any{cmp.UpdatedBy}, New: []any{r.UpdatedBy}})
	}

	if r.DeletedBy != cmp.DeletedBy {
		out = append(out, &revisions.Change{Key: "deletedBy", Old: []any{cmp.DeletedBy}, New: []any{r.DeletedBy}})
	}

	return out
}

func (r ProjectMonitoringRuleMeta) Clone() *ProjectMonitoringRuleMeta {
	dup := r
	if r.Steps != nil {
		dup.Steps = make([]ProjectMonitoringRuleStep, len(r.Steps))
		for i := range r.Steps {
			dup.Steps[i] = *r.Steps[i].Clone()
		}
	}

	return &dup
}

func (r ProjectMonitoringRuleMeta) Diff(cmp *ProjectMonitoringRuleMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRuleMeta{}
	}
	if r.WindowN != cmp.WindowN {
		out = append(out, &revisions.Change{Key: "windowN", Old: []any{cmp.WindowN}, New: []any{r.WindowN}})
	}

	if r.WindowUnit != cmp.WindowUnit {
		out = append(out, &revisions.Change{Key: "windowUnit", Old: []any{cmp.WindowUnit}, New: []any{r.WindowUnit}})
	}

	if r.Count != cmp.Count {
		out = append(out, &revisions.Change{Key: "count", Old: []any{cmp.Count}, New: []any{r.Count}})
	}

	if !reflect.DeepEqual(r.Steps, cmp.Steps) {
		out = append(out, &revisions.Change{Key: "steps", Old: []any{cmp.Steps}, New: []any{r.Steps}})
	}

	if r.Notes != cmp.Notes {
		out = append(out, &revisions.Change{Key: "notes", Old: []any{cmp.Notes}, New: []any{r.Notes}})
	}

	return out
}

func (r *ProjectMonitoringRuleMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectMonitoringRuleMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectMonitoringRuleStep) Clone() *ProjectMonitoringRuleStep {
	dup := r
	return &dup
}

func (r ProjectMonitoringRuleStep) Diff(cmp *ProjectMonitoringRuleStep) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRuleStep{}
	}
	if r.Event != cmp.Event {
		out = append(out, &revisions.Change{Key: "event", Old: []any{cmp.Event}, New: []any{r.Event}})
	}

	if r.Target != cmp.Target {
		out = append(out, &revisions.Change{Key: "target", Old: []any{cmp.Target}, New: []any{r.Target}})
	}

	if r.Scope != cmp.Scope {
		out = append(out, &revisions.Change{Key: "scope", Old: []any{cmp.Scope}, New: []any{r.Scope}})
	}

	return out
}

func (r *ProjectMonitoringRuleStep) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectMonitoringRuleStep) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectMonitoringRuleMeta(ss []string) (p ProjectMonitoringRuleMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
