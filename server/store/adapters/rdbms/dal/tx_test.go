package dal_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/filter"
	. "github.com/crusttech/human/server/store/adapters/rdbms/dal"
	"github.com/crusttech/human/server/tests/testdb"
	"github.com/stretchr/testify/require"
)

// A connection's transaction commits what fn wrote, rolls it back when fn
// fails, lets fn read its own writes, and is joined by a nested call. SQLite
// runs fn without one, so a failed fn keeps what it wrote there.
func TestConnection_Tx(t *testing.T) {
	var (
		req = require.New(t)
		ctx = context.Background()

		model = &dal.Model{
			Ident: "dal_connection_tx_test",
			Attributes: dal.AttributeSet{
				dal.PrimaryAttribute("id", &dal.CodecPlain{}),
				dal.FullAttribute("name", &dal.TypeText{}, &dal.CodecPlain{}),
			},
		}

		conn = Connection(s.DB, s.Dialect, s.DataDefiner)

		rolledBack = !testdb.IsSQLite()
		fail       = errors.New("fn failed")
		nextID     = uint64(0)
	)

	_ = s.DataDefiner.TableDrop(ctx, model.Ident)
	req.NoError(conn.CreateModel(ctx, model))
	defer func() { _ = s.DataDefiner.TableDrop(ctx, model.Ident) }()

	create := func(ctx context.Context, name string) error {
		nextID++
		_, err := conn.Create(ctx, model, kv{"id": nextID, "name": name})
		return err
	}

	count := func(ctx context.Context) uint {
		n, err := conn.Count(ctx, model, filter.Generic())
		req.NoError(err)
		return n
	}

	names := func(ctx context.Context) (out []string) {
		i, err := conn.Search(ctx, model, filter.Generic(filter.WithOrderBy(filter.SortExprSet{{Column: "id"}})))
		req.NoError(err)
		defer i.Close()

		for i.Next(ctx) {
			row := kv{}
			req.NoError(i.Scan(row))
			out = append(out, fmt.Sprint(row["name"]))
		}
		req.NoError(i.Err())
		return
	}

	t.Run("commit", func(t *testing.T) {
		req.NoError(conn.Tx(ctx, func(ctx context.Context) error {
			req.Equal(rolledBack, dal.InTx(ctx))
			return create(ctx, "committed")
		}))

		req.Equal(uint(1), count(ctx))
	})

	t.Run("rollback, reading its own writes", func(t *testing.T) {
		err := conn.Tx(ctx, func(txCtx context.Context) error {
			req.NoError(create(txCtx, "rolled back"))
			req.Equal(uint(2), count(txCtx), "a count in the transaction sees its write")
			req.Equal([]string{"committed", "rolled back"}, names(txCtx), "a search in the transaction sees its write")

			if rolledBack {
				req.Equal(uint(1), count(ctx), "outside the transaction the write is not there yet")
			}

			return fail
		})
		req.ErrorIs(err, fail)

		if rolledBack {
			req.Equal([]string{"committed"}, names(ctx))
		} else {
			req.Equal([]string{"committed", "rolled back"}, names(ctx))
		}
	})

	t.Run("a nested call joins", func(t *testing.T) {
		before := count(ctx)

		err := conn.Tx(ctx, func(ctx context.Context) error {
			req.NoError(conn.Tx(ctx, func(ctx context.Context) error {
				req.Equal(rolledBack, dal.InTx(ctx))
				return create(ctx, "nested")
			}))

			req.Equal(before+1, count(ctx), "the outer transaction sees the nested write")
			return fail
		})
		req.ErrorIs(err, fail)

		if rolledBack {
			req.Equal(before, count(ctx), "the nested write rolls back with the outer transaction")
		}
	})

	t.Run("no transaction in the context", func(t *testing.T) {
		req.False(dal.InTx(ctx))
		req.NoError(create(ctx, "plain"))
	})
}
