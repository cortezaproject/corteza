package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a workflow writes to a queue only when whoever it runs as may write
// to that queue; a queue that is not set up, or was deleted, takes nothing.
func TestQueueWriteGuard(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	writerID, otherID := nextID(), nextID()
	name := "orders-" + time.Now().Format("150405.000000000")
	gone := name + "-gone"
	deletedAt := time.Now()
	require.NoError(t, store.CreateQueue(ctx, s,
		&types.Queue{ID: nextID(), Queue: name, Consumer: "store", CreatedAt: time.Now()},
		&types.Queue{ID: nextID(), Queue: gone, Consumer: "store", CreatedAt: time.Now(), DeletedAt: &deletedAt},
	))

	guard := queueWriteGuard(s, func(ctx context.Context, q *types.Queue) bool {
		return q.Queue == name && a.GetIdentityFromContext(ctx).Identity() == writerID
	})

	require.NoError(t, guard(asUser(writerID), name))

	err := guard(asUser(otherID), name)
	require.True(t, errors.IsUnauthorized(err), "a caller without queue.write is refused, got %v", err)

	err = guard(asUser(writerID), name+"-missing")
	require.True(t, errors.IsNotFound(err), "a queue that is not set up is refused, got %v", err)

	err = guard(asUser(writerID), gone)
	require.True(t, errors.IsNotFound(err), "a deleted queue is refused, got %v", err)
}
