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
	ProjectKnowledgeRegister struct {
		ID              uint64                       `json:"projectKnowledgeRegisterID,string"`
		TenantID        uint64                       `json:"tenantID,string,omitempty"`
		ProjectID       uint64                       `json:"projectID,string"`
		Name            string                       `json:"name"`
		Status          string                       `json:"status"`
		IntendedUse     string                       `json:"intendedUse,omitempty"`
		KnowledgeBaseID uint64                       `json:"knowledgeBaseID,string,omitempty"`
		OwnerID         uint64                       `json:"ownerID,string"`
		Meta            ProjectKnowledgeRegisterMeta `json:"meta"`
		CreatedAt       time.Time                    `json:"createdAt,omitempty"`
		UpdatedAt       *time.Time                   `json:"updatedAt,omitempty"`
		DeletedAt       *time.Time                   `json:"deletedAt,omitempty"`
		CreatedBy       uint64                       `json:"createdBy,string"`
		UpdatedBy       uint64                       `json:"updatedBy,string,omitempty"`
		DeletedBy       uint64                       `json:"deletedBy,string,omitempty"`
	}

	ProjectKnowledgeRegisterMeta struct {
		ModuleIDs          []string                         `json:"moduleIDs,omitempty"`
		DocTypes           string                           `json:"docTypes,omitempty"`
		ThirdParty         string                           `json:"thirdParty,omitempty"`
		ThirdPartyCategory string                           `json:"thirdPartyCategory,omitempty"`
		Provenance         string                           `json:"provenance,omitempty"`
		CreatedOn          *time.Time                       `json:"createdOn,omitempty"`
		UpdatedOn          *time.Time                       `json:"updatedOn,omitempty"`
		ImportDates        []string                         `json:"importDates,omitempty"`
		Country            string                           `json:"country,omitempty"`
		BusinessUnit       string                           `json:"businessUnit,omitempty"`
		LegalDomain        string                           `json:"legalDomain,omitempty"`
		Languages          []string                         `json:"languages,omitempty"`
		Notes              string                           `json:"notes,omitempty"`
		Reviews            []ProjectKnowledgeRegisterReview `json:"reviews,omitempty"`
		Icon               string                           `json:"icon,omitempty"`
		Color              string                           `json:"color,omitempty"`
	}

	ProjectKnowledgeRegisterReview struct {
		ID         string     `json:"id,omitempty"`
		Title      string     `json:"title,omitempty"`
		Type       string     `json:"type,omitempty"`
		Frequency  string     `json:"frequency,omitempty"`
		Scope      string     `json:"scope,omitempty"`
		ReviewerID string     `json:"reviewerID,omitempty"`
		Status     string     `json:"status,omitempty"`
		Due        *time.Time `json:"due,omitempty"`
		ApproverID string     `json:"approverID,omitempty"`
		Revision   string     `json:"revision,omitempty"`
		Backlog    []string   `json:"backlog,omitempty"`
	}
)

