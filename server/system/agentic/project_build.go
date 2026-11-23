package agentic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/policy"
	"github.com/crusttech/human/server/system/agentic/skills"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	autoAgentic "github.com/crusttech/human/server/automation/agentic"
	cmpAgentic "github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/pkg/actionlog"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Project-scoped build tools: system_project_<kind>_<verb>, one per existing
// build tool, generated from that tool's own declaration and handler. A variant
// takes a required projectID where its source takes a namespace, and cannot
// place what it builds outside the project:
//
//   - a compose resource belongs to the project through its namespace, so the
//     project's namespace is passed as the source's `namespace`;
//   - an agent, chatbot, custom application, role, TAQ, workflow, trigger or
//     label carries a ProjectID
//     column, so the project
//     travels on the context (projectlink) for the source handler to stamp on
//     what it creates and to narrow a listing by, and every reference argument
//     is resolved inside the project and handed on as an ID.
//
// A read loads the project; anything else requires it to be a draft, except a
// role membership change, which every version shares.

// projectBuildAgents is the agent service the compose module handler takes, to
// drop a deleted module from agents' scope.
type projectBuildAgents interface {
	Search(ctx context.Context, f sysTypes.AgentFilter) (sysTypes.AgentSet, sysTypes.AgentFilter, error)
	Update(ctx context.Context, upd *sysTypes.Agent) (*sysTypes.Agent, error)
}

// buildRef resolves a reference argument to the ID of a resource the project
// owns, refusing one that belongs elsewhere.
type buildRef func(ctx context.Context, projectID uint64, ref string) (uint64, error)

// buildSource is one source tool and what its variant checks.
type buildSource struct {
	name string

	// refs are the arguments naming a resource the project must own.
	refs []string

	// run marks a tool that executes the resource. It runs on the live version
	// as well as the draft, without the permission to read the project: who
	// may run it is the resource's own permissions. The project is checked but
	// not carried on the context: what runs is not building the project.
	run bool

	// chainWide marks a write shared by every version of the project, which
	// any version takes, not only a draft.
	chainWide bool

	// data marks a write to the project's records: data, not build, which the
	// live version takes as well as the draft.
	data bool

	// records marks a record tool. It finds its project without the
	// permission to read the project: an end-user's agent reaches the records
	// their module and record permissions allow, and nothing of the project.
	records bool

	// note is what the variant's description adds to its source's: behaviour
	// the source does not have inside a project.
	note string

	// without are the source's arguments the variant does not take.
	without []string
}

// buildKind groups the sources of one resource. resolve is nil for a compose
// kind, which is confined by its namespace alone; byRef resolves the reference
// arguments that name a resource of another kind.
// chainNote and chainProjectID, when set, replace the role wording of a write
// every version takes. link, when set, is the project console's screen for the
// kind, which the variant's result links to in place of the source's own.
type buildKind struct {
	resolve        buildRef
	byRef          map[string]buildRef
	sources        []buildSource
	chainNote      string
	chainProjectID string
	link           *consoleLink
}

// consoleLink is where the project console shows a kind: section is its
// stage and section, e.g. "build/roles"; key the result field it replaces;
// query the parameter that opens one item there, carrying the result's idField,
// and none when the screen opens no item from a link.
type consoleLink struct {
	section, key, query, idField string
}

func sectionLink(section string) *consoleLink {
	return &consoleLink{section: section, key: "url"}
}

func panelLink(section, idField string) *consoleLink {
	return &consoleLink{section: section, key: "url", query: "panel", idField: idField}
}

func src(name string, refs ...string) buildSource { return buildSource{name: name, refs: refs} }

func runSrc(name string, refs ...string) buildSource {
	return buildSource{name: name, refs: refs, run: true}
}

func chainSrc(name string, refs ...string) buildSource {
	return buildSource{name: name, refs: refs, chainWide: true}
}

func dataSrc(name string, refs ...string) buildSource {
	return buildSource{name: name, refs: refs, data: true, records: true}
}

