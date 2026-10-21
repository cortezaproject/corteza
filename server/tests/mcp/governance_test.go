package mcp_test

import (
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/agentic/policy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TL;DR: a client asked to build something is sent to a project, and to a
// standalone namespace only when the person explicitly asks for one.
// Example: Claude built "Lenny's Place" as a bare namespace: nothing a client
// read at connect said that an application is a project unless asked
// otherwise, and compose_namespace_create was the first tool its skills named.
func TestBuildingStartsAProjectUnlessAskedOtherwise(t *testing.T) {
	reg := buildRegistry(t)

	connect := strings.Join(reg.Instructions(), "\n")
	assert.Contains(t, connect, "build it as a project", "what a client is told at connect")
	assert.Contains(t, connect, "project_setup")
	assert.Contains(t, connect, "only when the person explicitly asks for one")

	var desc string
	for _, tool := range reg.Tools() {
		if tool.Name == "compose_namespace_create" {
			desc = tool.Description
		}
	}
	require.NotEmpty(t, desc)
	assert.Contains(t, desc, "system_project_create")
	assert.Contains(t, desc, "explicitly asks for a namespace outside a project")
}

// TL;DR: changing a project ends in an impact review, and scenarios never
// settle on the fundamental-rights framework without asking about another.
// Example: asked to extend a project, Claude added harm and benefit scenarios
// under fundamental rights and never asked whether the change brought the
// application under another instrument that called for its own framework.
func TestChangingAProjectReviewsItsImpact(t *testing.T) {
	var body string
	for _, s := range skillLibrary(t).All() {
		if s.Name == "project_setup" {
			body = s.Body
		}
	}
	require.NotEmpty(t, body)
	assert.Contains(t, body, "## Changing a project")
	assert.Contains(t, body, "Write only what the person approves")
	assert.Contains(t, body, "Always ask whether a custom framework fits")
	assert.Contains(t, body, "Never settle on `rights` alone without asking")
	assert.Contains(t, body, "again on every change")
}

// TL;DR: every governance tool of a project loads a skill, so
// system_skill_lookup on it answers. A build tool the project wraps shares the
// skills of the tool it wraps and is not counted here.
// Example: system_skill_lookup {"tool":"system_project_ai_system_create"}
// returned nothing, because project_setup's triggers did not list the AI
// system tools.
func TestEveryProjectGovernanceToolLoadsASkill(t *testing.T) {
	reg := buildRegistry(t)
	lib := skillLibrary(t)

	var missing []string
	for _, tool := range reg.Tools() {
		if _, wraps := policy.ProjectVariantSource(tool.Name); wraps || !strings.HasPrefix(tool.Name, "system_project_") {
			continue
		}
		if len(lib.ForTool(tool.Name)) == 0 {
			missing = append(missing, tool.Name)
		}
	}
	assert.Empty(t, missing, "project governance tools no skill triggers on")
}