func (r ProjectKnowledgeRegister) Clone() *ProjectKnowledgeRegister {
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

func (r ProjectKnowledgeRegister) Diff(cmp *ProjectKnowledgeRegister) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectKnowledgeRegister{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectKnowledgeRegisterID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

	if r.IntendedUse != cmp.IntendedUse {
		out = append(out, &revisions.Change{Key: "intendedUse", Old: []any{cmp.IntendedUse}, New: []any{r.IntendedUse}})
	}

	if r.KnowledgeBaseID != cmp.KnowledgeBaseID {
		out = append(out, &revisions.Change{Key: "knowledgeBaseID", Old: []any{cmp.KnowledgeBaseID}, New: []any{r.KnowledgeBaseID}})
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

func (r ProjectKnowledgeRegisterMeta) Clone() *ProjectKnowledgeRegisterMeta {
	dup := r
	if r.ModuleIDs != nil {
		dup.ModuleIDs = make([]string, len(r.ModuleIDs))
		copy(dup.ModuleIDs, r.ModuleIDs)
	}

	if r.CreatedOn != nil {
		v := *r.CreatedOn
		dup.CreatedOn = &v
	}

	if r.UpdatedOn != nil {
		v := *r.UpdatedOn
		dup.UpdatedOn = &v
	}

	if r.ImportDates != nil {
		dup.ImportDates = make([]string, len(r.ImportDates))
		copy(dup.ImportDates, r.ImportDates)
	}

	if r.Languages != nil {
		dup.Languages = make([]string, len(r.Languages))
		copy(dup.Languages, r.Languages)
	}

	if r.Reviews != nil {
		dup.Reviews = make([]ProjectKnowledgeRegisterReview, len(r.Reviews))
		for i := range r.Reviews {
			dup.Reviews[i] = *r.Reviews[i].Clone()
		}
	}

	return &dup
}

func (r ProjectKnowledgeRegisterMeta) Diff(cmp *ProjectKnowledgeRegisterMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectKnowledgeRegisterMeta{}
	}
	if !reflect.DeepEqual(r.ModuleIDs, cmp.ModuleIDs) {
		out = append(out, &revisions.Change{Key: "moduleIDs", Old: []any{cmp.ModuleIDs}, New: []any{r.ModuleIDs}})
	}

	if r.DocTypes != cmp.DocTypes {
		out = append(out, &revisions.Change{Key: "docTypes", Old: []any{cmp.DocTypes}, New: []any{r.DocTypes}})
	}

	if r.ThirdParty != cmp.ThirdParty {
		out = append(out, &revisions.Change{Key: "thirdParty", Old: []any{cmp.ThirdParty}, New: []any{r.ThirdParty}})
	}

	if r.ThirdPartyCategory != cmp.ThirdPartyCategory {
		out = append(out, &revisions.Change{Key: "thirdPartyCategory", Old: []any{cmp.ThirdPartyCategory}, New: []any{r.ThirdPartyCategory}})
	}

	if r.Provenance != cmp.Provenance {
		out = append(out, &revisions.Change{Key: "provenance", Old: []any{cmp.Provenance}, New: []any{r.Provenance}})
	}

	if !reflect.DeepEqual(r.CreatedOn, cmp.CreatedOn) {
		out = append(out, &revisions.Change{Key: "createdOn", Old: []any{cmp.CreatedOn}, New: []any{r.CreatedOn}})
	}

	if !reflect.DeepEqual(r.UpdatedOn, cmp.UpdatedOn) {
		out = append(out, &revisions.Change{Key: "updatedOn", Old: []any{cmp.UpdatedOn}, New: []any{r.UpdatedOn}})
	}

	if !reflect.DeepEqual(r.ImportDates, cmp.ImportDates) {
		out = append(out, &revisions.Change{Key: "importDates", Old: []any{cmp.ImportDates}, New: []any{r.ImportDates}})
	}

	if r.Country != cmp.Country {
		out = append(out, &revisions.Change{Key: "country", Old: []any{cmp.Country}, New: []any{r.Country}})
	}

	if r.BusinessUnit != cmp.BusinessUnit {
		out = append(out, &revisions.Change{Key: "businessUnit", Old: []any{cmp.BusinessUnit}, New: []any{r.BusinessUnit}})
	}

	if r.LegalDomain != cmp.LegalDomain {
		out = append(out, &revisions.Change{Key: "legalDomain", Old: []any{cmp.LegalDomain}, New: []any{r.LegalDomain}})
	}

	if !reflect.DeepEqual(r.Languages, cmp.Languages) {
		out = append(out, &revisions.Change{Key: "languages", Old: []any{cmp.Languages}, New: []any{r.Languages}})
	}

	if r.Notes != cmp.Notes {
		out = append(out, &revisions.Change{Key: "notes", Old: []any{cmp.Notes}, New: []any{r.Notes}})
	}

	if !reflect.DeepEqual(r.Reviews, cmp.Reviews) {
		out = append(out, &revisions.Change{Key: "reviews", Old: []any{cmp.Reviews}, New: []any{r.Reviews}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	return out
}

func (r *ProjectKnowledgeRegisterMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectKnowledgeRegisterMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectKnowledgeRegisterReview) Clone() *ProjectKnowledgeRegisterReview {
	dup := r
	if r.Due != nil {
		v := *r.Due
		dup.Due = &v
	}

	if r.Backlog != nil {
		dup.Backlog = make([]string, len(r.Backlog))
		copy(dup.Backlog, r.Backlog)
	}

	return &dup
}

func (r ProjectKnowledgeRegisterReview) Diff(cmp *ProjectKnowledgeRegisterReview) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectKnowledgeRegisterReview{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "id", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.Type != cmp.Type {
		out = append(out, &revisions.Change{Key: "type", Old: []any{cmp.Type}, New: []any{r.Type}})
	}

	if r.Frequency != cmp.Frequency {
		out = append(out, &revisions.Change{Key: "frequency", Old: []any{cmp.Frequency}, New: []any{r.Frequency}})
	}

	if r.Scope != cmp.Scope {
		out = append(out, &revisions.Change{Key: "scope", Old: []any{cmp.Scope}, New: []any{r.Scope}})
	}

	if r.ReviewerID != cmp.ReviewerID {
		out = append(out, &revisions.Change{Key: "reviewerID", Old: []any{cmp.ReviewerID}, New: []any{r.ReviewerID}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if !reflect.DeepEqual(r.Due, cmp.Due) {
		out = append(out, &revisions.Change{Key: "due", Old: []any{cmp.Due}, New: []any{r.Due}})
	}

	if r.ApproverID != cmp.ApproverID {
		out = append(out, &revisions.Change{Key: "approverID", Old: []any{cmp.ApproverID}, New: []any{r.ApproverID}})
	}

	if r.Revision != cmp.Revision {
		out = append(out, &revisions.Change{Key: "revision", Old: []any{cmp.Revision}, New: []any{r.Revision}})
	}

	if !reflect.DeepEqual(r.Backlog, cmp.Backlog) {
		out = append(out, &revisions.Change{Key: "backlog", Old: []any{cmp.Backlog}, New: []any{r.Backlog}})
	}

	return out
}

func (r *ProjectKnowledgeRegisterReview) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectKnowledgeRegisterReview) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectKnowledgeRegisterMeta(ss []string) (p ProjectKnowledgeRegisterMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
