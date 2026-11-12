package rest

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	McpSession struct {
		svc mcpHistoryService
	}

	mcpHistoryService interface {
		Sessions(ctx context.Context, f service.McpHistoryFilter) ([]*service.McpSessionSummary, error)
		TraceSessions(ctx context.Context, traceIDs []string) ([]*service.McpTraceSession, error)
		Facets(ctx context.Context) (*service.McpHistoryFacets, error)
		Session(ctx context.Context, sessionID uint64) (*service.McpSessionDetail, error)
	}
)

func (McpSession) New() *McpSession {
	return &McpSession{svc: service.DefaultMcpHistory}
}

// List is a page of the organisation's sessions, or with traceIDs the
// sessions those traces belong to.
func (ctrl *McpSession) List(ctx context.Context, r *request.McpSessionList) (interface{}, error) {
	if len(r.TraceID) > 0 {
		set, err := ctrl.svc.TraceSessions(ctx, r.TraceID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"set": set}, nil
	}
	f, err := mcpHistoryFilter(r.Status, r.UserID, r.Client, r.ProjectID, r.From)
	if err != nil {
		return nil, err
	}
	f.BeforeSessionID, f.Limit, f.Search = r.BeforeSessionID, r.Limit, r.Query
	set, err := ctrl.svc.Sessions(ctx, f)
	if err != nil {
		return nil, err
	}
	return map[string]any{"set": set}, nil
}

func (ctrl *McpSession) Facets(ctx context.Context, _ *request.McpSessionFacets) (interface{}, error) {
	return ctrl.svc.Facets(ctx)
}

func (ctrl *McpSession) Read(ctx context.Context, r *request.McpSessionRead) (interface{}, error) {
	return ctrl.svc.Session(ctx, r.SessionID)
}

var mcpStatuses = []string{types.McpSessionApplied, types.McpSessionReadOnly, types.McpSessionDenied, types.McpSessionFailed}

// mcpHistoryFilter reads an MCP history page's filter parameters.
func mcpHistoryFilter(statuses, userIDs, clients, projectIDs []string, from *time.Time) (f service.McpHistoryFilter, err error) {
	for _, st := range statuses {
		if !slices.Contains(mcpStatuses, st) {
			return f, errors.InvalidData("unknown MCP session status %q", st)
		}
	}
	if f.UserIDs, err = mcpIDs(userIDs); err != nil {
		return f, err
	}
	if f.ProjectIDs, err = mcpIDs(projectIDs); err != nil {
		return f, err
	}
	f.Statuses, f.ClientNames, f.From = statuses, clients, from
	return f, nil
}

func mcpIDs(ss []string) ([]uint64, error) {
	out := make([]uint64, 0, len(ss))
	for _, s := range ss {
		id, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, errors.InvalidData("invalid ID %q", s)
		}
		out = append(out, id)
	}
	return out, nil
}
