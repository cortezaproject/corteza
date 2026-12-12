package automation

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A list hands back an empty page with a cursor when the rows on it were all
// ones the caller may not read; an iterator reads past it to the rows after.
func TestSetIteratorsReadPastEmptyPages(t *testing.T) {
	// one row, two empty pages that hand on a cursor, one row
	pages := [][]uint64{{1}, {}, {}, {2}}

	type iterator interface {
		More(context.Context, *expr.Vars) (bool, error)
		Next(context.Context, *expr.Vars) (*expr.Vars, error)
	}

	// load serves the pages in turn, returning the page and whether another follows
	load := func() func() ([]uint64, bool) {
		at := 0
		return func() ([]uint64, bool) {
			p := pages[at]
			at++
			return p, at < len(pages)
		}
	}

	cursor := func(more bool) *filter.PagingCursor {
		if more {
			return &filter.PagingCursor{}
		}
		return nil
	}

	walk := func(t *testing.T, it iterator, start func() error) {
		req := require.New(t)
		req.NoError(start())

		ctx := context.Background()
		var read int
		for {
			more, err := it.More(ctx, nil)
			req.NoError(err)
			if !more {
				break
			}

			_, err = it.Next(ctx, nil)
			req.NoError(err)
			read++
			req.LessOrEqual(read, 2)
		}

		req.Equal(2, read)
	}

	t.Run("users", func(t *testing.T) {
		next, it := load(), &userSetIterator{}
		it.loader = func() error {
			ids, more := next()
			it.ptr, it.buffer = 0, nil
			for _, id := range ids {
				it.buffer = append(it.buffer, &types.User{ID: id})
			}
			it.filter.NextPage = cursor(more)
			return nil
		}
		walk(t, it, it.loader)
	})

	t.Run("roles", func(t *testing.T) {
		next, it := load(), &roleSetIterator{}
		it.loader = func() error {
			ids, more := next()
			it.ptr, it.buffer = 0, nil
			for _, id := range ids {
				it.buffer = append(it.buffer, &types.Role{ID: id})
			}
			it.filter.NextPage = cursor(more)
			return nil
		}
		walk(t, it, it.loader)
	})

	t.Run("templates", func(t *testing.T) {
		next, it := load(), &templateSetIterator{}
		it.loader = func() error {
			ids, more := next()
			it.ptr, it.buffer = 0, nil
			for _, id := range ids {
				it.buffer = append(it.buffer, &types.Template{ID: id})
			}
			it.filter.NextPage = cursor(more)
			return nil
		}
		walk(t, it, it.loader)
	})

	t.Run("reminders", func(t *testing.T) {
		next, it := load(), &reminderSetIterator{}
		it.loader = func() error {
			ids, more := next()
			it.ptr, it.buffer = 0, nil
			for _, id := range ids {
				it.buffer = append(it.buffer, &types.Reminder{ID: id})
			}
			it.filter.NextPage = cursor(more)
			return nil
		}
		walk(t, it, it.loader)
	})
}
