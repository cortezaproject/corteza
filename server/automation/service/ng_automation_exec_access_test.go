package service

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// ngAutomationExecAccess allows everything but what it is told to refuse.
type ngAutomationExecAccess struct {
	permissiveNgAutomationAccess
	read, execute bool
}

func (a ngAutomationExecAccess) CanReadNgAutomation(context.Context, *types.NgAutomation) bool {
	return a.read
}

func (a ngAutomationExecAccess) CanExecuteNgAutomation(context.Context, *types.NgAutomation) bool {
	return a.execute
}

func execRefusal(err error) string {
	var e *errors.Error
	if errors.As(err, &e) {
		if v, ok := e.MetaValue("type"); ok {
			return fmt.Sprint(v)
		}
	}
	return ""
}

// TL;DR: every run a caller starts takes read and execute on the TAQ —
// REST, the MCP tool and agents alike; only a TAQ's own triggers and chatbot
// hooks run without them.
func TestNgAutomation_ExecNeedsReadAndExecute(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	// disabled, so a run that gets past access stops before the engine
	a := h.seedTAQ(t, validTAQ(p.ID, "on_demand", false))

	entries := map[string]func() error{
		"ExecAndWait": func() error {
			_, err := h.svc.ExecAndWait(h.ctx, a.ID, types.NgAutomationExecParams{})
			return err
		},
		"Exec": func() error {
			_, err := h.svc.Exec(h.ctx, a.ID, types.NgAutomationExecParams{})
			return err
		},
	}

	for entry, exec := range entries {
		for _, tc := range []struct {
			name          string
			read, execute bool
			refusal       string
		}{
			{"neither", false, false, "notAllowedToRead"},
			{"read only", true, false, "notAllowedToExecute"},
			{"execute only", false, true, "notAllowedToRead"},
			{"both", true, true, "disabled"},
		} {
			t.Run(entry+"/"+tc.name, func(t *testing.T) {
				h.svc.ac = ngAutomationExecAccess{read: tc.read, execute: tc.execute}
				require.Equal(t, tc.refusal, execRefusal(exec()), entry)
			})
		}
	}
}

func TestNgAutomation_ExecTriggeredSkipsAccess(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := h.seedTAQ(t, validTAQ(p.ID, "triggered", false))

	h.svc.ac = ngAutomationExecAccess{}
	_, err := h.svc.ExecTriggered(h.ctx, a.ID, types.NgAutomationExecParams{})
	require.Equal(t, "disabled", execRefusal(err), "%v", err)
}

// A triggered run is logged against the TAQ it ran, and the TAQ's project.
func TestNgAutomation_ExecTriggeredIsLoggedOnItsTAQ(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := h.seedTAQ(t, validTAQ(p.ID, "triggered", false))

	log := &recordingActionlog{}
	h.svc.ac = ngAutomationExecAccess{}
	h.svc.actionlog = log
	_, _ = h.svc.ExecTriggered(h.ctx, a.ID, types.NgAutomationExecParams{})

	require.Len(t, log.recorded, 1)
	id := strconv.FormatUint(a.ID, 10)
	require.Contains(t, log.recorded[0].Description, "triggered", "named by its handle")
	require.Contains(t, log.recorded[0].Resource, id)
	require.Equal(t, p.ID, log.recorded[0].ResourceProjectID)
}

type recordingActionlog struct{ recorded []*actionlog.Action }

func (r *recordingActionlog) Record(_ context.Context, a *actionlog.Action) {
	r.recorded = append(r.recorded, a)
}

func (r *recordingActionlog) Find(context.Context, actionlog.Filter) (actionlog.ActionSet, actionlog.Filter, error) {
	return nil, actionlog.Filter{}, nil
}

func (r *recordingActionlog) Report(context.Context, actionlog.ReportRequest) (actionlog.ReportRowSet, error) {
	return nil, nil
}

func (ngAutomationExecAccess) CanBuildInProject(context.Context, uint64) bool { return true }

