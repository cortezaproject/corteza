package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// What a scheme tied to a project means, said once for every tool that makes or lists one.
const chartColorSchemeScopeDoc = `A scheme made with a namespace that belongs to a project is tied to that project: only its charts are offered it, in every version of the project. One made without a namespace, or in a namespace outside any project, is offered to every namespace and needs permission to manage settings.`

// This file holds declarations only. Implementations are in
// chart_color_scheme_handler.go, in the same order.

func (h *chartHandler) registerColorSchemes() {
	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_color_scheme_lookup",
			mcp.WithDescription(
				"List the colour schemes a chart may use as its config.colorScheme. Returns the instance's own "+
					"schemes (id, name, colours, and projectID when tied to a project) and the built-in families "+
					"with how many schemes each holds; pass family to also get that family's built-in schemes with "+
					"their colours, so a palette can be chosen by how it looks. Built-in IDs are <family>.<Name>, "+
					"the number at the end being the swatch count; the instance's own IDs start with \"custom-\". "+
					chartColorSchemeScopeDoc,
			),
			mcp.WithString("namespace", mcp.Description("Namespace name, handle, slug, or ID whose charts the schemes are for; its project's own schemes are listed beside the shared ones. Omit for the shared ones only.")),
			mcp.WithString("family", mcp.Description(`A built-in family to list with colours: "tableau", "brewer" or "office". Omit to list only the instance's own schemes and the family counts.`)),
			hmcp.InGroup(hmcp.GroupConfiguring, hmcp.GroupUsage),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Look up chart colour schemes",
		h.colorSchemeLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_color_scheme_create",
			mcp.WithDescription(
				"Create a chart colour scheme and return its ID, which a chart then names as config.colorScheme. "+
					"Series take the colours in order, wrapping round when there are more series than colours. "+
					"Name the namespace as compose_namespace_lookup returns it. "+
					chartColorSchemeScopeDoc,
			),
			mcp.WithString("namespace", mcp.Description("Namespace name, handle, slug, or ID (from compose_namespace_lookup) the scheme is made for; ties it to the namespace's project when it has one. Omit for a scheme every namespace sees.")),
			mcp.WithString("name", mcp.Required(), mcp.Description("What people call the scheme, e.g. \"Brand\".")),
			mcp.WithString("colors", mcp.Required(), mcp.Description(`JSON array of hex colours, e.g. ["#09344E","#F28E2B","#59A14F"].`)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create chart colour scheme",
		h.colorSchemeCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_color_scheme_update",
			mcp.WithDescription(
				"Change a chart colour scheme's name and colours. Every chart naming it redraws in the new "+
					"colours. The project it is tied to stays as it is: a shared scheme needs permission to "+
					"manage settings, a project's scheme the right to build in that project.",
			),
			mcp.WithString("scheme", mcp.Required(), mcp.Description(`The scheme's ID, e.g. "custom-517120536103026689", from compose_chart_color_scheme_lookup.`)),
			mcp.WithString("name", mcp.Required(), mcp.Description("The scheme's name.")),
			mcp.WithString("colors", mcp.Required(), mcp.Description(`JSON array of hex colours, replacing the current ones, e.g. ["#09344E","#F28E2B"].`)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update chart colour scheme",
		h.colorSchemeUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_color_scheme_delete",
			mcp.WithDescription(
				"Delete a chart colour scheme by its ID. Charts still naming it draw in the default palette with no "+
					"error, so point them at another scheme first (compose_chart_update). The delete cannot be undone. "+
					"A shared scheme needs permission to manage settings; a project's scheme the right to build in that project.",
			),
			mcp.WithString("scheme", mcp.Required(), mcp.Description(`The scheme's ID, e.g. "custom-517120536103026689".`)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete chart colour scheme",
		h.colorSchemeDelete,
	)
}
