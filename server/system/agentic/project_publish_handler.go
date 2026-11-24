package agentic

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"

	herrors "github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

var publishProject = func(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	return sysService.DefaultProject.Publish(ctx, projectID, sysTypes.PublishRequest{Confirm: true})
}

func (h *projectHandler) publish(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if !toolkit.Bool(args, "confirm") {
		return nil, toolkit.Requiredf("confirm: publish only once the person said to, then pass confirm=true")
	}

	p, err := publishProject(ctx, projectID)
	if err != nil {
		if open := unsignedGates(ctx, projectID, err); open != "" {
			return nil, toolkit.WithCode(fmt.Errorf("every approval gate on this version has to be signed before it is published; open: %s", open), toolkit.CodeForbidden, "ask the people who sign these gates to sign them in the console, then publish again")
		}
		return nil, toolkit.Errf("project publish", err)
	}
	return toolkit.JSONResult(map[string]any{
		"projectID": strconv.FormatUint(p.ID, 10),
		"handle":    p.Handle,
		"status":    p.Status,
		"revision":  p.Revision,
	})
}

// unsignedGates names the gates a publish was refused for, with who signs
// each; empty for any other refusal
func unsignedGates(ctx context.Context, projectID uint64, err error) string {
	var e *herrors.Error
	if !herrors.As(err, &e) {
		return ""
	}
	if t, _ := e.MetaValue("type"); t != "gatesUnsigned" {
		return ""
	}
	view, gerr := projectGates(ctx, projectID)
	if gerr != nil || view == nil {
		return "see system_project_gate_lookup"
	}
	var open []string
	for _, g := range view.Gates {
		if g.State == "signed" {
			continue
		}
		who := make([]string, 0, len(g.Signatories))
		for _, r := range g.Signatories {
			who = append(who, string(r))
		}
		open = append(open, fmt.Sprintf("%s (%s; signed by %s)", g.Key, g.State, strings.Join(who, " or ")))
	}
	return strings.Join(open, ", ")
}
