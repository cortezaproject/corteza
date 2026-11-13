package automation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSequenceIteratorCounts(t *testing.T) {
	counters := func(i *sequenceIterator) (out []int64) {
		ctx := context.Background()
		for n := 0; n < 100; n++ {
			more, _ := i.More(ctx, nil)
			if !more {
				return
			}
			v, err := i.Next(ctx, nil)
			require.NoError(t, err)
			out = append(out, v.GetValue()["counter"].Get().(int64))
		}
		t.Fatal("the sequence did not end")
		return
	}

	cases := []struct {
		name              string
		first, last, step int64
		through           bool
		want              []int64
	}{
		{"up", 0, 3, 1, false, []int64{0, 1, 2}},
		{"down", 3, 0, -1, false, []int64{3, 2, 1}},
		{"up through", 0, 3, 1, true, []int64{0, 1, 2, 3}},
		{"down through", 3, 0, -1, true, []int64{3, 2, 1, 0}},
		{"down by two", 10, 0, -2, false, []int64{10, 8, 6, 4, 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			i := &sequenceIterator{counter: c.first, cFirst: c.first, cLast: c.last, cStep: c.step, through: c.through}
			require.Equal(t, c.want, counters(i))
		})
	}
}
