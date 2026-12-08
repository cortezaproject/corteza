package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	autoService "github.com/crusttech/human/server/automation/service"
	pkgErrors "github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/projectref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

type (
	// AgentToolCatalog is the part of a tool registry that tells a real tool
	// name from a typo.
	AgentToolCatalog interface {
		HasTool(name string) bool
		Tools() []mcp.Tool
	}

	// AgentToolGroups is the part of a tool registry that expands a group grant.
	AgentToolGroups interface {
		ToolNamesIn(group, maxRisk string) []string
	}
)

// What a grant may name. Mirrors mcpkit's Group and Risk without importing the
// vocabulary; "development" is the developer MCP's surface, not grantable.
var (
	agentGrantGroups = []string{"configuring", "usage", "project"}
	agentGrantRisks  = []string{"read", "write", "destructive"}
)

// agentDefaultGrantRisk is what a group grant without a risk permits.
const agentDefaultGrantRisk = "read"

// ErrAgentAccessMintedName marks a malformed "taq_<id>" / "workflow_<id>"
// entry.
var ErrAgentAccessMintedName = errors.New("invalid TAQ or workflow grant")

// agentToolRegistry is the registry agent tool grants are checked against; nil
// when none is wired up.
func agentToolRegistry() any {
	if DefaultMCPRegistry == nil {
		return nil
	}
	return DefaultMCPRegistry
}

// ValidateAgentAccess refuses an agent whose access names a tool the registry
// does not know, or a TAQ / workflow that does not exist. A registry that is
// not an AgentToolCatalog skips the tool check.
//
// The runtime resolves an agent's whole allow-list at once and fails on the
// first unknown name, while a dangling automation ID is skipped in silence;
// both only surface when the agent runs, so they are checked where written.
func ValidateAgentAccess(ctx context.Context, reg any, a *types.Agent) error {
	if err := ValidateAgentAutomations(ctx, a); err != nil {
		return err
	}
	return ValidateAgentTools(reg, a)
}

// ValidateAgentAutomations refuses a "taq_<id>" or "workflow_<id>" entry whose
// ID does not parse, that also names a group or risk, or whose TAQ or workflow
// cannot be found. The existence check stands down when the automation
// services are not wired up.
func ValidateAgentAutomations(ctx context.Context, a *types.Agent) error {
	for i, t := range a.Access.Tools {
		m, ok := types.ParseAgentMintedTool(t.Name)
		if !ok {
			continue
		}

		if m.ID == 0 {
			prefix := types.AgentToolTAQPrefix
			if m.Workflow {
				prefix = types.AgentToolWorkflowPrefix
			}
			return fmt.Errorf(
				"access.tools[%d]: %w — %q names no %s ID; a %s is granted as \"%s<id>\", by its numeric ID",
				i, ErrAgentAccessMintedName, t.Name, m.Kind(), m.Kind(), prefix,
			)
		}
		if t.Group != "" || t.MaxRisk != "" {
			return fmt.Errorf(
				`access.tools[%d]: %w — %q grants one %s, so it takes no "group" or "maxRisk"`,
				i, ErrAgentAccessMintedName, t.Name, m.Kind(),
			)
		}

		if m.Workflow {
			if svc := autoService.DefaultWorkflow; svc != nil {
				wf, err := svc.FindByID(ctx, m.ID)
				if err != nil {
					return fmt.Errorf(
						"access.tools[%d]: no workflow with ID %d. The agent would be handed a tool that fails when it calls it: %w",
						i, m.ID, err,
					)
				}
				if err = agentRefInProject(a, "access.tools", i, "workflow", m.ID, wf.ProjectID); err != nil {
					return err
				}
			}
			continue
		}

		if svc := autoService.DefaultNgAutomation; svc != nil {
			taq, err := svc.FindByID(ctx, m.ID)
			if err != nil {
				return fmt.Errorf(
					"access.tools[%d]: no TAQ with ID %d. A TAQ the runtime cannot find is skipped in silence, so the agent would simply not have it: %w",
					i, m.ID, err,
				)
			}
			if err = agentRefInProject(a, "access.tools", i, "TAQ", m.ID, taq.ProjectID); err != nil {
				return err
			}
		}
	}

	return nil
}

