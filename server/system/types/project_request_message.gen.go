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
	ProjectRequestMessage struct {
		ID        uint64                    `json:"messageID,string"`
		TenantID  uint64                    `json:"tenantID,string,omitempty"`
		ProjectID uint64                    `json:"projectID,string"`
		RequestID uint64                    `json:"requestID,string"`
		Body      string                    `json:"body"`
		Meta      ProjectRequestMessageMeta `json:"meta"`
		CreatedAt time.Time                 `json:"createdAt,omitempty"`
		UpdatedAt *time.Time                `json:"updatedAt,omitempty"`
		CreatedBy uint64                    `json:"createdBy,string"`
	}

	ProjectRequestMessageMeta struct {
		Mentioned []string                       `json:"mentioned,omitempty"`
		History   []ProjectRequestMessageVersion `json:"history,omitempty"`
	}

	ProjectRequestMessageVersion struct {
		Body       string    `json:"body"`
		ReplacedAt time.Time `json:"replacedAt"`
	}
)

func (r ProjectRequestMessage) Clone() *ProjectRequestMessage {
	dup := r
	dup.Meta = *r.Meta.Clone()

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	return &dup
}

func (r ProjectRequestMessage) Diff(cmp *ProjectRequestMessage) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRequestMessage{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "messageID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.RequestID != cmp.RequestID {
		out = append(out, &revisions.Change{Key: "requestID", Old: []any{cmp.RequestID}, New: []any{r.RequestID}})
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

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	return out
}

func (r ProjectRequestMessageMeta) Clone() *ProjectRequestMessageMeta {
	dup := r
	if r.Mentioned != nil {
		dup.Mentioned = make([]string, len(r.Mentioned))
		copy(dup.Mentioned, r.Mentioned)
	}

	if r.History != nil {
		dup.History = make([]ProjectRequestMessageVersion, len(r.History))
		for i := range r.History {
			dup.History[i] = *r.History[i].Clone()
		}
	}

	return &dup
}

func (r ProjectRequestMessageMeta) Diff(cmp *ProjectRequestMessageMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRequestMessageMeta{}
	}
	if !reflect.DeepEqual(r.Mentioned, cmp.Mentioned) {
		out = append(out, &revisions.Change{Key: "mentioned", Old: []any{cmp.Mentioned}, New: []any{r.Mentioned}})
	}

	if !reflect.DeepEqual(r.History, cmp.History) {
		out = append(out, &revisions.Change{Key: "history", Old: []any{cmp.History}, New: []any{r.History}})
	}

	return out
}

func (r *ProjectRequestMessageMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRequestMessageMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectRequestMessageVersion) Clone() *ProjectRequestMessageVersion {
	dup := r
	return &dup
}

func (r ProjectRequestMessageVersion) Diff(cmp *ProjectRequestMessageVersion) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRequestMessageVersion{}
	}
	if r.Body != cmp.Body {
		out = append(out, &revisions.Change{Key: "body", Old: []any{cmp.Body}, New: []any{r.Body}})
	}

	if !reflect.DeepEqual(r.ReplacedAt, cmp.ReplacedAt) {
		out = append(out, &revisions.Change{Key: "replacedAt", Old: []any{cmp.ReplacedAt}, New: []any{r.ReplacedAt}})
	}

	return out
}

func (r *ProjectRequestMessageVersion) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRequestMessageVersion) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectRequestMessageMeta(ss []string) (p ProjectRequestMessageMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
