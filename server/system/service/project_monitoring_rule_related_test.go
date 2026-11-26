package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A firing's related events are what the AI system of the rule's scenario
// did around it: its components' own events, and every automation run that
// touched one and logged in the window, shown whole.
func TestMonitoringEvidence_Related(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	root := rev.ProjectID

	mod := &composeTypes.Module{ID: nextID(), NamespaceID: nextID(), ProjectID: rev.ID, Handle: "kornel", Name: "Kornel", CreatedAt: time.Now()}
	require.NoError(t, store.CreateComposeModule(ctx, s, mod))
	wf := &automationTypes.Workflow{ID: nextID(), ProjectID: rev.ID, Handle: "escalate", Meta: &automationTypes.WorkflowMeta{Name: "Escalate"}, CreatedAt: time.Now()}
	other := &automationTypes.Workflow{ID: nextID(), ProjectID: rev.ID, Handle: "copy-on-update", Meta: &automationTypes.WorkflowMeta{Name: "Copy on update"}, CreatedAt: time.Now()}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, wf, other))

	sys := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, Meta: types.ProjectAiSystemMeta{Short: "Intruder alert"}, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, sys))
	modRef := "corteza::compose:module/" + strconv.FormatUint(mod.ID, 10)
	wfRef := "corteza::automation:workflow/" + strconv.FormatUint(wf.ID, 10)
	require.NoError(t, store.CreateProjectAiSystemEntry(ctx, s,
		&types.ProjectAiSystemEntry{ID: nextID(), ProjectAiSystemID: sys.ID, ResourceRef: modRef, CreatedAt: time.Now()},
		&types.ProjectAiSystemEntry{ID: nextID(), ProjectAiSystemID: sys.ID, ResourceRef: wfRef, CreatedAt: time.Now()},
	))
	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Intrusion", Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: []uint64{sys.ID}}, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))

	rule := &types.ProjectMonitoringRule{ID: nextID(), ProjectID: rev.ID, RiskScenarioID: scn.ID, Status: "active", Pattern: "single", CreatedAt: time.Now()}
	bare := &types.ProjectMonitoringRule{ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "single", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule, bare))

	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	recordOf := func(moduleID uint64) string {
		return "corteza::compose:record/" + strconv.FormatUint(mod.NamespaceID, 10) + "/" + strconv.FormatUint(moduleID, 10) + "/" + strconv.FormatUint(nextID(), 10)
	}
	log := &mrLog{}
	ev := func(at time.Duration, trace, origin, resource, action string, rootProject uint64, meta actionlog.Meta) *actionlog.Action {
		a := &actionlog.Action{
			ID: nextID(), Timestamp: t0.Add(at), TraceID: trace, RequestOrigin: origin, Resource: resource, Action: action,
			RootProjectID: rootProject, Severity: actionlog.Notice, Meta: meta,
		}
		log.Record(ctx, a)
		return a
	}

	matched := ev(0, "t-match", actionlog.RequestOrigin_API_REST, recordOf(mod.ID), "update", root, nil)
	sysEv := ev(time.Minute, "t-user", actionlog.RequestOrigin_API_REST, recordOf(mod.ID), "lookup", root, nil)
	ev(2*time.Minute, "t-else", actionlog.RequestOrigin_API_REST, recordOf(nextID()), "update", root, nil)
	ev(time.Minute, "t-far", actionlog.RequestOrigin_API_REST, recordOf(mod.ID), "update", nextID(), nil)

	// a user's write sets off a workflow that writes to the module and ends
	// after the window
	runStart := ev(-time.Minute, "t-run", actionlog.RequestOrigin_API_REST, recordOf(nextID()), "update", root, nil)
	runStep := ev(2*time.Minute, "t-run", actionlog.RequestOrigin_Automation, recordOf(mod.ID), "create", root, nil)
	ev(3*time.Minute, "t-run", actionlog.RequestOrigin_Automation, recordOf(mod.ID), "update", nextID(), nil)
	taqEnd := ev(2*time.Minute+time.Second, "t-run", actionlog.RequestOrigin_Automation, ngAutomationRunResource, "run", 0,
		actionlog.Meta{"automationID": "404", "executionID": "91"})
	runEnd := ev(8*time.Minute, "t-run", actionlog.RequestOrigin_Automation, workflowRunResource, "run", 0,
		actionlog.Meta{"workflowID": strconv.FormatUint(other.ID, 10), "sessionID": "77"})

	// a run of the system's own workflow logs nothing but its end
	wfEnd := ev(4*time.Minute, "t-wf", actionlog.RequestOrigin_Automation, workflowRunResource, "run", 0,
		actionlog.Meta{"workflowID": strconv.FormatUint(wf.ID, 10), "sessionID": "78"})

	// runs that never touch the system, or log outside the window
	ev(time.Minute, "t-elsewhere", actionlog.RequestOrigin_Automation, recordOf(nextID()), "create", root, nil)
	ev(20*time.Minute, "t-late", actionlog.RequestOrigin_Automation, recordOf(mod.ID), "create", root, nil)

	f := &types.ProjectMonitoringRuleFiring{ID: nextID(), RuleID: rule.ID, FiredAt: t0, Events: 1,
		Meta: types.ProjectMonitoringRuleFiringMeta{Matches: []types.ProjectMonitoringRuleFiringMatch{{ActionID: matched.ID, At: t0}}}}
	fb := &types.ProjectMonitoringRuleFiring{ID: nextID(), RuleID: bare.ID, FiredAt: t0, Events: 1}
	require.NoError(t, store.CreateProjectMonitoringRuleFiring(ctx, s, f, fb))

	svc := &projectMonitoringRule{store: s, ac: &mrReadAC{read: true}, actionlog: log}
	related := func(scope string) *MonitoringRelated {
		t.Helper()
		out, err := svc.Evidence(ctx, rule.ID, f.ID, MonitoringEvidenceOptions{Related: 5, Scope: scope})
		require.NoError(t, err)
		require.NotNil(t, out.Related)
		return out.Related
	}
	ids := func(ee []MonitoringRelatedEvent) (out []uint64) {
		for _, e := range ee {
			out = append(out, e.ActionID)
		}
		return
	}

	out, err := svc.Evidence(ctx, rule.ID, f.ID, MonitoringEvidenceOptions{})
	require.NoError(t, err)
	require.Nil(t, out.Related, "related was not asked for")
	require.Equal(t, sys.ID, out.AiSystemID, "the AI system is named whether related is asked for or not")
	require.Equal(t, "Intruder alert", out.AiSystem)

	r := related("")
	require.Equal(t, MonitoringRelatedBoth, r.Scope)
	require.Equal(t, uint(5), r.Minutes)
	require.ElementsMatch(t, []MonitoringComponent{
		{Ref: modRef, Kind: "corteza::compose:module", Name: "Kornel"},
		{Ref: wfRef, Kind: "corteza::automation:workflow", Name: "Escalate"},
	}, r.Components)

	require.Equal(t, []uint64{sysEv.ID}, ids(r.System), "the components' own events, the rule's match and the runs' left out")
	require.Equal(t, modRef, r.System[0].Component)

	require.Len(t, r.Runs, 2)
	run := r.Runs[0]
	require.Equal(t, "t-run", run.TraceID)
	require.Equal(t, []MonitoringAutomation{
		{Kind: "taq", AutomationID: 404, RunID: 91},
		{Kind: "workflow", AutomationID: other.ID, Name: "Copy on update", RunID: 77},
	}, run.Automations, "every automation that ran in the trace, a gone one unnamed")
	require.Equal(t, []string{modRef}, run.Touches)
	require.Equal(t, []uint64{runStart.ID, runStep.ID, taqEnd.ID, runEnd.ID}, ids(run.Events), "whole, oldest first, another project's event left out")
	require.Equal(t, 1, run.Outside)
	require.True(t, run.Events[1].Inside)
	require.False(t, run.Events[3].Inside, "the run ended after the window")

	require.Equal(t, "t-wf", r.Runs[1].TraceID)
	require.Equal(t, []uint64{wfEnd.ID}, ids(r.Runs[1].Events))
	require.Equal(t, []string{wfRef}, r.Runs[1].Touches, "a run of a component workflow touches it")
	require.Equal(t, "Escalate", r.Runs[1].Automations[0].Name)

	r = related(MonitoringRelatedSystem)
	require.Equal(t, []uint64{sysEv.ID, runStep.ID}, ids(r.System), "without runs, their component events count")
	require.Empty(t, r.Runs)

	r = related(MonitoringRelatedAutomation)
	require.Empty(t, r.System)
	require.Len(t, r.Runs, 2)

	out, err = svc.Evidence(ctx, bare.ID, fb.ID, MonitoringEvidenceOptions{Related: 5})
	require.NoError(t, err)
	require.True(t, out.Related.NoAiSystem)
	require.Zero(t, out.AiSystemID)
	require.Empty(t, out.Related.Components)
	require.Empty(t, out.Related.System)

	for i := 0; i < monitoringRelatedRuns; i++ {
		ev(time.Duration(i)*time.Second, "t-many-"+strconv.Itoa(i), actionlog.RequestOrigin_Automation, recordOf(mod.ID), "create", root, nil)
	}
	r = related(MonitoringRelatedAutomation)
	require.Len(t, r.Runs, monitoringRelatedRuns)
	require.True(t, r.Truncated, "more runs than are shown")
}