// ValidateAgentKnowledgeBases refuses a project agent naming a knowledge base
// that does not exist or that another project owns. An agent in no project is
// not checked.
func ValidateAgentKnowledgeBases(ctx context.Context, s store.KnowledgeBases, a *types.Agent) error {
	if a.ProjectID == 0 || s == nil {
		return nil
	}

	for i, id := range a.Behavior.KnowledgeBases {
		kb, err := store.LookupKnowledgeBaseByID(ctx, s, id)
		if pkgErrors.IsNotFound(err) {
			return fmt.Errorf("behavior.knowledgeBases[%d]: no knowledge base with ID %d", i, id)
		}
		if err != nil {
			return err
		}
		if err = agentRefInProject(a, "behavior.knowledgeBases", i, "knowledge base", id, kb.ProjectID); err != nil {
			return err
		}
	}

	return nil
}

// agentRefInProject refuses a reference from a project agent to a resource
// another project owns; global resources (project 0) are shared.
func agentRefInProject(a *types.Agent, path string, i int, kind string, id, owner uint64) error {
	return projectref.Check(a.ProjectID, owner, "agent", fmt.Sprintf("%s[%d]", path, i), kind, id)
}

// ValidateAgentNamespaces refuses a project agent whose access names another
// project's namespace, in its own scope or in a tool's.
func ValidateAgentNamespaces(ctx context.Context, s store.ComposeNamespaces, a *types.Agent) error {
	if a.ProjectID == 0 || s == nil {
		return nil
	}

	check := func(path string, i int, nsID uint64) error {
		if nsID == 0 {
			return nil
		}
		ns, err := store.LookupComposeNamespaceByID(ctx, s, nsID)
		if pkgErrors.IsNotFound(err) {
			// A scope naming no namespace reaches nothing; it is not a foreign one.
			return nil
		}
		if err != nil {
			return err
		}
		return agentRefInProject(a, path, i, "namespace", nsID, ns.ProjectID)
	}

	for i, al := range a.Access.Allow {
		if err := check("access.allow", i, al.NamespaceID); err != nil {
			return err
		}
	}
	for t, tool := range a.Access.Tools {
		for i, al := range tool.Allow {
			if err := check(fmt.Sprintf("access.tools[%d].allow", t), i, al.NamespaceID); err != nil {
				return err
			}
		}
	}

	return nil
}

// ValidateAgentModules refuses an access entry naming a module that is not in
// the entry's namespace. The runtime matches the namespace first and the module
// within it, so such a module grants nothing and the entry reads as if it did.
func ValidateAgentModules(ctx context.Context, s store.ComposeModules, a *types.Agent) error {
	if s == nil {
		return nil
	}

	check := func(path string, i int, al types.AgentAccessAllow) error {
		if al.NamespaceID == 0 {
			return nil
		}
		for _, modID := range al.ModuleIDs {
			mod, err := store.LookupComposeModuleByID(ctx, s, modID)
			if pkgErrors.IsNotFound(err) {
				return fmt.Errorf("%s[%d]: module %d does not exist", path, i, modID)
			}
			if err != nil {
				return err
			}
			if mod.NamespaceID != al.NamespaceID {
				return fmt.Errorf(
					"%s[%d]: module %d (%q) is in namespace %d, not %d — an entry's modules are its namespace's",
					path, i, modID, mod.Handle, mod.NamespaceID, al.NamespaceID,
				)
			}
		}
		return nil
	}

	for i, al := range a.Access.Allow {
		if err := check("access.allow", i, al); err != nil {
			return err
		}
	}
	for t, tool := range a.Access.Tools {
		for i, al := range tool.Allow {
			if err := check(fmt.Sprintf("access.tools[%d].allow", t), i, al); err != nil {
				return err
			}
		}
	}

	return nil
}

