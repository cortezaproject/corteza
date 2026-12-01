// Package mcp_test holds the structural assertions that keep the MCP tool
// surface honest as it grows from ~36 tools toward ~200.
//
// It cannot live in server/system/agentic/mcp: every handler package imports
// that package, so a test there that imported the handlers back would close a
// cycle. It lives here instead, as a leaf that imports everything and is
// imported by nothing.
//
// The rules asserted here are specified in
// server/system/agentic/mcp/CONVENTIONS.md; the resource-name table it checks
// against is RESOURCES.md alongside it. When a rule changes, change the spec
// first.
package mcp_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	autoAgentic "github.com/crusttech/human/server/automation/agentic"
	cmpAgentic "github.com/crusttech/human/server/compose/agentic"
	a "github.com/crusttech/human/server/pkg/auth"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	sysAgentic "github.com/crusttech/human/server/system/agentic"
	"github.com/crusttech/human/server/system/agentic/policy"
	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubSigner satisfies the discovery handler's unexported signer interface.
// Discovery registers only when it has a base URL, so the test supplies one
// that is never dialled — registration is all this file cares about.
type stubSigner struct{}

func (stubSigner) Sign(...a.IssueOptFn) ([]byte, error) { return []byte("stub"), nil }

// buildRegistry wires every handler into a fresh registry, mirroring
// app/boot_levels.go. Handlers only touch the registrar at construction, so no
// services or database are needed.
//
// A handler added to boot_levels.go and not added here is invisible to every
// assertion below — TestRegistryMatchesBootWiring guards that.
func buildRegistry(t *testing.T) *hmcp.Registry {
	t.Helper()

	reg := hmcp.NewRegistry()

	cmpAgentic.RecordHandler(reg)
	cmpAgentic.NamespaceHandler(reg, nil)
	cmpAgentic.ModuleHandler(reg, nil)
	cmpAgentic.PageHandler(reg)
	cmpAgentic.PageLayoutHandler(reg)
	cmpAgentic.ChartHandler(reg)
	autoAgentic.TAQHandler(reg)
	autoAgentic.WorkflowHandler(reg)
	autoAgentic.TriggerHandler(reg)
	autoAgentic.EventTypeHandler(reg)
	autoAgentic.ConstructHandler(reg)
	sysAgentic.ReminderHandler(reg)
	sysAgentic.UserHandler(reg)
	sysAgentic.UserGroupHandler(reg)
	sysAgentic.RoleHandler(reg)
	sysAgentic.PermissionHandler(reg)
	sysAgentic.AuthClientHandler(reg)
	sysAgentic.FederationHandler(reg)
	sysAgentic.ApplicationHandler(reg)
	sysAgentic.ThemeHandler(reg)
	sysAgentic.SignupHandler(reg)
	sysAgentic.LinkHandler(reg)
	sysAgentic.ViewHandler(reg)
	sysAgentic.TopbarHandler(reg)
	sysAgentic.AiConversationHandler(reg)
	sysAgentic.ChatHandler(reg)
	sysAgentic.EmailServerHandler(reg)
	sysAgentic.SkillHandler(reg, skillLibrary(t))
	sysAgentic.AgentHandler(reg)
	sysAgentic.LlmProviderHandler(reg)
	sysAgentic.ScriptHandler(reg)
	sysAgentic.ChatbotHandler(reg)
	sysAgentic.LabelHandler(reg)
	sysAgentic.ConnectionHandler(reg)
	sysAgentic.ConfiguredConnectionHandler(reg)
	sysAgentic.ProjectHandler(reg)
	sysAgentic.ProjectBuildHandler(reg, nil)
	sysAgentic.PromotionHandler(reg)
	sysAgentic.DiscoveryHandler(reg, "http://discovery.invalid", stubSigner{})

	return reg
}

// skillLibrary loads the embedded skill library the same way boot does. A
// failure here is a malformed markdown file in the library, not a test problem.
func skillLibrary(t *testing.T) skills.Registry {
	t.Helper()
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)
	return lib
}

