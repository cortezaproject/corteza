package runtime

import (
	"context"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func agentWith(names ...string) *types.Agent {
	tools := make([]types.AgentAccessTool, 0, len(names))
	for _, n := range names {
		tools = append(tools, types.AgentAccessTool{Name: n})
	}
	return &types.Agent{Access: types.AgentAccess{Tools: tools}}
}

// TL;DR: an agent that cannot build a schema is not told to build one.
// Example: the build guidance says not to tell the user something cannot be
// done when creating a namespace, module or record would do it. Handed to a
// read-only agent that is an instruction to attempt what the policy refuses —
// the denial handler already argues against it — and it buries the author's own
// prompt under a page the agent cannot act on.
func TestSystemContextFor(t *testing.T) {
	const buildHeading = "## Building Data Structures"

	t.Run("a read-only agent does not get the build section", func(t *testing.T) {
		out := systemContextFor(agentWith("compose_record_lookup", "compose_record_report"))
		require.NotContains(t, out, buildHeading)
		require.NotContains(t, out, "build:start")
		require.NotContains(t, out, "build:end")
	})

	t.Run("everything else survives the cut", func(t *testing.T) {
		out := systemContextFor(agentWith("compose_record_lookup"))
		for _, keep := range []string{
			"# System Context", "## Platform Concepts", "## General Rules",
		} {
			require.Contains(t, out, keep)
		}
		require.NotEmpty(t, strings.TrimSpace(out))
	})

	t.Run("an agent that only writes records does not get it", func(t *testing.T) {
		require.NotContains(t, systemContextFor(agentWith("compose_record_create", "system_project_record_create")), buildHeading)
	})

	t.Run("an agent that can build keeps it", func(t *testing.T) {
		out := systemContextFor(agentWith("compose_record_lookup", "compose_module_create"))
		require.Contains(t, out, buildHeading)
		// The guidance itself, not just its heading.
		require.Contains(t, out, "figure out what namespaces, modules, and fields would represent that data")
	})

	t.Run("an agent granted nothing gets no build section", func(t *testing.T) {
		require.NotContains(t, systemContextFor(&types.Agent{}), buildHeading)
		require.NotContains(t, systemContextFor(nil), buildHeading)
	})

	// The markers must never reach a model, whichever branch is taken.
	t.Run("markers never leak", func(t *testing.T) {
		require.NotContains(t, humanSystemContext, "<!-- build:start -->\n<!-- build:end -->")
		for _, a := range []*types.Agent{agentWith("compose_module_create"), agentWith("compose_record_lookup")} {
			out := systemContextFor(a)
			require.NotContains(t, out, "build:end")
		}
	})
}

func TestAgentCanBuild(t *testing.T) {
	require.True(t, agentCanBuild(agentWith("compose_namespace_create")))
	require.True(t, agentCanBuild(agentWith("compose_record_lookup", "system_project_module_create")))
	require.False(t, agentCanBuild(agentWith("compose_record_create", "system_user_create")))
	require.False(t, agentCanBuild(agentWith("compose_record_lookup", "compose_record_update")))
	require.False(t, agentCanBuild(agentWith()))
	require.False(t, agentCanBuild(nil))
}

// TL;DR: the platform context follows the agent's tools, and the confirm rule
// follows whether anybody is there to confirm.
// Example: an automation agent granted compose_record_delete is told what a
// module is, but not to ask a person who does not exist before deleting.
func TestBuildSystemPrompt(t *testing.T) {
	const (
		contextHeading = "# System Context"
		denialRule     = "If a tool call is denied, stop and tell the user exactly what was denied."
		confirmRule    = "Confirm a delete with the user first, unless the system asks them to approve the call itself."
	)

	prompt := func(a *types.Agent, unattended bool) string {
		out, _ := (&runtime{}).buildSystemPrompt(context.Background(), a, nil, nil, unattended, false, "CT-test")
		return out
	}

	t.Run("an agent granted a tool gets the platform context", func(t *testing.T) {
		require.Contains(t, prompt(agentWith("compose_record_lookup"), false), contextHeading)
	})

	t.Run("an agent granted nothing does not", func(t *testing.T) {
		require.NotContains(t, prompt(&types.Agent{}, false), contextHeading)
	})

	t.Run("every run is told to stop on a denial", func(t *testing.T) {
		for _, a := range []*types.Agent{agentWith("compose_record_lookup"), {}} {
			for _, unattended := range []bool{false, true} {
				require.Contains(t, prompt(a, unattended), denialRule)
			}
		}
	})

	t.Run("an attended run is told to confirm destructive actions", func(t *testing.T) {
		require.Contains(t, prompt(agentWith("compose_record_delete"), false), confirmRule)
		require.Contains(t, prompt(&types.Agent{}, false), confirmRule)
	})

	t.Run("an unattended run is not", func(t *testing.T) {
		require.NotContains(t, prompt(agentWith("compose_record_delete"), true), confirmRule)
	})
}

// An agent whose tools only read is told so once, so it does not offer what
// it cannot do; one that can write, or run an automation, is not.
func TestBuildSystemPrompt_ReadOnlyAgent(t *testing.T) {
	const line = "You can only read: you cannot create, change or delete anything, so do not offer to."
	rt := &runtime{mcp: &mockMCP{inGroup: map[string][]string{
		"usage/read": {"compose_record_lookup"},
	}}}
	prompt := func(a *types.Agent) string {
		out, _ := rt.buildSystemPrompt(context.Background(), a, nil, nil, false, false, "CT-test")
		return out
	}

	require.Contains(t, prompt(agentWith("compose_record_lookup")), line)
	require.NotContains(t, prompt(agentWith("compose_record_lookup", "compose_record_create")), line)

	withTAQ := agentWith("compose_record_lookup", "taq_1")
	require.NotContains(t, prompt(withTAQ), line)
	require.NotContains(t, prompt(&types.Agent{}), line)
}

type fixedSkills []*skills.Skill

func (f fixedSkills) ForTool(string) []*skills.Skill { return nil }
func (f fixedSkills) All() []*skills.Skill           { return f }

// An agent is told which skill to read before the work that skill governs,
// when it holds one of the skill's tools and can look the skill up.
func TestBuildSystemPrompt_AnnouncesSkillsToReadFirst(t *testing.T) {
	rt := &runtime{skills: fixedSkills{
		{Name: "custom_app", Announce: "Asked to build a page, read custom_app.", Triggers: []string{"system_application_source_set"}},
		{Name: "quiet", Triggers: []string{"system_application_source_set"}},
	}}
	prompt := func(held ...string) string {
		set := map[string]bool{}
		for _, h := range held {
			set[h] = true
		}
		out, _ := rt.buildSystemPrompt(context.Background(), &types.Agent{}, nil, set, false, false, "CT-test")
		return out
	}

	const line = `- Asked to build a page, read custom_app. Read it first with system_skill_lookup {"skill": "custom_app"}.`

	require.Contains(t, prompt("system_application_source_set", "system_skill_lookup"), line)
	require.NotContains(t, prompt("system_application_source_set", "system_skill_lookup"), "quiet")
	require.NotContains(t, prompt("compose_record_lookup", "system_skill_lookup"), "Skills to read first")
	require.NotContains(t, prompt("system_application_source_set"), "Skills to read first")
}