func recordSrc(name string) buildSource { return buildSource{name: name, records: true} }

// noted is s with a project-only note on its description.
func noted(s buildSource, note string) buildSource {
	s.note = note
	return s
}

// without is s with args left out of its variant.
func without(s buildSource, args ...string) buildSource {
	s.without = args
	return s
}

// projectBuildKinds is every tool that gets a project variant.
//
// Left out: compose_namespace_* (the project owns its namespace),
// compose_page_block_schema (takes no namespace; the project group lists it
// as it is), and permissions (a rule's resource can name anything on the
// instance).
var projectBuildKinds = []buildKind{
	{link: panelLink("build/dataLayer", "moduleID"), sources: []buildSource{
		src("compose_module_lookup"), src("compose_module_create"), src("compose_module_update"),
		src("compose_module_delete"), src("compose_module_undelete"),
	}},
	{link: &consoleLink{section: "build/pages", key: "editUrl", query: "page", idField: "pageID"}, sources: []buildSource{
		src("compose_page_lookup"), src("compose_page_create"), src("compose_page_update"),
		src("compose_page_delete"), src("compose_page_undelete"), src("compose_page_reorder"),
		src("compose_page_remove_blocks"),
	}},
	{link: &consoleLink{section: "build/pages", key: "url", query: "page", idField: "pageID"}, sources: []buildSource{
		src("compose_page_layout_lookup"), src("compose_page_layout_create"),
		src("compose_page_layout_update"), src("compose_page_layout_delete"),
	}},
	{sources: []buildSource{
		src("compose_chart_lookup"), src("compose_chart_create"), src("compose_chart_update"),
		src("compose_chart_delete"), src("compose_chart_undelete"),
	}},
	{sources: []buildSource{
		src("compose_chart_color_scheme_lookup"), src("compose_chart_color_scheme_create"),
		src("compose_chart_color_scheme_update"), src("compose_chart_color_scheme_delete"),
	}},
	{sources: []buildSource{
		recordSrc("compose_record_lookup"), recordSrc("compose_record_report"), recordSrc("compose_record_draft"),
		dataSrc("compose_record_create"), dataSrc("compose_record_update"), dataSrc("compose_record_delete"),
		dataSrc("compose_record_undelete"),
	}},
	{resolve: agentInProject, link: sectionLink("build/agents"), sources: []buildSource{
		src("system_agent_lookup", "agent"), src("system_agent_create"), src("system_agent_update", "agent"),
		src("system_agent_delete", "agent"), src("system_agent_undelete", "agent"),
		runSrc("system_agent_exec", "agent"),
	}},
	{resolve: chatbotInProject, link: sectionLink("build/chatbots"), sources: []buildSource{
		src("system_chatbot_lookup", "chatbot"), src("system_chatbot_create"),
		src("system_chatbot_update", "chatbot"), src("system_chatbot_delete", "chatbot"),
		src("system_chatbot_undelete", "chatbot"), src("system_chatbot_regenerate_key", "chatbot"),
	}},
	{resolve: applicationInProject, link: panelLink("build/customApp", "applicationID"), sources: []buildSource{
		src("system_application_lookup", "application"), src("system_application_create"),
		src("system_application_update", "application"), src("system_application_delete", "application"),
		src("system_application_undelete", "application"),
		src("system_application_source_get", "application"), src("system_application_source_set", "application"),
		src("system_application_public_set", "application"), src("system_application_public_check", "application"),
	}},
	{resolve: roleInProject, link: panelLink("build/roles", "roleID"), byRef: map[string]buildRef{"userGroup": userGroupInProject}, sources: []buildSource{
		src("system_role_lookup", "role"), noted(src("system_role_create"), roleCreateNote),
		src("system_role_update", "role"), noted(src("system_role_delete", "role"), roleDeleteNote),
		src("system_role_undelete", "role"),
		src("system_role_archive", "role"), src("system_role_unarchive", "role"),
		src("system_role_member_list", "role"),
		without(noted(chainSrc("system_role_member_add", "role", "userGroup"), roleMemberAddNote), "user"),
		chainSrc("system_role_member_remove", "role", "userGroup"), src("system_role_clone_rules", "role", "targetRole"),
	}},
	{resolve: userGroupInProject, link: panelLink("build/userGroups", "userGroupID"), chainNote: userGroupChainNote, chainProjectID: userGroupProjectID, sources: []buildSource{
		src("system_user_group_lookup", "userGroup"),
		noted(chainSrc("system_user_group_create"), userGroupCreateNote),
		chainSrc("system_user_group_update", "userGroup"), chainSrc("system_user_group_delete", "userGroup"),
		chainSrc("system_user_group_undelete", "userGroup"), src("system_user_group_member_list", "userGroup"),
		noted(chainSrc("system_user_group_member_add", "userGroup"), userGroupMemberAddNote),
	}},
	{resolve: taqInProject, link: sectionLink("build/automations"), sources: []buildSource{
		src("automation_taq_lookup", "taq"), src("automation_taq_create"), src("automation_taq_update", "taq"),
		src("automation_taq_delete", "taq", "taqID"), src("automation_taq_undelete", "taq"),
		runSrc("automation_taq_exec", "taq"), src("automation_taq_executions", "taq"),
		src("automation_taq_execution_trace", "taq"), src("automation_taq_script_test"),
	}},
	{resolve: workflowInProject, link: sectionLink("build/automations"), sources: []buildSource{
		src("automation_workflow_lookup", "workflow"), src("automation_workflow_create"),
		src("automation_workflow_update", "workflow"), src("automation_workflow_delete", "workflow"),
		src("automation_workflow_undelete", "workflow"), runSrc("automation_workflow_exec", "workflow"),
		src("automation_workflow_executions", "workflow"), src("automation_workflow_execution_trace", "workflow"),
	}},
	{resolve: triggerInProject, link: sectionLink("build/automations"), byRef: map[string]buildRef{"workflow": workflowInProject}, sources: []buildSource{
		src("automation_trigger_lookup", "trigger", "triggerID", "workflow"), src("automation_trigger_create", "workflow"),
		src("automation_trigger_update", "trigger", "triggerID", "workflow"),
		src("automation_trigger_delete", "trigger", "triggerID"), src("automation_trigger_undelete", "trigger"),
	}},
	{resolve: configuredConnectionInProject, link: panelLink("build/connections", "connectionID"), sources: []buildSource{
		src("system_configured_connection_lookup", "configuredConnection"),
		noted(src("system_configured_connection_create"), configuredConnectionCreateNote),
		src("system_configured_connection_update", "configuredConnection"),
		src("system_configured_connection_delete", "configuredConnection"),
		src("system_configured_connection_check", "configuredConnection"),
		src("system_configured_connection_enable", "configuredConnection"),
	}},
	{resolve: labelInProject, sources: []buildSource{
		src("system_label_lookup", "label"), src("system_label_create"),
		src("system_label_update", "label"), src("system_label_delete", "label"),
	}},
}