// legacyNames are the three shipped tool names that predate the grammar and are
// grandfathered rather than renamed. discovery_search is additionally hardcoded
// in eight places in runtime/executor.go. See CONVENTIONS.md §6.
//
// This list must not grow. A new tool that needs an entry here is a tool named
// wrongly.
var legacyNames = map[string]bool{
	"discovery_search":               true,
	"compose_page_block_schema":      true,
	"automation_taq_execution_trace": true,
}

// validOps is the op vocabulary from CONVENTIONS.md §6. Domain ops are allowed
// beyond this set, so a name failing here is reported rather than failed —
// except that its resource segment must still appear in RESOURCES.md.
var validOps = map[string]bool{
	"lookup": true, "create": true, "update": true,
	"delete": true, "undelete": true, "exec": true,
}

// splitName breaks a tool name into its app, resource and op segments.
//
// The resource segment is snake_case and so contains underscores, which is why
// nothing in the codebase parses tool names structurally — RESOURCES.md is the
// authority. Splitting on the first and last underscore is good enough for the
// assertions here.
func splitName(name string) (app, resource, op string) {
	first := strings.Index(name, "_")
	last := strings.LastIndex(name, "_")
	if first < 0 || first == last {
		return name, "", ""
	}
	return name[:first], name[first+1 : last], name[last+1:]
}

