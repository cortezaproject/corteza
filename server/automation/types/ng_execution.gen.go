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
	NgExecution struct {
		ID           uint64                `json:"executionID,string"`
		TenantID     uint64                `json:"tenantID,string,omitempty"`
		ProjectID    uint64                `json:"projectID,string,omitempty"`
		AutomationID uint64                `json:"automationID,string,omitempty"`
		Revision     int                   `json:"revision"`
		Status       string                `json:"status"`
		EventType    string                `json:"eventType"`
		ResourceType string                `json:"resourceType"`
		EntryPoint   string                `json:"entryPoint"`
		TraceID      string                `json:"traceID"`
		Stacktrace   NgExecutionStacktrace `json:"stacktrace"`
		CreatedBy    uint64                `json:"createdBy,string,omitempty"`
		CreatedAt    time.Time             `json:"createdAt,omitempty"`
		UpdatedAt    *time.Time            `json:"updatedAt,omitempty"`
		CompletedAt  *time.Time            `json:"completedAt,omitempty"`
		PurgeAt      *time.Time            `json:"purgeAt,omitempty"`
		Error        string                `json:"error"`
	}
)

func (r NgExecution) Clone() *NgExecution {
	dup := r
	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	if r.CompletedAt != nil {
		v := *r.CompletedAt
		dup.CompletedAt = &v
	}

	if r.PurgeAt != nil {
		v := *r.PurgeAt
		dup.PurgeAt = &v
	}

	return &dup
}

func (r NgExecution) Diff(cmp *NgExecution) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &NgExecution{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "executionID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.AutomationID != cmp.AutomationID {
		out = append(out, &revisions.Change{Key: "automationID", Old: []any{cmp.AutomationID}, New: []any{r.AutomationID}})
	}

	if r.Revision != cmp.Revision {
		out = append(out, &revisions.Change{Key: "revision", Old: []any{cmp.Revision}, New: []any{r.Revision}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.EventType != cmp.EventType {
		out = append(out, &revisions.Change{Key: "eventType", Old: []any{cmp.EventType}, New: []any{r.EventType}})
	}

	if r.ResourceType != cmp.ResourceType {
		out = append(out, &revisions.Change{Key: "resourceType", Old: []any{cmp.ResourceType}, New: []any{r.ResourceType}})
	}

	if r.EntryPoint != cmp.EntryPoint {
		out = append(out, &revisions.Change{Key: "entryPoint", Old: []any{cmp.EntryPoint}, New: []any{r.EntryPoint}})
	}

	if r.TraceID != cmp.TraceID {
		out = append(out, &revisions.Change{Key: "traceID", Old: []any{cmp.TraceID}, New: []any{r.TraceID}})
	}

	if !reflect.DeepEqual(r.Stacktrace, cmp.Stacktrace) {
		out = append(out, &revisions.Change{Key: "stacktrace", Old: []any{cmp.Stacktrace}, New: []any{r.Stacktrace}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.UpdatedAt, cmp.UpdatedAt) {
		out = append(out, &revisions.Change{Key: "updatedAt", Old: []any{cmp.UpdatedAt}, New: []any{r.UpdatedAt}})
	}

	if !reflect.DeepEqual(r.CompletedAt, cmp.CompletedAt) {
		out = append(out, &revisions.Change{Key: "completedAt", Old: []any{cmp.CompletedAt}, New: []any{r.CompletedAt}})
	}

	if !reflect.DeepEqual(r.PurgeAt, cmp.PurgeAt) {
		out = append(out, &revisions.Change{Key: "purgeAt", Old: []any{cmp.PurgeAt}, New: []any{r.PurgeAt}})
	}

	if r.Error != cmp.Error {
		out = append(out, &revisions.Change{Key: "error", Old: []any{cmp.Error}, New: []any{r.Error}})
	}

	return out
}

func (m *NgExecutionStacktrace) Scan(src any) error          { return sql.ParseJSON(src, m) }
func (m NgExecutionStacktrace) Value() (driver.Value, error) { return json.Marshal(m) }

func ParseNgExecutionStacktrace(ss []string) (p NgExecutionStacktrace, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
