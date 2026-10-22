package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/automation_exec/ledger"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// an engine that has dropped every run, the way one does after a restart
type droppedRunsEngine struct{ *fakeTAQEngine }

func (droppedRunsEngine) GetExecutionTrace(context.Context, id.ID, int, id.ID) ([]execTypes.StackFrame, error) {
	return nil, ledger.ErrExecutionNotFound
}

// TL;DR: TAQ runs are read from the table, so they outlive the engine that ran them.
// Example: the server restarts overnight; the admin still finds the 3am run that
// failed, with the frames that explain it, and pages through every run newest first.
func TestNgExecutions_OutliveTheEngine(t *testing.T) {
	h := newTAQProjectHarness(t)
	ctx := h.ctx
	req := require.New(t)

	// a ledger writing through to the store, run as the engine would
	led := ledger.Ledger(zap.NewNop(), ledger.WithStore(storeNgExecution(h.s, zap.NewNop())))
	atm := h.seedTAQ(t, validTAQ(h.project(t, systemTypes.ProjectStatusDraft).ID, "nightly", false))
	atmID := id.MustNumID(atm.ID)
	failed, traced := id.MustNumID(id.Next()), id.MustNumID(id.Next())

	req.NoError(led.RegisterExecution(ctx, atmID, failed, 0, execTypes.ExecutionParams{TraceID: "41", InvokedBy: 7, KeepFor: 3600, EntryPoint: "on_create"}))
	req.NoError(led.RecordFrame(ctx, atmID, failed, 0, execTypes.StackFrame{ID: id.MustNumID(id.Next()), StepID: id.MustNumID(3), Handle: "step_3", Error: errors.New("no such module")}))
	req.NoError(led.ExecutionFailed(ctx, atmID, failed, 0, errors.New("no such module")))

	req.NoError(led.RegisterExecution(ctx, atmID, traced, 0, execTypes.ExecutionParams{Trace: true}))
	req.NoError(led.RecordFrame(ctx, atmID, traced, 0, execTypes.StackFrame{ID: id.MustNumID(id.Next()), StepID: id.MustNumID(4)}))
	req.NoError(led.ExecutionCompleted(ctx, atmID, traced, 0))

	// the ledger is gone; only the store and a new engine remain
	rt, _ := scope.Default.Get(scope.Scope{})
	scope.Set[executionEngine](rt.Container(), droppedRunsEngine{h.eng})

	runs, err := h.svc.GetExecutions(ctx, atmID.Num())
	req.NoError(err)
	req.Len(runs, 2)
	req.Equal(traced, runs[0].ExecutionID, "newest first")
	req.Equal(execTypes.StatusFailed, runs[1].Status)
	req.Equal("no such module", runs[1].Error)
	req.Equal("on_create", runs[1].EntryPoint, "a run names the trigger it started from")
	req.NotEmpty(runs[1].Duration)

	row, err := h.s.LookupAutomationNgExecutionByID(ctx, failed.Num())
	req.NoError(err)
	req.Equal("41", row.TraceID)
	req.Equal("on_create", row.EntryPoint)
	req.Equal(uint64(7), row.CreatedBy)
	req.NotNil(row.PurgeAt)
	req.Equal(row.CreatedAt.Unix()+3600, row.PurgeAt.Unix())

	frames, err := h.svc.GetExecutionTrace(ctx, atmID.Num(), failed.Num(), 0)
	req.NoError(err)
	req.Len(frames, 1)
	req.Equal("step_3", frames[0].Handle)
	req.EqualError(frames[0].Error, "no such module")
	wire, err := json.Marshal(frames[0])
	req.NoError(err)
	req.Contains(string(wire), `"error":{"message":"no such module"}`, "a stored step error keeps its message over the API")

	frames, err = h.svc.GetExecutionTrace(ctx, atmID.Num(), traced.Num(), 0)
	req.NoError(err)
	req.Empty(frames, "a traced run's frames are never stored")

	_, err = h.svc.GetExecutionTrace(ctx, id.Next(), failed.Num(), 0)
	req.Error(err, "a run is only found under its own TAQ")

	f := types.NgExecutionFilter{AutomationID: id.Strings(atm.ID)}
	f.Limit = 1
	f.IncTotal = true
	page, f, err := h.svc.GetAllExecutions(ctx, f)
	req.NoError(err)
	req.Len(page, 1)
	req.Equal(uint(2), f.Total)
	req.NotNil(f.NextPage)
	req.Equal(traced, page[0].ExecutionID)

	next := types.NgExecutionFilter{AutomationID: id.Strings(atm.ID)}
	next.Limit = 1
	next.PageCursor = f.NextPage
	page2, _, err := h.svc.GetAllExecutions(ctx, next)
	req.NoError(err)
	req.Len(page2, 1)
	req.Equal(failed, page2[0].ExecutionID)
}

