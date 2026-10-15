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
	ProjectPersonalDataGroup struct {
		ID        uint64                       `json:"projectPersonalDataGroupID,string"`
		TenantID  uint64                       `json:"tenantID,string,omitempty"`
		ProjectID uint64                       `json:"projectID,string"`
		Name      string                       `json:"name"`
		Meta      ProjectPersonalDataGroupMeta `json:"meta"`
		CreatedAt time.Time                    `json:"createdAt,omitempty"`
		UpdatedAt *time.Time                   `json:"updatedAt,omitempty"`
		DeletedAt *time.Time                   `json:"deletedAt,omitempty"`
		CreatedBy uint64                       `json:"createdBy,string"`
		UpdatedBy uint64                       `json:"updatedBy,string,omitempty"`
		DeletedBy uint64                       `json:"deletedBy,string,omitempty"`
	}

	ProjectPersonalDataGroupMeta struct {
		Picks    []ProjectPersonalDataGroupPick    `json:"picks,omitempty"`
		Purposes []ProjectPersonalDataGroupPurpose `json:"purposes,omitempty"`
	}

	ProjectPersonalDataGroupPick struct {
		ModuleID string   `json:"moduleID,omitempty"`
		Fields   []string `json:"fields,omitempty"`
	}

	ProjectPersonalDataGroupPurpose struct {
		ID           string `json:"id,omitempty"`
		Purpose      string `json:"purpose,omitempty"`
		Basis        string `json:"basis,omitempty"`
		Necessity    string `json:"necessity,omitempty"`
		Transparency string `json:"transparency,omitempty"`
		Retention    string `json:"retention,omitempty"`
	}
)

func (r ProjectPersonalDataGroup) Clone() *ProjectPersonalDataGroup {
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

func (r ProjectPersonalDataGroup) Diff(cmp *ProjectPersonalDataGroup) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPersonalDataGroup{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectPersonalDataGroupID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

func (r ProjectPersonalDataGroupMeta) Clone() *ProjectPersonalDataGroupMeta {
	dup := r
	if r.Picks != nil {
		dup.Picks = make([]ProjectPersonalDataGroupPick, len(r.Picks))
		for i := range r.Picks {
			dup.Picks[i] = *r.Picks[i].Clone()
		}
	}

	if r.Purposes != nil {
		dup.Purposes = make([]ProjectPersonalDataGroupPurpose, len(r.Purposes))
		for i := range r.Purposes {
			dup.Purposes[i] = *r.Purposes[i].Clone()
		}
	}

	return &dup
}

func (r ProjectPersonalDataGroupMeta) Diff(cmp *ProjectPersonalDataGroupMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPersonalDataGroupMeta{}
	}
	if !reflect.DeepEqual(r.Picks, cmp.Picks) {
		out = append(out, &revisions.Change{Key: "picks", Old: []any{cmp.Picks}, New: []any{r.Picks}})
	}

	if !reflect.DeepEqual(r.Purposes, cmp.Purposes) {
		out = append(out, &revisions.Change{Key: "purposes", Old: []any{cmp.Purposes}, New: []any{r.Purposes}})
	}

	return out
}

func (r *ProjectPersonalDataGroupMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPersonalDataGroupMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectPersonalDataGroupPick) Clone() *ProjectPersonalDataGroupPick {
	dup := r
	if r.Fields != nil {
		dup.Fields = make([]string, len(r.Fields))
		copy(dup.Fields, r.Fields)
	}

	return &dup
}

func (r ProjectPersonalDataGroupPick) Diff(cmp *ProjectPersonalDataGroupPick) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPersonalDataGroupPick{}
	}
	if r.ModuleID != cmp.ModuleID {
		out = append(out, &revisions.Change{Key: "moduleID", Old: []any{cmp.ModuleID}, New: []any{r.ModuleID}})
	}

	if !reflect.DeepEqual(r.Fields, cmp.Fields) {
		out = append(out, &revisions.Change{Key: "fields", Old: []any{cmp.Fields}, New: []any{r.Fields}})
	}

	return out
}

func (r *ProjectPersonalDataGroupPick) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPersonalDataGroupPick) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectPersonalDataGroupPurpose) Clone() *ProjectPersonalDataGroupPurpose {
	dup := r
	return &dup
}

func (r ProjectPersonalDataGroupPurpose) Diff(cmp *ProjectPersonalDataGroupPurpose) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPersonalDataGroupPurpose{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "id", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.Purpose != cmp.Purpose {
		out = append(out, &revisions.Change{Key: "purpose", Old: []any{cmp.Purpose}, New: []any{r.Purpose}})
	}

	if r.Basis != cmp.Basis {
		out = append(out, &revisions.Change{Key: "basis", Old: []any{cmp.Basis}, New: []any{r.Basis}})
	}

	if r.Necessity != cmp.Necessity {
		out = append(out, &revisions.Change{Key: "necessity", Old: []any{cmp.Necessity}, New: []any{r.Necessity}})
	}

	if r.Transparency != cmp.Transparency {
		out = append(out, &revisions.Change{Key: "transparency", Old: []any{cmp.Transparency}, New: []any{r.Transparency}})
	}

	if r.Retention != cmp.Retention {
		out = append(out, &revisions.Change{Key: "retention", Old: []any{cmp.Retention}, New: []any{r.Retention}})
	}

	return out
}

func (r *ProjectPersonalDataGroupPurpose) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPersonalDataGroupPurpose) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectPersonalDataGroupMeta(ss []string) (p ProjectPersonalDataGroupMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
