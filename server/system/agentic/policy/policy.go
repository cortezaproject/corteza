package policy

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/system/types"
)

// toolAliases mirrors the alias map in the mcp package.
// Keep both in sync when renaming tools.
//
// The duplication is deliberate — policy must not import mcp, which would close
// the cycle mcp → runtime → policy. ToolAliases below exposes it so a test can
// assert the two agree.
var toolAliases = map[string]string{
	"compose_namespace_list": "compose_namespace_lookup",
	"compose_module_list":    "compose_module_lookup",
}

// ToolAliases returns a copy of this package's alias map, for the structural
// test that keeps it in step with the mcp package's.
func ToolAliases() map[string]string {
	out := make(map[string]string, len(toolAliases))
	for k, v := range toolAliases {
		out[k] = v
	}
	return out
}

// How an allowed tool call should be treated. A grant that names no mode is
// resolved from the tool's risk when the agent loads, so an empty string
// reaching a caller means "nothing said otherwise" rather than a fourth mode.
const (
	PermissionAlways = "always"
	PermissionAsk    = "ask"
	PermissionDeny   = "deny"
)

type (
	OwnershipFallback func(ctx context.Context, args ValueGetter) bool

	ValueGetter interface {
		Get(key string) (any, bool)
		Keys() []string
	}

	ValueSetter interface {
		Set(key string, val any)
	}

	MapValues map[string]any

	Decision struct {
		Allowed bool
		Reason  string
		// Permission is how the caller should treat an allowed call:
		// PermissionAlways to run it, PermissionAsk to put it to the user
		// first. It is empty on a denial, and on a grant that carries no mode
		// of its own.
		Permission    string
		SanitizedArgs map[string]any
		// MissingArg marks a denial for an argument the call left out: a slip
		// the caller fixes by calling again, not a refusal of access.
		MissingArg bool
		// Plain is a denial said the way the console says it, for the model
		// to tell a person: no tool, entry or ID in it. Reason stays for the
		// audit log and for whoever configures the agent.
		Plain string
	}
)

// Denials in the console's words, for the person a run answers.
const (
	plainNotGranted = "this assistant has not been given this; an admin can grant it under this assistant's Tools & access"
	plainDenied     = "an admin has turned this off for this assistant under Tools & access"
	plainOutOfScope = "this is outside the namespaces and modules this assistant may reach; an admin can widen them under this assistant's Tools & access"
)

// plainNotRunnable is the console's word for a TAQ or workflow the agent
// may not run.
func plainNotRunnable(kind string) string {
	return "this assistant may not run that " + kind + "; an admin can allow it, picked by its name, under this assistant's Tools & access › Actions"
}

func (m MapValues) Get(key string) (any, bool) { v, ok := m[key]; return v, ok }
func (m MapValues) Set(key string, val any)    { m[key] = val }
func (m MapValues) Keys() []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// projectVariants maps each project-scoped build tool to the tool it wraps.
var projectVariants = map[string]string{}

// RegisterProjectVariant records that variant wraps source, so Evaluate gates
// the variant exactly as it gates its source. Called at registration.
func RegisterProjectVariant(variant, source string) { projectVariants[variant] = source }

// ProjectVariantSource is the tool a project-scoped variant wraps.
func ProjectVariantSource(variant string) (string, bool) {
	src, ok := projectVariants[variant]
	return src, ok
}

