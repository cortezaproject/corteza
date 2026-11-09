package mcp_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
)

// TL;DR: every project tool names the console section it works in, so MCP
// History can chip the sections a session touched.
// Example: a session that only read a project's CDNs showed no section,
// because system_project_cdn_lookup had no entry in the map.
func TestEveryProjectToolHasAHistorySection(t *testing.T) {
	areas := types.ProjectSectionAreas()
	stages := types.ProjectStages

	var missing, unknown []string
	for _, tool := range buildRegistry(t).Tools() {
		if !strings.HasPrefix(tool.Name, "system_project_") || slices.Contains(service.McpToolsWithoutSection, tool.Name) {
			continue
		}
		section := service.McpToolSection(tool.Name)
		switch {
		case section == "":
			missing = append(missing, tool.Name)
		case !slices.Contains(areas, section) && !slices.Contains(stages, section):
			unknown = append(unknown, tool.Name+" → "+section)
		}
	}
	assert.Empty(t, missing, "project tools with no section in system/service/mcp_tool_sections.go")
	assert.Empty(t, unknown, "project tools mapped to a section the console does not have")
}

func TestMcpToolSectionPicksTheLongestFamily(t *testing.T) {
	assert.Equal(t, "context.privacyNotice", service.McpToolSection("system_project_end_user_notice_update"))
	assert.Equal(t, "build.users", service.McpToolSection("system_project_end_user_lookup"))
	assert.Equal(t, "setup.cdn", service.McpToolSection("system_project_cdnjs_set"))
	assert.Equal(t, "", service.McpToolSection("system_project_lookup"))
	assert.Equal(t, "", service.McpToolSection("system_user_lookup"))
}
