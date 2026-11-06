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
	ProjectPolicy struct {
		ID        uint64            `json:"projectPolicyID,string"`
		TenantID  uint64            `json:"tenantID,string,omitempty"`
		ProjectID uint64            `json:"projectID,string"`
		Title     string            `json:"title"`
		Category  string            `json:"category"`
		Status    string            `json:"status"`
		Kind      string            `json:"kind"`
		OwnerID   uint64            `json:"ownerID,string"`
		Version   string            `json:"version"`
		Body      string            `json:"body"`
		Meta      ProjectPolicyMeta `json:"meta"`
		CreatedAt time.Time         `json:"createdAt,omitempty"`
		UpdatedAt *time.Time        `json:"updatedAt,omitempty"`
		DeletedAt *time.Time        `json:"deletedAt,omitempty"`
		CreatedBy uint64            `json:"createdBy,string"`
		UpdatedBy uint64            `json:"updatedBy,string,omitempty"`
		DeletedBy uint64            `json:"deletedBy,string,omitempty"`
	}

	ProjectPolicyMeta struct {
		AppVersion string                      `json:"appVersion,omitempty"`
		Clauses    []string                    `json:"clauses,omitempty"`
		History    []ProjectPolicyHistoryEntry `json:"history,omitempty"`
		FileName   string                      `json:"fileName,omitempty"`
		FileSize   string                      `json:"fileSize,omitempty"`
		Icon       string                      `json:"icon,omitempty"`
		Color      string                      `json:"color,omitempty"`
	}

	ProjectPolicyHistoryEntry struct {
		Version    string     `json:"version,omitempty"`
		AppVersion string     `json:"appVersion,omitempty"`
		At         *time.Time `json:"at,omitempty"`
		By         uint64     `json:"by,string,omitempty"`
		Note       string     `json:"note,omitempty"`
	}
)

func (r ProjectPolicy) Clone() *ProjectPolicy {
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

func (r ProjectPolicy) Diff(cmp *ProjectPolicy) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPolicy{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectPolicyID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

	if r.Category != cmp.Category {
		out = append(out, &revisions.Change{Key: "category", Old: []any{cmp.Category}, New: []any{r.Category}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.OwnerID != cmp.OwnerID {
		out = append(out, &revisions.Change{Key: "ownerID", Old: []any{cmp.OwnerID}, New: []any{r.OwnerID}})
	}

	if r.Version != cmp.Version {
		out = append(out, &revisions.Change{Key: "version", Old: []any{cmp.Version}, New: []any{r.Version}})
	}

	if r.Body != cmp.Body {
		out = append(out, &revisions.Change{Key: "body", Old: []any{cmp.Body}, New: []any{r.Body}})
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

func (r ProjectPolicyMeta) Clone() *ProjectPolicyMeta {
	dup := r
	if r.Clauses != nil {
		dup.Clauses = make([]string, len(r.Clauses))
		copy(dup.Clauses, r.Clauses)
	}

	if r.History != nil {
		dup.History = make([]ProjectPolicyHistoryEntry, len(r.History))
		for i := range r.History {
			dup.History[i] = *r.History[i].Clone()
		}
	}

	return &dup
}

func (r ProjectPolicyMeta) Diff(cmp *ProjectPolicyMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPolicyMeta{}
	}
	if r.AppVersion != cmp.AppVersion {
		out = append(out, &revisions.Change{Key: "appVersion", Old: []any{cmp.AppVersion}, New: []any{r.AppVersion}})
	}

	if !reflect.DeepEqual(r.Clauses, cmp.Clauses) {
		out = append(out, &revisions.Change{Key: "clauses", Old: []any{cmp.Clauses}, New: []any{r.Clauses}})
	}

	if !reflect.DeepEqual(r.History, cmp.History) {
		out = append(out, &revisions.Change{Key: "history", Old: []any{cmp.History}, New: []any{r.History}})
	}

	if r.FileName != cmp.FileName {
		out = append(out, &revisions.Change{Key: "fileName", Old: []any{cmp.FileName}, New: []any{r.FileName}})
	}

	if r.FileSize != cmp.FileSize {
		out = append(out, &revisions.Change{Key: "fileSize", Old: []any{cmp.FileSize}, New: []any{r.FileSize}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	return out
}

func (r *ProjectPolicyMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPolicyMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectPolicyHistoryEntry) Clone() *ProjectPolicyHistoryEntry {
	dup := r
	if r.At != nil {
		v := *r.At
		dup.At = &v
	}

	return &dup
}

func (r ProjectPolicyHistoryEntry) Diff(cmp *ProjectPolicyHistoryEntry) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPolicyHistoryEntry{}
	}
	if r.Version != cmp.Version {
		out = append(out, &revisions.Change{Key: "version", Old: []any{cmp.Version}, New: []any{r.Version}})
	}

	if r.AppVersion != cmp.AppVersion {
		out = append(out, &revisions.Change{Key: "appVersion", Old: []any{cmp.AppVersion}, New: []any{r.AppVersion}})
	}

	if !reflect.DeepEqual(r.At, cmp.At) {
		out = append(out, &revisions.Change{Key: "at", Old: []any{cmp.At}, New: []any{r.At}})
	}

	if r.By != cmp.By {
		out = append(out, &revisions.Change{Key: "by", Old: []any{cmp.By}, New: []any{r.By}})
	}

	if r.Note != cmp.Note {
		out = append(out, &revisions.Change{Key: "note", Old: []any{cmp.Note}, New: []any{r.Note}})
	}

	return out
}

func (r *ProjectPolicyHistoryEntry) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPolicyHistoryEntry) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectPolicyMeta(ss []string) (p ProjectPolicyMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