// camelCase converts a snake_case resource segment to the camelCase form a
// param uses: auth_client -> authClient, user_group -> userGroup.
func camelCase(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

func TestToolNamesFollowTheGrammar(t *testing.T) {
	for _, tool := range buildRegistry(t).Tools() {
		if legacyNames[tool.Name] {
			continue
		}

		app, resource, op := splitName(tool.Name)

		assert.Containsf(t, []string{"compose", "automation", "system"}, app,
			"tool %q has an unknown app segment", tool.Name)
		assert.NotEmptyf(t, resource, "tool %q has no resource segment", tool.Name)
		assert.NotEmptyf(t, op, "tool %q has no op segment", tool.Name)

		// Domain ops beyond the standard vocabulary are allowed (§6), so an
		// unrecognised op is reported rather than failed — it is a prompt to
		// check the name was deliberate, not a defect on its own.
		if op != "" && !validOps[op] {
			t.Logf("note: %q uses domain op %q, outside the standard vocabulary", tool.Name, op)
		}

		assert.Equalf(t, strings.ToLower(tool.Name), tool.Name,
			"tool %q is not all lower snake_case; see RESOURCES.md", tool.Name)
	}
}

func TestEveryToolIsTagged(t *testing.T) {
	validGroups := map[hmcp.Group]bool{
		hmcp.GroupDevelopment:   true,
		hmcp.GroupConfiguring:   true,
		hmcp.GroupUsage:         true,
		hmcp.GroupProject:       true,
		hmcp.GroupSitePromotion: true,
	}
	validRisks := map[hmcp.Risk]bool{
		hmcp.RiskRead: true, hmcp.RiskWrite: true, hmcp.RiskDestructive: true,
	}

	for _, tool := range buildRegistry(t).Tools() {
		groups := hmcp.GroupsOf(tool)
		require.NotEmpty(t, groups, "tool %q has no group; see CONVENTIONS.md §3", tool.Name)
		for _, g := range groups {
			assert.True(t, validGroups[g], "tool %q has unknown group %q", tool.Name, g)
		}

		risk := hmcp.RiskOf(tool)
		require.NotEmpty(t, risk, "tool %q has no risk; see CONVENTIONS.md §4", tool.Name)
		assert.True(t, validRisks[risk], "tool %q has unknown risk %q", tool.Name, risk)
	}
}

// TestRiskDrivesAnnotations guards the defect that motivated making WithRisk the
// sole writer of the hints: mcp.NewTool defaults DestructiveHint and
// OpenWorldHint to true, so a tool that does not go through WithRisk advertises
// itself to every client as destructive and open-world.
func TestRiskDrivesAnnotations(t *testing.T) {
	for _, tool := range buildRegistry(t).Tools() {
		risk := hmcp.RiskOf(tool)
		require.NotNil(t, tool.Annotations.ReadOnlyHint, tool.Name)
		require.NotNil(t, tool.Annotations.DestructiveHint, tool.Name)
		require.NotNil(t, tool.Annotations.OpenWorldHint, tool.Name)

		assert.False(t, *tool.Annotations.OpenWorldHint,
			"tool %q claims openWorld; every @Human tool acts on this instance", tool.Name)

		switch risk {
		case hmcp.RiskRead:
			assert.True(t, *tool.Annotations.ReadOnlyHint, "read tool %q is not readOnly", tool.Name)
			assert.False(t, *tool.Annotations.DestructiveHint, "read tool %q claims destructive", tool.Name)
		case hmcp.RiskDestructive:
			assert.True(t, *tool.Annotations.DestructiveHint, "destructive tool %q does not say so", tool.Name)
		case hmcp.RiskWrite:
			assert.False(t, *tool.Annotations.ReadOnlyHint, "write tool %q claims readOnly", tool.Name)
		}
	}
}

// minDescription is a floor, not a standard. It catches "Execute a TAQ" — the
// kind of description that is useless to a caller without the source. Quality
// is a review criterion; see CONVENTIONS.md §8.5.
const minDescription = 200

func TestDescriptionsAreSubstantial(t *testing.T) {
	for _, tool := range buildRegistry(t).Tools() {
		assert.GreaterOrEqualf(t, len(tool.Description), minDescription,
			"tool %q has a %d-char description; a caller without the repo has only this",
			tool.Name, len(tool.Description))
		assert.NotContains(t, tool.Description, "Corteza",
			"tool %q says Corteza; the product is @Human", tool.Name)
	}
}

// referenceParams are the parameters that name another resource. A create
// tool taking one has a prerequisite the caller must resolve, and its
// description has to say which lookup does that: without the repo, the
// description is the only place the dependency is written down.
var referenceParams = []string{
	"namespace", "module", "page", "chart", "layout", "agent", "agentID", "role", "user",
	"userGroup", "llmProvider", "workflow", "taq", "chatbot", "application", "impersonateUser",
}

func TestCreatesNameTheirLookup(t *testing.T) {
	for _, tool := range buildRegistry(t).Tools() {
		if !strings.HasSuffix(tool.Name, "_create") {
			continue
		}
		refs := []string{}
		for _, p := range referenceParams {
			if _, ok := tool.InputSchema.Properties[p]; ok {
				refs = append(refs, p)
			}
		}
		if len(refs) == 0 {
			continue
		}
		assert.Containsf(t, tool.Description, "_lookup",
			"tool %q takes %v but its description names no *_lookup tool to resolve them with", tool.Name, refs)
	}
}

// TestUndeleteTakesWhatItsDeleteTakes: an undelete names what it restores by
// the same argument its delete took, so a caller that just deleted something
// can reverse it with the arguments it already used. Only the ID will do on an
// undelete, since a deleted resource resolves by nothing else.
func TestUndeleteTakesWhatItsDeleteTakes(t *testing.T) {
	tools := map[string]map[string]any{}
	required := map[string][]string{}
	for _, tool := range buildRegistry(t).Tools() {
		tools[tool.Name] = tool.InputSchema.Properties
		required[tool.Name] = tool.InputSchema.Required
	}

	for name := range tools {
		del, ok := strings.CutSuffix(name, "_undelete")
		if !ok {
			continue
		}
		takes, ok := tools[del+"_delete"]
		require.Truef(t, ok, "%s has no %s_delete", name, del)
		for _, p := range required[name] {
			_, ok := takes[p]
			assert.Truef(t, ok, "%s requires %q, which %s_delete does not take", name, p, del)
			if short, ok := strings.CutSuffix(p, "ID"); ok {
				_, named := takes[short]
				assert.Falsef(t, named, "%s requires %q where %s_delete takes %q", name, p, del, short)
			}
		}
	}
}

// TestIDParamsAreDeclaredAsStrings enforces CONVENTIONS.md §8.3. @Human IDs are
// uint64 and exceed JavaScript's safe integer range, so a numeric param would
// silently truncate.
func TestIDParamsAreDeclaredAsStrings(t *testing.T) {
	for _, tool := range buildRegistry(t).Tools() {
		for name, raw := range tool.InputSchema.Properties {
			if !strings.HasSuffix(name, "ID") && !strings.HasSuffix(name, "IDs") {
				continue
			}
			prop, ok := raw.(map[string]any)
			require.Truef(t, ok, "tool %q param %q has an unreadable schema", tool.Name, name)
			assert.Equalf(t, "string", prop["type"],
				"tool %q param %q must be a string to avoid precision loss", tool.Name, name)
		}
	}
}

// TestLookupContract enforces CONVENTIONS.md §8.1.
//
// discovery_search is exempt from paging only: its backing service offsets with
// `from` and returns no cursor, so a pageCursor param would advertise paging
// that cannot work.
func TestLookupContract(t *testing.T) {
	// Tools whose backing data cannot be paged, and why. §8.1's rule is that a
	// lookup must be bounded — not that every lookup must page. Advertising a
	// cursor that cannot be honoured is the failure the rule exists to prevent,
	// so a genuine exemption is safer than a broken cursor.
	//
	// An entry here is a claim about the data source, not a convenience. Both
	// were verified against the source, not assumed.
	noCursor := map[string]bool{
		// Elasticsearch-style API: offsets with `from`, returns no cursor.
		"discovery_search": true,
		// A compile-time constant slice, not a store. Measured at 118 entries
		// and 37 KB — 14% of the JSONResult ceiling — so it returns whole.
		"automation_event_type_lookup": true,
		// The construct library and the workflow function registry are both
		// process-wide in-memory registries with no store behind them. Measured
		// at 13 KB and 44 KB with the webapp's form spec dropped, so both return
		// whole; their own filters narrow them.
		"automation_taq_construct_lookup":     true,
		"automation_workflow_function_lookup": true,
		// One setting holding three themes — general, light, dark — fixed at
		// provisioning. There is no store behind it to page through, and the
		// whole palette is a few hundred bytes.
		"system_theme_lookup": true,
		// The sign-up settings and the outgoing mail servers are a few settings
		// values each, with no store behind them to page through.
		"system_signup_lookup": true,
		"system_topbar_lookup": true,
		// A person's Messaging rooms are assembled in memory from their
		// memberships, with no cursor to page by.
		"system_chat_room_lookup":    true,
		"system_email_server_lookup": true,
		// The Service Desk's approvals are assembled in memory from every
		// readable project's gate requests, with no cursor over them; cut at
		// 'limit' and reported as truncated.
		"system_project_approval_lookup": true,
		// The instance's colour schemes are one setting with no store behind
		// it, a handful of palettes; the built-ins beside them are compiled-in
		// tables listed one family at a time, the largest (brewer) 265 short
		// palettes. Measured at 40 KB for that family, indented — about 15% of
		// the JSONResult ceiling.
		"compose_chart_color_scheme_lookup":        true,
		"system_project_chart_color_scheme_lookup": true,
		// An embedded markdown library, compiled in. Listing it returns a name
		// and a one-line description each, and reading one is deliberately the
		// whole file.
		"system_skill_lookup": true,
		// RBAC keeps its whole rule set in memory as one slice and offers no
		// cursor over it; the rules are read with FindRulesByRoleID, which
		// filters that slice. The tool caps and reports the overflow instead.
		"system_permission_lookup": true,
		// The six project roles are a compile-time list; each carries its
		// matrix and the IDs of the project's members holding it.
		"system_project_member_role_lookup": true,
		// Assembled from the role-member rows of a version's handful of
		// end-user roles, which the store returns whole with no cursor; cut at
		// 'limit' and reported as truncated, narrowed by 'user'.
		"system_project_end_user_lookup": true,
		// One project's privacy notice: a handful of versions, the history
		// without their text; one version's text is asked for by number.
		"system_project_end_user_notice_lookup": true,
		"system_project_governance_lookup":      true,
		"system_project_gate_lookup":            true,
		// Computed from RBAC traces of the version's resources, which RBAC
		// answers from memory with no cursor; cut at 'limit' per role and
		// reported as truncated, narrowed by 'role' and 'kind'.
		"system_project_permission_lookup": true,
	}

	// Of those, the ones that cannot meaningfully bound either. discovery_search
	// still caps result size, so it keeps its `limit`.
	noLimit := map[string]bool{
		"automation_event_type_lookup":          true,
		"automation_taq_construct_lookup":       true,
		"automation_workflow_function_lookup":   true,
		"system_theme_lookup":                   true,
		"system_signup_lookup":                  true,
		"system_topbar_lookup":                  true,
		"system_email_server_lookup":            true,
		"system_skill_lookup":                   true,
		"system_project_member_role_lookup":     true,
		"system_project_end_user_notice_lookup": true,
		"system_project_governance_lookup":      true,
		"system_project_gate_lookup":            true,
		// Same reason as above: one setting and compiled-in tables, narrowed by family.
		"compose_chart_color_scheme_lookup":        true,
		"system_project_chart_color_scheme_lookup": true,
	}

	for _, tool := range buildRegistry(t).Tools() {
		if !strings.HasSuffix(tool.Name, "_lookup") && tool.Name != "discovery_search" {
			continue
		}

		// Only the tool's own reference param must stay optional. A parent-scope
		// param is a different thing and may well be required: listing modules
		// without saying which namespace is meaningless, so
		// compose_module_lookup requires `namespace` and leaves `module` free.
		//
		// The resource segment is snake_case while a param is camelCase, so
		// `auth_client` has to be matched against `authClient`. Comparing the two
		// verbatim silently matched nothing and quietly exempted every
		// multi-word resource from this assertion.
		_, resource, _ := splitName(tool.Name)
		refNames := map[string]bool{
			resource: true, resource + "ID": true,
			camelCase(resource): true, camelCase(resource) + "ID": true,
		}

		for _, req := range tool.InputSchema.Required {
			assert.Falsef(t, refNames[req],
				"lookup %q marks its own reference param %q required, which makes list mode unreachable",
				tool.Name, req)
		}

		if !noLimit[tool.Name] {
			assert.Containsf(t, tool.InputSchema.Properties, "limit",
				"lookup %q declares no limit; an unbounded list can drain a module into the caller's context", tool.Name)
		}

		if !noCursor[tool.Name] {
			assert.Containsf(t, tool.InputSchema.Properties, "pageCursor",
				"lookup %q declares no pageCursor", tool.Name)
		}
	}
}

// TestEveryToolIsClassifiedInPolicy keeps the in-process authorization gate in
// step with the registry. policy.go cannot import the registry (it would close
// the cycle mcp → runtime → policy), so this is the seam that catches a new
// tool arriving with no resource scoping. See CONVENTIONS.md §2.4.
func TestEveryToolIsClassifiedInPolicy(t *testing.T) {
	for _, tool := range buildRegistry(t).Tools() {
		assert.Truef(t, policy.IsClassified(tool.Name),
			"tool %q has no buildResource case and is not in resourceScopeExempt "+
				"(server/system/agentic/policy/policy.go)", tool.Name)
	}
}

func TestAliasMapsAgree(t *testing.T) {
	assert.Equal(t, hmcp.ToolAliases, policy.ToolAliases(),
		"the alias maps in mcp and policy have drifted; both must list every rename")
}

// TestDeclarationsLiveInToolsFiles enforces the file split in CONVENTIONS.md §5:
// reading every *_tools.go must give a complete picture of the tool surface,
// which only holds if no declaration hides in a handler file.
func TestDeclarationsLiveInToolsFiles(t *testing.T) {
	for _, dir := range agenticDirs(t) {
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)

		for _, e := range entries {
			name := e.Name()
			if !strings.HasSuffix(name, "_handler.go") {
				continue
			}
			body, err := os.ReadFile(filepath.Join(dir, name))
			require.NoError(t, err)

			assert.NotContainsf(t, string(body), "mcp.NewTool(",
				"%s declares a tool; declarations belong in the matching _tools.go", filepath.Join(dir, name))
		}
	}
}

