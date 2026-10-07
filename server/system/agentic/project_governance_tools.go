package agentic

import (
	"context"
	"errors"
	"time"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// governedOnlySetting is the instance setting that allows only governed
// projects: while it is on, no namespace is created, cloned or imported
// outside a project.
const governedOnlySetting = "compose.namespace.governed-only"

var errGovernedOnlyArg = errors.New("governedOnly must be true or false")

const governedOnlyDoc = "While it is on, a namespace exists only as a project's: compose_namespace_create, " +
	"cloning a namespace and importing one are refused for everyone, and anything built is built as a " +
	"project (system_project_create). Namespaces that already exist without a project are left as they are."

func (h *projectHandler) registerGovernance() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_governance_lookup",
			mcp.WithDescription(
				"Read whether this instance only allows governed projects (Global Admin › Compose settings). "+
					governedOnlyDoc+" Reading it takes the permission to read settings.",
			),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Instance governance",
		h.governanceLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_governance_update",
			mcp.WithDescription(
				"Turn 'only allow governed projects' on or off for the whole instance (Global Admin › Compose "+
					"settings). "+governedOnlyDoc+" It applies to every user at once, so confirm with the person "+
					"before changing it. Changing it takes the permission to manage settings.",
			),
			mcp.WithBoolean("governedOnly", mcp.Required(), mcp.Description("true allows only governed projects; false allows standalone namespaces again.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Change instance governance",
		h.governanceUpdate,
	)
}

func (h *projectHandler) governanceLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	v, err := sysService.DefaultSettings.Get(ctx, governedOnlySetting, 0)
	if err != nil {
		return nil, toolkit.Errf("instance governance", err)
	}
	return toolkit.JSONResult(map[string]any{
		"governedOnly": v != nil && v.Bool(),
		"setting":      governedOnlySetting,
	})
}

func (h *projectHandler) governanceUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	on, ok := args["governedOnly"].(bool)
	if !ok {
		return nil, errGovernedOnlyArg
	}

	v := sysTypes.MakeSettingValue(governedOnlySetting, on)
	v.UpdatedAt = time.Now()
	if err = sysService.DefaultSettings.Set(ctx, v); err != nil {
		return nil, toolkit.Errf("instance governance", err)
	}

	note := "Standalone namespaces can be created, cloned and imported again."
	if on {
		note = "From now on a namespace is made only by creating a project."
	}
	return toolkit.JSONResult(map[string]any{"governedOnly": on, "setting": governedOnlySetting, "note": note})
}
