package rdbms

import (
	"context"
	"time"

	"github.com/doug-martin/goqu/v9"
)

func (s Store) DeleteExpiredAutomationNgExecutions(ctx context.Context) error {
	return s.Exec(ctx, automationNgExecutionDeleteQuery(s.Dialect.GOQU(), goqu.C("purge_at").Lt(time.Now())))
}
