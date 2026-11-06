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
		WindowN    int                           `json:"windowN,omitempty"`
		WindowUnit string                        `json:"windowUnit,omitempty"`
		Count      int                           `json:"count,omitempty"`
		Steps      []ProjectMonitoringRuleStep   `json:"steps,omitempty"`
		Notes      string                        `json:"notes,omitempty"`
		Actions    []ProjectMonitoringRuleAction `json:"actions,omitempty"`
		Icon       string                        `json:"icon,omitempty"`
		Color      string                        `json:"color,omitempty"`
	}

	ProjectMonitoringRuleAction struct {
		ID             string            `json:"id"`
		Type           string            `json:"type"`
		Title          string            `json:"title,omitempty"`
		Description    string            `json:"description,omitempty"`
		Impact         string            `json:"impact,omitempty"`
		Urgency        string            `json:"urgency,omitempty"`
		Priority       string            `json:"priority,omitempty"`
		Fields         map[string]string `json:"fields,omitempty"`
		Tags           []string          `json:"tags,omitempty"`
		DueN           int               `json:"dueN,omitempty"`
		DueUnit        string            `json:"dueUnit,omitempty"`
		EveryFiring    bool              `json:"everyFiring,omitempty"`
		AssigneeID     string            `json:"assigneeID,omitempty"`
		NotifyUserIDs  []string          `json:"notifyUserIDs,omitempty"`
		NotifyRoles    []string          `json:"notifyRoles,omitempty"`
		NotifyBy       []string          `json:"notifyBy,omitempty"`
		Message        string            `json:"message,omitempty"`
		ParentActionID string            `json:"parentActionID,omitempty"`
		Optional       bool              `json:"optional,omitempty"`
	}

	ProjectMonitoringRuleStep struct {
		Event    string `json:"event"`
		Target   string `json:"target,omitempty"`
		Field    string `json:"field,omitempty"`
		RecordID string `json:"recordID,omitempty"`
		Scope    string `json:"scope,omitempty"`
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

	if r.Actions != nil {
		dup.Actions = make([]ProjectMonitoringRuleAction, len(r.Actions))
		for i := range r.Actions {
			dup.Actions[i] = *r.Actions[i].Clone()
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

	if !reflect.DeepEqual(r.Actions, cmp.Actions) {
		out = append(out, &revisions.Change{Key: "actions", Old: []any{cmp.Actions}, New: []any{r.Actions}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	return out
}

func (r *ProjectMonitoringRuleMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectMonitoringRuleMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectMonitoringRuleAction) Clone() *ProjectMonitoringRuleAction {
	dup := r
	if r.Fields != nil {
		dup.Fields = make(map[string]string, len(r.Fields))
		for k, v := range r.Fields {
			dup.Fields[k] = v
		}
	}

	if r.Tags != nil {
		dup.Tags = make([]string, len(r.Tags))
		copy(dup.Tags, r.Tags)
	}

	if r.NotifyUserIDs != nil {
		dup.NotifyUserIDs = make([]string, len(r.NotifyUserIDs))
		copy(dup.NotifyUserIDs, r.NotifyUserIDs)
	}

	if r.NotifyRoles != nil {
		dup.NotifyRoles = make([]string, len(r.NotifyRoles))
		copy(dup.NotifyRoles, r.NotifyRoles)
	}

	if r.NotifyBy != nil {
		dup.NotifyBy = make([]string, len(r.NotifyBy))
		copy(dup.NotifyBy, r.NotifyBy)
	}

	return &dup
}

func (r ProjectMonitoringRuleAction) Diff(cmp *ProjectMonitoringRuleAction) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMonitoringRuleAction{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "id", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.Type != cmp.Type {
		out = append(out, &revisions.Change{Key: "type", Old: []any{cmp.Type}, New: []any{r.Type}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.Impact != cmp.Impact {
		out = append(out, &revisions.Change{Key: "impact", Old: []any{cmp.Impact}, New: []any{r.Impact}})
	}

	if r.Urgency != cmp.Urgency {
		out = append(out, &revisions.Change{Key: "urgency", Old: []any{cmp.Urgency}, New: []any{r.Urgency}})
	}

	if r.Priority != cmp.Priority {
		out = append(out, &revisions.Change{Key: "priority", Old: []any{cmp.Priority}, New: []any{r.Priority}})
	}

	if !reflect.DeepEqual(r.Fields, cmp.Fields) {
		out = append(out, &revisions.Change{Key: "fields", Old: []any{cmp.Fields}, New: []any{r.Fields}})
	}

	if !reflect.DeepEqual(r.Tags, cmp.Tags) {
		out = append(out, &revisions.Change{Key: "tags", Old: []any{cmp.Tags}, New: []any{r.Tags}})
	}

	if r.DueN != cmp.DueN {
		out = append(out, &revisions.Change{Key: "dueN", Old: []any{cmp.DueN}, New: []any{r.DueN}})
	}

	if r.DueUnit != cmp.DueUnit {
		out = append(out, &revisions.Change{Key: "dueUnit", Old: []any{cmp.DueUnit}, New: []any{r.DueUnit}})
	}

	if r.EveryFiring != cmp.EveryFiring {
		out = append(out, &revisions.Change{Key: "everyFiring", Old: []any{cmp.EveryFiring}, New: []any{r.EveryFiring}})
	}

	if r.AssigneeID != cmp.AssigneeID {
		out = append(out, &revisions.Change{Key: "assigneeID", Old: []any{cmp.AssigneeID}, New: []any{r.AssigneeID}})
	}

	if !reflect.DeepEqual(r.NotifyUserIDs, cmp.NotifyUserIDs) {
		out = append(out, &revisions.Change{Key: "notifyUserIDs", Old: []any{cmp.NotifyUserIDs}, New: []any{r.NotifyUserIDs}})
	}

	if !reflect.DeepEqual(r.NotifyRoles, cmp.NotifyRoles) {
		out = append(out, &revisions.Change{Key: "notifyRoles", Old: []any{cmp.NotifyRoles}, New: []any{r.NotifyRoles}})
	}

	if !reflect.DeepEqual(r.NotifyBy, cmp.NotifyBy) {
		out = append(out, &revisions.Change{Key: "notifyBy", Old: []any{cmp.NotifyBy}, New: []any{r.NotifyBy}})
	}

	if r.Message != cmp.Message {
		out = append(out, &revisions.Change{Key: "message", Old: []any{cmp.Message}, New: []any{r.Message}})
	}

	if r.ParentActionID != cmp.ParentActionID {
		out = append(out, &revisions.Change{Key: "parentActionID", Old: []any{cmp.ParentActionID}, New: []any{r.ParentActionID}})
	}

	if r.Optional != cmp.Optional {
		out = append(out, &revisions.Change{Key: "optional", Old: []any{cmp.Optional}, New: []any{r.Optional}})
	}

	return out
}

func (r *ProjectMonitoringRuleAction) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectMonitoringRuleAction) Value() (driver.Value, error) { return json.Marshal(r) }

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

	if r.Field != cmp.Field {
		out = append(out, &revisions.Change{Key: "field", Old: []any{cmp.Field}, New: []any{r.Field}})
	}

	if r.RecordID != cmp.RecordID {
		out = append(out, &revisions.Change{Key: "recordID", Old: []any{cmp.RecordID}, New: []any{r.RecordID}})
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
