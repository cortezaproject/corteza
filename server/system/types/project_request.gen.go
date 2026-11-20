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
	ProjectRequest struct {
		ID               uint64             `json:"requestID,string"`
		TenantID         uint64             `json:"tenantID,string,omitempty"`
		ProjectID        uint64             `json:"projectID,string"`
		RevisionID       uint64             `json:"revisionID,string"`
		LastRevisionID   uint64             `json:"lastRevisionID,string"`
		Test             bool               `json:"test"`
		Untriaged        bool               `json:"untriaged"`
		Type             string             `json:"type"`
		RefNo            int                `json:"refNo"`
		Title            string             `json:"title"`
		Description      string             `json:"description"`
		Status           string             `json:"status"`
		Priority         string             `json:"priority"`
		Queue            string             `json:"queue"`
		Source           string             `json:"source"`
		Channel          string             `json:"channel"`
		RequesterID      uint64             `json:"requesterID,string"`
		RequesterName    string             `json:"requesterName"`
		RequesterContact string             `json:"requesterContact"`
		AssigneeID       uint64             `json:"assigneeID,string"`
		RiskScenarioID   uint64             `json:"riskScenarioID,string"`
		AiSystemID       uint64             `json:"aiSystemID,string"`
		RuleID           uint64             `json:"ruleID,string"`
		FiringID         uint64             `json:"firingID,string"`
		ParentID         uint64             `json:"parentID,string"`
		DueAt            *time.Time         `json:"dueAt,omitempty"`
		ResolvedAt       *time.Time         `json:"resolvedAt,omitempty"`
		RespondBy        *time.Time         `json:"respondBy,omitempty"`
		ResolveBy        *time.Time         `json:"resolveBy,omitempty"`
		RespondedAt      *time.Time         `json:"respondedAt,omitempty"`
		PausedAt         *time.Time         `json:"pausedAt,omitempty"`
		SlaWarnAt        *time.Time         `json:"slaWarnAt,omitempty"`
		Meta             ProjectRequestMeta `json:"meta"`
		CreatedAt        time.Time          `json:"createdAt,omitempty"`
		UpdatedAt        *time.Time         `json:"updatedAt,omitempty"`
		DeletedAt        *time.Time         `json:"deletedAt,omitempty"`
		CreatedBy        uint64             `json:"createdBy,string"`
		UpdatedBy        uint64             `json:"updatedBy,string,omitempty"`
		DeletedBy        uint64             `json:"deletedBy,string,omitempty"`
	}

	ProjectRequestMeta struct {
		Tags         []string              `json:"tags,omitempty"`
		Fields       map[string]string     `json:"fields,omitempty"`
		Impact       string                `json:"impact,omitempty"`
		Urgency      string                `json:"urgency,omitempty"`
		Resolution   string                `json:"resolution,omitempty"`
		ActionID     string                `json:"actionID,omitempty"`
		Repeats      int                   `json:"repeats,omitempty"`
		LastFiredAt  *time.Time            `json:"lastFiredAt,omitempty"`
		BlocksParent bool                  `json:"blocksParent,omitempty"`
		SLAPolicy    string                `json:"slaPolicy,omitempty"`
		RespondMins  int                   `json:"respondMins,omitempty"`
		ResolveMins  int                   `json:"resolveMins,omitempty"`
		SLATold      map[string]string     `json:"slaTold,omitempty"`
		Advice       *ProjectRequestAdvice `json:"advice,omitempty"`
		TriageReason string                `json:"triageReason,omitempty"`
	}
)