const (
	scopedByNamespace = "Scoped to a project: resolves the project's namespace and links what it creates to the project."
	scopedByColumn    = "Scoped to a project: links what it creates to the project and refuses anything the project does not own."

	projectIDParam = "ID of the project, as a string. Only a draft project can be changed; reads work on any revision."

	chainWideNote      = "Who holds a project role is shared by every version of the project: the change is made on the role of the same handle in every live version, and works on a published version as well as on the draft."
	chainWideProjectID = "ID of any version of the project, as a string: role membership is shared by every version, so a published one works too."

	roleCreateNote    = "In a project the role is stored with the handle proj_<projectID>_<handle> (proj_<projectID>_<name as a slug> when none is given), which is what system_project_role_lookup shows; every system_project_role_* tool also accepts the handle as you gave it."
	roleMemberAddNote = "In a project a role is given to one of the project's user groups (userGroup; system_project_user_group_lookup lists them), never to a person: everyone in the group holds it while they are in it, and a person is put in a group with system_project_user_group_member_add."
	roleDeleteNote    = "Every project starts with an \"End user\" role (handle proj_<projectID>_end_user). It can be deleted like any other role, but whoever holds it loses what it allows: delete it only when its end-users hold another role of the project."

	userGroupChainNote     = "A project's user groups and who is in them are shared by every version of the project: this works on a published version as well as on the draft."
	userGroupProjectID     = "ID of any version of the project, as a string: its user groups are shared by every version, so a published one works too."
	userGroupCreateNote    = "In a project no parent is needed: the group is placed under the root group, on the project, and holds only the project's end-users. Give it roles with system_project_role_member_add and userGroup."
	userGroupMemberAddNote = "A project's group takes only people who lose nothing by moving: those in the default group for new users or in another group of the same project. They hold the end-user roles the group is given, and are then end-users of the project."

	configuredConnectionCreateNote = "In a project the connector must be one the project permits (system_project_connection_lookup, system_project_connection_permit), and the connection is the project's own: only the project's automations can use it."

	dataNote      = "Records are the application's data, not its build: they are written on the live (active) version as well as on the draft."
	dataProjectID = "ID of the project version whose records to write, as a string: the draft or the live (active) version."

	runProjectID = "ID of the project version to run in, as a string: the draft or the live (active) version."
)