// TestRegistryMatchesBootWiring fails when a handler is wired into the app but
// not into buildRegistry, which would silently exempt its tools from every
// assertion in this file.
func TestRegistryMatchesBootWiring(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "server", "app", "boot_levels.go"))
	require.NoError(t, err)

	src := string(body)
	for _, ctor := range []string{
		"RecordHandler(", "NamespaceHandler(", "ModuleHandler(", "PageHandler(",
		"ChartHandler(", "PageLayoutHandler(", "TAQHandler(", "WorkflowHandler(", "TriggerHandler(", "EventTypeHandler(", "ConstructHandler(", "ReminderHandler(",
		"DiscoveryHandler(", "UserHandler(", "UserGroupHandler(", "RoleHandler(", "PermissionHandler(",
		"AuthClientHandler(", "FederationHandler(", "ApplicationHandler(", "ThemeHandler(", "SignupHandler(", "LinkHandler(", "TopbarHandler(", "AiConversationHandler(", "ChatHandler(", "EmailServerHandler(", "SkillHandler(",
		"AgentHandler(", "ChatbotHandler(", "LabelHandler(", "LlmProviderHandler(", "ScriptHandler(", "ProjectHandler(",
		"ConnectionHandler(", "ConfiguredConnectionHandler(",
		"ProjectBuildHandler(", "PromotionHandler(",
	} {
		assert.Containsf(t, src, ctor,
			"buildRegistry wires %s but boot_levels.go does not; one of them is wrong", ctor)
	}

	// The reverse direction: every *Handler( call in the wiring block must be
	// one this test knows about.
	known := map[string]bool{
		"RecordHandler": true, "NamespaceHandler": true, "ModuleHandler": true,
		"PageHandler": true, "ChartHandler": true, "PageLayoutHandler": true, "TAQHandler": true,
		"WorkflowHandler": true, "TriggerHandler": true, "EventTypeHandler": true,
		"ConstructHandler": true,
		"ReminderHandler":  true, "DiscoveryHandler": true,
		"UserHandler": true, "UserGroupHandler": true, "RoleHandler": true,
		"PermissionHandler": true,
		"AuthClientHandler": true, "FederationHandler": true, "ApplicationHandler": true, "ThemeHandler": true,
		"SkillHandler": true, "AgentHandler": true, "ChatbotHandler": true, "LabelHandler": true,
		"LlmProviderHandler": true, "ScriptHandler": true, "SignupHandler": true, "LinkHandler": true, "ViewHandler": true, "TopbarHandler": true, "AiConversationHandler": true, "ChatHandler": true, "EmailServerHandler": true, "ProjectHandler": true, "ProjectBuildHandler": true, "PromotionHandler": true,
		"ConnectionHandler": true, "ConfiguredConnectionHandler": true,
	}
	for _, line := range strings.Split(src, "\n") {
		for _, prefix := range []string{"cmpAgentic.", "autoAgentic.", "sysAgentic."} {
			idx := strings.Index(line, prefix)
			if idx < 0 {
				continue
			}
			rest := line[idx+len(prefix):]
			end := strings.Index(rest, "(")
			if end < 0 {
				continue
			}
			ctor := rest[:end]

			// Only tool handlers matter here. These packages also export
			// non-registry helpers wired elsewhere in boot — NsModResolver
			// serves the agentic runtime, not the MCP registry.
			if !strings.HasSuffix(ctor, "Handler") {
				continue
			}

			assert.Truef(t, known[ctor],
				"boot_levels.go wires %s%s, which buildRegistry does not know about", prefix, ctor)
		}
	}
}

