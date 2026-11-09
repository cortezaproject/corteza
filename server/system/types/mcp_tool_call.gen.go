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
	McpToolCall struct {
		ID            uint64    `json:"callID,string"`
		SessionID     uint64    `json:"sessionID,string"`
		Tool          string    `json:"tool"`
		Risk          string    `json:"risk"`
		Outcome       string    `json:"outcome"`
		ErrorCode     string    `json:"errorCode"`
		Args          string    `json:"args"`
		Result        string    `json:"result"`
		ProjectID     uint64    `json:"projectID,string,omitempty"`
		RootProjectID uint64    `json:"rootProjectID,string"`
		Sections      string    `json:"sections"`
		CreatedAt     time.Time `json:"createdAt,omitempty"`
		DurationMs    int       `json:"durationMs"`
	}
)

func (r McpToolCall) Clone() *McpToolCall {
	dup := r
	return &dup
}

func (r McpToolCall) Diff(cmp *McpToolCall) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &McpToolCall{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "callID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.SessionID != cmp.SessionID {
		out = append(out, &revisions.Change{Key: "sessionID", Old: []any{cmp.SessionID}, New: []any{r.SessionID}})
	}

	if r.Tool != cmp.Tool {
		out = append(out, &revisions.Change{Key: "tool", Old: []any{cmp.Tool}, New: []any{r.Tool}})
	}

	if r.Risk != cmp.Risk {
		out = append(out, &revisions.Change{Key: "risk", Old: []any{cmp.Risk}, New: []any{r.Risk}})
	}

	if r.Outcome != cmp.Outcome {
		out = append(out, &revisions.Change{Key: "outcome", Old: []any{cmp.Outcome}, New: []any{r.Outcome}})
	}

	if r.ErrorCode != cmp.ErrorCode {
		out = append(out, &revisions.Change{Key: "errorCode", Old: []any{cmp.ErrorCode}, New: []any{r.ErrorCode}})
	}

	if r.Args != cmp.Args {
		out = append(out, &revisions.Change{Key: "args", Old: []any{cmp.Args}, New: []any{r.Args}})
	}

	if r.Result != cmp.Result {
		out = append(out, &revisions.Change{Key: "result", Old: []any{cmp.Result}, New: []any{r.Result}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.RootProjectID != cmp.RootProjectID {
		out = append(out, &revisions.Change{Key: "rootProjectID", Old: []any{cmp.RootProjectID}, New: []any{r.RootProjectID}})
	}

	if r.Sections != cmp.Sections {
		out = append(out, &revisions.Change{Key: "sections", Old: []any{cmp.Sections}, New: []any{r.Sections}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if r.DurationMs != cmp.DurationMs {
		out = append(out, &revisions.Change{Key: "durationMs", Old: []any{cmp.DurationMs}, New: []any{r.DurationMs}})
	}

	return out
}
