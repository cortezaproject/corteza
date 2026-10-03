package agentic

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_application_tools.go, in the
// same order.

// projectApplications are the calls the link tools make; a variable so tests
// can stand in for the services.
var projectApplications = struct {
	find   func(ctx context.Context, ref string) (*sysTypes.Application, error)
	inProj func(ctx context.Context, projectID uint64, ref string) (uint64, error)
	link   func(ctx context.Context, id, projectID uint64) (*sysTypes.Application, error)
	unlink func(ctx context.Context, id uint64) (*sysTypes.Application, error)
}{
	find: func(ctx context.Context, ref string) (*sysTypes.Application, error) {
		return resolveApplication(ctx, ref, filter.StateExcluded)
	},
	inProj: applicationInProject,
	link: func(ctx context.Context, id, projectID uint64) (*sysTypes.Application, error) {
		return sysService.DefaultApplication.Link(ctx, id, projectID)
	},
	unlink: func(ctx context.Context, id uint64) (*sysTypes.Application, error) {
		return sysService.DefaultApplication.Unlink(ctx, id)
	},
}

type linkedApplication struct {
	ApplicationID string `json:"applicationID"`
	Name          string `json:"name"`
	ProjectID     string `json:"projectID,omitempty"`
	Enabled       bool   `json:"enabled"`
}

func (h *projectHandler) applicationLink(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}
	app, err := projectApplications.find(ctx, strings.TrimSpace(ref))
	if err != nil {
		return nil, err
	}

	if app, err = projectApplications.link(ctx, app.ID, p.ID); err != nil {
		return nil, toolkit.Errf("application link", err)
	}
	return linkedResult(p, app)
}

func (h *projectHandler) applicationUnlink(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}
	id, err := projectApplications.inProj(ctx, p.ID, strings.TrimSpace(ref))
	if err != nil {
		return nil, err
	}

	app, err := projectApplications.unlink(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("application unlink", err)
	}
	return linkedResult(p, app)
}

func linkedResult(p *sysTypes.Project, app *sysTypes.Application) (*mcp.CallToolResult, error) {
	return toolkit.JSONResultWith(linkedApplication{
		ApplicationID: idStr(app.ID),
		Name:          app.Name,
		ProjectID:     optIDStr(app.ProjectID),
		Enabled:       app.Enabled,
	}, map[string]string{"url": projectSectionURL(p.ID, "build", "customApp")})
}
