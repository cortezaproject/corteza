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
	KnowledgeSource struct {
		ID              uint64               `json:"knowledgeSourceID,string"`
		TenantID        uint64               `json:"tenantID,string,omitempty"`
		ProjectID       uint64               `json:"projectID,string"`
		KnowledgeBaseID uint64               `json:"knowledgeBaseID,string"`
		Kind            string               `json:"kind"`
		Title           string               `json:"title"`
		AttachmentID    uint64               `json:"attachmentID,omitempty,string"`
		URL             string               `json:"url,omitempty"`
		Status          string               `json:"status"`
		Error           string               `json:"error,omitempty"`
		Passages        int                  `json:"passages"`
		ContentHash     string               `json:"contentHash,omitempty"`
		Scan            *KnowledgeSourceScan `json:"scan,omitempty"`
		IndexedAt       *time.Time           `json:"indexedAt,omitempty"`
		CreatedAt       time.Time            `json:"createdAt,omitempty"`
		UpdatedAt       *time.Time           `json:"updatedAt,omitempty"`
		CreatedBy       uint64               `json:"createdBy,string"`
		UpdatedBy       uint64               `json:"updatedBy,string,omitempty"`
	}

	KnowledgeSourceScan struct {
		Pages     int    `json:"pages"`
		PagesRead int    `json:"pagesRead,omitempty"`
		ReadBy    string `json:"readBy,omitempty"`
		AgentID   uint64 `json:"agentID,string,omitempty"`
	}
)

func (r KnowledgeSource) Clone() *KnowledgeSource {
	dup := r
	if r.Scan != nil {
		dup.Scan = r.Scan.Clone()
	}

	if r.IndexedAt != nil {
		v := *r.IndexedAt
		dup.IndexedAt = &v
	}

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	return &dup
}

func (r KnowledgeSource) Diff(cmp *KnowledgeSource) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &KnowledgeSource{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "knowledgeSourceID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.KnowledgeBaseID != cmp.KnowledgeBaseID {
		out = append(out, &revisions.Change{Key: "knowledgeBaseID", Old: []any{cmp.KnowledgeBaseID}, New: []any{r.KnowledgeBaseID}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.AttachmentID != cmp.AttachmentID {
		out = append(out, &revisions.Change{Key: "attachmentID", Old: []any{cmp.AttachmentID}, New: []any{r.AttachmentID}})
	}

	if r.URL != cmp.URL {
		out = append(out, &revisions.Change{Key: "url", Old: []any{cmp.URL}, New: []any{r.URL}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Error != cmp.Error {
		out = append(out, &revisions.Change{Key: "error", Old: []any{cmp.Error}, New: []any{r.Error}})
	}

	if r.Passages != cmp.Passages {
		out = append(out, &revisions.Change{Key: "passages", Old: []any{cmp.Passages}, New: []any{r.Passages}})
	}

	if r.ContentHash != cmp.ContentHash {
		out = append(out, &revisions.Change{Key: "contentHash", Old: []any{cmp.ContentHash}, New: []any{r.ContentHash}})
	}

	if (r.Scan == nil) != (cmp.Scan == nil) {
		out = append(out, &revisions.Change{Key: "scan", Old: []any{cmp.Scan}, New: []any{r.Scan}})
	} else if r.Scan != nil {
		for _, c := range r.Scan.Diff(cmp.Scan) {
			c.Key = "scan." + c.Key
			out = append(out, c)
		}
	}

	if !reflect.DeepEqual(r.IndexedAt, cmp.IndexedAt) {
		out = append(out, &revisions.Change{Key: "indexedAt", Old: []any{cmp.IndexedAt}, New: []any{r.IndexedAt}})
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

	if r.UpdatedBy != cmp.UpdatedBy {
		out = append(out, &revisions.Change{Key: "updatedBy", Old: []any{cmp.UpdatedBy}, New: []any{r.UpdatedBy}})
	}

	return out
}

func (r KnowledgeSourceScan) Clone() *KnowledgeSourceScan {
	dup := r
	return &dup
}

func (r KnowledgeSourceScan) Diff(cmp *KnowledgeSourceScan) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &KnowledgeSourceScan{}
	}
	if r.Pages != cmp.Pages {
		out = append(out, &revisions.Change{Key: "pages", Old: []any{cmp.Pages}, New: []any{r.Pages}})
	}

	if r.PagesRead != cmp.PagesRead {
		out = append(out, &revisions.Change{Key: "pagesRead", Old: []any{cmp.PagesRead}, New: []any{r.PagesRead}})
	}

	if r.ReadBy != cmp.ReadBy {
		out = append(out, &revisions.Change{Key: "readBy", Old: []any{cmp.ReadBy}, New: []any{r.ReadBy}})
	}

	if r.AgentID != cmp.AgentID {
		out = append(out, &revisions.Change{Key: "agentID", Old: []any{cmp.AgentID}, New: []any{r.AgentID}})
	}

	return out
}

func (r *KnowledgeSourceScan) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r KnowledgeSourceScan) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseKnowledgeSourceScan(ss []string) (p KnowledgeSourceScan, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
