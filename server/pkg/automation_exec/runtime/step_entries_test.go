package runtime

import (
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
)

// TL;DR: A run starts only the steps the trigger that fired leads to.
// Example: "approved" and "rejected" triggers, each with its own branch, and a
// step left unconnected — an approval runs the approval branch alone.
func TestEntriesPerTrigger(t *testing.T) {
	exe := mkExe(mkStep(1, "function"), mkStep(2, "function"), mkStep(3, "function"))
	exe.Entries = map[string][]id.ID{
		"approved": {stepID(1)},
		"rejected": {stepID(2)},
	}

	started := func(ss *scheduler) (out []id.ID) {
		for _, f := range ss.stack {
			out = append(out, f.stepID)
		}
		return
	}

	require.Equal(t, []id.ID{stepID(1)}, started(newEntryScheduler(exe, "approved")))
	require.Equal(t, []id.ID{stepID(2)}, started(newEntryScheduler(exe, "rejected")))
	require.Equal(t, []id.ID{stepID(1), stepID(2)}, started(newEntryScheduler(exe, "")))
	require.Equal(t, []id.ID{stepID(1), stepID(2)}, started(newEntryScheduler(exe, "unknown")))
}

// TL;DR: An executable that records no entries starts every parentless step.
func TestEntriesAbsent(t *testing.T) {
	exe := mkExe(mkStep(1, "function"), mkStep(2, "function"))
	require.Len(t, newEntryScheduler(exe, "any").stack, 2)
}

// TL;DR: A trigger's first step starts its run even when another trigger's
// lane leads into it.
// Example: "created" runs a step of its own (1) before the step both triggers
// share (2); a manual run starts at 2, though 2 has 1 as its parent.
func TestEntryWithAParentStarts(t *testing.T) {
	shared := mkStep(2, "function")
	lane := mkStep(1, "function", shared)
	shared.Parents = []types.Step{lane}

	exe := mkExe(lane, shared)
	exe.Entries = map[string][]id.ID{
		"manual":  {stepID(2)},
		"created": {stepID(1)},
	}

	started := func(ss *scheduler) (out []id.ID) {
		for _, f := range ss.stack {
			out = append(out, f.stepID)
		}
		return
	}

	require.Equal(t, []id.ID{stepID(2)}, started(newEntryScheduler(exe, "manual")))
	require.Equal(t, []id.ID{stepID(1)}, started(newEntryScheduler(exe, "created")))
	// with no trigger named, the shared step starts once, through the lane
	require.Equal(t, []id.ID{stepID(1)}, started(newEntryScheduler(exe, "")))
}
