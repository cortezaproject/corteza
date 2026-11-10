package agentic

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/revisions"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project event tools: what was recorded against a project version — the
// console's Change log and event log — for a caller asking what changed.

var projectEventLog = func(ctx context.Context, projectID uint64, f sysService.ProjectEventLogFilter) ([]*sysService.ProjectEventLogEntry, error) {
	return sysService.DefaultProject.EventLog(ctx, projectID, f)
}

func (h *projectHandler) registerEvents() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_event_lookup",
			mcp.WithDescription(
				"List what was recorded against a project version, newest first: each change made to it and to what "+
					"it holds (policies, registers, roles, modules, pages, requests, publishing), with who made it "+
					"(actorID), when, a one-line 'description', the 'area' of the console that shows it (\"<stage>\" or "+
					"\"<stage>.<section>\") and 'delta', each changed key's value before and after. Reads are left out, "+
					"failures kept with their 'error', and only what the caller may see is listed. Answers \"what changed "+
					"this week\": pass 'from'. Across projects, call it once per project's live version and draft "+
					"(system_project_lookup). Page back with 'pageCursor', the nextPageCursor a page returns.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project version ID as a string, as system_project_lookup returns it.")),
			mcp.WithString("from", mcp.Description("Only what was recorded at or after this time, RFC3339.")),
			mcp.WithString("to", mcp.Description("Only what was recorded before this time, RFC3339.")),
			mcp.WithString("stage", mcp.Enum(sysTypes.ProjectStages...), mcp.Description("Only what one stage's sections show.")),
			mcp.WithString("actorID", mcp.Description("Only what this user did, as a string.")),
			mcp.WithBoolean("failed", mcp.Description("true for only what failed, false for only what went through; omit for both.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project events",
		h.eventLookup,
	)
}

type eventItem struct {
	ActionID    string              `json:"actionID"`
	Timestamp   time.Time           `json:"timestamp"`
	ActorID     string              `json:"actorID"`
	Action      string              `json:"action"`
	Resource    string              `json:"resource"`
	Description string              `json:"description"`
	Area        string              `json:"area,omitempty"`
	Error       string              `json:"error,omitempty"`
	Delta       []*revisions.Change `json:"delta,omitempty"`
}

func (h *projectHandler) eventLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	f := sysService.ProjectEventLogFilter{Limit: toolkit.Page(args).Limit}
	if err = setTime(args, "from", &f.From); err != nil {
		return nil, err
	}
	if err = setTime(args, "to", &f.To); err != nil {
		return nil, err
	}
	if f.Stage = strings.TrimSpace(toolkit.Str(args, "stage")); f.Stage != "" && !slices.Contains(sysTypes.ProjectStages, f.Stage) {
		return nil, fmt.Errorf("stage %q is not one of %s", f.Stage, strings.Join(sysTypes.ProjectStages, ", "))
	}
	if f.ActorID, err = toolkit.ID(args, "actorID"); err != nil {
		return nil, err
	}
	if f.BeforeActionID, err = toolkit.ID(args, "pageCursor"); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}
	if v, ok := toolkit.OptBool(args, "failed"); ok {
		f.Failed = &v
	}

	set, err := projectEventLog(ctx, projectID, f)
	if err != nil {
		return nil, toolkit.Errf("project event lookup", err)
	}
	out := make([]eventItem, 0, len(set))
	for _, e := range set {
		out = append(out, eventItem{
			ActionID:    strconv.FormatUint(e.ID, 10),
			Timestamp:   e.Timestamp,
			ActorID:     idStr(e.ActorID),
			Action:      e.Action,
			Resource:    e.Resource,
			Description: e.Description,
			Area:        e.Area,
			Error:       e.Error,
			Delta:       e.Delta,
		})
	}
	next := ""
	if len(out) > 0 && uint(len(out)) == f.Limit {
		next = out[len(out)-1].ActionID
	}
	return toolkit.JSONResult(map[string]any{"events": out, "nextPageCursor": next})
}
