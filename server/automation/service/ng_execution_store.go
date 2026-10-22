package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/crusttech/human/server/automation/types"
	runnerSvc "github.com/crusttech/human/server/pkg/automation_exec"
	"github.com/crusttech/human/server/pkg/automation_exec/ledger"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"go.uber.org/zap"
)

const (
	// how often TAQ runs past their purge time are deleted
	ngExecutionPurgeInterval = time.Hour

	// runs the per-TAQ list returns, newest first
	ngExecutionListLimit = 100

	// the error a run left unfinished by a stopped server is closed with
	ngExecutionInterrupted = "interrupted: the server stopped before the run finished"
)

// failInterruptedNgExecutions marks failed the runs a previous server process
// left unfinished, since nothing is left to finish them; it runs before the
// engine starts any run of its own
func failInterruptedNgExecutions(ctx context.Context, s store.AutomationNgExecutions, log *zap.Logger) {
	rows, _, err := store.SearchAutomationNgExecutions(ctx, s, types.NgExecutionFilter{
		Status: []string{string(execTypes.StatusCreated), string(execTypes.StatusRunning), string(execTypes.StatusPaused)},
	})
	if err != nil {
		log.Error("failed to find interrupted TAQ executions", zap.Error(err))
		return
	}

	at := time.Now().UTC()
	for _, row := range rows {
		row.Status = string(execTypes.StatusFailed)
		row.Error = ngExecutionInterrupted
		row.CompletedAt = &at
		row.UpdatedAt = &at

		if err = store.UpdateAutomationNgExecution(ctx, s, row); err != nil {
			log.Error("failed to close interrupted TAQ execution", zap.Uint64("executionID", row.ID), zap.Error(err))
		}
	}

	if len(rows) > 0 {
		log.Info("closed TAQ executions interrupted by a restart", zap.Int("count", len(rows)))
	}
}

// storeNgExecution returns the ledger's store: every TAQ run is written when
// it starts and whenever its status changes
func storeNgExecution(s store.AutomationNgExecutions, log *zap.Logger) ledger.ExecutionSink {
	return func(ctx context.Context, ex execTypes.Execution) {
		// a cancelled run still has to be recorded as one
		ctx = context.WithoutCancel(ctx)

		if err := store.UpsertAutomationNgExecution(ctx, s, ngExecutionRow(ex)); err != nil {
			log.Error("failed to store TAQ execution",
				zap.Uint64("executionID", ex.ID.Num()),
				zap.String("status", string(ex.Status)),
				zap.Error(err),
			)
		}
	}
}

// purgeNgExecutions deletes the TAQ runs whose purge time has passed, every
// ngExecutionPurgeInterval until ctx is done
func purgeNgExecutions(ctx context.Context, s store.AutomationNgExecutions, log *zap.Logger) {
	ticker := time.NewTicker(ngExecutionPurgeInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := store.DeleteExpiredAutomationNgExecutions(ctx, s); err != nil {
				log.Error("failed to purge expired TAQ executions", zap.Error(err))
			}
		}
	}
}

