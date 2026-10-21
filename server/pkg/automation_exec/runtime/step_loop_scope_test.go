package runtime

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

// itemsOf hands an iterator whose passes carry item = 1, 2, … max
type itemsOf struct{ max int }

func (l itemsOf) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	out := &expr.Vars{}
	_ = out.Set("_iter_handler", expr.Must(expr.NewAny(&itemIterator{max: l.max})))
	return out, nil
}

type itemIterator struct{ n, max int }

func (m *itemIterator) Start(context.Context, *expr.Vars) error { return nil }
func (m *itemIterator) More(context.Context, *expr.Vars) (bool, error) {
	return m.n < m.max, nil
}
func (m *itemIterator) Next(context.Context, *expr.Vars) (*expr.Vars, error) {
	m.n++
	return expr.NewVars(map[string]any{"item": expr.Must(expr.NewInteger(m.n))})
}
func (m *itemIterator) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	return nil, nil
}

// seeItem is a gateway that records the loop item it was shown
type seeItem struct{ seen *[]any }

func (p seeItem) Select(_ context.Context, scope map[string]*expr.Vars) ([]int, error) {
	if it := scope["it"]; it != nil {
		*p.seen = append(*p.seen, it.GetValue()["item"].Get())
	}
	return []int{0}, nil
}
func (seeItem) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	return nil, nil
}

// TL;DR: A branch inside a loop decides on the current item.
// Example: for each order, "if it.item.total > 100" — the condition reads the order.
func TestLoopScope_GatewaySeesItem(t *testing.T) {
	var seen []any
	end := loopStep(4, "end", "termination", noopHandler{}, 3)
	B := loopStep(3, "b", "function", noopHandler{}, 2, end)
	G := loopStep(2, "g", "gatewayExclusive", seeItem{&seen}, 1, B)
	it := loopStep(1, "it", "iterator", itemsOf{2}, 0, G)

	runLoop(t, it, G, B, end)
	require.Equal(t, []any{int64(1), int64(2)}, seen)
}

// readItem records the item the named loop's scope holds
type readItem struct {
	loop string
	got  *[]any
}

func (h readItem) ExecN(_ context.Context, r *types.ExecRequest) (types.ExecResponse, error) {
	if it := r.Scope[h.loop]; it != nil {
		*h.got = append(*h.got, it.GetValue()["item"].Get())
	}
	return nil, nil
}

// TL;DR: A step after a loop reads what the loop last held.
// Example: after "for each line", a summary step reads it.counter.
func TestLoopScope_OutputAfterLoop(t *testing.T) {
	var got []any
	body := loopStep(2, "b", "function", noopHandler{}, 1)
	exitEnd := loopStep(4, "end_exit", "termination", noopHandler{}, 3)
	after := loopStep(3, "after", "function", readItem{"it", &got}, 1, exitEnd)
	after.Arguments = []types.StepArg{{Expr: &types.Expr{ArgumentName: "a", Scope: "it", Source: "item"}}}
	it := loopStep(1, "it", "iterator", itemsOf{3}, 0, body, after)

	runLoop(t, it, body, after, exitEnd)
	require.Equal(t, []any{int64(3)}, got)
}

// TL;DR: An inner loop run again starts from its first item, not the last
// item of its previous run.
// Example: for each customer, for each order — the second customer's orders
// read as theirs.
func TestLoopScope_InnerLoopRunAgain(t *testing.T) {
	var got []any
	read := loopStep(3, "read", "function", readItem{"inner", &got}, 2)
	read.Arguments = []types.StepArg{{Expr: &types.Expr{ArgumentName: "a", Scope: "inner", Source: "item"}}}
	innerEnd := loopStep(4, "end_inner", "termination", noopHandler{}, 2)
	inner := loopStep(2, "inner", "iterator", itemsOf{2}, 1, read, innerEnd)
	outerEnd := loopStep(5, "end_outer", "termination", noopHandler{}, 1)
	outer := loopStep(1, "outer", "iterator", loopOf{2}, 0, inner, outerEnd)

	runLoop(t, outer, inner, read, innerEnd, outerEnd)
	require.Equal(t, []any{int64(1), int64(2), int64(1), int64(2)}, got)
}
