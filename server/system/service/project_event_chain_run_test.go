package service

import (
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/stretchr/testify/require"
)

// TestEventChainShowsTheVersionsOwnAutomationRuns — a workflow or TAQ run
// recorded against the version reads in full in the chain of what set it off,
// for whoever reads Build › Automations; for anyone else it is a blank.
func TestEventChainShowsTheVersionsOwnAutomationRuns(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &reportingActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "eventchain-runs")

	builder, dataOnly := nextID(), nextID()
	projectaccess.SetLookup(func(id uint64) projectaccess.Access {
		return projectaccess.Access{
			Members: []uint64{builder, dataOnly},
			SectionReaders: map[string][]uint64{
				"manage.eventLog":   {builder, dataOnly},
				"build.dataLayer":   {builder, dataOnly},
				"build.automations": {builder},
			},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	at := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	add := func(id, parent uint64, resource, action string) {
		log.actions = append(log.actions, &actionlog.Action{
			ID: id, ResourceRevisionID: p.ID, ParentActionID: parent, TraceID: "t",
			Timestamp: at.Add(time.Duration(id) * time.Millisecond),
			Resource:  resource, Action: action,
		})
	}
	add(1, 0, "corteza::compose:record/4/5/6", "update")
	add(2, 1, "automation:workflow", "run")
	add(3, 1, "automation:ng-automation", "run")

	hidden := func(c *ProjectEventChain) map[uint64]bool {
		out := map[uint64]bool{}
		for _, e := range c.Set {
			out[e.ID] = e.Hidden
		}
		return out
	}

	chain, err := svc.EventChain(asUser(builder), p.ID, 1)
	require.NoError(t, err)
	require.Equal(t, map[uint64]bool{1: false, 2: false, 3: false}, hidden(chain))
	for _, e := range chain.Set {
		if e.ID == 1 {
			continue
		}
		require.Equal(t, "build.automations", e.Area)
		require.Equal(t, uint64(1), e.ParentActionID, "a run hangs from the update that set it off")
	}

	theirs, err := svc.EventChain(asUser(dataOnly), p.ID, 1)
	require.NoError(t, err)
	require.Equal(t, map[uint64]bool{1: false, 2: true, 3: true}, hidden(theirs),
		"runs are blanks without Build › Automations")
}
