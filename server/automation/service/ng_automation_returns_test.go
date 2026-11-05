package service

import (
	"context"
	"sync"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/automation_exec/runtime"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type returnsLedger struct {
	returned  map[string]expr.TypedValue
	completed int
}

func (*returnsLedger) StepStarted(context.Context, id.ID, id.ID, id.ID, int) error        { return nil }
func (*returnsLedger) StepCompleted(context.Context, id.ID, id.ID, id.ID, int, any) error { return nil }
func (*returnsLedger) StepFailed(context.Context, id.ID, id.ID, id.ID, int, error) error  { return nil }
func (l *returnsLedger) ExecutionReturned(_ context.Context, _, _ id.ID, _ int, out map[string]expr.TypedValue) error {
	l.returned = out
	return nil
}
func (l *returnsLedger) ExecutionCompleted(context.Context, id.ID, id.ID, int) error {
	l.completed++
	return nil
}
func (*returnsLedger) ExecutionFailed(context.Context, id.ID, id.ID, int, error) error { return nil }
func (*returnsLedger) RecordFrame(context.Context, id.ID, id.ID, int, execTypes.StackFrame) error {
	return nil
}

type openGate struct{}

func (openGate) Request(id.ID, int) (<-chan struct{}, error) {
	ch := make(chan struct{})
	close(ch)
	return ch, nil
}

func returnsTAQ(end ...*types.Expr) *types.NgAutomation {
	return &types.NgAutomation{
		ID:       1,
		RunAs:    1,
		Triggers: types.NgAutomationTriggerSet{{ID: 11, Handle: "ask", Enabled: true, ResourceType: "compose:record", EventType: "onManual"}},
		Steps:    types.NgAutomationStepSet{{ID: 21, Handle: "end", Kind: "termination", Ref: "termination", Arguments: end}},
		Paths:    types.NgAutomationPathSet{{ParentID: 11, ChildID: 21}},
	}
}

func returnsService() *ngAutomation {
	Registry().AddTypes(&expr.Any{}, &expr.Boolean{}, &expr.String{}, &expr.Integer{})
	return &ngAutomation{services: &ngAutomationServices{
		log:    zap.NewNop(),
		mux:    &sync.RWMutex{},
		parser: expr.NewParser(),
	}}
}

// An End's Returns are evaluated when the run reaches it, each under its own
// name: a literal as the type it was given, a linked value as what it reads.
func TestNgAutomation_EndReturnsItsValues(t *testing.T) {
	ctx := cli.Context()
	id.Init(ctx)

	a := returnsTAQ(
		&types.Expr{ArgumentName: "returns", Target: "found", Type: "Boolean", Value: "true"},
		&types.Expr{ArgumentName: "returns", Target: "code", Type: "String", Scope: "ask", Expr: "code"},
	)

	exe, issues := ConvertNgAutomation(ctx, returnsService(), a)
	require.Empty(t, issues)

	l := &returnsLedger{}
	global := expr.Must(expr.NewVars(map[string]expr.TypedValue{"code": expr.Must(expr.NewString("Q7f"))}))
	r := runtime.Runtime(zap.NewNop(), id.MustNumID(id.Next()), exe, openGate{}, l, "ask")
	require.NoError(t, r.Start(context.Background(), global.(*expr.Vars)))

	require.Equal(t, 1, l.completed)
	require.Len(t, l.returned, 2)
	require.Equal(t, true, l.returned["found"].Get())
	require.Equal(t, "Q7f", l.returned["code"].Get())
}

// An End returning one name twice, or a value with no name, is refused when
// the TAQ is stored, not discovered when it runs.
func TestNgAutomation_EndReturnsAreNamedOnce(t *testing.T) {
	ctx := cli.Context()
	id.Init(ctx)

	cases := map[string][]*types.Expr{
		"twice": {
			{ArgumentName: "returns", Target: "found", Type: "String", Value: "a"},
			{ArgumentName: "returns", Target: "found", Type: "String", Value: "b"},
		},
		"nameless": {{Type: "String", Value: "a"}},
	}

	for name, end := range cases {
		t.Run(name, func(t *testing.T) {
			_, issues := ConvertNgAutomation(ctx, returnsService(), returnsTAQ(end...))
			require.NotEmpty(t, issues)
		})
	}
}
