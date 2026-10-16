package dalutils

import (
	"context"
	"errors"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/stretchr/testify/require"
)

// sliceIterator hands out record IDs a window at a time, the way a database
// iterator returns one page per fetch
type sliceIterator struct {
	ids    []uint64
	pos    int
	window uint
	served uint
}

func (i *sliceIterator) Next(context.Context) bool {
	if i.pos >= len(i.ids) || i.served >= i.window {
		return false
	}
	i.pos++
	i.served++
	return true
}

func (i *sliceIterator) More(limit uint, _ dal.ValueGetter) error {
	i.window, i.served = limit, 0
	return nil
}

func (i *sliceIterator) Scan(r dal.ValueSetter) error {
	return r.SetValue("id", 0, i.ids[i.pos-1])
}

func (i *sliceIterator) Err() error                  { return nil }
func (i *sliceIterator) Close() error                { return nil }
func (i *sliceIterator) Sorting() filter.SortExprSet { return nil }

func (i *sliceIterator) Preload(context.Context, uint, *filter.PagingCursor) error { return nil }

func (i *sliceIterator) BackCursor(dal.ValueGetter) (*filter.PagingCursor, error) {
	return &filter.PagingCursor{}, nil
}

func (i *sliceIterator) ForwardCursor(dal.ValueGetter) (*filter.PagingCursor, error) {
	return &filter.PagingCursor{}, nil
}

// The total comes from the database when the connection can count, and from
// walking the records when it can not (an API-backed connection)
func TestDrainIteratorTotal(t *testing.T) {
	var (
		ctx = context.Background()
		mod = &types.Module{ID: 1, NamespaceID: 2}

		f = types.RecordFilter{}

		run = func(count func() (uint, error)) uint {
			iter := &sliceIterator{ids: []uint64{1, 2, 3, 4, 5, 6, 7}, window: 2}
			_, _, out, err := drainIterator(ctx, iter, mod, f, count)
			require.NoError(t, err)
			return out.Total
		}
	)

	f.Limit = 2
	f.IncTotal = true

	require.Equal(t, uint(7), run(nil), "no counter: the records are walked")
	require.Equal(t, uint(42), run(func() (uint, error) { return 42, nil }), "the database counts")
	require.Equal(t, uint(7), run(func() (uint, error) { return 0, errors.New("operation not supported: count") }),
		"a connection that can not count: the records are walked")
}
