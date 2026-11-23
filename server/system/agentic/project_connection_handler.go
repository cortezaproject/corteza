package agentic

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_connection_tools.go, in the
// same order.

// setProjectConnectors replaces the connectors a project permits; a variable
// so tests can stand in for the project service.
var setProjectConnectors = func(ctx context.Context, projectID uint64, connectionIDs []string) (sysTypes.ProjectConnectorSet, error) {
	return sysService.DefaultProject.SetConnections(ctx, projectID, connectionIDs)
}

// projectConnectorItem is a connector as a project lists it.
type projectConnectorItem struct {
	connectorItem
	Permitted bool `json:"permitted"`

	// Missing marks a permitted connector that is no longer installed.
	Missing bool `json:"missing,omitempty"`
}

// projectConnectorDetail is one of a project's connectors with its guide.
type projectConnectorDetail struct {
	projectConnectorItem
	Guide *connectionGuide `json:"guide,omitempty"`
}

func projectConnectorItemOf(pc *sysTypes.ProjectConnector) projectConnectorItem {
	it := projectConnectorItem{
		connectorItem: connectorItemOf(pc.Connection),
		Permitted:     pc.Permitted,
		Missing:       pc.Missing,
	}
	it.Installed = !pc.Installable && !pc.Missing
	it.Configured = pc.Configured
	return it
}

// projectConnectorResult is pc with its guide. An app-store connector not
// installed yet is listed as a summary, so its definition is read by its ID; a
// missing one has no definition left to read.
func projectConnectorResult(ctx context.Context, projectID uint64, pc *sysTypes.ProjectConnector, extra map[string]string) (*mcp.CallToolResult, error) {
	d := projectConnectorDetail{projectConnectorItem: projectConnectorItemOf(pc)}

	if !pc.Missing {
		c := pc.Connection
		if pc.Installable {
			full, err := connectorService().FindByID(ctx, c.ID)
			if err != nil {
				return nil, toolkit.Errf("connector lookup", err)
			}
			c = full
		}
		d.Guide = connectorGuide(ctx, c, projectGuideTools, !pc.Permitted)
	}

	if extra == nil {
		extra = map[string]string{}
	}
	if pc.Permitted && !pc.Missing {
		extra["url"] = weburl.ProjectConnector(projectID, pc.Connection.ID)
	} else {
		extra["url"] = weburl.ProjectConnectionPermits(projectID)
	}

	return toolkit.JSONResultWith(d, extra)
}

func (h *projectHandler) connectionLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	if ref := toolkit.Str(args, "connection"); ref != "" {
		pc, err := findProjectConnector(ctx, projectID, ref)
		if err != nil {
			return nil, err
		}
		return projectConnectorResult(ctx, projectID, pc, nil)
	}

	set, err := projectConnectors(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("connector lookup", err)
	}

	query := strings.ToLower(strings.TrimSpace(toolkit.Str(args, "query")))
	items := make([]projectConnectorItem, 0, len(set))
	for _, pc := range set {
		if pc.Connection == nil {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(pc.Connection.Handle), query) &&
			!strings.Contains(strings.ToLower(pc.Connection.Meta.Short), query) {
			continue
		}
		items = append(items, projectConnectorItemOf(pc))
	}

	// The service lists the connectors whole; the cursor is the offset of the
	// next one.
	page := toolkit.Page(args)
	from := 0
	if page.Cursor != "" {
		if from, err = strconv.Atoi(page.Cursor); err != nil || from < 0 {
			return nil, fmt.Errorf("invalid pageCursor: %q", page.Cursor)
		}
	}
	if from > len(items) {
		from = len(items)
	}
	to := from + int(page.Limit)
	next := ""
	if to < len(items) {
		next = strconv.Itoa(to)
	} else {
		to = len(items)
	}

	return toolkit.JSONResultWith(map[string]any{
		"connections":    items[from:to],
		"nextPageCursor": next,
	}, map[string]string{
		"url": weburl.ProjectConnectionPermits(projectID),
	})
}

// permittedConnectorIDs are the connectors set permits, as the service takes
// them.
func permittedConnectorIDs(set sysTypes.ProjectConnectorSet) []string {
	var ids []string
	for _, pc := range set {
		if pc.Permitted && pc.Connection != nil {
			ids = append(ids, strconv.FormatUint(pc.Connection.ID, 10))
		}
	}
	return ids
}

func (h *projectHandler) connectionPermit(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	ref, err := toolkit.ReqStr(args, "connection")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	set, err := projectConnectors(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("connector lookup", err)
	}
	pc, err := findProjectConnector(ctx, projectID, ref)
	if err != nil {
		return nil, err
	}

	next := "Make a connection of it with system_project_configured_connection_create, following guide.howTo."
	if pc.Permitted && !pc.Missing {
		return projectConnectorResult(ctx, projectID, pc, map[string]string{
			"note": "The project already permits this connector; nothing changed.",
			"next": next,
		})
	}
	if pc.Missing && pc.InstallID == "" {
		return nil, fmt.Errorf("connector %q is no longer installed and the app store no longer offers it", pc.Connection.Handle)
	}

	id := strconv.FormatUint(pc.Connection.ID, 10)
	permits := permittedConnectorIDs(set)
	if pc.Missing {
		// The missing connector's permit gives way to the one installed now.
		permits = slices.DeleteFunc(permits, func(p string) bool { return p == id })
		id = pc.InstallID
	}
	handle := pc.Connection.Handle

	if _, err = setProjectConnectors(ctx, projectID, append(permits, id)); err != nil {
		return nil, toolkit.Errf("connector permit", err)
	}

	// Installing gives the connector its own ID: it is found again by handle.
	permitted, err := findProjectConnector(ctx, projectID, handle)
	if err != nil {
		return nil, err
	}
	return projectConnectorResult(ctx, projectID, permitted, map[string]string{"next": next})
}

func (h *projectHandler) connectionUnpermit(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	ref, err := toolkit.ReqStr(args, "connection")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	set, err := projectConnectors(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("connector lookup", err)
	}
	pc, err := findProjectConnector(ctx, projectID, ref)
	if err != nil {
		return nil, err
	}
	if !pc.Permitted {
		return toolkit.Done("The project does not permit connector %q; nothing changed.", pc.Connection.Handle), nil
	}
	if pc.Configured > 0 {
		return nil, toolkit.WithCode(
			fmt.Errorf("the project still has %d connection(s) of connector %q", pc.Configured, pc.Connection.Handle),
			toolkit.CodeConflict, "delete them with system_project_configured_connection_delete first; system_project_configured_connection_lookup with 'connection' lists them",
		)
	}

	drop := strconv.FormatUint(pc.Connection.ID, 10)
	keep := make([]string, 0, len(set))
	for _, id := range permittedConnectorIDs(set) {
		if id != drop {
			keep = append(keep, id)
		}
	}

	if _, err = setProjectConnectors(ctx, projectID, keep); err != nil {
		return nil, toolkit.Errf("connector unpermit", err)
	}

	return toolkit.Done("The project no longer permits connector %q. It stays installed; system_project_connection_permit gives the permit back.", pc.Connection.Handle), nil
}
