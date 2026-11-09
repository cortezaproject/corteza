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
	ProjectPrivacyNoticeVersion struct {
		ID          uint64                          `json:"projectPrivacyNoticeVersionID,string"`
		TenantID    uint64                          `json:"tenantID,string,omitempty"`
		ProjectID   uint64                          `json:"projectID,string"`
		Number      int                             `json:"number"`
		Title       string                          `json:"title"`
		Body        string                          `json:"body"`
		Meta        ProjectPrivacyNoticeVersionMeta `json:"meta"`
		PublishedAt *time.Time                      `json:"publishedAt,omitempty"`
		PublishedBy uint64                          `json:"publishedBy,string"`
		CreatedAt   time.Time                       `json:"createdAt,omitempty"`
		CreatedBy   uint64                          `json:"createdBy,string"`
		UpdatedAt   *time.Time                      `json:"updatedAt,omitempty"`
		UpdatedBy   uint64                          `json:"updatedBy,string"`
	}

	ProjectPrivacyNoticeVersionMeta struct {
		Checklist []string `json:"checklist"`
	}
)

func (r ProjectPrivacyNoticeVersion) Clone() *ProjectPrivacyNoticeVersion {
	dup := r
	dup.Meta = *r.Meta.Clone()

	if r.PublishedAt != nil {
		v := *r.PublishedAt
		dup.PublishedAt = &v
	}

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	return &dup
}

func (r ProjectPrivacyNoticeVersion) Diff(cmp *ProjectPrivacyNoticeVersion) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPrivacyNoticeVersion{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectPrivacyNoticeVersionID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Number != cmp.Number {
		out = append(out, &revisions.Change{Key: "number", Old: []any{cmp.Number}, New: []any{r.Number}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.Body != cmp.Body {
		out = append(out, &revisions.Change{Key: "body", Old: []any{cmp.Body}, New: []any{r.Body}})
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
		out = append(out, c)
	}

	if !reflect.DeepEqual(r.PublishedAt, cmp.PublishedAt) {
		out = append(out, &revisions.Change{Key: "publishedAt", Old: []any{cmp.PublishedAt}, New: []any{r.PublishedAt}})
	}

	if r.PublishedBy != cmp.PublishedBy {
		out = append(out, &revisions.Change{Key: "publishedBy", Old: []any{cmp.PublishedBy}, New: []any{r.PublishedBy}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	if !reflect.DeepEqual(r.UpdatedAt, cmp.UpdatedAt) {
		out = append(out, &revisions.Change{Key: "updatedAt", Old: []any{cmp.UpdatedAt}, New: []any{r.UpdatedAt}})
	}

	if r.UpdatedBy != cmp.UpdatedBy {
		out = append(out, &revisions.Change{Key: "updatedBy", Old: []any{cmp.UpdatedBy}, New: []any{r.UpdatedBy}})
	}

	return out
}

func (r ProjectPrivacyNoticeVersionMeta) Clone() *ProjectPrivacyNoticeVersionMeta {
	dup := r
	if r.Checklist != nil {
		dup.Checklist = make([]string, len(r.Checklist))
		copy(dup.Checklist, r.Checklist)
	}

	return &dup
}

func (r ProjectPrivacyNoticeVersionMeta) Diff(cmp *ProjectPrivacyNoticeVersionMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPrivacyNoticeVersionMeta{}
	}
	if !reflect.DeepEqual(r.Checklist, cmp.Checklist) {
		out = append(out, &revisions.Change{Key: "checklist", Old: []any{cmp.Checklist}, New: []any{r.Checklist}})
	}

	return out
}

func (r *ProjectPrivacyNoticeVersionMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPrivacyNoticeVersionMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectPrivacyNoticeVersionMeta(ss []string) (p ProjectPrivacyNoticeVersionMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
