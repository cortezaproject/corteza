package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// labelDoc is what every label tool says a label is.
const labelDoc = "A label is a catalogue entry resources carry to be grouped and filtered across the console: " +
	"a name people read, a colour and an icon its pill is drawn with, and a key resources store. " +
	"Global labels can go on any resource; a project's own labels only on that project's resources. " +
	"Resources take labels through the 'labels' argument of their own create and update tools, as a " +
	"JSON array of keys."

func (h *labelHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_label_lookup",
			mcp.WithDescription(
				"Read the label catalogue. "+labelDoc+" "+
					"Provide 'label' (its key or ID) to fetch one with its description and how many live "+
					"resources of each kind carry it; omit it to list the labels as {labelDefinitionID, key, "+
					"name, color, icon, scope}. Call this before setting labels on a resource: only keys "+
					"listed here are accepted, and a missing one is added with system_label_create.",
			),
			mcp.WithString("label", mcp.Description("The label's key (e.g. \"high-priority\"), or its ID as a string to prevent precision loss. Omit to list.")),
			mcp.WithString("query", mcp.Description("Filter the listing to labels whose key or name contains this text.")),
			mcp.WithString("limit", mcp.Description("Maximum labels to return when listing, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup label",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_label_create",
			mcp.WithDescription(
				"Add a label to the catalogue. "+labelDoc+" "+
					"The key is derived from the name (\"High priority\" becomes \"high-priority\") unless "+
					"given, and is refused when the label's scope already has it; check system_label_lookup "+
					"first. Outside a project this makes a global label, which takes the right to manage "+
					"labels; inside one, the project's own, which its builders make in a draft.",
			),
			mcp.WithString("name", mcp.Required(), mcp.Description("The name people read on the pill, e.g. \"High priority\".")),
			mcp.WithString("key", mcp.Description("The key resources store, e.g. \"high-priority\": lower case letters, digits, '.', '_' and '-'. Omit to derive it from the name. It cannot be changed afterwards.")),
			mcp.WithString("color", mcp.Description("The hue the pill is tinted in. Default gray."), mcp.Enum(sysTypes.LabelHues...)),
			mcp.WithString("icon", mcp.Description("A PrimeIcons class shown on the pill, e.g. \"pi pi-flag\", \"pi pi-shield\", \"pi pi-star\". Left out, the pill shows the name alone.")),
			mcp.WithString("description", mcp.Description("What the label means and when to use it, in a sentence.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create label",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_label_update",
			mcp.WithDescription(
				"Change a label's name, colour, icon or description. "+labelDoc+" "+
					"The key stays as it is, so every resource carrying the label keeps it and shows the "+
					"new name, colour and icon at once. Omitted arguments are left as they are. Find the "+
					"label with system_label_lookup.",
			),
			mcp.WithString("label", mcp.Required(), mcp.Description("The label's key, or its ID as a string to prevent precision loss.")),
			mcp.WithString("name", mcp.Description("New name. An empty string is ignored: a label needs one.")),
			mcp.WithString("color", mcp.Description("New hue."), mcp.Enum(sysTypes.LabelHues...)),
			mcp.WithString("icon", mcp.Description("New PrimeIcons class, e.g. \"pi pi-flag\".")),
			mcp.WithString("description", mcp.Description("New description. Pass an empty string to clear it.")),
			toolkit.WithUpdatedAt(),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update label",
		h.update,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_label_delete",
			mcp.WithDescription(
				"Remove a label from the catalogue. "+labelDoc+" "+
					"Resources that carry it keep its key, but it is no longer shown on them, offered in "+
					"pickers or accepted by the 'labels' argument of a create or update. To take it off "+
					"resources instead, update them with the labels they should keep.",
			),
			mcp.WithString("label", mcp.Required(), mcp.Description("The label's key, or its ID as a string to prevent precision loss.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete label",
		h.del,
	)
}
