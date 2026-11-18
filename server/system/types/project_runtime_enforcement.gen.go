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
	ProjectRuntimeEnforcement struct {
		ID             uint64                        `json:"projectRuntimeEnforcementID,string"`
		TenantID       uint64                        `json:"tenantID,string,omitempty"`
		ProjectID      uint64                        `json:"projectID,string"`
		Title          string                        `json:"title"`
		Status         string                        `json:"status"`
		Stage          string                        `json:"stage"`
		Kind           string                        `json:"kind"`
		Action         string                        `json:"action"`
		Matching       string                        `json:"matching"`
		AiSystemID     uint64                        `json:"aiSystemID,string"`
		RiskScenarioID uint64                        `json:"riskScenarioID,string"`
		ResourceRef    string                        `json:"resourceRef,omitempty"`
		OwnerID        uint64                        `json:"ownerID,string"`
		Meta           ProjectRuntimeEnforcementMeta `json:"meta"`
		CreatedAt      time.Time                     `json:"createdAt,omitempty"`
		UpdatedAt      *time.Time                    `json:"updatedAt,omitempty"`
		DeletedAt      *time.Time                    `json:"deletedAt,omitempty"`
		CreatedBy      uint64                        `json:"createdBy,string"`
		UpdatedBy      uint64                        `json:"updatedBy,string,omitempty"`
		DeletedBy      uint64                        `json:"deletedBy,string,omitempty"`
	}

	ProjectRuntimeEnforcementMeta struct {
		Terms                []string `json:"terms,omitempty"`
		Patterns             []string `json:"patterns,omitempty"`
		Detectors            []string `json:"detectors,omitempty"`
		ClassifierProviderID uint64   `json:"classifierProviderID,string,omitempty"`
		ClassifierCategories []string `json:"classifierCategories,omitempty"`
		Message              string   `json:"message,omitempty"`
		RevealTerm           bool     `json:"revealTerm,omitempty"`
		Source               string   `json:"source,omitempty"`
		FileName             string   `json:"fileName,omitempty"`
		Notes                string   `json:"notes,omitempty"`
		Icon                 string   `json:"icon,omitempty"`
		Color                string   `json:"color,omitempty"`
	}
)

func (r ProjectRuntimeEnforcement) Clone() *ProjectRuntimeEnforcement {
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

func (r ProjectRuntimeEnforcement) Diff(cmp *ProjectRuntimeEnforcement) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRuntimeEnforcement{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectRuntimeEnforcementID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Stage != cmp.Stage {
		out = append(out, &revisions.Change{Key: "stage", Old: []any{cmp.Stage}, New: []any{r.Stage}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.Action != cmp.Action {
		out = append(out, &revisions.Change{Key: "action", Old: []any{cmp.Action}, New: []any{r.Action}})
	}

	if r.Matching != cmp.Matching {
		out = append(out, &revisions.Change{Key: "matching", Old: []any{cmp.Matching}, New: []any{r.Matching}})
	}

	if r.AiSystemID != cmp.AiSystemID {
		out = append(out, &revisions.Change{Key: "aiSystemID", Old: []any{cmp.AiSystemID}, New: []any{r.AiSystemID}})
	}

	if r.RiskScenarioID != cmp.RiskScenarioID {
		out = append(out, &revisions.Change{Key: "riskScenarioID", Old: []any{cmp.RiskScenarioID}, New: []any{r.RiskScenarioID}})
	}

	if r.ResourceRef != cmp.ResourceRef {
		out = append(out, &revisions.Change{Key: "resourceRef", Old: []any{cmp.ResourceRef}, New: []any{r.ResourceRef}})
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

func (r ProjectRuntimeEnforcementMeta) Clone() *ProjectRuntimeEnforcementMeta {
	dup := r
	if r.Terms != nil {
		dup.Terms = make([]string, len(r.Terms))
		copy(dup.Terms, r.Terms)
	}

	if r.Patterns != nil {
		dup.Patterns = make([]string, len(r.Patterns))
		copy(dup.Patterns, r.Patterns)
	}

	if r.Detectors != nil {
		dup.Detectors = make([]string, len(r.Detectors))
		copy(dup.Detectors, r.Detectors)
	}

	if r.ClassifierCategories != nil {
		dup.ClassifierCategories = make([]string, len(r.ClassifierCategories))
		copy(dup.ClassifierCategories, r.ClassifierCategories)
	}

	return &dup
}

func (r ProjectRuntimeEnforcementMeta) Diff(cmp *ProjectRuntimeEnforcementMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRuntimeEnforcementMeta{}
	}
	if !reflect.DeepEqual(r.Terms, cmp.Terms) {
		out = append(out, &revisions.Change{Key: "terms", Old: []any{cmp.Terms}, New: []any{r.Terms}})
	}

	if !reflect.DeepEqual(r.Patterns, cmp.Patterns) {
		out = append(out, &revisions.Change{Key: "patterns", Old: []any{cmp.Patterns}, New: []any{r.Patterns}})
	}

	if !reflect.DeepEqual(r.Detectors, cmp.Detectors) {
		out = append(out, &revisions.Change{Key: "detectors", Old: []any{cmp.Detectors}, New: []any{r.Detectors}})
	}

	if r.ClassifierProviderID != cmp.ClassifierProviderID {
		out = append(out, &revisions.Change{Key: "classifierProviderID", Old: []any{cmp.ClassifierProviderID}, New: []any{r.ClassifierProviderID}})
	}

	if !reflect.DeepEqual(r.ClassifierCategories, cmp.ClassifierCategories) {
		out = append(out, &revisions.Change{Key: "classifierCategories", Old: []any{cmp.ClassifierCategories}, New: []any{r.ClassifierCategories}})
	}

	if r.Message != cmp.Message {
		out = append(out, &revisions.Change{Key: "message", Old: []any{cmp.Message}, New: []any{r.Message}})
	}

	if r.RevealTerm != cmp.RevealTerm {
		out = append(out, &revisions.Change{Key: "revealTerm", Old: []any{cmp.RevealTerm}, New: []any{r.RevealTerm}})
	}

	if r.Source != cmp.Source {
		out = append(out, &revisions.Change{Key: "source", Old: []any{cmp.Source}, New: []any{r.Source}})
	}

	if r.FileName != cmp.FileName {
		out = append(out, &revisions.Change{Key: "fileName", Old: []any{cmp.FileName}, New: []any{r.FileName}})
	}

	if r.Notes != cmp.Notes {
		out = append(out, &revisions.Change{Key: "notes", Old: []any{cmp.Notes}, New: []any{r.Notes}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	return out
}

func (r *ProjectRuntimeEnforcementMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRuntimeEnforcementMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectRuntimeEnforcementMeta(ss []string) (p ProjectRuntimeEnforcementMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
