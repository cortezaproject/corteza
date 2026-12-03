package mcpkit

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type (
	registeredTool struct {
		Tool        mcp.Tool
		Handler     server.ToolHandlerFunc
		InputSchema map[string]any
		Title       string
		Hidden      bool
		Available   func() bool // optional; if set, tool is skipped when it returns false
		// Previews says the handler answers a preview call (WithPreview).
		Previews bool
	}

	registeredResource struct {
		Resource mcp.Resource
		Handler  server.ResourceHandlerFunc
	}

	Registry struct {
		tools     map[string]registeredTool
		resources map[string]registeredResource
		// The UI resources registered, by whether MCP clients are served them.
		publicUI     map[string]bool
		privateUI    map[string]bool
		chatUI       map[string]bool
		instructions []string
		classify     Classifier
		groupNames   map[Group]func(string) string
		itemAccess   atomic.Pointer[ItemAccess]
	}

	// RegisterOption adjusts how a tool is registered. These are
	// registration-time concerns — on which surface a tool appears — as
	// opposed to tool-definition concerns (group, risk, annotations), which
	// travel on the mcp.Tool itself via the options in tool_options.go.
	RegisterOption func(*registeredTool)
)

// Hidden marks a tool as in-process only: the agentic runtime can see and call
// it, remote MCP clients cannot. See NewMCPServer for how this is enforced.
func Hidden() RegisterOption {
	return func(t *registeredTool) { t.Hidden = true }
}

// Available gates a tool on a runtime predicate. It is re-evaluated on every
// listing, so it may depend on live state (a health check, an option).
func Available(fn func() bool) RegisterOption {
	return func(t *registeredTool) { t.Available = fn }
}

// ToolAliases maps old tool names to their current equivalents.
// Add entries here when a tool is renamed so existing agents keep working.
//
// Aliases matter for the in-process surface only: agent definitions store tool
// names by value, so a rename would otherwise strand them. Remote MCP clients
// list tools live and never hold a stale name, which is why aliases are
// deliberately not registered with the mcp-go server — doing so would
// advertise every historical name to every client. A remote call by one still
// runs as the tool it names (redirectUnknownTools).
//
// Keep in sync with server/system/agentic/policy/policy.go; the structural
// test asserts the two maps agree.
var ToolAliases = map[string]string{
	"compose_namespace_list": "compose_namespace_lookup",
	"compose_module_list":    "compose_module_lookup",
}

// ResolveToolAlias returns the current tool name for a given name, resolving any alias.
func ResolveToolAlias(name string) string {
	if alias, ok := ToolAliases[name]; ok {
		return alias
	}
	return name
}

func NewRegistry() *Registry {
	return &Registry{
		tools:     make(map[string]registeredTool),
		resources: make(map[string]registeredResource),
		publicUI:  make(map[string]bool),
		privateUI: make(map[string]bool),
		chatUI:    make(map[string]bool),
	}
}

// inputSchema flattens a tool's declared schema into the shape the agentic
// runtime hands to an LLM.
func inputSchema(tool mcp.Tool) map[string]any {
	schema := map[string]any{
		"type":       tool.InputSchema.Type,
		"properties": tool.InputSchema.Properties,
	}
	if len(tool.InputSchema.Required) > 0 {
		schema["required"] = tool.InputSchema.Required
	}
	return schema
}

// RegisterTool adds a tool to the registry.
//
// Registration happens once, at boot. A duplicate name is a programming error —
// two handlers claiming one name would otherwise produce a green build with one
// tool missing — so it panics rather than returning an error no caller checks.
func (r *Registry) RegisterTool(tool mcp.Tool, title string, handler server.ToolHandlerFunc, opts ...RegisterOption) {
	if _, exists := r.tools[tool.Name]; exists {
		panic(fmt.Sprintf("mcp: duplicate tool registration for %q", tool.Name))
	}

	t := registeredTool{
		Tool:        tool,
		Handler:     r.withItemAccess(tool.Name, handler),
		InputSchema: inputSchema(tool),
		Title:       title,
	}
	for _, opt := range opts {
		opt(&t)
	}

	r.tools[tool.Name] = t
}

