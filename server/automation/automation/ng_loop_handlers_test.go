package automation

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/stretchr/testify/require"
)

// counts drains an iterator into the counters it hands out and the counter
// it marks as last
func counts(t *testing.T, it wfexec.IteratorHandler) (got []int64, last int64) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < 100; i++ {
		more, err := it.More(ctx, nil)
		require.NoError(t, err)
		if !more {
			return
		}
		out, err := it.Next(ctx, nil)
		require.NoError(t, err)
		c := out.GetValue()["counter"].Get().(int64)
		got = append(got, c)
		if out.GetValue()["isLast"].Get().(bool) {
			last = c
		}
	}
	t.Fatal("the count did not end")
	return
}

func countArgs(first, last, step int64) *expr.Vars {
	in := &expr.Vars{}
	_ = in.Set("first", first)
	_ = in.Set("last", last)
	_ = in.Set("step", step)
	return in
}

// TL;DR: A TAQ Count runs from first through last, either way, and marks
// the pass on last as the last one.
// Example: Count 1 to 3 sends 3 reminders, not 2.
func TestNgLoopSequence_RunsThroughLast(t *testing.T) {
	seq := ngLoopHandler{}.Sequence().Iterator

	for _, c := range []struct {
		first, last, step int64
		want              []int64
	}{
		{1, 3, 1, []int64{1, 2, 3}},
		{3, 1, -1, []int64{3, 2, 1}},
		{2, 2, 1, []int64{2}},
		{1, 10, 4, []int64{1, 5, 9}},
	} {
		it, err := seq(context.Background(), countArgs(c.first, c.last, c.step))
		require.NoError(t, err)
		got, last := counts(t, it)
		require.Equal(t, c.want, got, "%d to %d by %d", c.first, c.last, c.step)
		require.Equal(t, c.want[len(c.want)-1], last)
	}
}

// TL;DR: A Count that could never reach last, or never move, is refused.
func TestNgLoopSequence_RefusesWhatCannotEnd(t *testing.T) {
	seq := ngLoopHandler{}.Sequence().Iterator

	_, err := seq(context.Background(), countArgs(1, 3, 0))
	require.Error(t, err)
	_, err = seq(context.Background(), countArgs(3, 1, 1))
	require.Error(t, err)
}

// TL;DR: A workflow's sequence loop still stops before last.
func TestLoopSequence_WorkflowStopsBeforeLast(t *testing.T) {
	it, err := loopHandler{}.sequence(context.Background(), &loopSequenceArgs{hasFirst: true, First: 1, hasLast: true, Last: 3})
	require.NoError(t, err)
	got, _ := counts(t, it)
	require.Equal(t, []int64{1, 2}, got)
}
