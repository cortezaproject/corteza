package runtime

import (
	"context"

	"github.com/crusttech/human/server/system/types"
)

type (
	// RunRecorder writes what an agent did to the action log: its runs, the
	// tools it called and what it was refused or held for.
	RunRecorder interface {
		// RunStarted reserves the entry of a run. The returned context runs
		// it, the entry as the cause of what it does; finish records it.
		RunStarted(ctx context.Context, agent *types.Agent) (_ context.Context, finish func(RunRecord))

		// ToolCalled reserves the entry of a tool call. The returned context
		// runs the tool; finish records it with what the tool returned.
		ToolCalled(ctx context.Context, agent *types.Agent, tool, risk string) (_ context.Context, finish func(error))

		ToolRefused(ctx context.Context, agent *types.Agent, tool, reason string)
		ToolHeld(ctx context.Context, agent *types.Agent, tool, risk string)
		GuardBlocked(ctx context.Context, agent *types.Agent, reason, source string)
	}

	// RunRecord is what the log keeps of a run: references, never the
	// conversation's text.
	RunRecord struct {
		ConversationID uint64

		// the run's trace in the agent observability exporters
		TraceID string

		ProviderID uint64
		Model      string
		ToolCalls  int
		Status     string
		Err        error
	}

	noRecorder struct{}
)

func (noRecorder) RunStarted(ctx context.Context, _ *types.Agent) (context.Context, func(RunRecord)) {
	return ctx, func(RunRecord) {}
}

func (noRecorder) ToolCalled(ctx context.Context, _ *types.Agent, _, _ string) (context.Context, func(error)) {
	return ctx, func(error) {}
}

func (noRecorder) ToolRefused(context.Context, *types.Agent, string, string)  {}
func (noRecorder) ToolHeld(context.Context, *types.Agent, string, string)     {}
func (noRecorder) GuardBlocked(context.Context, *types.Agent, string, string) {}

func (r *runtime) SetRecorder(rec RunRecorder) {
	r.recorder = rec
}

// record is where the runtime writes what agents do; nowhere when no
// recorder is set.
func (r *runtime) record() RunRecorder {
	if r.recorder == nil {
		return noRecorder{}
	}
	return r.recorder
}