// ProjectBuildHandler registers the project variant of every build tool.
//
// The source handlers are constructed against a registrar that captures their
// declarations instead of registering them; the originals are registered by
// their own constructors in boot.
func ProjectBuildHandler(reg toolRegistrar, agents projectBuildAgents) {
	sources := buildSources(reg, agents)

	// A project session reads every tool's documentation with the tools it can
	// call: the shared catalogues name the generic tools too.
	if n, ok := reg.(groupToolNamer); ok {
		n.SetGroupToolNames(hmcp.GroupProject, projectToolNames().Replace)
	}

	for _, k := range projectBuildKinds {
		for _, s := range k.sources {
			c, ok := sources.tools[s.name]
			if !ok {
				panic(fmt.Sprintf("mcp: project build source %q is not registered", s.name))
			}
			tool := projectBuildTool(c.tool, k.resolve != nil)
			for _, arg := range s.without {
				delete(tool.InputSchema.Properties, arg)
				tool.InputSchema.Required = slices.DeleteFunc(slices.Clone(tool.InputSchema.Required), func(r string) bool { return r == arg })
			}
			projectNamedTool(&tool)
			switch {
			case s.run:
				runTool(&tool)
			case s.chainWide:
				chainWideTool(&tool, k)
			case s.data:
				dataTool(&tool)
			}
			if s.note != "" {
				tool.Description = strings.TrimSpace(tool.Description) + " " + s.note
			}
			reg.RegisterTool(tool, c.title, projectBuildHandler(tool, c, s, k), c.opts...)
			policy.RegisterProjectVariant(tool.Name, s.name)
			skills.AliasTool(tool.Name, s.name)
		}
	}
}

// buildSources constructs every source handler against a capture.
func buildSources(reg toolRegistrar, agents projectBuildAgents) *buildCapture {
	sources := newBuildCapture(reg)

	cmpAgentic.ModuleHandler(sources, agents)
	cmpAgentic.PageHandler(sources)
	cmpAgentic.PageLayoutHandler(sources)
	cmpAgentic.ChartHandler(sources)
	cmpAgentic.RecordHandler(sources)
	autoAgentic.TAQHandler(sources)
	autoAgentic.WorkflowHandler(sources)
	autoAgentic.TriggerHandler(sources)
	AgentHandler(sources)
	ChatbotHandler(sources)
	ApplicationHandler(sources)
	RoleHandler(sources)
	UserGroupHandler(sources)
	LabelHandler(sources)
	ConfiguredConnectionHandler(sources)

	return sources
}