func (r ProjectRequest) Clone() *ProjectRequest {
	dup := r
	if r.DueAt != nil {
		v := *r.DueAt
		dup.DueAt = &v
	}

	if r.ResolvedAt != nil {
		v := *r.ResolvedAt
		dup.ResolvedAt = &v
	}

	if r.RespondBy != nil {
		v := *r.RespondBy
		dup.RespondBy = &v
	}

	if r.ResolveBy != nil {
		v := *r.ResolveBy
		dup.ResolveBy = &v
	}

	if r.RespondedAt != nil {
		v := *r.RespondedAt
		dup.RespondedAt = &v
	}

	if r.PausedAt != nil {
		v := *r.PausedAt
		dup.PausedAt = &v
	}

	if r.SlaWarnAt != nil {
		v := *r.SlaWarnAt
		dup.SlaWarnAt = &v
	}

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

func (r ProjectRequest) Diff(cmp *ProjectRequest) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRequest{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "requestID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.RevisionID != cmp.RevisionID {
		out = append(out, &revisions.Change{Key: "revisionID", Old: []any{cmp.RevisionID}, New: []any{r.RevisionID}})
	}

	if r.LastRevisionID != cmp.LastRevisionID {
		out = append(out, &revisions.Change{Key: "lastRevisionID", Old: []any{cmp.LastRevisionID}, New: []any{r.LastRevisionID}})
	}

	if r.Test != cmp.Test {
		out = append(out, &revisions.Change{Key: "test", Old: []any{cmp.Test}, New: []any{r.Test}})
	}

	if r.Untriaged != cmp.Untriaged {
		out = append(out, &revisions.Change{Key: "untriaged", Old: []any{cmp.Untriaged}, New: []any{r.Untriaged}})
	}

	if r.Type != cmp.Type {
		out = append(out, &revisions.Change{Key: "type", Old: []any{cmp.Type}, New: []any{r.Type}})
	}

	if r.RefNo != cmp.RefNo {
		out = append(out, &revisions.Change{Key: "refNo", Old: []any{cmp.RefNo}, New: []any{r.RefNo}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Priority != cmp.Priority {
		out = append(out, &revisions.Change{Key: "priority", Old: []any{cmp.Priority}, New: []any{r.Priority}})
	}

	if r.Queue != cmp.Queue {
		out = append(out, &revisions.Change{Key: "queue", Old: []any{cmp.Queue}, New: []any{r.Queue}})
	}

	if r.Source != cmp.Source {
		out = append(out, &revisions.Change{Key: "source", Old: []any{cmp.Source}, New: []any{r.Source}})
	}

	if r.Channel != cmp.Channel {
		out = append(out, &revisions.Change{Key: "channel", Old: []any{cmp.Channel}, New: []any{r.Channel}})
	}

	if r.RequesterID != cmp.RequesterID {
		out = append(out, &revisions.Change{Key: "requesterID", Old: []any{cmp.RequesterID}, New: []any{r.RequesterID}})
	}

	if r.RequesterName != cmp.RequesterName {
		out = append(out, &revisions.Change{Key: "requesterName", Old: []any{cmp.RequesterName}, New: []any{r.RequesterName}})
	}

	if r.RequesterContact != cmp.RequesterContact {
		out = append(out, &revisions.Change{Key: "requesterContact", Old: []any{cmp.RequesterContact}, New: []any{r.RequesterContact}})
	}

	if r.AssigneeID != cmp.AssigneeID {
		out = append(out, &revisions.Change{Key: "assigneeID", Old: []any{cmp.AssigneeID}, New: []any{r.AssigneeID}})
	}

	if r.RiskScenarioID != cmp.RiskScenarioID {
		out = append(out, &revisions.Change{Key: "riskScenarioID", Old: []any{cmp.RiskScenarioID}, New: []any{r.RiskScenarioID}})
	}

	if r.AiSystemID != cmp.AiSystemID {
		out = append(out, &revisions.Change{Key: "aiSystemID", Old: []any{cmp.AiSystemID}, New: []any{r.AiSystemID}})
	}

	if r.RuleID != cmp.RuleID {
		out = append(out, &revisions.Change{Key: "ruleID", Old: []any{cmp.RuleID}, New: []any{r.RuleID}})
	}

	if r.FiringID != cmp.FiringID {
		out = append(out, &revisions.Change{Key: "firingID", Old: []any{cmp.FiringID}, New: []any{r.FiringID}})
	}

	if r.ParentID != cmp.ParentID {
		out = append(out, &revisions.Change{Key: "parentID", Old: []any{cmp.ParentID}, New: []any{r.ParentID}})
	}

	if !reflect.DeepEqual(r.DueAt, cmp.DueAt) {
		out = append(out, &revisions.Change{Key: "dueAt", Old: []any{cmp.DueAt}, New: []any{r.DueAt}})
	}

	if !reflect.DeepEqual(r.ResolvedAt, cmp.ResolvedAt) {
		out = append(out, &revisions.Change{Key: "resolvedAt", Old: []any{cmp.ResolvedAt}, New: []any{r.ResolvedAt}})
	}

	if !reflect.DeepEqual(r.RespondBy, cmp.RespondBy) {
		out = append(out, &revisions.Change{Key: "respondBy", Old: []any{cmp.RespondBy}, New: []any{r.RespondBy}})
	}

	if !reflect.DeepEqual(r.ResolveBy, cmp.ResolveBy) {
		out = append(out, &revisions.Change{Key: "resolveBy", Old: []any{cmp.ResolveBy}, New: []any{r.ResolveBy}})
	}

	if !reflect.DeepEqual(r.RespondedAt, cmp.RespondedAt) {
		out = append(out, &revisions.Change{Key: "respondedAt", Old: []any{cmp.RespondedAt}, New: []any{r.RespondedAt}})
	}

	if !reflect.DeepEqual(r.PausedAt, cmp.PausedAt) {
		out = append(out, &revisions.Change{Key: "pausedAt", Old: []any{cmp.PausedAt}, New: []any{r.PausedAt}})
	}

	if !reflect.DeepEqual(r.SlaWarnAt, cmp.SlaWarnAt) {
		out = append(out, &revisions.Change{Key: "slaWarnAt", Old: []any{cmp.SlaWarnAt}, New: []any{r.SlaWarnAt}})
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

func (r ProjectRequestMeta) Clone() *ProjectRequestMeta {
	dup := r
	if r.Tags != nil {
		dup.Tags = make([]string, len(r.Tags))
		copy(dup.Tags, r.Tags)
	}

	if r.Fields != nil {
		dup.Fields = make(map[string]string, len(r.Fields))
		for k, v := range r.Fields {
			dup.Fields[k] = v
		}
	}

	if r.LastFiredAt != nil {
		v := *r.LastFiredAt
		dup.LastFiredAt = &v
	}

	if r.SLATold != nil {
		dup.SLATold = make(map[string]string, len(r.SLATold))
		for k, v := range r.SLATold {
			dup.SLATold[k] = v
		}
	}

	if r.Advice != nil {
		v := *r.Advice
		dup.Advice = &v
	}

	return &dup
}

func (r ProjectRequestMeta) Diff(cmp *ProjectRequestMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRequestMeta{}
	}
	if !reflect.DeepEqual(r.Tags, cmp.Tags) {
		out = append(out, &revisions.Change{Key: "tags", Old: []any{cmp.Tags}, New: []any{r.Tags}})
	}

	if !reflect.DeepEqual(r.Fields, cmp.Fields) {
		out = append(out, &revisions.Change{Key: "fields", Old: []any{cmp.Fields}, New: []any{r.Fields}})
	}

	if r.Impact != cmp.Impact {
		out = append(out, &revisions.Change{Key: "impact", Old: []any{cmp.Impact}, New: []any{r.Impact}})
	}

	if r.Urgency != cmp.Urgency {
		out = append(out, &revisions.Change{Key: "urgency", Old: []any{cmp.Urgency}, New: []any{r.Urgency}})
	}

	if r.Resolution != cmp.Resolution {
		out = append(out, &revisions.Change{Key: "resolution", Old: []any{cmp.Resolution}, New: []any{r.Resolution}})
	}

	if r.ActionID != cmp.ActionID {
		out = append(out, &revisions.Change{Key: "actionID", Old: []any{cmp.ActionID}, New: []any{r.ActionID}})
	}

	if r.Repeats != cmp.Repeats {
		out = append(out, &revisions.Change{Key: "repeats", Old: []any{cmp.Repeats}, New: []any{r.Repeats}})
	}

	if !reflect.DeepEqual(r.LastFiredAt, cmp.LastFiredAt) {
		out = append(out, &revisions.Change{Key: "lastFiredAt", Old: []any{cmp.LastFiredAt}, New: []any{r.LastFiredAt}})
	}

	if r.BlocksParent != cmp.BlocksParent {
		out = append(out, &revisions.Change{Key: "blocksParent", Old: []any{cmp.BlocksParent}, New: []any{r.BlocksParent}})
	}

	if r.SLAPolicy != cmp.SLAPolicy {
		out = append(out, &revisions.Change{Key: "slaPolicy", Old: []any{cmp.SLAPolicy}, New: []any{r.SLAPolicy}})
	}

	if r.RespondMins != cmp.RespondMins {
		out = append(out, &revisions.Change{Key: "respondMins", Old: []any{cmp.RespondMins}, New: []any{r.RespondMins}})
	}

	if r.ResolveMins != cmp.ResolveMins {
		out = append(out, &revisions.Change{Key: "resolveMins", Old: []any{cmp.ResolveMins}, New: []any{r.ResolveMins}})
	}

	if !reflect.DeepEqual(r.SLATold, cmp.SLATold) {
		out = append(out, &revisions.Change{Key: "slaTold", Old: []any{cmp.SLATold}, New: []any{r.SLATold}})
	}

	if !reflect.DeepEqual(r.Advice, cmp.Advice) {
		out = append(out, &revisions.Change{Key: "advice", Old: []any{cmp.Advice}, New: []any{r.Advice}})
	}

	if r.TriageReason != cmp.TriageReason {
		out = append(out, &revisions.Change{Key: "triageReason", Old: []any{cmp.TriageReason}, New: []any{r.TriageReason}})
	}

	return out
}

func (r *ProjectRequestMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRequestMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectRequestMeta(ss []string) (p ProjectRequestMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
