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
	ProjectSensitiveData struct {
		ID        uint64                   `json:"projectSensitiveDataID,string"`
		TenantID  uint64                   `json:"tenantID,string,omitempty"`
		ProjectID uint64                   `json:"projectID,string"`
		Name      string                   `json:"name"`
		Category  string                   `json:"category"`
		Level     string                   `json:"level"`
		Status    string                   `json:"status"`
		OwnerID   uint64                   `json:"ownerID,string"`
		Meta      ProjectSensitiveDataMeta `json:"meta"`
		CreatedAt time.Time                `json:"createdAt,omitempty"`
		UpdatedAt *time.Time               `json:"updatedAt,omitempty"`
		DeletedAt *time.Time               `json:"deletedAt,omitempty"`
		CreatedBy uint64                   `json:"createdBy,string"`
		UpdatedBy uint64                   `json:"updatedBy,string,omitempty"`
		DeletedBy uint64                   `json:"deletedBy,string,omitempty"`
	}

	ProjectSensitiveDataMeta struct {
		Subject     string                         `json:"subject,omitempty"`
		Description string                         `json:"description,omitempty"`
		Purpose     string                         `json:"purpose,omitempty"`
		Source      string                         `json:"source,omitempty"`
		ReviewedAt  *time.Time                     `json:"reviewedAt,omitempty"`
		Locations   []ProjectSensitiveDataLocation `json:"locations,omitempty"`
		Roles       []string                       `json:"roles,omitempty"`
		Retention   string                         `json:"retention,omitempty"`
		Deletion    string                         `json:"deletion,omitempty"`
		Controls    []string                       `json:"controls,omitempty"`
		Recipients  []string                       `json:"recipients,omitempty"`
		Countries   []string                       `json:"countries,omitempty"`
		Icon        string                         `json:"icon,omitempty"`
		Color       string                         `json:"color,omitempty"`
	}

	ProjectSensitiveDataLocation struct {
		ID          string `json:"id,omitempty"`
		Kind        string `json:"kind,omitempty"`
		Place       string `json:"place,omitempty"`
		ModuleID    string `json:"moduleID,omitempty"`
		Field       string `json:"field,omitempty"`
		Region      string `json:"region,omitempty"`
		Persistence string `json:"persistence,omitempty"`
	}
)

func (r ProjectSensitiveData) Clone() *ProjectSensitiveData {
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

func (r ProjectSensitiveData) Diff(cmp *ProjectSensitiveData) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectSensitiveData{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectSensitiveDataID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

	if r.Category != cmp.Category {
		out = append(out, &revisions.Change{Key: "category", Old: []any{cmp.Category}, New: []any{r.Category}})
	}

	if r.Level != cmp.Level {
		out = append(out, &revisions.Change{Key: "level", Old: []any{cmp.Level}, New: []any{r.Level}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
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

func (r ProjectSensitiveDataMeta) Clone() *ProjectSensitiveDataMeta {
	dup := r
	if r.ReviewedAt != nil {
		v := *r.ReviewedAt
		dup.ReviewedAt = &v
	}

	if r.Locations != nil {
		dup.Locations = make([]ProjectSensitiveDataLocation, len(r.Locations))
		for i := range r.Locations {
			dup.Locations[i] = *r.Locations[i].Clone()
		}
	}

	if r.Roles != nil {
		dup.Roles = make([]string, len(r.Roles))
		copy(dup.Roles, r.Roles)
	}

	if r.Controls != nil {
		dup.Controls = make([]string, len(r.Controls))
		copy(dup.Controls, r.Controls)
	}

	if r.Recipients != nil {
		dup.Recipients = make([]string, len(r.Recipients))
		copy(dup.Recipients, r.Recipients)
	}

	if r.Countries != nil {
		dup.Countries = make([]string, len(r.Countries))
		copy(dup.Countries, r.Countries)
	}

	return &dup
}

func (r ProjectSensitiveDataMeta) Diff(cmp *ProjectSensitiveDataMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectSensitiveDataMeta{}
	}
	if r.Subject != cmp.Subject {
		out = append(out, &revisions.Change{Key: "subject", Old: []any{cmp.Subject}, New: []any{r.Subject}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.Purpose != cmp.Purpose {
		out = append(out, &revisions.Change{Key: "purpose", Old: []any{cmp.Purpose}, New: []any{r.Purpose}})
	}

	if r.Source != cmp.Source {
		out = append(out, &revisions.Change{Key: "source", Old: []any{cmp.Source}, New: []any{r.Source}})
	}

	if !reflect.DeepEqual(r.ReviewedAt, cmp.ReviewedAt) {
		out = append(out, &revisions.Change{Key: "reviewedAt", Old: []any{cmp.ReviewedAt}, New: []any{r.ReviewedAt}})
	}

	if !reflect.DeepEqual(r.Locations, cmp.Locations) {
		out = append(out, &revisions.Change{Key: "locations", Old: []any{cmp.Locations}, New: []any{r.Locations}})
	}

	if !reflect.DeepEqual(r.Roles, cmp.Roles) {
		out = append(out, &revisions.Change{Key: "roles", Old: []any{cmp.Roles}, New: []any{r.Roles}})
	}

	if r.Retention != cmp.Retention {
		out = append(out, &revisions.Change{Key: "retention", Old: []any{cmp.Retention}, New: []any{r.Retention}})
	}

	if r.Deletion != cmp.Deletion {
		out = append(out, &revisions.Change{Key: "deletion", Old: []any{cmp.Deletion}, New: []any{r.Deletion}})
	}

	if !reflect.DeepEqual(r.Controls, cmp.Controls) {
		out = append(out, &revisions.Change{Key: "controls", Old: []any{cmp.Controls}, New: []any{r.Controls}})
	}

	if !reflect.DeepEqual(r.Recipients, cmp.Recipients) {
		out = append(out, &revisions.Change{Key: "recipients", Old: []any{cmp.Recipients}, New: []any{r.Recipients}})
	}

	if !reflect.DeepEqual(r.Countries, cmp.Countries) {
		out = append(out, &revisions.Change{Key: "countries", Old: []any{cmp.Countries}, New: []any{r.Countries}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	return out
}

func (r *ProjectSensitiveDataMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectSensitiveDataMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectSensitiveDataLocation) Clone() *ProjectSensitiveDataLocation {
	dup := r
	return &dup
}

func (r ProjectSensitiveDataLocation) Diff(cmp *ProjectSensitiveDataLocation) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectSensitiveDataLocation{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "id", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.Place != cmp.Place {
		out = append(out, &revisions.Change{Key: "place", Old: []any{cmp.Place}, New: []any{r.Place}})
	}

	if r.ModuleID != cmp.ModuleID {
		out = append(out, &revisions.Change{Key: "moduleID", Old: []any{cmp.ModuleID}, New: []any{r.ModuleID}})
	}

	if r.Field != cmp.Field {
		out = append(out, &revisions.Change{Key: "field", Old: []any{cmp.Field}, New: []any{r.Field}})
	}

	if r.Region != cmp.Region {
		out = append(out, &revisions.Change{Key: "region", Old: []any{cmp.Region}, New: []any{r.Region}})
	}

	if r.Persistence != cmp.Persistence {
		out = append(out, &revisions.Change{Key: "persistence", Old: []any{cmp.Persistence}, New: []any{r.Persistence}})
	}

	return out
}

func (r *ProjectSensitiveDataLocation) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectSensitiveDataLocation) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectSensitiveDataMeta(ss []string) (p ProjectSensitiveDataMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