// projectBuildName is the variant's name: the source's resource and verb under
// system_project_.
func projectBuildName(source string) string {
	_, rest, _ := strings.Cut(source, "_")
	return "system_project_" + rest
}

// projectBuildTool derives the variant's declaration from the source's. Every
// map it changes is copied: the source's are shared with the registry.
func projectBuildTool(t mcp.Tool, linked bool) mcp.Tool {
	out := t
	out.Name = projectBuildName(t.Name)

	props := make(map[string]any, len(t.InputSchema.Properties)+1)
	for k, v := range t.InputSchema.Properties {
		props[k] = v
	}
	if _, clash := props["projectID"]; clash {
		panic(fmt.Sprintf("mcp: project build source %q already takes a projectID", t.Name))
	}
	_, byNamespace := props["namespace"]
	delete(props, "namespace")
	props["projectID"] = map[string]any{"type": "string", "description": projectIDParam}
	out.InputSchema.Properties = props

	required := []string{"projectID"}
	for _, r := range t.InputSchema.Required {
		if r != "namespace" {
			required = append(required, r)
		}
	}
	out.InputSchema.Required = required

	scoped := scopedByColumn
	if byNamespace || !linked {
		scoped = scopedByNamespace
	}
	out.Description = insertAfterSummary(t.Description, scoped)

	if t.Meta != nil {
		meta := *t.Meta
		meta.AdditionalFields = make(map[string]any, len(t.Meta.AdditionalFields))
		for k, v := range t.Meta.AdditionalFields {
			meta.AdditionalFields[k] = v
		}
		out.Meta = &meta
	}
	hmcp.InGroup(hmcp.GroupProject)(&out)

	return out
}

// chainWideTool rewrites a variant's draft-only wording for a write every
// version takes, in the kind's words when it has its own. The variant's
// property map is its own copy.
func chainWideTool(t *mcp.Tool, k buildKind) {
	note, pid := chainWideNote, chainWideProjectID
	if k.chainNote != "" {
		note, pid = k.chainNote, k.chainProjectID
	}
	t.InputSchema.Properties["projectID"] = map[string]any{"type": "string", "description": pid}
	t.Description = strings.TrimSpace(t.Description) + " " + note
}

// dataTool rewrites a record write variant's draft-only wording: records are
// written on the live version too.
func dataTool(t *mcp.Tool) {
	t.InputSchema.Properties["projectID"] = map[string]any{"type": "string", "description": dataProjectID}
	t.Description = strings.TrimSpace(t.Description) + " " + dataNote
}

// runTool rewrites a run variant's draft-only wording: the live version runs
// as well as the draft.
func runTool(t *mcp.Tool) {
	t.InputSchema.Properties["projectID"] = map[string]any{"type": "string", "description": runProjectID}
}

// insertAfterSummary places s after the description's first sentence. The
// listing summarises a tool to that sentence, so it stays the source's own.
func insertAfterSummary(desc, s string) string {
	desc = strings.TrimSpace(desc)
	cut := summaryEnd(desc)
	head, tail := desc[:cut], desc[cut:]
	if strings.HasPrefix(tail, "\n") {
		return head + "\n" + s + tail
	}
	return head + " " + s + tail
}

// summaryEnd is where the listing's summary of desc ends: the first line
// break, or the first full stop that is not an abbreviation's.
func summaryEnd(desc string) int {
	for i := 0; i < len(desc)-1; i++ {
		if desc[i] == '\n' {
			return i
		}
		if desc[i] != '.' || desc[i+1] != ' ' {
			continue
		}
		word := desc[:i]
		if j := strings.LastIndexAny(word, " ("); j >= 0 {
			word = word[j+1:]
		}
		if summaryAbbreviations[strings.ToLower(word)] {
			continue
		}
		return i + 1
	}
	return len(desc)
}

var summaryAbbreviations = map[string]bool{
	"e.g": true, "i.e": true, "etc": true, "cf": true, "vs": true, "no": true,
}

