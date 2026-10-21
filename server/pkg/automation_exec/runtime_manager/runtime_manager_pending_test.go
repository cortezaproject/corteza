package manager

import (
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
)

// TL;DR: The runs a server holds are counted by how long ago they started.
// Example: one run started 2 days ago, one 3 hours ago, two in the last minute.
func TestPending_CountsRunsByAge(t *testing.T) {
	rm := newRM(t, &mockRegistry{}, &mockLedger{}, &mockGovernor{}, defaultConfig())
	now := time.Now()

	for _, age := range []time.Duration{48 * time.Hour, 3 * time.Hour, 5 * time.Minute, 10 * time.Second, 0} {
		eid := id.MustNumID(id.Next())
		rm.executions[eid] = &RuntimeEntry{execID: eid, created: now.Add(-age)}
	}

	got := rm.pending(now)
	want := pendingStats{total: 5, pending: 2, pending1m: 1, pending1h: 1, pending1d: 1}
	if got != want {
		t.Fatalf("want %+v, got %+v", want, got)
	}
}