// Tools returns every registered tool definition, sorted by name.
// Tools returns the registered tool definitions whole — Meta and annotations
// included. The structural test and the coverage matrix need exactly those,
// which is why this exists next to the projections that drop them.
func (r *Registry) Tools() []mcp.Tool {
	out := make([]mcp.Tool, 0, len(r.tools))
	for _, t := range r.tools {
		out = append(out, t.Tool)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// IsHidden reports whether a tool is registered as in-process only.
func (r *Registry) IsHidden(name string) bool {
	t, ok := r.tools[ResolveToolAlias(name)]
	return ok && t.Hidden
}

func (r *Registry) HasTool(name string) bool {
	_, ok := r.tools[ResolveToolAlias(name)]
	return ok
}

// AddInstructions appends a paragraph to what the server tells a client at
// initialize, after its own. It is plain text: whatever registers tools may
// say when to reach for them, and the server stays ignorant of what it says.
func (r *Registry) AddInstructions(text string) {
	if text = strings.TrimSpace(text); text != "" {
		r.instructions = append(r.instructions, text)
	}
}

// Instructions is every paragraph added, in the order it was added.
func (r *Registry) Instructions() []string {
	return append([]string(nil), r.instructions...)
}

func (r *Registry) RegisterResource(resource mcp.Resource, handler server.ResourceHandlerFunc) {
	r.resources[resource.URI] = registeredResource{Resource: resource, Handler: handler}
}

// ToolDef is a registered tool reduced to what a consumer outside this package
// needs to describe it: no Meta, no annotations, no handler.
type ToolDef struct {
	Name        string
	Title       string
	Description string
	InputSchema map[string]any

	// The tool's own classification, carried so a caller choosing tools can
	// group them and say what allowing one costs. Selecting tools to RUN does
	// not need either; selecting tools to GRANT does.
	Groups []Group
	Risk   Risk
}

// Select returns the definitions for the named tools, or every non-hidden
// available tool when names is nil.
//
// It exists because the agentic runtime wants these projected into its own Tool
// type, which this package cannot name — so it hands out the parts and lets the
// caller build its own shape. Unknown names are an error rather than a silent
// omission: an agent configured with a tool that does not exist should be told,
// not quietly given a shorter list.
func (r *Registry) Select(names []string) ([]ToolDef, error) {
	isAvailable := func(t registeredTool) bool {
		return t.Available == nil || t.Available()
	}

	def := func(t registeredTool) ToolDef {
		return ToolDef{
			Name:        t.Tool.Name,
			Title:       t.Title,
			Description: t.Tool.Description,
			InputSchema: t.InputSchema,
			Groups:      GroupsOf(t.Tool),
			Risk:        RiskOf(t.Tool),
		}
	}

	// nil means no filter — every non-hidden registered tool.
	if names == nil {
		out := make([]ToolDef, 0, len(r.tools))
		for _, t := range r.tools {
			if t.Hidden || !isAvailable(t) {
				continue
			}
			out = append(out, def(t))
		}
		return out, nil
	}

	out := make([]ToolDef, 0, len(names))
	for _, name := range names {
		t, ok := r.tools[ResolveToolAlias(name)]
		if !ok {
			return nil, fmt.Errorf("tool not found: %s", name)
		}
		if !isAvailable(t) {
			continue
		}
		out = append(out, def(t))
	}
	return out, nil
}

func (r *Registry) ExecuteTool(ctx context.Context, toolName string, args map[string]any) (any, error) {
	res, _, err := r.execute(ctx, toolName, args)
	return res, err
}

// ExecuteToolWithView runs a tool as ExecuteTool does and also returns the page
// @Human's chat draws its result with: nil for a tool linked to no page the
// chat draws, for a call that failed, and for a result its handler attached no
// view data to, which has nothing to draw.
//
// A drawn result comes back without the keys its handler named WithViewOnly.
func (r *Registry) ExecuteToolWithView(ctx context.Context, toolName string, args map[string]any) (any, *ToolView, error) {
	res, view, err := r.execute(ctx, toolName, args)
	if obj, ok := res.(map[string]any); ok && view != nil {
		for _, k := range view.viewOnly {
			delete(obj, k)
		}
	}
	return res, view, err
}

func (r *Registry) execute(ctx context.Context, toolName string, args map[string]any) (res any, view *ToolView, err error) {
	// A handler that panics fails its call, not the process: an agent's run
	// may sit in a background automation, where nothing else would catch it.
	defer func() {
		if p := recover(); p != nil {
			res, view, err = nil, nil, fmt.Errorf("tool %s failed unexpectedly: %v", toolName, p)
		}
	}()

	// Resolve first: agent definitions store tool names by value, so a stored
	// pre-rename name reaches dispatch verbatim. GetTools and HasTool already
	// resolve, so without this an aliased tool lists fine and fails on call.
	toolName = ResolveToolAlias(toolName)

	t, ok := r.tools[toolName]
	if !ok {
		return nil, nil, fmt.Errorf("tool not found: %s", toolName)
	}

	req := mcp.CallToolRequest{}
	req.Params.Name = toolName
	req.Params.Arguments = args

	result, err := t.Handler(ctx, req)
	if err != nil {
		return nil, nil, err
	}

	if uri := UIOf(t.Tool); r.chatUI[uri] && !result.IsError && result.Meta != nil {
		if data := result.Meta.AdditionalFields[MetaViewData]; data != nil {
			shown, _ := result.Meta.AdditionalFields[MetaViewShown].(string)
			only, _ := result.Meta.AdditionalFields[MetaViewOnly].([]string)
			view = &ToolView{Resource: uri, Data: data, Shown: shown, viewOnly: only}
		}
	}

	for _, c := range result.Content {
		switch v := c.(type) {
		case mcp.TextContent:
			var parsed any
			if err := json.Unmarshal([]byte(v.Text), &parsed); err == nil {
				return parsed, view, nil
			}
			return v.Text, view, nil
		default:
			return nil, nil, fmt.Errorf("tool %q returned unsupported content type %T", toolName, c)
		}
	}

	return nil, view, nil
}

// ToolNamesIn returns the names of every registered tool in the group whose
// risk is at or below the ceiling, sorted.
//
// An untagged risk never qualifies (Risk.AtOrBelow says so), so a tool that
// forgot to declare one cannot be swept into a grant by accident. Hidden and
// unavailable tools are left out for the same reason they are left out of a
// listing: nothing can call them.
func (r *Registry) ToolNamesIn(group Group, maxRisk Risk) []string {
	out := make([]string, 0, len(r.tools))

	for _, t := range r.tools {
		if t.Hidden || (t.Available != nil && !t.Available()) {
			continue
		}

		if !slices.Contains(GroupsOf(t.Tool), group) {
			continue
		}

		if !RiskOf(t.Tool).AtOrBelow(maxRisk) {
			continue
		}

		out = append(out, t.Tool.Name)
	}

	sort.Strings(out)
	return out
}
