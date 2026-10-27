package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	_ "github.com/joho/godotenv/autoload"
	"github.com/stretchr/testify/require"
)

func testAutomationScriptRuns(t *testing.T, s store.Storer) {
	var (
		ctx = context.Background()

		makeNew = func(script, kind, status string) *types.ScriptRun {
			return &types.ScriptRun{
				ID:        id.Next(),
				Script:    script,
				Label:     "Probe",
				Kind:      kind,
				Status:    status,
				EventType: "onManual",
				CreatedAt: *now(),
			}
		}
	)

	// the runs list is read by other tests too
	defer func() { require.NoError(t, s.TruncateAutomationScriptRuns(ctx)) }()

	t.Run("keeps the logs", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateAutomationScriptRuns(ctx))

		r := makeNew("/server-scripts/probe.js:default", "manual", "failed")
		r.Logs = types.ScriptRunLogs{"INFO started", "INFO half way"}
		r.Error = "probe exploded"
		req.NoError(s.CreateAutomationScriptRun(ctx, r))

		fetched, err := s.LookupAutomationScriptRunByID(ctx, r.ID)
		req.NoError(err)
		req.Equal(types.ScriptRunLogs{"INFO started", "INFO half way"}, fetched.Logs)
		req.Equal("probe exploded", fetched.Error)
	})

	t.Run("delete expired", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateAutomationScriptRuns(ctx))

		var (
			past   = now().Add(-time.Minute)
			future = now().Add(time.Hour)

			expired = makeNew("a", "manual", "completed")
			pending = makeNew("a", "manual", "failed")
		)

		expired.PurgeAt = &past
		pending.PurgeAt = &future
		req.NoError(s.CreateAutomationScriptRun(ctx, expired, pending))
		req.NoError(s.DeleteExpiredAutomationScriptRuns(ctx))

		_, err := s.LookupAutomationScriptRunByID(ctx, expired.ID)
		req.EqualError(err, store.ErrNotFound.Error())

		_, err = s.LookupAutomationScriptRunByID(ctx, pending.ID)
		req.NoError(err)
	})

	t.Run("search", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateAutomationScriptRuns(ctx))
		req.NoError(s.CreateAutomationScriptRun(ctx,
			makeNew("a", "manual", "completed"),
			makeNew("a", "test", "failed"),
			makeNew("b", "scheduled", "completed"),
		))

		set, _, err := s.SearchAutomationScriptRuns(ctx, types.ScriptRunFilter{Script: "a"})
		req.NoError(err)
		req.Len(set, 2)

		set, _, err = s.SearchAutomationScriptRuns(ctx, types.ScriptRunFilter{Kind: []string{"test", "scheduled"}})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("listed with the other engines' runs", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateAutomationScriptRuns(ctx))
		req.NoError(s.TruncateAutomationSessions(ctx))
		req.NoError(s.TruncateAutomationNgExecutions(ctx))

		aborted := makeNew("/server-scripts/refuse.js:default", "event", "aborted")
		req.NoError(s.CreateAutomationScriptRun(ctx,
			makeNew("/server-scripts/probe.js:default", "manual", "completed"),
			aborted,
		))

		all, _, err := s.SearchAutomationRuns(ctx, types.RunFilter{Paging: filter.Paging{IncTotal: true}})
		req.NoError(err)
		req.Len(all, 2)
		for _, r := range all {
			req.Equal(types.RunKindScript, r.Kind)
			req.Equal("Probe", r.AutomationName, "a script's label stands in for its name")
			req.Zero(r.AutomationID)
		}

		set, _, err := s.SearchAutomationRuns(ctx, types.RunFilter{Status: []string{types.RunCancelled}})
		req.NoError(err)
		req.Len(set, 1, "a script that refused its operation is a cancelled run")
		req.Equal(aborted.ID, set[0].RunID)

		set, _, err = s.SearchAutomationRuns(ctx, types.RunFilter{Script: "/server-scripts/probe.js:default"})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal("/server-scripts/probe.js:default", set[0].AutomationHandle)

		set, _, err = s.SearchAutomationRuns(ctx, types.RunFilter{Kind: types.RunKindTAQ})
		req.NoError(err)
		req.Empty(set)
	})
}