// ValidateAgentTools refuses a tool grant naming a tool the registry does not
// know, or a group grant that is malformed or covers nothing. A "taq_<id>" or
// "workflow_<id>" name is not the registry's; ValidateAgentAutomations checks it.
func ValidateAgentTools(reg any, a *types.Agent) error {
	cat, ok := reg.(AgentToolCatalog)
	if !ok {
		return nil
	}

	for i, t := range a.Access.Tools {
		// A grant names one tool, or a group and a risk ceiling standing for
		// every tool in it.
		if t.Group != "" {
			if err := validateAgentGrantGroup(i, t, reg); err != nil {
				return err
			}
			continue
		}

		if strings.TrimSpace(t.Name) == "" {
			return fmt.Errorf(`access.tools[%d]: needs a "name" (one tool) or a "group" (every tool in it, capped by "maxRisk")`, i)
		}
		if cat.HasTool(t.Name) {
			continue
		}
		// A denied tool is never offered, so a name the registry does not
		// know denies nothing and breaks nothing.
		if t.Permission == "deny" {
			continue
		}
		if m, minted := types.ParseAgentMintedTool(t.Name); minted && m.ID != 0 {
			continue
		}

		msg := fmt.Sprintf(
			"access.tools[%d]: no tool named %q. An agent's allow-list is resolved as a whole, "+
				"so one unknown name stops the agent running at all",
			i, t.Name,
		)
		if near := NearestToolNames(t.Name, cat.Tools()); len(near) > 0 {
			return fmt.Errorf("%s. Did you mean %s?", msg, strings.Join(quoteToolNames(near), " or "))
		}
		return fmt.Errorf("%s", msg)
	}

	return nil
}

// validateAgentGrantGroup checks a group grant names a real group and risk,
// and that the pair stands for at least one tool.
func validateAgentGrantGroup(i int, t types.AgentAccessTool, reg any) error {
	if t.Name != "" {
		return fmt.Errorf(
			`access.tools[%d]: set "name" or "group", not both — %q would be granted twice over and it is not clear which scope wins`,
			i, t.Name,
		)
	}

	if !slices.Contains(agentGrantGroups, t.Group) {
		return fmt.Errorf(
			"access.tools[%d]: group %q is not one of %s",
			i, t.Group, strings.Join(quoteToolNames(agentGrantGroups), ", "),
		)
	}

	risk := t.MaxRisk
	if risk == "" {
		risk = agentDefaultGrantRisk
	}

	if !slices.Contains(agentGrantRisks, risk) {
		return fmt.Errorf(
			"access.tools[%d]: maxRisk %q is not one of %s",
			i, t.MaxRisk, strings.Join(quoteToolNames(agentGrantRisks), ", "),
		)
	}

	lister, ok := reg.(AgentToolGroups)
	if !ok {
		return nil
	}

	if len(lister.ToolNamesIn(t.Group, risk)) == 0 {
		return fmt.Errorf(
			"access.tools[%d]: group %q at maxRisk %q covers no tools, so the entry grants nothing",
			i, t.Group, risk,
		)
	}

	return nil
}

// NearestToolNames returns up to three registered names closest to a misspelt
// one: within two edits, or sharing a prefix.
func NearestToolNames(name string, tools []mcp.Tool) []string {
	want := strings.ToLower(strings.TrimSpace(name))

	type scored struct {
		name string
		dist int
	}
	var out []scored

	for _, t := range tools {
		k := strings.ToLower(t.Name)
		d := editDistance(want, k)
		if d <= 2 || strings.HasPrefix(k, want) || strings.HasPrefix(want, k) {
			out = append(out, scored{t.Name, d})
		}
	}

	if len(out) == 0 {
		return nil
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].dist != out[j].dist {
			return out[i].dist < out[j].dist
		}
		return out[i].name < out[j].name
	})

	names := make([]string, 0, 3)
	for _, s := range out {
		if len(names) == 3 {
			break
		}
		names = append(names, s.name)
	}
	return names
}

// editDistance is Levenshtein, over two rows rather than a full matrix.
func editDistance(a, b string) int {
	if a == b {
		return 0
	}
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}

	prev := make([]int, len(rb)+1)
	curr := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(ra); i++ {
		curr[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			curr[j] = min(prev[j]+1, min(curr[j-1]+1, prev[j-1]+cost))
		}
		prev, curr = curr, prev
	}

	return prev[len(rb)]
}

func quoteToolNames(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}
