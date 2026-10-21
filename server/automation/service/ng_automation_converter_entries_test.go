package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
)

// Each trigger starts the steps its own paths lead to; a step nothing leads
// to starts with none of them.
func TestConvertNgAutomation_entriesPerTrigger(t *testing.T) {
	ctx := cli.Context()
	id.Init(ctx)

	manual := func(tid uint64, handle string) *types.NgAutomationTrigger {
		return &types.NgAutomationTrigger{ID: tid, Handle: handle, Enabled: true, ResourceType: "compose:record", EventType: "onManual"}
	}
	step := func(sid uint64, handle string) *types.NgAutomationStep {
		return &types.NgAutomationStep{ID: sid, Handle: handle, Kind: "error", Ref: "error"}
	}

	a := &types.NgAutomation{
		ID:       1,
		RunAs:    1,
		Triggers: types.NgAutomationTriggerSet{manual(11, "approve"), manual(12, "reject")},
		Steps:    types.NgAutomationStepSet{step(21, "a"), step(22, "b"), step(23, "stray")},
		Paths: types.NgAutomationPathSet{
			{ParentID: 11, ChildID: 21},
			{ParentID: 12, ChildID: 22},
		},
	}

	exe, issues := ConvertNgAutomation(ctx, nil, a)
	require.Empty(t, issues)

	handle := func(ids []id.ID) (out []string) {
		for _, sid := range ids {
			for _, s := range exe.Steps {
				if s.ID.Equal(sid) {
					out = append(out, s.Handle)
				}
			}
		}
		return
	}
	require.Equal(t, []string{"a"}, handle(exe.Entries["approve"]))
	require.Equal(t, []string{"b"}, handle(exe.Entries["reject"]))
}

// One unconnected trigger and one parentless step are taken to belong together.
func TestConvertNgAutomation_entryInferred(t *testing.T) {
	ctx := cli.Context()
	id.Init(ctx)

	a := &types.NgAutomation{
		ID:       1,
		RunAs:    1,
		Triggers: types.NgAutomationTriggerSet{{ID: 11, Handle: "go", Enabled: true, ResourceType: "compose:record", EventType: "onManual"}},
		Steps:    types.NgAutomationStepSet{{ID: 21, Handle: "a", Kind: "error", Ref: "error"}},
	}

	exe, issues := ConvertNgAutomation(ctx, nil, a)
	require.Empty(t, issues)
	require.Len(t, exe.Entries["go"], 1)
}

// The End wired after a TAQ's last steps is marked as the engine's own, on
// the step and on every edge leading to it; an End the TAQ has is not.
func TestConvertNgAutomation_autoTerminationIsSynthetic(t *testing.T) {
	ctx := cli.Context()
	id.Init(ctx)

	convert := func(steps ...*types.NgAutomationStep) []execTypes.Step {
		paths := types.NgAutomationPathSet{{ParentID: 11, ChildID: steps[0].ID}}
		for i := 1; i < len(steps); i++ {
			paths = append(paths, &types.NgAutomationPath{ParentID: steps[i-1].ID, ChildID: steps[i].ID})
		}
		exe, issues := ConvertNgAutomation(ctx, nil, &types.NgAutomation{
			ID:       1,
			RunAs:    1,
			Triggers: types.NgAutomationTriggerSet{{ID: 11, Handle: "go", Enabled: true, ResourceType: "compose:record", EventType: "onManual"}},
			Steps:    steps,
			Paths:    paths,
		})
		require.Empty(t, issues)
		return exe.Steps
	}

	steps := convert(&types.NgAutomationStep{ID: 21, Handle: "a", Kind: "error", Ref: "error"})
	require.Len(t, steps, 2)
	require.False(t, steps[0].Synthetic)
	require.True(t, steps[1].Synthetic)
	require.Len(t, steps[0].Children, 1)
	require.True(t, steps[0].Children[0].Synthetic)

	steps = convert(
		&types.NgAutomationStep{ID: 21, Handle: "a", Kind: "error", Ref: "error"},
		&types.NgAutomationStep{ID: 22, Handle: "end", Kind: "termination", Ref: "termination"},
	)
	for _, s := range steps {
		require.False(t, s.Synthetic, s.Handle)
	}
}
