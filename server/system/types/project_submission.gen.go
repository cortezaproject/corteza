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
	ProjectSubmission struct {
		ID             uint64                `json:"submissionID,string"`
		TenantID       uint64                `json:"tenantID,string,omitempty"`
		ProjectID      uint64                `json:"projectID,string"`
		RevisionID     uint64                `json:"revisionID,string"`
		AiSystemID     uint64                `json:"aiSystemID,string"`
		Regime         string                `json:"regime"`
		Obligation     string                `json:"obligation"`
		Status         string                `json:"status"`
		RefNo          int                   `json:"refNo"`
		RequestID      uint64                `json:"requestID,string"`
		DueAt          *time.Time            `json:"dueAt,omitempty"`
		SubmittedAt    *time.Time            `json:"submittedAt,omitempty"`
		AcknowledgedAt *time.Time            `json:"acknowledgedAt,omitempty"`
		Meta           ProjectSubmissionMeta `json:"meta"`
		CreatedAt      time.Time             `json:"createdAt,omitempty"`
		UpdatedAt      *time.Time            `json:"updatedAt,omitempty"`
		DeletedAt      *time.Time            `json:"deletedAt,omitempty"`
		CreatedBy      uint64                `json:"createdBy,string"`
		UpdatedBy      uint64                `json:"updatedBy,string,omitempty"`
		DeletedBy      uint64                `json:"deletedBy,string,omitempty"`
	}

	ProjectSubmissionMeta struct {
		Scope       string                     `json:"scope,omitempty"`
		DueNote     string                     `json:"dueNote,omitempty"`
		Sections    []ProjectSubmissionSection `json:"sections"`
		GeneratedAt *time.Time                 `json:"generatedAt,omitempty"`
	}

	ProjectSubmissionSection struct {
		Title    string                 `json:"title"`
		LegalRef string                 `json:"legalRef"`
		Rows     []ProjectSubmissionRow `json:"rows"`
	}

	ProjectSubmissionRow struct {
		Requirement string     `json:"requirement"`
		Where       string     `json:"where,omitempty"`
		Area        string     `json:"area,omitempty"`
		Sourced     string     `json:"sourced,omitempty"`
		Written     string     `json:"written,omitempty"`
		AcceptedBy  uint64     `json:"acceptedBy,string,omitempty"`
		AcceptedAt  *time.Time `json:"acceptedAt,omitempty"`
	}
)

