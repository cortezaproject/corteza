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
	ProjectPwa struct {
		ID        uint64         `json:"projectPwaID,string"`
		TenantID  uint64         `json:"tenantID,string,omitempty"`
		ProjectID uint64         `json:"projectID,string"`
		Name      string         `json:"name"`
		URL       string         `json:"url"`
		Access    string         `json:"access"`
		ClientID  uint64         `json:"clientID,string"`
		Meta      ProjectPwaMeta `json:"meta"`
		CreatedAt time.Time      `json:"createdAt,omitempty"`
		UpdatedAt *time.Time     `json:"updatedAt,omitempty"`
		DeletedAt *time.Time     `json:"deletedAt,omitempty"`
		CreatedBy uint64         `json:"createdBy,string"`
		UpdatedBy uint64         `json:"updatedBy,string,omitempty"`
		DeletedBy uint64         `json:"deletedBy,string,omitempty"`
	}

	ProjectPwaMeta struct {
		Description string                    `json:"description"`
		Controls    []string                  `json:"controls"`
		Stores      []ProjectPwaStore         `json:"stores"`
		Maintainer  ProjectExternalMaintainer `json:"maintainer"`
		Source      ProjectExternalSource     `json:"source"`
	}

	ProjectPwaStore struct {
		Name       string `json:"name"`
		Kind       string `json:"kind"`
		Encryption string `json:"encryption"`
	}
)

func (r ProjectPwa) Clone() *ProjectPwa {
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

func (r ProjectPwa) Diff(cmp *ProjectPwa) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPwa{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectPwaID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

func (r ProjectPwaMeta) Clone() *ProjectPwaMeta {
	dup := r
	if r.Controls != nil {
		dup.Controls = make([]string, len(r.Controls))
		copy(dup.Controls, r.Controls)
	}

	if r.Stores != nil {
		dup.Stores = make([]ProjectPwaStore, len(r.Stores))
		for i := range r.Stores {
			dup.Stores[i] = *r.Stores[i].Clone()
		}
	}

	return &dup
}

func (r ProjectPwaMeta) Diff(cmp *ProjectPwaMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPwaMeta{}
	}
	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if !reflect.DeepEqual(r.Controls, cmp.Controls) {
		out = append(out, &revisions.Change{Key: "controls", Old: []any{cmp.Controls}, New: []any{r.Controls}})
	}

	if !reflect.DeepEqual(r.Stores, cmp.Stores) {
		out = append(out, &revisions.Change{Key: "stores", Old: []any{cmp.Stores}, New: []any{r.Stores}})
	}

	if !reflect.DeepEqual(r.Maintainer, cmp.Maintainer) {
		out = append(out, &revisions.Change{Key: "maintainer", Old: []any{cmp.Maintainer}, New: []any{r.Maintainer}})
	}

	if !reflect.DeepEqual(r.Source, cmp.Source) {
		out = append(out, &revisions.Change{Key: "source", Old: []any{cmp.Source}, New: []any{r.Source}})
	}

	return out
}

func (r *ProjectPwaMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPwaMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectPwaStore) Clone() *ProjectPwaStore {
	dup := r
	return &dup
}

func (r ProjectPwaStore) Diff(cmp *ProjectPwaStore) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPwaStore{}
	}
	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.Encryption != cmp.Encryption {
		out = append(out, &revisions.Change{Key: "encryption", Old: []any{cmp.Encryption}, New: []any{r.Encryption}})
	}

	return out
}

func (r *ProjectPwaStore) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPwaStore) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectPwaMeta(ss []string) (p ProjectPwaMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
