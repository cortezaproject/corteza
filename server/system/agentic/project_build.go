package agentic

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/policy"
	"github.com/crusttech/human/server/system/agentic/skills"
	"slices"
	"sort"
	"strconv"
	"strings"

	autoAgentic "github.com/crusttech/human/server/automation/agentic"
	cmpAgentic "github.com/crusttech/human/server/compose/agentic"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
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
//   - an agent, chatbot, custom application, role, TAQ, workflow or trigger
//     carries a ProjectID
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

	// run marks a tool that executes the resource. The project is checked but
	// not carried on the context: what runs is not building the project.
	run bool

	// chainWide marks a write shared by every version of the project, which
	// any version takes, not only a draft.
	chainWide bool
}

// buildKind groups the sources of one resource. resolve is nil for a compose
// kind, which is confined by its namespace alone; byRef resolves the reference
// arguments that name a resource of another kind.
type buildKind struct {
	resolve buildRef
	byRef   map[string]buildRef
	sources []buildSource
}

func src(name string, refs ...string) buildSource { return buildSource{name: name, refs: refs} }

func runSrc(name string, refs ...string) buildSource {
	return buildSource{name: name, refs: refs, run: true}
}

func chainSrc(name string, refs ...string) buildSource {
	return buildSource{name: name, refs: refs, chainWide: true}
}

// projectBuildKinds is every tool that gets a project variant.
//
// Left out: compose_namespace_* (the project owns its namespace),
// compose_page_block_schema (takes no namespace; the project group lists it
// as it is), and permissions (a rule's resource can name anything on the
// instance).
var projectBuildKinds = []buildKind{
	{sources: []buildSource{
		src("compose_module_lookup"), src("compose_module_create"), src("compose_module_update"),
		src("compose_module_delete"), src("compose_module_undelete"),
	}},
	{sources: []buildSource{
		src("compose_page_lookup"), src("compose_page_create"), src("compose_page_update"),
		src("compose_page_delete"), src("compose_page_undelete"), src("compose_page_reorder"),
		src("compose_page_remove_blocks"),
	}},
	{sources: []buildSource{
		src("compose_page_layout_lookup"), src("compose_page_layout_create"),
		src("compose_page_layout_update"), src("compose_page_layout_delete"),
	}},
	{sources: []buildSource{
		src("compose_chart_lookup"), src("compose_chart_create"), src("compose_chart_update"),
		src("compose_chart_delete"), src("compose_chart_undelete"),
	}},
	{sources: []buildSource{
		src("compose_record_lookup"), src("compose_record_report"), src("compose_record_draft"),
		src("compose_record_create"), src("compose_record_update"), src("compose_record_delete"),
		src("compose_record_undelete"),
	}},
	{resolve: agentInProject, sources: []buildSource{
		src("system_agent_lookup", "agent"), src("system_agent_create"), src("system_agent_update", "agent"),
		src("system_agent_delete", "agent"), src("system_agent_undelete", "agentID"),
		runSrc("system_agent_exec", "agent"),
	}},
	{resolve: chatbotInProject, sources: []buildSource{
		src("system_chatbot_lookup", "chatbot"), src("system_chatbot_create"),
		src("system_chatbot_update", "chatbot"), src("system_chatbot_delete", "chatbot"),
		src("system_chatbot_undelete", "chatbotID"), src("system_chatbot_regenerate_key", "chatbot"),
	}},
	{resolve: applicationInProject, sources: []buildSource{
		src("system_application_lookup", "application"), src("system_application_create"),
		src("system_application_update", "application"), src("system_application_delete", "application"),
		src("system_application_undelete", "applicationID"),
		src("system_application_source_get", "application"), src("system_application_source_set", "application"),
	}},
	{resolve: roleInProject, sources: []buildSource{
		src("system_role_lookup", "role"), src("system_role_create"), src("system_role_update", "role"),
		src("system_role_delete", "role"), src("system_role_undelete", "roleID"),
		src("system_role_archive", "role"), src("system_role_unarchive", "role"),
		src("system_role_member_list", "role"), chainSrc("system_role_member_add", "role"),
		chainSrc("system_role_member_remove", "role"), src("system_role_clone_rules", "role", "targetRole"),
	}},
	{resolve: taqInProject, sources: []buildSource{
		src("automation_taq_lookup", "taq"), src("automation_taq_create"), src("automation_taq_update", "taq"),
		src("automation_taq_delete", "taq", "taqID"), src("automation_taq_undelete", "taqID"),
		runSrc("automation_taq_exec", "taq"), src("automation_taq_executions", "taq"),
		src("automation_taq_execution_trace", "taq"),
	}},
	{resolve: workflowInProject, sources: []buildSource{
		src("automation_workflow_lookup", "workflow"), src("automation_workflow_create"),
		src("automation_workflow_update", "workflow"), src("automation_workflow_delete", "workflow"),
		src("automation_workflow_undelete", "workflowID"), runSrc("automation_workflow_exec", "workflow"),
	}},
	{resolve: triggerInProject, byRef: map[string]buildRef{"workflow": workflowInProject}, sources: []buildSource{
		src("automation_trigger_lookup", "triggerID", "workflow"), src("automation_trigger_create", "workflow"),
		src("automation_trigger_update", "triggerID", "workflow"), src("automation_trigger_delete", "triggerID"),
		src("automation_trigger_undelete", "triggerID"),
	}},
}

const (
	scopedByNamespace = "Scoped to a project: resolves the project's namespace and links what it creates to the project."
	scopedByColumn    = "Scoped to a project: links what it creates to the project and refuses anything the project does not own."

	projectIDParam = "ID of the project, as a string. Only a draft project can be changed; reads work on any revision."

	chainWideNote      = "Who holds a project role is shared by every version of the project: the change is made on the role of the same handle in every live version, and works on a published version as well as on the draft."
	chainWideProjectID = "ID of any version of the project, as a string: role membership is shared by every version, so a published one works too."
)

// ProjectBuildHandler registers the project variant of every build tool.
//
// The source handlers are constructed against a registrar that captures their
// declarations instead of registering them; the originals are registered by
// their own constructors in boot.
func ProjectBuildHandler(reg toolRegistrar, agents projectBuildAgents) {
	sources := buildSources(reg, agents)

	for _, k := range projectBuildKinds {
		for _, s := range k.sources {
			c, ok := sources.tools[s.name]
			if !ok {
				panic(fmt.Sprintf("mcp: project build source %q is not registered", s.name))
			}
			tool := projectBuildTool(c.tool, k.resolve != nil)
			if s.chainWide {
				chainWideTool(&tool)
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
// version takes. The variant's property map is its own copy.
func chainWideTool(t *mcp.Tool) {
	t.InputSchema.Properties["projectID"] = map[string]any{"type": "string", "description": chainWideProjectID}
	t.Description = strings.TrimSpace(t.Description) + " " + chainWideNote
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
		if write && !s.chainWide {
			p, err = requireDraftProject(ctx, projectID)
		} else if p, err = findProject(ctx, projectID); err != nil {
			err = toolkit.Errf("project lookup", err)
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

		req.Params.Name = c.tool.Name
		req.Params.Arguments = fwd
		return c.handler(ctx, req)
	}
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
