package runtime

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func mkResolveRuntime(t *testing.T) *runtime {
	t.Helper()

	global, err := expr.NewVars(map[string]any{"greeting": "hello"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	return &runtime{
		globalState: global,
		entryPoint:  "trigger_1",
		scheduler:   &scheduler{},
		log:         zap.NewNop(),
	}
}

func argScoped(scope string) types.StepArg {
	return types.StepArg{Expr: &types.Expr{ArgumentName: "a", Scope: scope, Source: "greeting"}}
}

// TL;DR: the reserved scope names are served from the global state, never looked up among step outputs.
// Example: identities the server injects (invoker, runner) live in the global scope, so a step
// referencing them names scope "global" — which no step ever produces an output under.
func TestResolveInputs_ReservedScopesComeFromGlobalState(t *testing.T) {
	for _, scope := range []string{"", "global", "trigger_1"} {
		r := mkResolveRuntime(t)
		step := &types.Step{Arguments: []types.StepArg{argScoped(scope)}}

		out, err := r.resolveInputs(step)
		if err != nil {
			t.Fatalf("scope %q: unexpected error: %v", scope, err)
		}
		if out[scope] != r.globalState {
			t.Errorf("scope %q: expected the global state, got %v", scope, out[scope])
		}
	}
}

// TL;DR: an unknown scope is still an error — the reserved-name shortcut must not swallow a real miss.
// Example: a step pulling from a sibling that was deleted should fail loudly, not read the global scope.
func TestResolveInputs_UnknownScopeStillFails(t *testing.T) {
	r := mkResolveRuntime(t)
	step := &types.Step{Arguments: []types.StepArg{argScoped("step_9")}}

	if _, err := r.resolveInputs(step); err == nil {
		t.Fatal("expected an error for a scope no step produces")
	}
}

// TL;DR: a trigger of the executable that did not start the run is an absent scope, not an unknown one.
// Example: a step shared by "record created" and "record updated" reads the updated trigger's values
// while "record created" started the run; the step decides what an absent value means.
func TestResolveInputs_UnfiredTriggerIsAbsent(t *testing.T) {
	r := mkResolveRuntime(t)
	r.exec = types.Executable{Entries: map[string][]id.ID{"trigger_1": nil, "trigger_2": nil}}
	step := &types.Step{Arguments: []types.StepArg{argScoped("trigger_2")}}

	out, err := r.resolveInputs(step)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	vv, has := out["trigger_2"]
	if !has || vv != nil {
		t.Errorf("expected trigger_2 as an absent (nil) scope, got %v (present: %v)", vv, has)
	}
}

// seeScopes is a gateway that records the scopes it was shown
type seeScopes struct{ seen *map[string]*expr.Vars }

func (p seeScopes) Select(_ context.Context, scope map[string]*expr.Vars) ([]int, error) {
	*p.seen = scope
	return []int{0}, nil
}
func (seeScopes) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	return nil, nil
}

// TL;DR: a condition sees a trigger that did not start the run as an empty scope.
// Example: "if trigger_a.record…" on a run started by trigger_b reads nothing instead of failing the run.
func TestGatewayScope_UnfiredTriggerIsEmpty(t *testing.T) {
	var seen map[string]*expr.Vars
	end := loopStep(3, "end", "termination", noopHandler{}, 2)
	B := loopStep(2, "b", "function", noopHandler{}, 1, end)
	G := loopStep(1, "g", "gatewayExclusive", seeScopes{&seen}, 0, B)

	l := &loopLedger{}
	exe := types.Executable{ID: stepID(999), Steps: []types.Step{G, B, end}, Entries: map[string][]id.ID{
		"trigger_a": {stepID(1)},
		"trigger_b": {stepID(1)},
	}}
	global, _ := expr.NewVars(map[string]any{"greeting": "hello"})
	r := Runtime(zap.NewNop(), stepID(77), exe, loopGate{}, l, "trigger_b")
	require.NoError(t, r.Start(context.Background(), global))
	require.Equal(t, 1, l.completed)

	require.NotNil(t, seen["trigger_a"], "the trigger that did not fire is a scope")
	require.False(t, seen["trigger_a"].Has("greeting"), "and it holds nothing")
	require.True(t, seen["trigger_b"].Has("greeting"), "the trigger that fired reads the run's input")
}
