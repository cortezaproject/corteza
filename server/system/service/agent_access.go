package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	autoService "github.com/crusttech/human/server/automation/service"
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
	agentGrantGroups = []string{"configuring", "usage"}
	agentGrantRisks  = []string{"read", "write", "destructive"}
)

// agentDefaultGrantRisk is what a group grant without a risk permits.
const agentDefaultGrantRisk = "read"

// agentToolRegistry is the registry agent tool grants are checked against; nil
// when none is wired up.
// ErrAgentAccessIDMissing marks an access entry that names no TAQ or workflow.
var ErrAgentAccessIDMissing = errors.New(`"id" is required`)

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
	if err := ValidateAgentTools(reg, a); err != nil {
		return err
	}
	return ValidateAgentAutomations(ctx, a)
}

// ValidateAgentAutomations refuses a TAQ or workflow entry with no ID or one
// that cannot be found. The existence check stands down when the automation
// services are not wired up.
func ValidateAgentAutomations(ctx context.Context, a *types.Agent) error {
	for i, t := range a.Access.TAQs {
		if t.ID == 0 {
			return fmt.Errorf(`access.taqs[%d]: %w — the TAQ this entry lets the agent run`, i, ErrAgentAccessIDMissing)
		}
		if svc := autoService.DefaultNgAutomation; svc != nil {
			if _, err := svc.FindByID(ctx, t.ID); err != nil {
				return fmt.Errorf(
					"access.taqs[%d]: no TAQ with ID %d. A TAQ the runtime cannot find is skipped in silence, so the agent would simply not have it: %w",
					i, t.ID, err,
				)
			}
		}
	}

	for i, w := range a.Access.Workflows {
		if w.ID == 0 {
			return fmt.Errorf(`access.workflows[%d]: %w — the workflow this entry lets the agent run`, i, ErrAgentAccessIDMissing)
		}
		if svc := autoService.DefaultWorkflow; svc != nil {
			if _, err := svc.FindByID(ctx, w.ID); err != nil {
				return fmt.Errorf(
					"access.workflows[%d]: no workflow with ID %d. The agent is still handed automation_workflow_exec, so this fails when it calls it: %w",
					i, w.ID, err,
				)
			}
		}
	}

	return nil
}

// ValidateAgentTools refuses a tool grant naming a tool the registry does not
// know, or a group grant that is malformed or covers nothing.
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
