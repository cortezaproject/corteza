package rdbms

import (
	"context"
	"time"

	"github.com/doug-martin/goqu/v9"
)

func (s Store) DeleteExpiredAutomationSessions(ctx context.Context) error {
	return s.Exec(ctx, automationSessionDeleteQuery(s.Dialect.GOQU(), goqu.C("purge_at").Lt(time.Now())))
}
