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
	ProjectExternalForm struct {
		ID        uint64                  `json:"projectExternalFormID,string"`
		TenantID  uint64                  `json:"tenantID,string,omitempty"`
		ProjectID uint64                  `json:"projectID,string"`
		Name      string                  `json:"name"`
		URL       string                  `json:"url"`
		Access    string                  `json:"access"`
		ClientID  uint64                  `json:"clientID,string"`
		Meta      ProjectExternalFormMeta `json:"meta"`
		CreatedAt time.Time               `json:"createdAt,omitempty"`
		UpdatedAt *time.Time              `json:"updatedAt,omitempty"`
		DeletedAt *time.Time              `json:"deletedAt,omitempty"`
		CreatedBy uint64                  `json:"createdBy,string"`
		UpdatedBy uint64                  `json:"updatedBy,string,omitempty"`
		DeletedBy uint64                  `json:"deletedBy,string,omitempty"`
	}

	ProjectExternalFormMeta struct {
		Description string                        `json:"description"`
		Controls    []string                      `json:"controls"`
		Maintainer  ProjectExternalFormMaintainer `json:"maintainer"`
		Source      ProjectExternalFormSource     `json:"source"`
	}

	ProjectExternalFormMaintainer struct {
		Type    string `json:"type"`
		UserID  uint64 `json:"userID,string,omitempty"`
		Name    string `json:"name"`
		Contact string `json:"contact"`
	}

	ProjectExternalFormSource struct {
		Version string `json:"version"`
		Repo    string `json:"repo"`
		Ref     string `json:"ref"`
		Note    string `json:"note"`
	}
)

func (r ProjectExternalForm) Clone() *ProjectExternalForm {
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

func (r ProjectExternalForm) Diff(cmp *ProjectExternalForm) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectExternalForm{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectExternalFormID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

	if r.URL != cmp.URL {
		out = append(out, &revisions.Change{Key: "url", Old: []any{cmp.URL}, New: []any{r.URL}})
	}

	if r.Access != cmp.Access {
		out = append(out, &revisions.Change{Key: "access", Old: []any{cmp.Access}, New: []any{r.Access}})
	}

	if r.ClientID != cmp.ClientID {
		out = append(out, &revisions.Change{Key: "clientID", Old: []any{cmp.ClientID}, New: []any{r.ClientID}})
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

func (r ProjectExternalFormMeta) Clone() *ProjectExternalFormMeta {
	dup := r
	if r.Controls != nil {
		dup.Controls = make([]string, len(r.Controls))
		copy(dup.Controls, r.Controls)
	}

	dup.Maintainer = *r.Maintainer.Clone()

	dup.Source = *r.Source.Clone()

	return &dup
}

func (r ProjectExternalFormMeta) Diff(cmp *ProjectExternalFormMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectExternalFormMeta{}
	}
	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if !reflect.DeepEqual(r.Controls, cmp.Controls) {
		out = append(out, &revisions.Change{Key: "controls", Old: []any{cmp.Controls}, New: []any{r.Controls}})
	}

	for _, c := range r.Maintainer.Diff(&cmp.Maintainer) {
		c.Key = "maintainer." + c.Key
		out = append(out, c)
	}

	for _, c := range r.Source.Diff(&cmp.Source) {
		c.Key = "source." + c.Key
		out = append(out, c)
	}

	return out
}

func (r *ProjectExternalFormMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectExternalFormMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectExternalFormMaintainer) Clone() *ProjectExternalFormMaintainer {
	dup := r
	return &dup
}

func (r ProjectExternalFormMaintainer) Diff(cmp *ProjectExternalFormMaintainer) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectExternalFormMaintainer{}
	}
	if r.Type != cmp.Type {
		out = append(out, &revisions.Change{Key: "type", Old: []any{cmp.Type}, New: []any{r.Type}})
	}

	if r.UserID != cmp.UserID {
		out = append(out, &revisions.Change{Key: "userID", Old: []any{cmp.UserID}, New: []any{r.UserID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Contact != cmp.Contact {
		out = append(out, &revisions.Change{Key: "contact", Old: []any{cmp.Contact}, New: []any{r.Contact}})
	}

	return out
}

func (r *ProjectExternalFormMaintainer) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectExternalFormMaintainer) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectExternalFormSource) Clone() *ProjectExternalFormSource {
	dup := r
	return &dup
}

func (r ProjectExternalFormSource) Diff(cmp *ProjectExternalFormSource) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectExternalFormSource{}
	}
	if r.Version != cmp.Version {
		out = append(out, &revisions.Change{Key: "version", Old: []any{cmp.Version}, New: []any{r.Version}})
	}

	if r.Repo != cmp.Repo {
		out = append(out, &revisions.Change{Key: "repo", Old: []any{cmp.Repo}, New: []any{r.Repo}})
	}

	if r.Ref != cmp.Ref {
		out = append(out, &revisions.Change{Key: "ref", Old: []any{cmp.Ref}, New: []any{r.Ref}})
	}

	if r.Note != cmp.Note {
		out = append(out, &revisions.Change{Key: "note", Old: []any{cmp.Note}, New: []any{r.Note}})
	}

	return out
}

func (r *ProjectExternalFormSource) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectExternalFormSource) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectExternalFormMeta(ss []string) (p ProjectExternalFormMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
