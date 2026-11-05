package runtime

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

// returns is an End handing back fixed values, as an End with Returns does
type returns map[string]string

func (r returns) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	out := make(map[string]expr.TypedValue, len(r))
	for k, v := range r {
		out[k] = expr.Must(expr.NewString(v))
	}
	return expr.NewVars(out)
}

func returned(l *loopLedger) map[string]string {
	if l.returned == nil {
		return nil
	}
	out := map[string]string{}
	for k, v := range l.returned {
		out[k] = v.Get().(string)
	}
	return out
}

// TL;DR: A run returns what the End it reached returned.
// Example: "code matches? → End found=yes / End found=no" returns found=no on the Else arm.
func TestReturns_TheEndReachedIsWhatTheRunReturns(t *testing.T) {
	for arm, want := range map[int]string{0: "yes", 1: "no"} {
		endYes := loopStep(3, "end_yes", "termination", returns{"found": "yes", "name": "Ana"}, 1)
		endNo := loopStep(4, "end_no", "termination", returns{"found": "no"}, 1)
		G := loopStep(1, "g", "gatewayExclusive", pick{[]int{arm}}, 0, endYes, endNo)

		l := runLoop(t, G, endYes, endNo)
		require.Equal(t, want, returned(l)["found"])
		if arm == 1 {
			require.NotContains(t, returned(l), "name", "the arm not taken returns nothing")
		}
	}
}

// TL;DR: Parallel arms that both return are merged; a name both return keeps the later one's value.
func TestReturns_ParallelArmsAreMerged(t *testing.T) {
	endB := loopStep(3, "end_b", "termination", returns{"b": "1", "same": "b"}, 1)
	endC := loopStep(4, "end_c", "termination", returns{"c": "1", "same": "c"}, 1)
	G := loopStep(1, "g", "gatewayInclusive", pick{[]int{0, 1}}, 0, endB, endC)

	got := returned(runLoop(t, G, endB, endC))
	require.Equal(t, "1", got["b"])
	require.Equal(t, "1", got["c"])
	require.Contains(t, []string{"b", "c"}, got["same"])
}

// TL;DR: An End with no Returns returns nothing, and the run still completes.
func TestReturns_NoneReturnsNothing(t *testing.T) {
	end := loopStep(2, "end", "termination", noopHandler{}, 1)
	B := loopStep(1, "b", "function", &countingHandler{}, 0, end)

	require.Nil(t, runLoop(t, B, end).returned)
}
