package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project content delivery networks: the only external hosts a project
// version's own code — its custom apps, the Custom, Content and IFrame blocks
// of its pages and its templates — may load files from, the console's Setup ›
// Content Delivery Networks. A CDN belongs to one version, so writes go
// through requireDraftProject like the rest of Setup.
//
// This file holds declarations only. Implementations are in
// project_cdn_handler.go, in the same order.

const (
	cdnIDDoc = "Content delivery network ID as a string."

	cdnHostsDoc = "The hosts it is reached on, as a JSON array or a comma-separated list of exact https origins " +
		"(https://host, no path, no wildcard), e.g. https://cdn.jsdelivr.net. A host another CDN of the version lists " +
		"is refused, and so is cdnjs (https://cdnjs.cloudflare.com), which is switched with system_project_cdnjs_set " +
		"instead of listed."

	cdnStatusDoc = "Where its approval stands: awaiting (the default), approved or declined. Only an approved CDN's " +
		"hosts may be loaded from. approved and declined need approverUserID; declined also declineReason. Set it " +
		"only as the human says it was decided."

	cdnAssetsDoc = "The files it serves, as a JSON array of {\"name\", \"version\", \"kind\", \"pin\"}: e.g. " +
		"{\"name\": \"chart.js\", \"version\": \"4.4.1\", \"kind\": \"JavaScript\", \"pin\": \"sha384 pinned\"}. " +
		"Each needs a name. The list is replaced whole."

	cdnEnforcementDoc = " Only an approved CDN's hosts, and cdnjs while it is on, may be named by the version's code: " +
		"a custom app's origins or source, a Custom block's origins or source, a Content block's HTML, an " +
		"IFrame block's fixed address and a template's markup are refused when stored if they name any other host. 'usedBy' lists what of the " +
		"version's code names one of a CDN's hosts."
)

func (h *projectHandler) registerCdns() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_cdn_lookup",
			mcp.WithDescription(
				"Look up a project's content delivery networks (Setup › Content Delivery Networks) — the only "+
					"external hosts the version's own code may load files from. Provide 'cdnID' to fetch one in full "+
					"(hosts, what it serves, AI designation, assets, approval, usedBy); omit it to list the version's "+
					"CDNs with each one's hosts, status and usedBy, and whether cdnjs is on. A CDN belongs to one "+
					"version, so each version lists its own."+cdnEnforcementDoc,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("cdnID", mcp.Description(cdnIDDoc+" Omit to list instead.")),
			mcp.WithString("status", mcp.Description("List filter: awaiting, approved or declined.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project content delivery network",
		h.cdnLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_cdn_create",
			mcp.WithDescription(
				"Add a content delivery network to a draft project (Setup › Content Delivery Networks): an external "+
					"host the version's code may load files from once it is approved. Give what it is, why the "+
					"project needs it, the hosts, what it serves, whether what it serves is an AI system (and which of "+
					"the version's AI systems, from system_project_ai_system_lookup), the assets with their versions "+
					"and pins, what data reaches it and where it serves from. Ask the user for each; never mark one "+
					"approved, or name an approver, unless the human says so."+cdnEnforcementDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What it is called, e.g. \"jsDelivr\".")),
			mcp.WithString("hosts", mcp.Required(), mcp.Description(cdnHostsDoc)),
			mcp.WithString("operator", mcp.Description("Who runs it, e.g. \"Cloudflare, Inc.\".")),
			mcp.WithString("description", mcp.Description("What it is.")),
			mcp.WithString("purpose", mcp.Description("Why this project needs it.")),
			mcp.WithString("nature", mcp.Description("What it serves and how that runs.")),
			mcp.WithBoolean("ai", mcp.Description("Whether what it serves is an AI system, e.g. model weights run in the browser.")),
			mcp.WithString("aiWhy", mcp.Description("Why it is or is not an AI system.")),
			mcp.WithString("aiSystemID", mcp.Description("The version's AI system it serves, from system_project_ai_system_lookup; kept only with ai true.")),
			mcp.WithString("assets", mcp.Description(cdnAssetsDoc)),
			mcp.WithString("dataLeaves", mcp.Description("What data reaches it when a file is fetched, e.g. the visitor's IP address.")),
			mcp.WithString("region", mcp.Description("Where it serves from.")),
			mcp.WithString("status", mcp.Description(cdnStatusDoc)),
			mcp.WithString("approverUserID", mcp.Description("The project member who approved or declined it, as a string, from system_project_member_lookup.")),
			mcp.WithString("declineReason", mcp.Description("Why it was declined.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project content delivery network",
		h.cdnCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_cdn_update",
			mcp.WithDescription(
				"Change a content delivery network of a draft project (Setup › Content Delivery Networks)."+mergeNote+
					" Vocabularies as in system_project_cdn_create: status awaiting|approved|declined. Declining or "+
					"removing a host does not refuse code already stored; it is refused the next time it is stored."+
					cdnEnforcementDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("cdnID", mcp.Required(), mcp.Description(cdnIDDoc)),
			mcp.WithString("name", mcp.Description("New name. Cannot be emptied.")),
			mcp.WithString("hosts", mcp.Description(cdnHostsDoc+" The list is replaced whole and cannot be emptied.")),
			mcp.WithString("operator", mcp.Description("Who runs it. Empty clears it.")),
			mcp.WithString("description", mcp.Description("What it is. Empty clears it.")),
			mcp.WithString("purpose", mcp.Description("Why this project needs it. Empty clears it.")),
			mcp.WithString("nature", mcp.Description("What it serves and how that runs. Empty clears it.")),
			mcp.WithBoolean("ai", mcp.Description("Whether what it serves is an AI system. false also unlinks its AI system.")),
			mcp.WithString("aiWhy", mcp.Description("Why it is or is not an AI system. Empty clears it.")),
			mcp.WithString("aiSystemID", mcp.Description("The version's AI system it serves. Empty unlinks it.")),
			mcp.WithString("assets", mcp.Description(cdnAssetsDoc+" [] clears it.")),
			mcp.WithString("dataLeaves", mcp.Description("What data reaches it. Empty clears it.")),
			mcp.WithString("region", mcp.Description("Where it serves from. Empty clears it.")),
			mcp.WithString("status", mcp.Description(cdnStatusDoc)),
			mcp.WithString("approverUserID", mcp.Description("The project member who approved or declined it. Empty clears it.")),
			mcp.WithString("declineReason", mcp.Description("Why it was declined. Empty clears it.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project content delivery network",
		h.cdnUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_cdn_delete",
			mcp.WithDescription(
				"Remove a content delivery network from a draft project (Setup › Content Delivery Networks). Code "+
					"already stored that loads from its hosts keeps doing so until it is next stored, which is then "+
					"refused."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("cdnID", mcp.Required(), mcp.Description(cdnIDDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project content delivery network",
		h.cdnDelete,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_cdnjs_set",
			mcp.WithDescription(
				"Switch cdnjs (https://cdnjs.cloudflare.com), the platform's default CDN, on or off for a draft project "+
					"(Setup › Content Delivery Networks). It is on unless switched off. Off, the version's custom apps "+
					"and Custom blocks are served without it at once, and code naming it is refused when stored. Ask "+
					"the human before switching it off: a page that loads a library from cdnjs stops working."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithBoolean("allowed", mcp.Required(), mcp.Description("true switches cdnjs on, false off.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Switch cdnjs for a project",
		h.cdnjsSet,
	)
}
