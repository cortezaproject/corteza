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
	ScriptRun struct {
		ID           uint64        `json:"runID,string"`
		ProjectID    uint64        `json:"projectID,string,omitempty"`
		Script       string        `json:"script"`
		Label        string        `json:"label"`
		Kind         string        `json:"kind"`
		Status       string        `json:"status"`
		EventType    string        `json:"eventType"`
		ResourceType string        `json:"resourceType"`
		TraceID      string        `json:"traceID"`
		RunAs        uint64        `json:"runAs,string,omitempty"`
		Logs         ScriptRunLogs `json:"logs"`
		Result       string        `json:"result"`
		Error        string        `json:"error"`
		Stack        string        `json:"stack"`
		CreatedBy    uint64        `json:"createdBy,string,omitempty"`
		CreatedAt    time.Time     `json:"createdAt,omitempty"`
		CompletedAt  *time.Time    `json:"completedAt,omitempty"`
		PurgeAt      *time.Time    `json:"purgeAt,omitempty"`
	}
)

func (r ScriptRun) Clone() *ScriptRun {
	dup := r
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

func (r ScriptRun) Diff(cmp *ScriptRun) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ScriptRun{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "runID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Script != cmp.Script {
		out = append(out, &revisions.Change{Key: "script", Old: []any{cmp.Script}, New: []any{r.Script}})
	}

	if r.Label != cmp.Label {
		out = append(out, &revisions.Change{Key: "label", Old: []any{cmp.Label}, New: []any{r.Label}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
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

	if r.TraceID != cmp.TraceID {
		out = append(out, &revisions.Change{Key: "traceID", Old: []any{cmp.TraceID}, New: []any{r.TraceID}})
	}

	if r.RunAs != cmp.RunAs {
		out = append(out, &revisions.Change{Key: "runAs", Old: []any{cmp.RunAs}, New: []any{r.RunAs}})
	}

	if !reflect.DeepEqual(r.Logs, cmp.Logs) {
		out = append(out, &revisions.Change{Key: "logs", Old: []any{cmp.Logs}, New: []any{r.Logs}})
	}

	if r.Result != cmp.Result {
		out = append(out, &revisions.Change{Key: "result", Old: []any{cmp.Result}, New: []any{r.Result}})
	}

	if r.Error != cmp.Error {
		out = append(out, &revisions.Change{Key: "error", Old: []any{cmp.Error}, New: []any{r.Error}})
	}

	if r.Stack != cmp.Stack {
		out = append(out, &revisions.Change{Key: "stack", Old: []any{cmp.Stack}, New: []any{r.Stack}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.CompletedAt, cmp.CompletedAt) {
		out = append(out, &revisions.Change{Key: "completedAt", Old: []any{cmp.CompletedAt}, New: []any{r.CompletedAt}})
	}

	if !reflect.DeepEqual(r.PurgeAt, cmp.PurgeAt) {
		out = append(out, &revisions.Change{Key: "purgeAt", Old: []any{cmp.PurgeAt}, New: []any{r.PurgeAt}})
	}

	return out
}

func (m *ScriptRunLogs) Scan(src any) error          { return sql.ParseJSON(src, m) }
func (m ScriptRunLogs) Value() (driver.Value, error) { return json.Marshal(m) }

func ParseScriptRunLogs(ss []string) (p ScriptRunLogs, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