// ngAutomationRunsAccess reads every TAQ and manages the runs only of those it
// lists.
type ngAutomationRunsAccess struct {
	permissiveNgAutomationAccess
	search  bool
	managed map[uint64]bool
}

func (a ngAutomationRunsAccess) CanSearchNgAutomations(context.Context) bool { return a.search }

func (a ngAutomationRunsAccess) CanManageExecutionsOnNgAutomation(_ context.Context, atm *types.NgAutomation) bool {
	return a.managed[atm.ID]
}

// A TAQ's runs, its traces and the list of all runs are read only by whoever
// manages the TAQ's runs; reading the TAQ is not enough.
func TestNgAutomation_ExecutionsNeedManageExecutions(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	mine := h.seedTAQ(t, validTAQ(p.ID, "mine", false))
	theirs := h.seedTAQ(t, validTAQ(p.ID, "theirs", false))

	runs := map[uint64]uint64{mine.ID: nextID(), theirs.ID: nextID()}
	for atmID, runID := range runs {
		require.NoError(t, store.CreateAutomationNgExecution(h.ctx, h.s, &types.NgExecution{
			ID: runID, AutomationID: atmID, Status: "completed", CreatedAt: time.Now(),
		}))
	}

	h.svc.ac = ngAutomationRunsAccess{search: true, managed: map[uint64]bool{mine.ID: true}}
	require.True(t, h.svc.ac.CanReadNgAutomation(h.ctx, theirs), "the caller reads the TAQ whose runs it may not read")

	got, err := h.svc.GetExecutions(h.ctx, mine.ID)
	require.NoError(t, err)
	require.Len(t, got, 1)

	_, err = h.svc.GetExecutions(h.ctx, theirs.ID)
	require.Equal(t, "notAllowedToManageExecutions", execRefusal(err), "%v", err)

	_, err = h.svc.GetExecutionTrace(h.ctx, theirs.ID, runs[theirs.ID], 0)
	require.Equal(t, "notAllowedToManageExecutions", execRefusal(err), "%v", err)

	all, _, err := h.svc.GetAllExecutions(h.ctx, types.NgExecutionFilter{})
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Equal(t, runs[mine.ID], all[0].ExecutionID.Num())

	h.svc.ac = ngAutomationRunsAccess{managed: map[uint64]bool{mine.ID: true}}
	_, _, err = h.svc.GetAllExecutions(h.ctx, types.NgExecutionFilter{})
	require.Equal(t, "notAllowedToSearch", execRefusal(err), "%v", err)
}

// TL;DR: a deleted TAQ neither runs nor takes edits until it is restored.
func TestNgAutomation_DeletedTAQ(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := h.seedTAQ(t, validTAQ(p.ID, "deleted", true))

	upd := a.Clone()
	upd.Meta = &types.NgAutomationMeta{Short: "registered"}
	_, err := h.svc.Update(h.ctx, upd)
	require.NoError(t, err)
	require.True(t, h.eng.registered[a.ID])

	require.NoError(t, h.svc.DeleteByID(h.ctx, a.ID))
	require.False(t, h.eng.registered[a.ID], "the executable leaves the engine")

	_, err = h.svc.ExecAndWait(h.ctx, a.ID, types.NgAutomationExecParams{})
	require.Equal(t, "notFound", execRefusal(err), "%v", err)

	_, err = h.svc.Exec(h.ctx, a.ID, types.NgAutomationExecParams{})
	require.Equal(t, "notFound", execRefusal(err), "%v", err)

	upd = a.Clone()
	upd.Meta = &types.NgAutomationMeta{Short: "edited after delete"}
	_, err = h.svc.Update(h.ctx, upd)
	require.Equal(t, "notFound", execRefusal(err), "%v", err)

	require.NoError(t, h.svc.UndeleteByID(h.ctx, a.ID))
	require.True(t, h.eng.registered[a.ID], "a restored TAQ is runnable again")
}