// TL;DR: a TAQ keeps keepSessions from create, and an update changes it like any other field.
// Example: an admin keeps a nightly import's runs for a week, later shortens it to
// a day; a rename in between leaves the week alone.
func TestNgAutomation_KeepSessions(t *testing.T) {
	h := newTAQProjectHarness(t)
	req := require.New(t)
	draft := h.project(t, systemTypes.ProjectStatusDraft)

	in := validTAQ(draft.ID, "kept_runs", false)
	in.KeepSessions = 7 * 86400
	res, err := h.svc.Create(h.ctx, in)
	req.NoError(err)

	stored, err := store.LookupAutomationNgAutomationByID(h.ctx, h.s, res.ID)
	req.NoError(err)
	req.Equal(7*86400, stored.KeepSessions)

	upd := stored.Clone()
	upd.Meta = &types.NgAutomationMeta{Short: "renamed"}
	_, err = h.svc.Update(h.ctx, upd)
	req.NoError(err)

	stored, err = store.LookupAutomationNgAutomationByID(h.ctx, h.s, res.ID)
	req.NoError(err)
	req.Equal(7*86400, stored.KeepSessions, "a rename leaves it alone")

	upd = stored.Clone()
	upd.KeepSessions = 86400
	_, err = h.svc.Update(h.ctx, upd)
	req.NoError(err)

	stored, err = store.LookupAutomationNgAutomationByID(h.ctx, h.s, res.ID)
	req.NoError(err)
	req.Equal(86400, stored.KeepSessions)
}

// TL;DR: at startup, runs a previous server left unfinished are marked failed; finished runs are left alone.
// Example: the server is restarted mid-import; the import's run reads failed with
// "interrupted", not running forever.
func TestNgExecutions_RestartFailsInterruptedRuns(t *testing.T) {
	h := newTAQProjectHarness(t)
	req := require.New(t)

	started := time.Now().Add(-time.Hour).UTC()
	running := &types.NgExecution{ID: id.Next(), Status: string(execTypes.StatusRunning), CreatedAt: started}
	paused := &types.NgExecution{ID: id.Next(), Status: string(execTypes.StatusPaused), CreatedAt: started}
	done := &types.NgExecution{ID: id.Next(), Status: string(execTypes.StatusCompleted), CreatedAt: started, CompletedAt: &started}
	req.NoError(store.CreateAutomationNgExecution(h.ctx, h.s, running, paused, done))

	failInterruptedNgExecutions(h.ctx, h.s, zap.NewNop())

	for _, ex := range []*types.NgExecution{running, paused} {
		row, err := store.LookupAutomationNgExecutionByID(h.ctx, h.s, ex.ID)
		req.NoError(err)
		req.Equal(string(execTypes.StatusFailed), row.Status)
		req.Equal(ngExecutionInterrupted, row.Error)
		req.NotNil(row.CompletedAt)
	}

	row, err := store.LookupAutomationNgExecutionByID(h.ctx, h.s, done.ID)
	req.NoError(err)
	req.Equal(string(execTypes.StatusCompleted), row.Status)
	req.Empty(row.Error)
}