// projectBuildHandler loads the project, confines the call to it and hands it
// to the source handler.
func projectBuildHandler(tool mcp.Tool, c capturedTool, s buildSource, k buildKind) server.ToolHandlerFunc {
	write := hmcp.RiskOf(tool) != hmcp.RiskRead
	_, byNamespace := c.tool.InputSchema.Properties["namespace"]
	nsRequired := slices.Contains(c.tool.InputSchema.Required, "namespace")

	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := toolkit.Args(req)
		if err != nil {
			return nil, err
		}

		// The transport refuses undeclared arguments; an in-process call does
		// not pass through it, and a key the source reads but the variant does
		// not declare (a namespace, a second name for a reference) would bypass
		// what is checked here.
		if err = declaredOnly(tool, args); err != nil {
			return nil, err
		}

		projectID, err := toolkit.ReqID(args, "projectID")
		if err != nil {
			return nil, err
		}

		var p *sysTypes.Project
		switch {
		case s.run:
			if p, err = findRecordsProject(ctx, projectID); err == nil {
				err = runVersion(p)
			}
		case s.records:
			if p, err = findRecordsProject(ctx, projectID); err == nil && write {
				err = dataVersion(p)
			}
		case write && s.data:
			p, err = requireDataProject(ctx, projectID)
		case write && !s.chainWide:
			p, err = requireDraftProject(ctx, projectID)
		default:
			if p, err = findProject(ctx, projectID); err != nil {
				err = toolkit.Errf("project lookup", err)
			}
		}
		if err != nil {
			return nil, err
		}

		fwd := make(map[string]any, len(args))
		for k, v := range args {
			if k != "projectID" {
				fwd[k] = v
			}
		}

		if byNamespace {
			switch {
			case p.Config.NamespaceID != 0:
				fwd["namespace"] = strconv.FormatUint(p.Config.NamespaceID, 10)
			case nsRequired:
				return nil, fmt.Errorf("project %s has no namespace to build in", projectName(p))
			}
		}

		for _, key := range s.refs {
			ref, err := toolkit.Ref(fwd, key)
			if err != nil {
				return nil, err
			}
			if ref == "" {
				continue
			}
			resolve := k.resolve
			if r, ok := k.byRef[key]; ok {
				resolve = r
			}
			id, err := resolve(ctx, p.ID, ref)
			if err != nil {
				return nil, err
			}
			fwd[key] = strconv.FormatUint(id, 10)
		}

		if k.resolve != nil && !s.run {
			ctx = projectlink.With(ctx, p.ID)
		}
		ctx = projectlink.WithCaller(ctx, p.ID)
		ctx = actionlog.WithProject(ctx, p.ID)

		req.Params.Name = c.tool.Name
		req.Params.Arguments = fwd
		res, err := projectNamedResult(c.handler(ctx, req))
		if err == nil {
			res = withConsoleLink(res, p.ID, k.link)
		}
		if err == nil && write && !s.run && reviewsImpact(s.name) && policiesAndRiskWritten(ctx, p.ID) {
			res = withImpactReview(res)
		}
		return res, err
	}
}

// projectEquivalents maps a tool the project group does not list, and that has
// no project variant, to the project tool that does its job there.
var projectEquivalents = map[string]string{
	"compose_namespace_lookup":  "system_project_lookup",
	"system_user_lookup":        "system_project_user_lookup",
	"system_user_create":        "system_project_end_user_create",
	"system_permission_lookup":  "system_project_permission_lookup",
	"system_permission_grant":   "system_project_permission_allow",
	"system_permission_revoke":  "system_project_permission_revoke",
	"system_auth_client_lookup": "system_project_auth_client_lookup",
	"system_auth_client_create": "system_project_auth_client_create",
	"system_auth_client_update": "system_project_auth_client_update",
	"system_auth_client_delete": "system_project_auth_client_delete",
	"system_connection_lookup":  "system_project_connection_lookup",
	"system_connection_install": "system_project_connection_permit",
}

var (
	projectNamesOnce sync.Once
	projectNames     *strings.Replacer
)

