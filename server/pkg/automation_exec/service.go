package automation_exec

import (
	"context"
	"fmt"
	"time"

	"github.com/crusttech/human/server/pkg/automation_exec/governor"
	"github.com/crusttech/human/server/pkg/automation_exec/ledger"
	"github.com/crusttech/human/server/pkg/automation_exec/registry"
	manager "github.com/crusttech/human/server/pkg/automation_exec/runtime_manager"
	"github.com/crusttech/human/server/pkg/automation_exec/supervisor"
	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"go.uber.org/zap"
)

type (
	automationService struct {
		log *zap.Logger
		reg registrySvc
		// @todo when needed
		sup interface{}

		rm  runtimeManagerAPI
		led ledgerAPI
	}

	registrySvc interface {
		Add(ctx context.Context, exec types.Executable) error
		Deprecate(ctx context.Context, executableID id.ID, revision int) error
		Remove(ctx context.Context, executableID id.ID, revision int) error
	}

	ledgerAPI interface {
		GetExecution(ctx context.Context, executableID, executionID id.ID, revision int) (*types.Execution, error)
		GetTrace(ctx context.Context, executableID, executionID id.ID, revision int) ([]types.StackFrame, error)
		ListExecutionsByExecutable(ctx context.Context, executableID id.ID) ([]*types.Execution, error)
		ListExecutions(ctx context.Context) ([]*types.Execution, error)
	}

	runtimeManagerAPI interface {
		Start(ctx context.Context, executableID id.ID, revision int, params types.ExecutionParams) (id.ID, error)
		StartEntry(ctx context.Context, executableID id.ID, revision int, params types.ExecutionParams) (*manager.RuntimeEntry, error)
		Get(execID id.ID) (*manager.RuntimeEntry, error)
		Stop(execID id.ID) error
	}
)

// Option configures the ledger the service is built around
type Option = ledger.Option

// WithExecutionSink hands every terminal execution to fn
func WithExecutionSink(fn ledger.ExecutionSink) Option {
	return ledger.WithTerminalSink(fn)
}

// WithExecutionStore hands every execution to fn as it starts and as its
// status changes; the ledger holds runs only while they run
func WithExecutionStore(fn ledger.ExecutionSink) Option {
	return ledger.WithStore(fn)
}

func AutomationService(ctx context.Context, log *zap.Logger, cfg manager.Config, opts ...Option) (*automationService, error) {
	log.Debug("initializing ledger")
	led := ledger.Ledger(log.Named("ledger"), opts...)
	go led.Watch(ctx)
	log.Debug("initialized ledger")

	log.Debug("initializing governor")
	gov := governor.Governor(ctx, log.Named("governor"))
	log.Debug("initialized governor")

	log.Debug("initializing registry")
	reg := registry.Registry(log.Named("registry"), led)
	log.Debug("initialized registry")

	log.Debug("initializing runtime-manager")
	rm, err := manager.RuntimeManager(ctx, log.Named("runtime-manager"), reg, led, gov, cfg)
	log.Debug("initialized runtime-manager")

	if err != nil {
		return nil, err
	}

	log.Debug("initializing supervisor")
	sup := supervisor.Supervisor(log.Named("supervisor"), led, rm)
	log.Debug("initialized supervisor")

	return &automationService{
		log: log,
		reg: reg,
		rm:  rm,
		led: led,
		sup: sup,
	}, nil
}

// ---- facade API ----

func (s *automationService) RegisterExecutable(ctx context.Context, exe types.Executable) error {
	return s.reg.Add(ctx, exe)
}

func (s *automationService) DeprecateExecutable(ctx context.Context, exeID id.ID, rev int) error {
	return s.reg.Deprecate(ctx, exeID, rev)
}

func (s *automationService) RemoveExecutable(ctx context.Context, exeID id.ID, rev int) error {
	return s.reg.Remove(ctx, exeID, rev)
}

func (s *automationService) Execute(
	ctx context.Context,
	exeID id.ID,
	rev int,
	params types.ExecutionParams,
) (id.ID, error) {
	return s.rm.Start(ctx, exeID, rev, params)
}

// StopExecution stops a run of the executable that is queued or running
func (s *automationService) StopExecution(_ context.Context, exeID, execID id.ID) error {
	e, err := s.rm.Get(execID)
	if err != nil {
		return err
	}
	if !e.ExecutableID().Equal(exeID) {
		return manager.ErrExecutionNotFound
	}
	return s.rm.Stop(execID)
}