func agenticDirs(t *testing.T) []string {
	t.Helper()
	root := repoRoot(t)
	return []string{
		filepath.Join(root, "server", "compose", "agentic"),
		filepath.Join(root, "server", "automation", "agentic"),
		filepath.Join(root, "server", "system", "agentic"),
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd() // server/tests/mcp
	require.NoError(t, err)
	return filepath.Join(wd, "..", "..", "..")
}

// toolRow is one line of the coverage matrix.
type toolRow struct {
	Name   string
	Groups string
	Risk   string
	Hidden bool
	// When is what has to be true for this tool to be registered at all, empty
	// for the tools every instance has. A caller reading the matrix as the list
	// of what it can call needs to know which entries are not promises.
	When string
}

func rows(t *testing.T, reg *hmcp.Registry) []toolRow {
	tools := reg.Tools()
	conditional := conditionalTools(t)
	out := make([]toolRow, 0, len(tools))
	for _, tool := range tools {
		groups := make([]string, 0, 2)
		for _, g := range hmcp.GroupsOf(tool) {
			groups = append(groups, string(g))
		}
		sort.Strings(groups)
		out = append(out, toolRow{
			Name:   tool.Name,
			Groups: strings.Join(groups, ", "),
			Risk:   string(hmcp.RiskOf(tool)),
			Hidden: reg.IsHidden(tool.Name),
			When:   conditional[tool.Name],
		})
	}
	return out
}

func renderMatrix(t *testing.T, reg *hmcp.Registry) string {
	var b strings.Builder

	b.WriteString("# MCP tool coverage\n\n")
	b.WriteString("Generated. Do not edit by hand — run:\n\n")
	b.WriteString("```sh\ncd server && go test ./tests/mcp/ -run TestToolsMatrix -update\n```\n\n")
	b.WriteString("Resource-to-tool naming is fixed by `RESOURCES.md`; the rules these\n")
	b.WriteString("tools are held to are in `CONVENTIONS.md`.\n\n")
	b.WriteString("This is the registry. Two more tools answer over HTTP and are deliberately\n")
	b.WriteString("not here — `human_tool_search` and `human_tool_load` belong to the transport\n")
	b.WriteString("rather than to @Human, and are added to the MCP server directly\n")
	b.WriteString("(`pkg/mcpkit/server.go`, `registerMetaTools`). A `tools/list` returns them\n")
	b.WriteString("too, so a live listing is two longer than this table.\n\n")

	rr := rows(t, reg)
	fmt.Fprintf(&b, "## Registered tools (%d)\n\n", len(rr))
	b.WriteString("| Tool | Group | Risk | Surface |\n|---|---|---|---|\n")
	for _, r := range rr {
		surface := "both"
		if r.Hidden {
			surface = "in-process"
		}
		if r.When != "" {
			surface += ", conditional"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", r.Name, r.Groups, r.Risk, surface)
	}

	b.WriteString(renderConditional(rr))

	byRisk := map[string]int{}
	byGroup := map[string]int{}
	for _, r := range rr {
		byRisk[r.Risk]++
		byGroup[r.Groups]++
	}

	b.WriteString("\n## Totals\n\n")
	b.WriteString("| Dimension | Value | Tools |\n|---|---|---|\n")
	for _, k := range sortedKeys(byGroup) {
		fmt.Fprintf(&b, "| group | %s | %d |\n", k, byGroup[k])
	}
	for _, k := range sortedKeys(byRisk) {
		fmt.Fprintf(&b, "| risk | %s | %d |\n", k, byRisk[k])
	}

	return b.String()
}

// renderConditional names the tools an instance may not have. Listing them
// beside the rest without saying so advertises a tool a caller cannot call, and
// the failure reads as a broken client rather than as a configuration.
func renderConditional(rr []toolRow) string {
	var b strings.Builder

	rows := make([]toolRow, 0, 2)
	for _, r := range rr {
		if r.When != "" {
			rows = append(rows, r)
		}
	}
	if len(rows) == 0 {
		return ""
	}

	b.WriteString("\n### Conditionally registered\n\n")
	b.WriteString("Present in the table above, but not on every instance.\n\n")
	b.WriteString("| Tool | Registered when |\n|---|---|\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| `%s` | %s |\n", r.Name, r.When)
	}

	return b.String()
}

// conditionalHandlers are the handlers app/boot_levels.go wires inside a
// condition rather than in the flat block, so their tools are on some instances
// and missing from others. The value is what has to be true, in the operator's
// terms; an empty value means the condition is a build invariant rather than a
// setting, and those tools are not marked in the matrix.
//
// TestConditionalWiringIsDocumented reads boot_levels.go and fails when a
// handler is wired conditionally without an entry here.
var conditionalHandlers = map[string]string{
	"DiscoveryHandler": "`DISCOVERY_ENABLED`, `DISCOVERY_BASE_URL` and `DISCOVERY_JWT_SECRET` are all set",
	// The skill library is embedded, so the only way it fails to load is a
	// malformed markdown file in the repository — a broken build, not an
	// instance without the tool.
	"SkillHandler": "",
	// Wired unconditionally, but its tools are listed only while the
	// federation services exist.
	"FederationHandler": "`FEDERATION_ENABLED` is set",
}

// conditionalTools maps a tool name to the condition its handler is wired
// under. Each handler goes into its own registry, which is the only way to ask
// which tools came from which handler — the shared one has no provenance.
func conditionalTools(t *testing.T) map[string]string {
	t.Helper()

	out := map[string]string{}
	for ctor, when := range conditionalHandlers {
		if when == "" {
			continue
		}

		reg := hmcp.NewRegistry()
		switch ctor {
		case "DiscoveryHandler":
			sysAgentic.DiscoveryHandler(reg, "http://discovery.invalid", stubSigner{})
		case "FederationHandler":
			sysAgentic.FederationHandler(reg)
		default:
			t.Fatalf("conditionalHandlers names %s but nothing here builds it", ctor)
		}

		for _, tool := range reg.Tools() {
			out[tool.Name] = when
		}
	}
	return out
}

// TestConditionalWiringIsDocumented catches a handler becoming conditional
// without the matrix saying so. Indentation is the signal: the wiring block
// puts every unconditional handler at one tab, so a deeper one is inside an if
// or an else.
func TestConditionalWiringIsDocumented(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "server", "app", "boot_levels.go"))
	require.NoError(t, err)

	for _, line := range strings.Split(string(body), "\n") {
		if !strings.HasPrefix(line, "\t\t") {
			continue
		}

		for _, prefix := range []string{"cmpAgentic.", "autoAgentic.", "sysAgentic."} {
			idx := strings.Index(line, prefix)
			if idx < 0 {
				continue
			}
			rest := line[idx+len(prefix):]
			end := strings.Index(rest, "(")
			if end < 0 {
				continue
			}
			ctor := rest[:end]
			if !strings.HasSuffix(ctor, "Handler") {
				continue
			}

			_, documented := conditionalHandlers[ctor]
			assert.Truef(t, documented,
				"boot_levels.go wires %s conditionally; add it to conditionalHandlers "+
					"so TOOLS.md does not advertise its tools as always present", ctor)
		}
	}
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Every tool system_link_resolve points a caller at is one the registry has.
func TestLinkResolveNamesRegisteredTools(t *testing.T) {
	have := map[string]bool{}
	for _, tool := range buildRegistry(t).Tools() {
		have[tool.Name] = true
	}
	for kind, name := range sysAgentic.LinkLookupTools() {
		assert.Truef(t, have[name], "%s points at %s, which is not registered", kind, name)
	}
}
