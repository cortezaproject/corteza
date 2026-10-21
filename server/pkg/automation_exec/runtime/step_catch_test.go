package runtime

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: A catch step runs only when the step it guards fails.
// Example: "send invoice" with a catch "notify finance" — a run where the
// invoice goes out never notifies finance.
func TestCatchStepIsNotAnEntry(t *testing.T) {
	guarded := mkStep(1, "function")
	guarded.ErrHandlerStepID = stepID(2)

	ss := newScheduler(mkExe(guarded, mkStep(2, "function")))

	require.Len(t, ss.stack, 1)
	require.Equal(t, stepID(1), ss.stack[0].stepID)
}

// TL;DR: A step's catch holds however its paths were ordered.
// Example: the path into "send invoice" comes before the path from it to its
// catch, so the copy its parent holds was taken before the catch was known.
func TestCatchAttachesAfterLaterWiring(t *testing.T) {
	ctx := context.Background()

	// first → guarded; the parent's copy of guarded has no catch yet
	guarded := mkStep(2, "function")
	first := mkStep(1, "function", guarded)
	guarded.Parents = []types.Step{first}
	guarded.ErrHandlerStepID = stepID(3)

	ss := newScheduler(mkExe(first, guarded, mkStep(3, "function")))

	s, _, _, _, err := ss.Next(ctx, nil, "")
	require.NoError(t, err)
	require.Equal(t, first.ID, s.ID)
	require.NoError(t, ss.StoreOutputs(first.ID, nil))
	require.NoError(t, ss.OnStepComplete(ctx, first.ID))

	catchID, _ := ss.FindCatch(len(ss.stack) - 1)
	require.Equal(t, stepID(3), catchID)
}

// TL;DR: A step a branch leads to keeps its catch.
// Example: "if overdue → send reminder", with a catch on "send reminder".
func TestCatchAttachesBehindGateway(t *testing.T) {
	ctx := context.Background()

	guarded := mkStep(2, "function")
	gw := mkStep(1, "gatewayExclusive", guarded)
	gw.Handler = &mockGatewayHandler{indices: []int{0}}
	guarded.Parents = []types.Step{gw}
	guarded.ErrHandlerStepID = stepID(3)

	ss := newScheduler(mkExe(gw, guarded, mkStep(3, "function")))

	s, _, _, _, err := ss.Next(ctx, nil, "")
	require.NoError(t, err)
	require.Equal(t, gw.ID, s.ID)
	require.NoError(t, ss.StoreOutputs(gw.ID, nil))
	require.NoError(t, ss.OnStepComplete(ctx, gw.ID))

	s, _, _, _, err = ss.Next(ctx, nil, "")
	require.NoError(t, err)
	require.Equal(t, guarded.ID, s.ID)

	catchID, _ := ss.FindCatch(len(ss.stack) - 1)
	require.Equal(t, stepID(3), catchID)
}
