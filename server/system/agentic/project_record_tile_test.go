package agentic

import (
	"testing"

	"github.com/stretchr/testify/require"

	sysTypes "github.com/crusttech/human/server/system/types"
)

// Every project record a register draws as a card takes its tile from the
// tool's icon and color arguments, and refuses one that is not a preset.
func TestProjectRecordArgsSetTheTile(t *testing.T) {
	type tile struct{ icon, color *string }
	cases := map[string]func(args map[string]any) (tile, error){
		"ai system": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectAiSystem{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applyAiSystemArgs(r, args)
		},
		"policy": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectPolicy{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applyPolicyArgs(r, args)
		},
		"sensitive data": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectSensitiveData{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applySensitiveDataArgs(r, args)
		},
		"dpia": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectDpia{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applyDpiaArgs(r, args)
		},
		"runtime enforcement": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectRuntimeEnforcement{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applyRuntimeEnforcementArgs(r, args)
		},
		"risk scenario": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectFriaScenario{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applyRiskScenarioArgs(r, args)
		},
		"knowledge register entry": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectKnowledgeRegister{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applyKnowledgeRegisterArgs(r, args)
		},
		"monitoring rule": func(args map[string]any) (tile, error) {
			r := &sysTypes.ProjectMonitoringRule{}
			return tile{&r.Meta.Icon, &r.Meta.Color}, applyMonitoringRuleArgs(r, args)
		},
	}
	for name, apply := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := apply(map[string]any{"icon": "pi pi-shield", "color": "teal"})
			require.NoError(t, err)
			require.Equal(t, "pi pi-shield", *got.icon)
			require.Equal(t, "teal", *got.color)

			_, err = apply(map[string]any{"icon": "pi pi-not-a-preset"})
			require.Error(t, err)
		})
	}
}
