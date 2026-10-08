package tools

import "testing"

// TestNeverFormat pins the files prettier must not rewrite: each one either
// fails a byte-for-byte generator test or changes meaning when reflowed.
func TestNeverFormat(t *testing.T) {
	cases := map[string]bool{
		"server/system/agentic/mcp/TOOLS.md":                   true,
		"docs/reference/mcp-tools.gen.md":                      true,
		"server/pkg/codegen/resource_schema.gen.json":          true,
		"server/docs/system.yaml":                              true,
		"docs/public/schemas/workflow.json":                    true,
		"docs/llms-full.txt":                                   true,
		"lib/js/src/api-clients/system.ts":                     true,
		"pnpm-lock.yaml":                                       true,
		".intent/intent.lock.json":                             true,
		"locale/en/human-webapp/general.yaml":                  true,
		"server/system/rest.yaml":                              true,
		"server/automation/service/ng_automation_actions.yaml": true,
		"server/store/models.gen.go":                           true,
		"server/vendor/x/y.go":                                 true,

		"client/web/unify/src/sections/app/hints.js": false,
		"lib/vue/src/components/chart/CChart.vue":    false,
		"dev/gotchas/server.md":                      false,
		"server/system/service/project.go":           false,
		"client/web/unify/package.json":              false,
	}

	for f, want := range cases {
		if got := neverFormat(f); got != want {
			t.Errorf("neverFormat(%q) = %v, want %v", f, got, want)
		}
	}
}
