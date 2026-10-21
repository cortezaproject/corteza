package runtime

import (
	"testing"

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
