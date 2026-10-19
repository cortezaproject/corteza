package workflows

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

// A traced run's stacktrace is read back from memory and never stored; a run
// that was not traced stores one only when it fails
func Test_trace_memory_only(t *testing.T) {
	var (
		ctx = bypassRBAC(context.Background())
		req = require.New(t)

		stored = func(sessionID uint64) types.Stacktrace {
			var st types.Stacktrace
			req.Eventually(func() bool {
				ses, err := store.LookupAutomationSessionByID(ctx, defStore, sessionID)
				if err != nil || ses.CompletedAt == nil {
					return false
				}

				st = ses.Stacktrace
				return true
			}, 5*time.Second, 20*time.Millisecond)

			return st
		}
	)

	loadNewScenario(ctx, t)

	t.Run("traced run", func(t *testing.T) {
		_, sessionID, trace, err := execWorkflow(ctx, "completes", types.WorkflowExecParams{Trace: true, Wait: true})
		req.NoError(err)
		req.NotEmpty(trace)
		req.Empty(stored(sessionID))

		ses, err := service.DefaultSession.LookupByID(ctx, sessionID)
		req.NoError(err)
		req.Len(ses.Stacktrace, len(trace))
	})

	t.Run("traced run that fails", func(t *testing.T) {
		_, sessionID, trace, err := execWorkflow(ctx, "fails", types.WorkflowExecParams{Trace: true, Wait: true})
		req.Error(err)
		req.NotEmpty(trace)
		req.Empty(stored(sessionID))
	})

	t.Run("run that completes", func(t *testing.T) {
		_, sessionID, trace, err := execWorkflow(ctx, "completes", types.WorkflowExecParams{Wait: true})
		req.NoError(err)
		req.Empty(trace)
		req.Empty(stored(sessionID))
	})

	t.Run("run that fails", func(t *testing.T) {
		_, sessionID, _, err := execWorkflow(ctx, "fails", types.WorkflowExecParams{Wait: true})
		req.Error(err)
		req.NotEmpty(stored(sessionID))
	})
}