// ngExecutionRow is the stored form of a run, its times in UTC
func ngExecutionRow(ex execTypes.Execution) *types.NgExecution {
	var (
		createdAt = ex.CreatedAt.UTC()
		updatedAt = ex.UpdatedAt.UTC()
	)

	row := &types.NgExecution{
		ID:           ex.ID.Num(),
		ProjectID:    ex.ProjectID,
		AutomationID: ex.ExecutableID.Num(),
		Revision:     ex.Revision,
		Status:       string(ex.Status),
		EventType:    ex.EventType,
		ResourceType: ex.ResourceType,
		EntryPoint:   ex.EntryPoint,
		TraceID:      ex.TraceID,
		CreatedBy:    ex.InvokedBy,
		CreatedAt:    createdAt,
		UpdatedAt:    &updatedAt,
	}

	if ex.EndedAt != nil {
		at := ex.EndedAt.UTC()
		row.CompletedAt = &at
	}

	if ex.KeepFor > 0 {
		at := createdAt.Add(time.Duration(ex.KeepFor) * time.Second)
		row.PurgeAt = &at
	}

	if ex.Error != nil {
		row.Error = ex.Error.Error()
	}

	if len(ex.Trace) > 0 {
		row.Stacktrace = make(types.NgExecutionStacktrace, len(ex.Trace))
		for i, f := range ex.Trace {
			row.Stacktrace[i] = types.NgExecutionFrame{
				ID:        f.ID.Num(),
				StepID:    f.StepID.Num(),
				ParentID:  f.ParentID.Num(),
				Handle:    f.Handle,
				Kind:      f.Kind,
				Input:     f.Input,
				Output:    f.Output,
				Args:      f.Args,
				StartedAt: f.StartedAt,
				EndedAt:   f.EndedAt,
			}
			if f.Error != nil {
				row.Stacktrace[i].Error = f.Error.Error()
			}
		}
	}

	return row
}

func ngExecutionResult(row *types.NgExecution) *execTypes.ExecutionResult {
	out := &execTypes.ExecutionResult{
		ExecutionID:  id.MustNumID(row.ID),
		ExecutableID: id.MustNumID(row.AutomationID),
		Revision:     row.Revision,
		Status:       execTypes.Status(row.Status),
		Error:        row.Error,
		StartedAt:    row.CreatedAt,
		EndedAt:      row.CompletedAt,
		EventType:    row.EventType,
		ResourceType: row.ResourceType,
		EntryPoint:   row.EntryPoint,
	}

	if row.CompletedAt != nil {
		out.Duration = runnerSvc.FormatDuration(row.CompletedAt.Sub(row.CreatedAt))
	}

	return out
}

func ngExecutionFrames(row *types.NgExecution) []execTypes.StackFrame {
	out := make([]execTypes.StackFrame, len(row.Stacktrace))
	for i, f := range row.Stacktrace {
		out[i] = execTypes.StackFrame{
			ID:        numID(f.ID),
			StepID:    numID(f.StepID),
			ParentID:  numID(f.ParentID),
			Handle:    f.Handle,
			Kind:      f.Kind,
			Input:     f.Input,
			Output:    f.Output,
			Args:      f.Args,
			StartedAt: f.StartedAt,
			EndedAt:   f.EndedAt,
		}
		if f.Error != "" {
			out[i].Error = storedFrameError(f.Error)
		}
	}

	return out
}

// storedFrameError is a step's error read back from the store: only its
// message survives, and it marshals the way the engine's errors do
type storedFrameError string

func (e storedFrameError) Error() string { return string(e) }

func (e storedFrameError) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"message": string(e)})
}

// engineDroppedRun reports whether the engine no longer holds the run, so
// the store has to answer for it
func engineDroppedRun(err error) bool {
	return errors.Is(err, ledger.ErrExecutionNotFound)
}

func numID(n uint64) id.ID {
	if n == 0 {
		return id.Zero()
	}
	return id.MustNumID(n)
}

// searchNgExecutions lists stored TAQ runs newest first
func searchNgExecutions(ctx context.Context, s store.AutomationNgExecutions, f types.NgExecutionFilter) ([]*execTypes.ExecutionResult, types.NgExecutionFilter, error) {
	if f.PageCursor == nil {
		var err error
		if f.Sorting, err = filter.NewSorting("createdAt DESC, id DESC"); err != nil {
			return nil, f, err
		}
	}

	rows, f, err := store.SearchAutomationNgExecutions(ctx, s, f)
	if err != nil {
		return nil, f, err
	}

	out := make([]*execTypes.ExecutionResult, len(rows))
	for i, row := range rows {
		out[i] = ngExecutionResult(row)
	}

	return out, f, nil
}