func Evaluate(ctx context.Context, agent *types.Agent, tool string, args ValueGetter, ownsTarget OwnershipFallback) Decision {
	// A project-scoped variant is granted under its own name but passes every
	// gate its source does: the automation grant, the page-tool rule and the
	// compose narrowing all apply to it.
	gate := tool
	if src, ok := projectVariants[tool]; ok {
		gate = src
	}

	// A TAQ or workflow tool ("taq_<id>", "workflow_<id>") is granted only by
	// an entry naming it; group grants never expand to one.
	if m, ok := types.ParseAgentMintedTool(gate); ok {
		if m.ID == 0 {
			return Decision{Allowed: false, Reason: fmt.Sprintf("tool %q names no %s ID", tool, m.Kind())}
		}
		entry := namedEntry(agent, gate)
		if entry == nil {
			return Decision{Allowed: false, Reason: fmt.Sprintf("tool %q is not in the agent's allow-list", tool), Plain: plainNotRunnable(m.Kind())}
		}
		return withPermission(allowedDecision(agent, entry, args), entry.Permission)
	}

	// The generic exec tools run only what the agent holds by name, under that
	// grant's pinned inputs and the stricter of the two permissions.
	if gate == "automation_taq_exec" || gate == "automation_workflow_exec" {
		return evaluateExec(agent, tool, gate, args)
	}

	if gate == "compose_page_block_schema" && agentHasPageTool(agent) {
		return allowedDecision(agent, nil, args)
	}

	entry := namedEntry(agent, tool)
	if entry == nil {
		return Decision{
			Allowed: false,
			Reason:  fmt.Sprintf("tool %q is not in the agent's allow-list", tool),
			Plain:   plainNotGranted,
		}
	}

	// A tool set to deny is refused whatever its scope says. It is the one mode
	// that needs checking before anything else: an operator turning a tool off
	// means off, not "off unless the resource happens to be in range".
	if entry.Permission == PermissionDeny {
		return Decision{Allowed: false, Reason: fmt.Sprintf("tool %q is set to deny on this agent", tool), Plain: plainDenied}
	}

	// Namespace create has no source namespace to validate against — the namespace
	// doesn't exist yet. RBAC handles the real permission check inside the service.
	if gate == "compose_namespace_create" {
		return allowedDecision(agent, entry, args)
	}

	// An unmapped tool gets no resource-level narrowing. That is deliberately
	// NOT denied here: Evaluate has already required the tool to be in the
	// agent's Access.Tools allow-list above, and denying at runtime would mean
	// every newly added tool silently breaks in-process agents until someone
	// remembers to edit this file — a cross-package coupling a tool author has
	// no reason to discover.
	//
	// The gap is caught at CI time instead: IsClassified below backs a test that
	// asserts every registered tool is either mapped by buildResource or listed
	// in resourceScopeExempt. The problem was that the default was *silent*, not
	// that it was permissive.
	resource, _ := buildResource(gate, args)

	// A federation tool other than the two that name a local module reaches
	// nodes and exposures the scope cannot describe, so a scoped agent has none.
	if strings.HasPrefix(gate, federationPrefix) && resource == "" &&
		(len(agent.Access.Allow) > 0 || len(entry.Allow) > 0) {
		return Decision{Allowed: false, Reason: fmt.Sprintf(
			"tool %q reaches federation nodes, which a namespace scope cannot narrow; it is refused to an agent or grant scoped to namespaces", tool)}
	}

	// Two narrowings, both optional and both applying: the agent's own scope
	// bounds everything it can reach, and the tool entry bounds that tool.
	// Naming a namespace on the agent is the one setting that holds however
	// its tools are granted, including the ones it inherits.
	scopes := []struct {
		allow []types.AgentAccessAllow
		whose string
	}{
		{agent.Access.Allow, "the agent's scope"},
		{entry.Allow, fmt.Sprintf("the scope of the agent's grant for %s", tool)},
	}
	for _, sc := range scopes {
		d := checkAllow(sc.allow, resource, sc.whose)
		if d.Allowed {
			continue
		}
		if ownsTarget != nil && ownsTarget(ctx, args) {
			return allowedDecision(agent, entry, args)
		}
		return d
	}

	return allowedDecision(agent, entry, args)
}

func allowedDecision(agent *types.Agent, entry *types.AgentAccessTool, args ValueGetter) Decision {
	keys := args.Keys()
	sanitized := make(map[string]any, len(keys))
	for _, k := range keys {
		v, _ := args.Get(k)
		sanitized[k] = v
	}

	if entry != nil {
		for k, v := range entry.Context.Defaults {
			if _, exists := sanitized[k]; !exists {
				sanitized[k] = v
			}
		}
		for k, v := range entry.Context.Overrides {
			sanitized[k] = v
		}
	}

	d := Decision{
		Allowed:       true,
		Reason:        "tool is in agent's allow-list",
		SanitizedArgs: sanitized,
	}
	if entry != nil {
		d.Permission = entry.Permission
	}
	return d
}

