package automation_exec

import (
	"context"
	"testing"

	manager "github.com/crusttech/human/server/pkg/automation_exec/runtime_manager"
	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
)

// A manager whose runs end before Start returns, as a run with nothing to wait
// on does; once ended, a run is no longer in the manager.
type finishedRunManager struct{}

func (finishedRunManager) Start(context.Context, id.ID, int, types.ExecutionParams) (id.ID, error) {
	return id.MustNumID(1), nil
}

func (finishedRunManager) StartEntry(context.Context, id.ID, int, types.ExecutionParams) (*manager.RuntimeEntry, error) {
	done := make(chan struct{})
	close(done)
	return &manager.RuntimeEntry{Done: done}, nil
}

func (finishedRunManager) Get(id.ID) (*manager.RuntimeEntry, error) {
	return nil, manager.ErrExecutionNotFound
}

func (finishedRunManager) Stop(id.ID) error { return manager.ErrExecutionNotFound }

type completedLedger struct{ ledgerAPI }

func (completedLedger) GetExecution(context.Context, id.ID, id.ID, int) (*types.Execution, error) {
	return &types.Execution{Status: types.StatusCompleted}, nil
}

// TL;DR: Waiting on a run that ends at once still hands back its result.
// Example: "Run" on a TAQ whose only step is End answers completed, not
// "execution not found".
func TestExecuteAndWait_RunEndsBeforeTheWait(t *testing.T) {
	svc := &automationService{rm: finishedRunManager{}, led: completedLedger{}}

	res, err := svc.ExecuteAndWait(context.Background(), id.MustNumID(1), 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("ExecuteAndWait: %v", err)
	}
	if res.Status != types.StatusCompleted {
		t.Fatalf("want completed, got %s", res.Status)
	}
}

type returningLedger struct{ ledgerAPI }

func (returningLedger) GetExecution(context.Context, id.ID, id.ID, int) (*types.Execution, error) {
	return &types.Execution{
		Status: types.StatusCompleted,
		Output: map[string]expr.TypedValue{
			"found": expr.Must(expr.NewBoolean(true)),
			"name":  expr.Must(expr.NewString("Ana")),
		},
	}, nil
}

// TL;DR: The caller that waited on a run gets what its End returned, as plain values.
// Example: a custom app page running "find client" reads output.found and output.name.
func TestExecuteAndWait_HandsBackTheOutput(t *testing.T) {
	svc := &automationService{rm: finishedRunManager{}, led: returningLedger{}}

	res, err := svc.ExecuteAndWait(context.Background(), id.MustNumID(1), 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("ExecuteAndWait: %v", err)
	}
	if res.Output["found"] != true || res.Output["name"] != "Ana" {
		t.Fatalf("want found=true, name=Ana, got %v", res.Output)
	}
}

// TL;DR: A run whose End returned nothing has no output at all, not an empty one.
func TestExecuteAndWait_NoOutputWhenNothingReturned(t *testing.T) {
	svc := &automationService{rm: finishedRunManager{}, led: completedLedger{}}

	res, err := svc.ExecuteAndWait(context.Background(), id.MustNumID(1), 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("ExecuteAndWait: %v", err)
	}
	if res.Output != nil {
		t.Fatalf("want no output, got %v", res.Output)
	}
}
