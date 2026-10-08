package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project permissions: what each end-user role of a project version may do in
// the running application — Build › Permissions in the console. A capability
// (view, create, edit, delete, use, answer, run, open) folds the RBAC
// operations it takes on one of the version's own resources into one state;
// project_permission_verbs.go holds the table. Raw rules are never shown or
// taken: system_permission_* is the general tool and is not in this group.
//
// This file holds declarations only. Implementations are in
// project_permission_handler.go, in the same order.

var permissionKinds = []string{"app", "module", "field", "page", "agent", "chatbot", "taq", "workflow", "application"}

var permissionVerbNames = []string{"view", "create", "edit", "delete", "use", "answer", "run", "open"}

const permissionKindDoc = "app — signing in to the application and opening the project's namespace, its charts included (what a chart draws still follows each module's view) (verb open; every role needs it before anything else shows); " +
	"module — the records of one module (view, create, edit, delete; view, edit and delete take a scope: every record, or only the records the user owns); " +
	"field — one field of a module's records (view, edit), named with module too; page — one page (view); agent (use); chatbot (answer: handle its conversations); " +
	"taq and workflow (run); application — a custom app of the version (open)."

func (h *projectHandler) registerPermissions() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_permission_lookup",
			mcp.WithDescription(
				"Show what each end-user role of a project version may do: per resource of the version — the app "+
					"itself, every module, page, agent, chatbot, TAQ, workflow and custom app — the state of each "+
					"capability: 'allow', 'deny' (not held), 'partial' (some of the operations it takes are held: "+
					"setting it again completes it) or 'unknown' (could not be read). A module's view, edit and delete "+
					"also say in 'scopes' whether they reach every record ('all') or only the records the user owns ('own'). "+
					"Fields are listed only with kind 'field': each field's view and edit follow its module, or are "+
					"'hidden' for the role. The console's Build › Permissions. "+
					"Read it before system_project_permission_allow or system_project_permission_revoke, and to confirm a change. Only the version's own "+
					"end-user roles are covered (system_project_role_lookup); member roles of the project are a "+
					"different thing (system_project_member_role_lookup). Reads work on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the project version, as a string.")),
			mcp.WithString("role", mcp.Description("One end-user role of the version: ID as a string, handle or name. Omit for every end-user role.")),
			mcp.WithString("kind", mcp.Enum(permissionKinds...), mcp.Description("Only resources of this kind.")),
			mcp.WithString("limit", mcp.Description("Maximum resources per role, default 50, capped at 200; 'truncated' says when there were more. Narrow with 'kind'.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project permissions",
		h.permissionLookup,
	)

	resourceParam := mcp.WithString("resource", mcp.Required(), mcp.Description(
		`JSON object naming the resource: {"kind":"module","ref":"ticket"}, or for a field {"kind":"field","module":"ticket","ref":"medical_note"}. kind is one of `+permissionKindDoc+
			` ref is the resource's ID as a string or its handle (a field by its name, an application by its exact name), resolved inside the version; app takes no ref. An "id" as system_project_permission_lookup lists it is taken as the ref.`))
	scopeParam := mcp.WithString("scope", mcp.Enum(scopeAll, scopeOwn), mcp.Description(
		"For a module's view, edit or delete: 'all' (default) reaches every record of the module, 'own' only the records "+
			"the user owns (by default the person who created it). Allowing in one scope replaces the other."))
	roleParam := mcp.WithString("role", mcp.Required(), mcp.Description("End-user role of the version: ID as a string, handle or name. system_project_role_lookup lists them."))
	verbParam := mcp.WithString("verb", mcp.Required(), mcp.Enum(permissionVerbNames...), mcp.Description("The capability: one the kind offers (see 'resource')."))
	projectParam := mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the draft project version, as a string."))

	h.reg.RegisterTool(
		mcp.NewTool("system_project_permission_allow",
			mcp.WithDescription(
				"Allow one capability of one end-user role on one resource of a draft project version, exactly as "+
					"ticking a cell of the console's Build › Permissions matrix: writes every operation the capability "+
					"takes. An end-user needs app → open before anything else is reachable, then module view for "+
					"records and page view for each page they open. Only the version's own end-user roles and "+
					"resources can be named; the one exception is the application entry and namespace listing that "+
					"app → open takes. 'scope' own limits a module's view, edit or delete to the records the user owns. "+
					"For a field, allow removes a hide (the field follows its module again). "+
					"You can only allow what you hold yourself. Refused unless the project is a "+
					"draft. Returns the resource's capabilities for the role after the change; people already signed "+
					"in see it after signing in again. system_project_permission_revoke takes a capability away.",
			),
			projectParam, roleParam, resourceParam, verbParam, scopeParam,
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Allow project permission",
		h.permissionAllow,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_permission_revoke",
			mcp.WithDescription(
				"Revoke one capability of one end-user role on one resource of a draft project version, exactly as "+
					"clearing a cell of the console's Build › Permissions matrix: removes the operations the capability "+
					"takes (back to inherited, never an explicit deny — fields aside, below) while keeping what another held capability of "+
					"the same resource still needs. Revoking app → open locks the role out of the application "+
					"altogether. Revoking a field's view or edit HIDES it from the role: an explicit deny on that one field, "+
					"which wins over every other role the person holds; allowing it again removes the deny so the field "+
					"follows its module. Only the version's own end-user roles and resources can be named. Refused unless the "+
					"project is a draft, and refused with nothing changed when what the role holds cannot be read. "+
					"Returns the resource's capabilities for the role after the change. "+
					"system_project_permission_allow grants one.",
			),
			projectParam, roleParam, resourceParam, verbParam,
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Revoke project permission",
		h.permissionRevoke,
	)
}