// withPermission settles how an allowed TAQ or workflow run is treated: an
// unstated mode asks, the rule a write tool follows.
func withPermission(d Decision, permission string) Decision {
	if !d.Allowed {
		return d
	}
	if permission == "" {
		permission = PermissionAsk
	}
	if permission == PermissionDeny {
		return Decision{Allowed: false, Reason: "this automation is set to deny on the agent"}
	}
	d.Permission = permission
	return d
}

// namedEntry is the agent's access.tools entry naming tool, aliases resolved.
func namedEntry(agent *types.Agent, tool string) *types.AgentAccessTool {
	for i := range agent.Access.Tools {
		stored := agent.Access.Tools[i].Name
		if alias, ok := toolAliases[stored]; ok {
			stored = alias
		}
		if stored == tool {
			return &agent.Access.Tools[i]
		}
	}
	return nil
}

// evaluateExec gates automation_taq_exec / automation_workflow_exec: the tool
// needs its own grant, and the TAQ or workflow it names needs a
// "taq_<id>" / "workflow_<id>" entry, whose context pins the run's input.
func evaluateExec(agent *types.Agent, tool, gate string, args ValueGetter) Decision {
	workflow := gate == "automation_workflow_exec"
	argName, kind := "taq", "TAQ"
	if workflow {
		argName, kind = "workflow", "workflow"
	}

	ref, _ := args.Get(argName)
	refStr := fmt.Sprintf("%v", ref)
	id, _ := strconv.ParseUint(refStr, 10, 64)
	var target *types.AgentAccessTool
	if id > 0 {
		target = namedEntry(agent, types.AgentMintedToolName(workflow, id))
	}
	if target == nil {
		return Decision{Allowed: false, Reason: fmt.Sprintf(
			"agent is not allowed to run %s %q — grant it as an access.tools entry named %q",
			kind, refStr, types.AgentMintedToolName(workflow, id),
		), Plain: plainNotRunnable(kind)}
	}

	entry := namedEntry(agent, tool)
	if entry == nil {
		return Decision{Allowed: false, Reason: fmt.Sprintf("tool %q is not in the agent's allow-list", tool), Plain: plainNotGranted}
	}
	if entry.Permission == PermissionDeny {
		return Decision{Allowed: false, Reason: fmt.Sprintf("tool %q is set to deny on this agent", tool), Plain: plainDenied}
	}

	d := withPermission(allowedDecision(agent, entry, args), target.Permission)
	if !d.Allowed {
		return d
	}
	if entry.Permission == PermissionAsk {
		d.Permission = PermissionAsk
	}

	input, err := inputObject(d.SanitizedArgs["input"])
	if err != nil {
		return Decision{Allowed: false, Reason: err.Error()}
	}
	d.SanitizedArgs["input"] = withContext(input, target.Context)
	return d
}