// TL;DR: a TAQ saved with issues is not run by an asynchronous run either.
func TestNgAutomation_ExecRefusesIssues(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := validTAQ(p.ID, "broken", true)
	a.Issues = types.NgAutomationIssueSet{{Code: types.IssueCodeGraphNoEntry, Message: "no entry steps"}}
	a = h.seedTAQ(t, a)

	_, err := h.svc.Exec(h.ctx, a.ID, types.NgAutomationExecParams{})
	requireErrorType(t, err, "unresolvedIssues")
	require.ErrorContains(t, err, "unresolved issues and cannot run: no entry steps")
}

// TL;DR: a run without a required input of its trigger is refused by name.
func TestNgAutomation_ExecRefusesMissingInput(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := validTAQ(p.ID, "needs_input", true)
	a.Triggers[0].InputSchema = types.NgAutomationTriggerSchema{{Name: "who", Required: true}}
	a = h.seedTAQ(t, a)

	_, err := h.svc.ExecAndWait(h.ctx, a.ID, types.NgAutomationExecParams{})
	requireErrorType(t, err, "missingInput")
	require.ErrorContains(t, err, "required input who")
}

func requireErrorType(t *testing.T, err error, typ string) {
	t.Helper()
	var e *errors.Error
	require.ErrorAs(t, err, &e)
	require.Equal(t, typ, e.Meta()["type"])
}

// TL;DR: a TAQ run its trigger waits for, and that fails, fails the event, so a
// before-save TAQ refuses the save the way a failing workflow does.
func TestNgAutomation_FailedTriggeredRunFailsTheEvent(t *testing.T) {
	h := newTAQProjectHarness(t)
	prevUsers := DefaultUser
	DefaultUser = anyUser{}
	t.Cleanup(func() { DefaultUser = prevUsers })

	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := h.seedTAQ(t, validTAQ(p.ID, "before_save", true))
	handle := makeAutomationHandler(h.svc, a, a.Triggers[0])

	h.eng.waitResult = &execTypes.ExecutionResult{Status: execTypes.StatusFailed, Error: "amount must be positive"}
	require.ErrorContains(t, handle(h.ctx, quietTestEvent{}), "amount must be positive")

	h.eng.waitResult = &execTypes.ExecutionResult{Status: execTypes.StatusCompleted}
	require.NoError(t, handle(h.ctx, quietTestEvent{}))
}

// A trace asked for a run that does not exist, or that is another TAQ's, is
// refused as a run not found; a stored run of the TAQ answers with its frames.
func TestNgAutomation_TraceOfAMissingRun(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	mine := h.seedTAQ(t, validTAQ(p.ID, "trace_mine", false))
	other := h.seedTAQ(t, validTAQ(p.ID, "trace_other", false))

	ran, othersRun := nextID(), nextID()
	require.NoError(t, store.CreateAutomationNgExecution(h.ctx, h.s,
		&types.NgExecution{ID: ran, AutomationID: mine.ID, Status: "completed", CreatedAt: time.Now()},
		&types.NgExecution{ID: othersRun, AutomationID: other.ID, Status: "completed", CreatedAt: time.Now()},
	))

	h.svc.ac = ngAutomationRunsAccess{managed: map[uint64]bool{mine.ID: true, other.ID: true}}

	// the engine holds none of them, the way it holds no run that ended a while ago
	rt, _ := scope.Default.Get(scope.Scope{})
	scope.Set[executionEngine](rt.Container(), droppedRunsEngine{h.eng})

	frames, err := h.svc.GetExecutionTrace(h.ctx, mine.ID, ran, 0)
	require.NoError(t, err)
	require.Empty(t, frames)

	_, err = h.svc.GetExecutionTrace(h.ctx, mine.ID, nextID(), 0)
	require.Equal(t, "executionNotFound", execRefusal(err), "%v", err)

	_, err = h.svc.GetExecutionTrace(h.ctx, mine.ID, othersRun, 0)
	require.Equal(t, "executionNotFound", execRefusal(err), "%v", err)
}
