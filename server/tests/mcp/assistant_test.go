package mcp_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/system/agentic/systemagents"
)

var (
	promptToolName  = regexp.MustCompile(`\b(?:compose|system|automation)_[a-z_]+\b`)
	promptSkillName = regexp.MustCompile(`\{"skill": "([a-z_]+)"\}`)
)

// TestShippedAgentsReachWhatTheirPromptsName holds each shipped agent's prompt
// to its grants: every tool it tells the model to call is one the agent's
// groups reach, and every skill it names is in the library.
func TestShippedAgentsReachWhatTheirPromptsName(t *testing.T) {
	reg := buildRegistry(t)
	lib := skillLibrary(t)

	skillNames := map[string]bool{}
	for _, s := range lib.All() {
		skillNames[s.Name] = true
	}

	for _, def := range systemagents.Catalogue {
		granted := map[string]bool{}
		for _, g := range def.Tools {
			if g.Group == "" {
				continue
			}
			for _, name := range reg.ToolNamesIn(hmcp.Group(g.Group), hmcp.Risk(g.MaxRisk)) {
				granted[name] = true
			}
		}
		for _, g := range def.Tools {
			if g.Permission == "deny" {
				delete(granted, g.Name)
			}
		}

		for _, name := range promptToolName.FindAllString(def.Prompt, -1) {
			require.Truef(t, granted[name], "%s's prompt names %s, which its grants do not reach", def.Handle, name)
		}
		for _, m := range promptSkillName.FindAllStringSubmatch(def.Prompt, -1) {
			require.Truef(t, skillNames[m[1]], "%s's prompt names skill %q, which the library does not hold", def.Handle, m[1])
		}
	}
}

// TestAssistantDeniesToolsThatExist holds the Assistant's deny list to the
// registry: a renamed tool would otherwise slip back in through its group.
func TestAssistantDeniesToolsThatExist(t *testing.T) {
	reg := buildRegistry(t)
	inGroups := map[string]bool{}
	for _, g := range []hmcp.Group{hmcp.GroupUsage, hmcp.GroupConfiguring, hmcp.GroupProject} {
		for _, name := range reg.ToolNamesIn(g, hmcp.RiskDestructive) {
			inGroups[name] = true
		}
	}
	for _, name := range systemagents.AssistantDenied {
		require.Truef(t, inGroups[name], "the Assistant denies %s, which no group it is granted holds", name)
	}
}
