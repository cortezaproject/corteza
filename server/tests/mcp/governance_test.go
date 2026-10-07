package mcp_test

import (
	"strings"
	"testing"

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