func (r ProjectSubmission) Clone() *ProjectSubmission {
	dup := r
	if r.DueAt != nil {
		v := *r.DueAt
		dup.DueAt = &v
	}

	if r.SubmittedAt != nil {
		v := *r.SubmittedAt
		dup.SubmittedAt = &v
	}

	if r.AcknowledgedAt != nil {
		v := *r.AcknowledgedAt
		dup.AcknowledgedAt = &v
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

func (r ProjectSubmission) Diff(cmp *ProjectSubmission) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectSubmission{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "submissionID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

	if r.AiSystemID != cmp.AiSystemID {
		out = append(out, &revisions.Change{Key: "aiSystemID", Old: []any{cmp.AiSystemID}, New: []any{r.AiSystemID}})
	}

	if r.Regime != cmp.Regime {
		out = append(out, &revisions.Change{Key: "regime", Old: []any{cmp.Regime}, New: []any{r.Regime}})
	}

	if r.Obligation != cmp.Obligation {
		out = append(out, &revisions.Change{Key: "obligation", Old: []any{cmp.Obligation}, New: []any{r.Obligation}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.RefNo != cmp.RefNo {
		out = append(out, &revisions.Change{Key: "refNo", Old: []any{cmp.RefNo}, New: []any{r.RefNo}})
	}

	if r.RequestID != cmp.RequestID {
		out = append(out, &revisions.Change{Key: "requestID", Old: []any{cmp.RequestID}, New: []any{r.RequestID}})
	}

	if !reflect.DeepEqual(r.DueAt, cmp.DueAt) {
		out = append(out, &revisions.Change{Key: "dueAt", Old: []any{cmp.DueAt}, New: []any{r.DueAt}})
	}

	if !reflect.DeepEqual(r.SubmittedAt, cmp.SubmittedAt) {
		out = append(out, &revisions.Change{Key: "submittedAt", Old: []any{cmp.SubmittedAt}, New: []any{r.SubmittedAt}})
	}

	if !reflect.DeepEqual(r.AcknowledgedAt, cmp.AcknowledgedAt) {
		out = append(out, &revisions.Change{Key: "acknowledgedAt", Old: []any{cmp.AcknowledgedAt}, New: []any{r.AcknowledgedAt}})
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

func (r ProjectSubmissionMeta) Clone() *ProjectSubmissionMeta {
	dup := r
	if r.Sections != nil {
		dup.Sections = make([]ProjectSubmissionSection, len(r.Sections))
		for i := range r.Sections {
			dup.Sections[i] = *r.Sections[i].Clone()
		}
	}

	if r.GeneratedAt != nil {
		v := *r.GeneratedAt
		dup.GeneratedAt = &v
	}

	return &dup
}

func (r ProjectSubmissionMeta) Diff(cmp *ProjectSubmissionMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectSubmissionMeta{}
	}
	if r.Scope != cmp.Scope {
		out = append(out, &revisions.Change{Key: "scope", Old: []any{cmp.Scope}, New: []any{r.Scope}})
	}

	if r.DueNote != cmp.DueNote {
		out = append(out, &revisions.Change{Key: "dueNote", Old: []any{cmp.DueNote}, New: []any{r.DueNote}})
	}

	if !reflect.DeepEqual(r.Sections, cmp.Sections) {
		out = append(out, &revisions.Change{Key: "sections", Old: []any{cmp.Sections}, New: []any{r.Sections}})
	}

	if !reflect.DeepEqual(r.GeneratedAt, cmp.GeneratedAt) {
		out = append(out, &revisions.Change{Key: "generatedAt", Old: []any{cmp.GeneratedAt}, New: []any{r.GeneratedAt}})
	}

	return out
}

func (r *ProjectSubmissionMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectSubmissionMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectSubmissionSection) Clone() *ProjectSubmissionSection {
	dup := r
	if r.Rows != nil {
		dup.Rows = make([]ProjectSubmissionRow, len(r.Rows))
		for i := range r.Rows {
			dup.Rows[i] = *r.Rows[i].Clone()
		}
	}

	return &dup
}

func (r ProjectSubmissionSection) Diff(cmp *ProjectSubmissionSection) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectSubmissionSection{}
	}
	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.LegalRef != cmp.LegalRef {
		out = append(out, &revisions.Change{Key: "legalRef", Old: []any{cmp.LegalRef}, New: []any{r.LegalRef}})
	}

	if !reflect.DeepEqual(r.Rows, cmp.Rows) {
		out = append(out, &revisions.Change{Key: "rows", Old: []any{cmp.Rows}, New: []any{r.Rows}})
	}

	return out
}

func (r *ProjectSubmissionSection) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectSubmissionSection) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectSubmissionRow) Clone() *ProjectSubmissionRow {
	dup := r
	if r.AcceptedAt != nil {
		v := *r.AcceptedAt
		dup.AcceptedAt = &v
	}

	return &dup
}

func (r ProjectSubmissionRow) Diff(cmp *ProjectSubmissionRow) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectSubmissionRow{}
	}
	if r.Requirement != cmp.Requirement {
		out = append(out, &revisions.Change{Key: "requirement", Old: []any{cmp.Requirement}, New: []any{r.Requirement}})
	}

	if r.Where != cmp.Where {
		out = append(out, &revisions.Change{Key: "where", Old: []any{cmp.Where}, New: []any{r.Where}})
	}

	if r.Area != cmp.Area {
		out = append(out, &revisions.Change{Key: "area", Old: []any{cmp.Area}, New: []any{r.Area}})
	}

	if r.Sourced != cmp.Sourced {
		out = append(out, &revisions.Change{Key: "sourced", Old: []any{cmp.Sourced}, New: []any{r.Sourced}})
	}

	if r.Written != cmp.Written {
		out = append(out, &revisions.Change{Key: "written", Old: []any{cmp.Written}, New: []any{r.Written}})
	}

	if r.AcceptedBy != cmp.AcceptedBy {
		out = append(out, &revisions.Change{Key: "acceptedBy", Old: []any{cmp.AcceptedBy}, New: []any{r.AcceptedBy}})
	}

	if !reflect.DeepEqual(r.AcceptedAt, cmp.AcceptedAt) {
		out = append(out, &revisions.Change{Key: "acceptedAt", Old: []any{cmp.AcceptedAt}, New: []any{r.AcceptedAt}})
	}

	return out
}

func (r *ProjectSubmissionRow) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectSubmissionRow) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectSubmissionMeta(ss []string) (p ProjectSubmissionMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
