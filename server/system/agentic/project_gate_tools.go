package agentic

import (
	"context"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

func (h *projectHandler) registerGates() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_gate_lookup",
			mcp.WithDescription(
				"List a project version's approval gates: the console's Setup › Approval Gates. Each gate is a stage "+
					"(setup, context, build, govern, manage, comply) or one section inside a stage, keyed '<stage>.<section>' "+
					"(e.g. build.dataLayer) and checked in addition to its stage's gate, with 'stage' and 'section' naming where it "+
					"sits, the roles that sign it ('signatories'), how many must sign "+
					"('needed'), its 'state' (not-requested, awaiting, signed, sent-back, lapsed) and its latest request. "+
					"'ready' says whether every gate is signed for the version as it stands, which publishing requires; a gate "+
					"lapses only when the part of the version it covers changes, and the comply gate covers all of it. "+
					"'settings' carries the quorum, who may raise requests, whether signers leave a note and when a "+
					"sign-off lapses; 'requests' is every request raised, newest first, each a 'changeType' (normal or "+
					"emergency; both are signed by the gate's roles and quorum) with 'decideBy', when a decision is due by "+
					"the Service Desk's target for that type. Read only: setting the gates, "+
					"raising a request and signing are done by people in the console.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project ID as a string: the version whose gates to list.")),
			hmcp.InGroup(hmcp.GroupProject, hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project approval gates",
		h.gateLookup,
	)
}

func (h *projectHandler) gateLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	view, err := projectGates(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project gate lookup", err)
	}

	return toolkit.JSONResult(view)
}
