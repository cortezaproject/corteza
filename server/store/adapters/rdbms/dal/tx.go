package dal

import (
	"context"
	"database/sql"
	"strings"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/jmoiron/sqlx"
)

type (
	// txKey keys a connection's open transaction in a context, by the
	// database handle the connection and its models run on
	txKey struct{ db any }

	txBeginner interface {
		BeginTxx(ctx context.Context, opts *sql.TxOptions) (*sqlx.Tx, error)
	}
)

// Tx runs fn in one transaction on the connection's database: every read and
// write any of its models makes with the context fn is given runs in it, and
// it commits when fn returns nil and rolls back otherwise.
//
// A context already carrying this connection's transaction joins it. SQLite
// runs fn without a transaction, as the store does.
func (c *connection) Tx(ctx context.Context, fn func(context.Context) error) (err error) {
	if _, ok := ctx.Value(txKey{c.db}).(*sqlx.Tx); ok {
		return fn(dal.WithTx(ctx, true))
	}

	b, ok := c.db.(txBeginner)
	if !ok || strings.HasPrefix(c.db.DriverName(), "sqlite") {
		return fn(dal.WithTx(ctx, false))
	}

	tx, err := b.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err = fn(dal.WithTx(context.WithValue(ctx, txKey{c.db}, tx), true)); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

// runner is the transaction ctx carries for the model's database, or the
// database itself
func (d *model) runner(ctx context.Context) queryRunner {
	if tx, ok := ctx.Value(txKey{d.conn}).(*sqlx.Tx); ok {
		return tx
	}

	return d.conn
}
