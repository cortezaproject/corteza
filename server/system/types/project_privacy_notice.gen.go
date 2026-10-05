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
	ProjectPrivacyNotice struct {
		ID         uint64     `json:"projectPrivacyNoticeID,string"`
		TenantID   uint64     `json:"tenantID,string,omitempty"`
		ProjectID  uint64     `json:"projectID,string"`
		UserID     uint64     `json:"userID,string"`
		VersionID  uint64     `json:"versionID,string"`
		AcceptedAt *time.Time `json:"acceptedAt,omitempty"`
		RecordedBy uint64     `json:"recordedBy,string"`
		Method     string     `json:"method"`
		Note       string     `json:"note"`
		CreatedAt  time.Time  `json:"createdAt,omitempty"`
		UpdatedAt  *time.Time `json:"updatedAt,omitempty"`
	}
)

func (r ProjectPrivacyNotice) Clone() *ProjectPrivacyNotice {
	dup := r
	if r.AcceptedAt != nil {
		v := *r.AcceptedAt
		dup.AcceptedAt = &v
	}

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	return &dup
}

func (r ProjectPrivacyNotice) Diff(cmp *ProjectPrivacyNotice) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPrivacyNotice{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectPrivacyNoticeID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.UserID != cmp.UserID {
		out = append(out, &revisions.Change{Key: "userID", Old: []any{cmp.UserID}, New: []any{r.UserID}})
	}

	if r.VersionID != cmp.VersionID {
		out = append(out, &revisions.Change{Key: "versionID", Old: []any{cmp.VersionID}, New: []any{r.VersionID}})
	}

	if !reflect.DeepEqual(r.AcceptedAt, cmp.AcceptedAt) {
		out = append(out, &revisions.Change{Key: "acceptedAt", Old: []any{cmp.AcceptedAt}, New: []any{r.AcceptedAt}})
	}

	if r.RecordedBy != cmp.RecordedBy {
		out = append(out, &revisions.Change{Key: "recordedBy", Old: []any{cmp.RecordedBy}, New: []any{r.RecordedBy}})
	}

	if r.Method != cmp.Method {
		out = append(out, &revisions.Change{Key: "method", Old: []any{cmp.Method}, New: []any{r.Method}})
	}

	if r.Note != cmp.Note {
		out = append(out, &revisions.Change{Key: "note", Old: []any{cmp.Note}, New: []any{r.Note}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.UpdatedAt, cmp.UpdatedAt) {
		out = append(out, &revisions.Change{Key: "updatedAt", Old: []any{cmp.UpdatedAt}, New: []any{r.UpdatedAt}})
	}

	return out
}