// projectToolNames rewrites every tool name a project session cannot call to
// the project tool that does the same: a source to its variant, and the
// equivalents above. Longer names go first, so automation_taq_executions is
// never read as automation_taq_exec.
func projectToolNames() *strings.Replacer {
	projectNamesOnce.Do(func() {
		pairs := map[string]string{}
		for _, k := range projectBuildKinds {
			for _, s := range k.sources {
				pairs[s.name] = projectBuildName(s.name)
			}
		}
		for from, to := range projectEquivalents {
			pairs[from] = to
		}

		names := make([]string, 0, len(pairs))
		for from := range pairs {
			names = append(names, from)
		}
		sort.Slice(names, func(i, j int) bool {
			if len(names[i]) != len(names[j]) {
				return len(names[i]) > len(names[j])
			}
			return names[i] < names[j]
		})

		args := make([]string, 0, len(names)*2)
		for _, from := range names {
			args = append(args, from, pairs[from])
		}
		projectNames = strings.NewReplacer(args...)
	})
	return projectNames
}

// projectNamedTool rewrites the tool names in a variant's description and its
// parameters' descriptions. The property map is the variant's own copy.
func projectNamedTool(t *mcp.Tool) {
	r := projectToolNames()
	t.Description = r.Replace(t.Description)
	for k, v := range t.InputSchema.Properties {
		prop, ok := v.(map[string]any)
		if !ok {
			continue
		}
		desc, ok := prop["description"].(string)
		if !ok {
			continue
		}
		cp := make(map[string]any, len(prop))
		for pk, pv := range prop {
			cp[pk] = pv
		}
		cp["description"] = r.Replace(desc)
		t.InputSchema.Properties[k] = cp
	}
}

// projectNamedResult rewrites the tool names in what a variant returns: an
// error's message, a plain-text result, and the hints of a JSON result (its
// top-level note and next). Data is left alone: an agent's granted tools are
// stored names, not hints.
func projectNamedResult(res *mcp.CallToolResult, err error) (*mcp.CallToolResult, error) {
	r := projectToolNames()
	if err != nil {
		return res, renameErr(err, r)
	}
	if res == nil {
		return res, nil
	}

	for i, c := range res.Content {
		tc, ok := c.(mcp.TextContent)
		if !ok {
			continue
		}
		var obj map[string]json.RawMessage
		if json.Unmarshal([]byte(tc.Text), &obj) != nil {
			if !strings.HasPrefix(strings.TrimSpace(tc.Text), "{") && !strings.HasPrefix(strings.TrimSpace(tc.Text), "[") {
				tc.Text = r.Replace(tc.Text)
				res.Content[i] = tc
			}
			continue
		}

		changed := false
		for _, key := range []string{"note", "next", "hint", "warning"} {
			var v string
			if raw, ok := obj[key]; !ok || json.Unmarshal(raw, &v) != nil {
				continue
			}
			if nv := r.Replace(v); nv != v {
				enc, _ := json.Marshal(nv)
				obj[key] = enc
				changed = true
			}
		}
		if changed {
			if out, mErr := json.Marshal(obj); mErr == nil {
				tc.Text = string(out)
				res.Content[i] = tc
			}
		}
	}
	return res, nil
}

// withConsoleLink points a result's link at the project console's screen for
// its kind, opening the item there when the screen can. A result without the
// link, or a kind with no screen, is left as the source returned it.
func withConsoleLink(res *mcp.CallToolResult, projectID uint64, l *consoleLink) *mcp.CallToolResult {
	if res == nil || l == nil {
		return res
	}
	for i, c := range res.Content {
		tc, ok := c.(mcp.TextContent)
		if !ok {
			continue
		}
		var obj map[string]json.RawMessage
		if json.Unmarshal([]byte(tc.Text), &obj) != nil {
			continue
		}
		if _, ok := obj[l.key]; !ok {
			continue
		}
		stage, section, _ := strings.Cut(l.section, "/")
		link := weburl.ProjectStage(projectID, stage) + "/" + section
		var id string
		if l.query != "" && json.Unmarshal(obj[l.idField], &id) == nil && id != "" && id != "0" {
			link += "?" + l.query + "=" + url.QueryEscape(id)
		}
		obj[l.key], _ = json.Marshal(link)
		if out, err := json.Marshal(obj); err == nil {
			tc.Text = string(out)
			res.Content[i] = tc
		}
	}
	return res
}