// inputObject reads an exec tool's input, a JSON object or its JSON text.
func inputObject(raw any) (map[string]any, error) {
	switch v := raw.(type) {
	case nil:
		return map[string]any{}, nil
	case map[string]any:
		return v, nil
	case string:
		out := map[string]any{}
		if strings.TrimSpace(v) == "" {
			return out, nil
		}
		if err := json.Unmarshal([]byte(v), &out); err != nil {
			return nil, fmt.Errorf("input must be a JSON object: %v", err)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("input must be a JSON object")
	}
}

// withContext applies a grant's defaults and overrides to a copy of args.
func withContext(args map[string]any, c types.AgentAccessToolContext) map[string]any {
	out := make(map[string]any, len(args)+len(c.Defaults)+len(c.Overrides))
	for k, v := range args {
		out[k] = v
	}
	for k, v := range c.Defaults {
		if _, exists := out[k]; !exists {
			out[k] = v
		}
	}
	for k, v := range c.Overrides {
		out[k] = v
	}
	return out
}

func agentHasPageTool(agent *types.Agent) bool {
	for _, t := range agent.Access.Tools {
		if strings.HasPrefix(t.Name, "compose_page_") {
			return true
		}
	}
	return false
}

// resourceScopeExempt lists tools that deliberately carry no compose/automation
// resource dimension, so checkAllow has nothing to narrow on. Being on this list
// is not a free pass: Evaluate has already required the tool to be in the
// agent's Access.Tools allow-list before reaching here.
//
// Membership is asserted at CI time via IsClassified, so a new tool arriving
// with no resource scoping fails a test rather than shipping unnoticed.
//
// TODO: compose_page_* and compose_chart_* are namespace-scoped in reality and
// should graduate to real buildResource cases. Left exempt here because adding
// mappings would change authorization for existing agent configs, which needs
// its own migration rather than riding along with a bug fix.
var resourceScopeExempt = map[string]bool{
	// A promotion moves a release of the whole instance, or of chosen
	// resources: the export and the import check the caller's rights on every
	// resource they hold, so there is no single namespace to narrow on.
	"system_export_link":         true,
	"system_import_fetch":        true,
	"system_import_plan":         true,
	"system_import_apply":        true,
	"system_import_prune":        true,
	"system_import_discard":      true,
	"compose_page_lookup":        true,
	"compose_page_create":        true,
	"compose_page_update":        true,
	"compose_page_delete":        true,
	"compose_page_undelete":      true,
	"compose_page_remove_blocks": true,
	"compose_page_reorder":       true,
	"compose_page_block_schema":  true,
	"compose_page_layout_lookup": true,
	"compose_page_layout_create": true,
	"compose_page_layout_update": true,
	"compose_page_layout_delete": true,
	"compose_chart_lookup":       true,
	"compose_chart_create":       true,
	"compose_chart_update":       true,
	"compose_chart_delete":       true,
	"compose_chart_undelete":     true,
	// A colour scheme is the instance's, not a namespace's: the scheme service
	// gates each write on settings management or on building in the project
	// the scheme is tied to.
	"compose_chart_color_scheme_lookup": true,
	"compose_chart_color_scheme_create": true,
	"compose_chart_color_scheme_update": true,
	"compose_chart_color_scheme_delete": true,
	"automation_taq_lookup":             true,
	"automation_taq_executions":         true,
	"automation_taq_execution_trace":    true,
	"automation_workflow_lookup":        true,

	// A run's history is read against the workflow it belongs to, which the
	// session service checks; it has no compose resource to narrow on.
	"automation_workflow_executions":      true,
	"automation_workflow_execution_trace": true,

	// Undelete restores a definition rather than running one, so it is
	// classified with its lookup sibling and not with exec. Mapping it in
	// buildResource instead would route it through checkAllow, which denies a
	// mapped resource whenever the agent has no allow entries — a restriction
	// exec carries deliberately and a configuring op has no reason to inherit.
	"automation_taq_undelete":      true,
	"automation_workflow_undelete": true,
	"discovery_search":             true,

	// A trigger carries no compose resource dimension: it is scoped by the
	// workflow it fires, and canManageTrigger checks CanManageTriggersOnWorkflow
	// against that workflow on every write. Event types are a compile-time
	// catalogue, identical for every caller.
	//
	// Listed by name rather than by prefix: the prefix list must not gain an
	// automation_ entry.
	"automation_trigger_lookup":    true,
	"automation_trigger_create":    true,
	"automation_trigger_update":    true,
	"automation_trigger_delete":    true,
	"automation_trigger_undelete":  true,
	"automation_event_type_lookup": true,

	// The construct library and the workflow function registry are read-only
	// catalogues of what an automation may be built from, identical for every
	// caller. There is no namespace, module or automation for checkAllow to
	// narrow on.
	"automation_taq_construct_lookup":     true,
	"automation_workflow_function_lookup": true,

	// A script test is a dry run that persists nothing. The records its
	// helpers reach are read through the compose services under the caller's
	// own permissions, and the service gates the run with CanTestScript.
	"automation_taq_script_test": true,

	// Theme colours are one instance-wide setting. There is no namespace or
	// module for checkAllow to narrow on — the palette is the same object for
	// every caller — and the settings service gates the write itself with
	// CanManageSettings.
	"system_theme_lookup": true,
	"system_theme_update": true,

	// Sign-up and the outgoing mail servers are instance-wide settings, the
	// same object for every caller; the settings service gates the read with
	// CanReadSettings and the write with CanManageSettings.
	"system_signup_lookup":       true,
	"system_signup_update":       true,
	"system_topbar_lookup":       true,
	"system_topbar_update":       true,
	"system_email_server_lookup": true,

	// A link is named through the service that owns what it points at, under
	// the caller's own access; the tool itself reads nothing.
	"system_link_resolve": true,

	// A view draws figures the model passed in; it reads and writes nothing.
	"system_view_show": true,

	// A conversation belongs to no namespace or module; the conversation
	// service gives a caller the ones they started, and others' only with
	// the right to read conversations.
	"system_ai_conversation_lookup": true,

	// Messaging belongs to no namespace or module; the service reads and
	// writes as the caller: only rooms they are a member of, only their own
	// messages to change, and room people only by their room role.
	"system_chat_room_lookup":     true,
	"system_chat_message_lookup":  true,
	"system_chat_room_create":     true,
	"system_chat_room_member_add": true,
	"system_chat_message_create":  true,
	"system_chat_message_update":  true,
	"system_chat_message_delete":  true,
	"system_chat_message_react":   true,

	// The skill library is an embedded set of markdown files, identical for
	// every caller and read-only. There is no namespace, module or record for
	// checkAllow to narrow on.
	"system_skill_lookup": true,

	// Agents and chatbots carry no compose namespace or module dimension for
	// checkAllow to narrow on, and every service method gates itself —
	// CanReadAgent / CanUpdateAgent / CanDeleteAgent, and the Chatbot
	// equivalents, including the widget-key rotation.
	//
	// Worth stating rather than assuming: system_agent_update can rewrite an
	// agent's own tool allow-list, so an agent granted it can re-grant itself
	// anything. That is a real escalation path and it is bounded by RBAC on the
	// invoking identity, not by this map.
	"system_agent_lookup":   true,
	"system_agent_create":   true,
	"system_agent_update":   true,
	"system_agent_delete":   true,
	"system_agent_undelete": true,

	// system_agent_exec is classified here rather than mapped in buildResource
	// because an agent carries no compose namespace or module dimension of its
	// own — the run is narrowed by the invoked agent's own allow-list and by
	// RBAC on the caller. Reaching it from inside an agent is refused in the
	// handler, so this entry cannot become a recursion grant.
	"system_agent_exec":             true,
	"system_chatbot_lookup":         true,
	"system_chatbot_create":         true,
	"system_chatbot_update":         true,
	"system_chatbot_delete":         true,
	"system_chatbot_undelete":       true,
	"system_chatbot_regenerate_key": true,

	// The label catalogue is instance-wide, or a project's own: neither has a
	// namespace or module for checkAllow to narrow on. The service gates every
	// call with its label-definition rights, a create in a project with the
	// project's build right as well.
	"system_label_lookup": true,
	"system_label_create": true,
	"system_label_update": true,
	"system_label_delete": true,

	// A connector is an instance-wide definition and a connection one
	// configured use of it: neither has a namespace or module for checkAllow
	// to narrow on. The services gate every call with the connection and
	// configured-connection rights, a project's with its sections as well.
	"system_connection_lookup":            true,
	"system_connection_install":           true,
	"system_connection_resync":            true,
	"system_configured_connection_lookup": true,
	"system_configured_connection_create": true,
	"system_configured_connection_update": true,
	"system_configured_connection_delete": true,
	"system_configured_connection_check":  true,
	"system_configured_connection_enable": true,

	// An LLM provider is one instance-wide connection to a model vendor. There
	// is no namespace or module for checkAllow to narrow on; the lookup goes
	// through Search, which checks CanSearchLlmProviders, and the update
	// through Update, which checks CanUpdateLlmProvider.
	"system_llm_provider_lookup": true,
	"system_llm_provider_update": true,

	// A Corredor script is an instance-wide file, not a compose resource: what
	// it reaches is decided by its own security and its runAs user, not by
	// the record it is given. The lookup is gated by CanSearchCorredorScripts,
	// a test by CanTestCorredorScripts, and a run on a record by read access
	// to that record in the record service.
	"system_script_lookup": true,
	"system_script_exec":   true,

	// TAQ authoring. Classified with lookup rather than with exec for the same
	// reason undelete is: it changes what an automation is, not which one runs.
	// A TAQ carries no compose namespace or module dimension for checkAllow to
	// narrow, and the service gates both writes itself —
	// CanCreateNgAutomation on create, CanUpdateNgAutomation inside
	// handleUpdate.
	"automation_taq_create": true,
	"automation_taq_update": true,

	// TAQ and workflow delete. Their exec siblings are mapped in buildResource
	// because running one acts on a specific automation; deleting is a
	// definition-level change gated by CanDeleteNgAutomation /
	// CanDeleteWorkflow in the service.
	"automation_taq_delete":      true,
	"automation_workflow_delete": true,

	// Workflow create and update, for the same reason: authoring a definition is
	// not running one. CanCreateWorkflow is a component-level check with no
	// workflow to narrow on at all, and CanUpdateWorkflow is checked in the
	// service against the loaded workflow. Mapping either in buildResource would
	// route it through checkAllow, which denies whenever the agent has no allow
	// entries — a restriction exec carries deliberately and authoring has no
	// reason to inherit.
	"automation_workflow_create": true,
	"automation_workflow_update": true,

	// Reminders carry no compose resource dimension — they are scoped to their
	// assignee inside the service (onLookup refuses a reminder assigned to
	// someone else, onSearch filters by the same predicate), which is an
	// authorization model checkAllow has nothing to narrow.
	"system_reminder_lookup":    true,
	"system_reminder_create":    true,
	"system_reminder_update":    true,
	"system_reminder_delete":    true,
	"system_reminder_dismiss":   true,
	"system_reminder_undismiss": true,
	"system_reminder_snooze":    true,
}

// resourceScopeExemptPrefixes covers whole tool families that carry no
// compose/automation resource dimension.
//
// The per-name map below stays the default, because naming a tool is what
// forces someone to think about its scoping. A prefix is only right where the
// whole resource is out of the compose/automation dimension by construction —
// a user or a role is not scoped to a namespace, and never will be — and it
// keeps a 40-tool batch from burying the one-off entries that do carry meaning.
//
// Do not add a compose_ or automation_ prefix here. Those resources have a real
// dimension and belong in buildResource.
var resourceScopeExemptPrefixes = []string{
	"system_permission_",
	"system_user_",
	"system_user_group_",
	"system_role_",
	"system_auth_client_",
	"system_application_",
	"system_reminder_",
	// A project and the records it holds — policies, the sensitive-data
	// register, risk scenarios — carry no compose dimension of their own: the
	// service gates every call on the project itself, and writes are refused
	// on anything but a draft.
	"system_project_",
}

const federationPrefix = "system_federation_"

// federationModuleTools are the federation tools that name a local compose
// module in their namespace and module arguments.
var federationModuleTools = map[string]bool{
	"system_federation_exposed_module_create": true,
	"system_federation_module_mapping_create": true,
}

// NamesComposeModule reports whether a tool outside the compose_ family names
// a compose namespace and module in its namespace and module arguments.
func NamesComposeModule(tool string) bool {
	return federationModuleTools[tool]
}

// IsClassified reports whether a tool has been given a resource mapping or been
// explicitly marked as carrying no resource dimension. It exists so a test in
// the mcp package can assert that every registered tool is one or the other —
// see the comment in Evaluate for why this is a CI-time check and not a runtime
// denial.
//
// TAQ and workflow tools ("taq_<id>", "workflow_<id>") are classified by
// construction.
func IsClassified(tool string) bool {
	if m, ok := types.ParseAgentMintedTool(tool); ok && m.ID != 0 {
		return true
	}
	if resourceScopeExempt[tool] {
		return true
	}
	for _, prefix := range resourceScopeExemptPrefixes {
		if strings.HasPrefix(tool, prefix) {
			return true
		}
	}
	if strings.HasPrefix(tool, federationPrefix) {
		return true
	}
	_, mapped := buildResource(tool, MapValues{})
	return mapped
}

// IsScopeExempt reports whether a tool is exempt from resource-level narrowing,
// by name or by family prefix. Evaluate does not branch on this — an unmapped
// tool is allowed either way, see the comment there — but it makes the two
// exemption mechanisms testable as one thing.
func IsScopeExempt(tool string) bool {
	if resourceScopeExempt[tool] {
		return true
	}
	for _, prefix := range resourceScopeExemptPrefixes {
		if strings.HasPrefix(tool, prefix) {
			return true
		}
	}
	return false
}

// buildResource constructs a @Human resource identifier from the tool name and
// args. Missing or zero-value segments are replaced with "*". The second return
// value reports whether the tool is known to this mapping at all.
func buildResource(tool string, args ValueGetter) (string, bool) {
	seg := func(key string) string {
		v, ok := args.Get(key)
		if !ok {
			return "*"
		}
		s := fmt.Sprintf("%v", v)
		if s == "" || s == "0" {
			return "*"
		}
		return s
	}

	switch {
	case strings.HasPrefix(tool, "compose_record_"):
		return fmt.Sprintf("corteza::compose:record/%s/%s/%s", seg("namespaceID"), seg("moduleID"), seg("recordID")), true
	case strings.HasPrefix(tool, "compose_module_"), federationModuleTools[tool]:
		return fmt.Sprintf("corteza::compose:module/%s/%s", seg("namespaceID"), seg("moduleID")), true
	case strings.HasPrefix(tool, "compose_namespace_"):
		return fmt.Sprintf("corteza::compose:namespace/%s", seg("namespaceID")), true
	case tool == "automation_taq_exec":
		return fmt.Sprintf("corteza::automation:ng-automation/%s", seg("taq")), true
	case tool == "automation_workflow_exec":
		return fmt.Sprintf("corteza::automation:workflow/%s", seg("workflow")), true
	default:
		return "", false
	}
}

// checkAllow narrows a tool to the namespaces and modules an allow list names.
// Each entry covers a namespace; an empty ModuleIDs covers every module in it.
// whose names the list in a refusal, so the model can tell the person which
// setting kept it out.
//
// An EMPTY list means the tool was not narrowed, and the agent reaches whatever
// the invoking user's own permissions reach — it runs as that user, so RBAC is
// the floor either way. It used to mean denied, on the reasoning that an
// unscoped grant was too broad to have been intended; that reading is what made
// an agent unusable until every tool was scoped by hand, and it is the opposite
// of the default this now has.
func checkAllow(allow []types.AgentAccessAllow, resource, whose string) Decision {
	if resource == "" || len(allow) == 0 {
		return Decision{Allowed: true}
	}

	// An allow entry describes a compose namespace and its modules, and can say
	// nothing about a resource of any other kind. Answering "allowed" for one
	// was how a namespace-scoped grant came to cover every TAQ on the instance:
	// the tool asked to be narrowed, the narrowing did not apply, and nothing
	// said so. A tool whose resource cannot be checked here is gated before it
	// arrives — and one that is not should fail loudly rather than run wide.
	if !strings.HasPrefix(resource, "corteza::compose:") {
		return Decision{Allowed: false, Reason: fmt.Sprintf("an allow entry cannot narrow %q; this tool needs its own grant", resource)}
	}

	parts := strings.Split(resource, "/")
	if len(parts) < 2 {
		return Decision{Allowed: true}
	}
	nsStr := parts[1]
	if nsStr == "*" {
		// The executor already errors out early when the LLM provides an invalid namespace,
		// so reaching "*" here means no namespace was provided at all.
		// Deny — when an explicit allow-list is present a namespace must be specified.
		return Decision{Allowed: false, MissingArg: true, Reason: "namespace is required but was not specified"}
	}
	modStr := ""
	if len(parts) > 2 {
		modStr = parts[2]
	}

	nsListed := false
	for _, a := range allow {
		if fmt.Sprintf("%d", a.NamespaceID) != nsStr {
			continue
		}
		nsListed = true
		if len(a.ModuleIDs) == 0 {
			return Decision{Allowed: true}
		}
		if modStr == "" || modStr == "*" {
			return Decision{Allowed: false, MissingArg: true, Reason: "module is required but was not specified"}
		}
		for _, mid := range a.ModuleIDs {
			if fmt.Sprintf("%d", mid) == modStr {
				return Decision{Allowed: true}
			}
		}
	}

	if nsListed {
		return Decision{Allowed: false, Reason: fmt.Sprintf("resource not in allow-list: module %s of namespace %s is outside %s", modStr, nsStr, whose), Plain: plainOutOfScope}
	}
	return Decision{Allowed: false, Reason: fmt.Sprintf("resource not in allow-list: namespace %s is outside %s", nsStr, whose), Plain: plainOutOfScope}
}