func (s *automationService) ExecuteAndWait(
	ctx context.Context,
	exeID id.ID,
	rev int,
	params types.ExecutionParams,
) (*types.ExecutionResult, error) {
	params.Wait = true
	entry, err := s.rm.StartEntry(ctx, exeID, rev, params)
	if err != nil {
		return nil, err
	}
	executionID := entry.ID()

	select {
	case <-entry.Done:
		// Fetch execution details from ledger
		exec, err := s.led.GetExecution(ctx, exeID, executionID, rev)
		if err != nil {
			return nil, err
		}

		out := s.prepMetaResponse(exec)
		out.Output = untypedOutput(exec.Output)
		return out, nil

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *automationService) GetExecutionTrace(ctx context.Context, exeID id.ID, rev int, executionID id.ID) ([]types.StackFrame, error) {
	// Every recorded frame, terminations included: a termination frame is how a
	// caller tells which branch arm ran, since only a reached one has a frame.
	return s.led.GetTrace(ctx, exeID, executionID, rev)
}

func (s *automationService) ListExecutions(ctx context.Context, exeID id.ID, rev int) ([]*types.ExecutionResult, error) {
	// @todo
	_ = rev

	execs, err := s.led.ListExecutionsByExecutable(ctx, exeID)
	if err != nil {
		return nil, err
	}

	out := make([]*types.ExecutionResult, 0, len(execs))
	for _, exec := range execs {
		out = append(out, s.prepMetaResponse(exec))
	}

	return out, nil
}

func (s *automationService) ListAllExecutions(ctx context.Context, f types.ExecutionFilter) ([]*types.ExecutionResult, error) {
	execs, err := s.led.ListExecutions(ctx)
	if err != nil {
		return nil, err
	}

	// build automationID set for O(1) lookup
	aidSet := make(map[string]struct{}, len(f.AutomationID))
	for _, a := range f.AutomationID {
		aidSet[a] = struct{}{}
	}
	statusSet := make(map[string]struct{}, len(f.Status))
	for _, s := range f.Status {
		statusSet[s] = struct{}{}
	}

	out := make([]*types.ExecutionResult, 0, len(execs))
	for _, exec := range execs {
		if len(aidSet) > 0 {
			if _, ok := aidSet[exec.ExecutableID.String()]; !ok {
				continue
			}
		}
		if f.EventType != "" && exec.EventType != f.EventType {
			continue
		}
		if f.ResourceType != "" && exec.ResourceType != f.ResourceType {
			continue
		}
		if len(statusSet) > 0 {
			if _, ok := statusSet[string(exec.Status)]; !ok {
				continue
			}
		}
		out = append(out, s.prepMetaResponse(exec))
	}

	return out, nil
}

func (s *automationService) prepMetaResponse(exec *types.Execution) *types.ExecutionResult {
	out := &types.ExecutionResult{
		ExecutionID:  exec.ID,
		ExecutableID: exec.ExecutableID,
		Revision:     exec.Revision,
		Status:       exec.Status,
		StartedAt:    exec.CreatedAt,
		EndedAt:      exec.EndedAt,
		EventType:    exec.EventType,
		ResourceType: exec.ResourceType,
		EntryPoint:   exec.EntryPoint,
	}

	if exec.EndedAt != nil {
		out.Duration = FormatDuration(exec.EndedAt.Sub(exec.CreatedAt))
	}

	if exec.Error != nil {
		out.Error = exec.Error.Error()
		out.Err = exec.Error
	}

	return out
}

// untypedOutput is what a run returned as plain values, nil when it
// returned nothing
func untypedOutput(in map[string]expr.TypedValue) map[string]any {
	if len(in) == 0 {
		return nil
	}

	return expr.Plain(in).(map[string]any)
}

func FormatDuration(d time.Duration) string {
	ms := float64(d.Nanoseconds()) / 1e6

	if ms < 100000 {
		return fmt.Sprintf("%.3fms", ms)
	}

	seconds := d.Seconds()
	if seconds < 1000 {
		return fmt.Sprintf("%.3fs", seconds)
	}

	minutes := d.Minutes()
	if minutes < 1000 {
		return fmt.Sprintf("%.3fmin", minutes)
	}

	return fmt.Sprintf("%.3fh", d.Hours())
}
