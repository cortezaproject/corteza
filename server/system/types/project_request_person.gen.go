package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/revisions"
	"reflect"
	"time"
)

type (
	ProjectRequestPerson struct {
		RequestID uint64    `json:"requestID,string"`
		UserID    uint64    `json:"userID,string"`
		TenantID  uint64    `json:"tenantID,string,omitempty"`
		ProjectID uint64    `json:"projectID,string"`
		Kind      string    `json:"kind"`
		CreatedAt time.Time `json:"createdAt,omitempty"`
		CreatedBy uint64    `json:"createdBy,string"`
	}
)

func (r ProjectRequestPerson) Clone() *ProjectRequestPerson {
	dup := r
	return &dup
}

func (r ProjectRequestPerson) Diff(cmp *ProjectRequestPerson) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRequestPerson{}
	}
	if r.RequestID != cmp.RequestID {
		out = append(out, &revisions.Change{Key: "requestID", Old: []any{cmp.RequestID}, New: []any{r.RequestID}})
	}

	if r.UserID != cmp.UserID {
		out = append(out, &revisions.Change{Key: "userID", Old: []any{cmp.UserID}, New: []any{r.UserID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	return out
}