// renamedErr is an error whose message names the project tools; it unwraps to
// the original so its kind and code still classify it.
type renamedErr struct {
	err error
	msg string
}

func (e *renamedErr) Error() string { return e.msg }
func (e *renamedErr) Unwrap() error { return e.err }

// renamedCodedErr is a renamedErr of an error that names its own code.
type renamedCodedErr struct {
	renamedErr
	code, next string
}

func (e *renamedCodedErr) ToolErrorCode() string { return e.code }
func (e *renamedCodedErr) ToolErrorNext() string { return e.next }

func renameErr(err error, r *strings.Replacer) error {
	msg := r.Replace(err.Error())
	var coded toolkit.Coded
	if errors.As(err, &coded) {
		return &renamedCodedErr{renamedErr: renamedErr{err: err, msg: msg}, code: coded.ToolErrorCode(), next: r.Replace(coded.ToolErrorNext())}
	}
	if msg == err.Error() {
		return err
	}
	return &renamedErr{err: err, msg: msg}
}

func declaredOnly(tool mcp.Tool, args map[string]any) error {
	var unknown []string
	for k := range args {
		if _, ok := tool.InputSchema.Properties[k]; !ok {
			unknown = append(unknown, fmt.Sprintf("%q", k))
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)
	return fmt.Errorf("%s does not take %s", tool.Name, strings.Join(unknown, ", "))
}

// ownedBy refuses a resource the project does not own.
func ownedBy(kind string, id, owner, projectID uint64) (uint64, error) {
	if owner != projectID {
		return 0, fmt.Errorf(
			"%s %d does not belong to project %d; project tools act only on what the project owns",
			kind, id, projectID,
		)
	}
	return id, nil
}

// groupToolNamer is a registrar that rewrites the tool names one group reads.
type groupToolNamer interface {
	SetGroupToolNames(g hmcp.Group, fn func(string) string)
}

// buildCapture is the registrar the source handlers are built against. It keeps
// each declaration and handler, and answers the registry questions a handler
// asks at call time (the agent handler checks tool names) from the real one.
// Where the real one cannot answer, every name and group passes, which is what
// the handler does with a registrar it cannot ask.
type buildCapture struct {
	reg   toolRegistrar
	tools map[string]capturedTool
}

type capturedTool struct {
	tool    mcp.Tool
	title   string
	handler server.ToolHandlerFunc
	opts    []hmcp.RegisterOption
}

func newBuildCapture(reg toolRegistrar) *buildCapture {
	return &buildCapture{reg: reg, tools: map[string]capturedTool{}}
}

func (b *buildCapture) RegisterTool(tool mcp.Tool, title string, handler server.ToolHandlerFunc, opts ...hmcp.RegisterOption) {
	b.tools[tool.Name] = capturedTool{tool: tool, title: title, handler: handler, opts: opts}
}

// RegisterUIResource is a no-op: the originals register the resources, and a
// variant's tool points at the same one.
func (b *buildCapture) RegisterUIResource(hmcp.UIResource) {}

func (b *buildCapture) HasTool(name string) bool {
	if k, ok := b.reg.(knownTools); ok {
		return k.HasTool(name)
	}
	return true
}

func (b *buildCapture) Tools() []mcp.Tool {
	if k, ok := b.reg.(knownTools); ok {
		return k.Tools()
	}
	return nil
}

func (b *buildCapture) ToolNamesIn(group, maxRisk string) []string {
	if l, ok := b.reg.(groupLister); ok {
		return l.ToolNamesIn(group, maxRisk)
	}
	return []string{group}
}
