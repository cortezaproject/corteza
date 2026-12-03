package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	_ "github.com/joho/godotenv/autoload"
	"github.com/stretchr/testify/require"
)

func testAutomationNgExecutions(t *testing.T, s store.AutomationNgExecutions) {
	var (
		ctx = context.Background()

		makeNew = func(automationID uint64, status string) *types.NgExecution {
			return &types.NgExecution{
				ID:           id.Next(),
				AutomationID: automationID,
				Status:       status,
				CreatedAt:    *now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.NgExecution) {
			req := require.New(t)
			req.NoError(s.TruncateAutomationNgExecutions(ctx))
			res := makeNew(0, "running")
			req.NoError(s.CreateAutomationNgExecution(ctx, res))
			return req, res
		}
	)

	t.Run("lookup by ID", func(t *testing.T) {
		req, ex := truncAndCreate(t)

		fetched, err := s.LookupAutomationNgExecutionByID(ctx, ex.ID)
		req.NoError(err)
		req.Equal(ex.ID, fetched.ID)
		req.Equal("running", fetched.Status)
	})

	t.Run("update keeps the stacktrace", func(t *testing.T) {
		req, ex := truncAndCreate(t)
		ex.Status = "failed"
		ex.Error = "boom"
		ex.Stacktrace = types.NgExecutionStacktrace{{ID: 1, StepID: 2, Handle: "step_2", Error: "boom"}}
		req.NoError(s.UpdateAutomationNgExecution(ctx, ex))

		fetched, err := s.LookupAutomationNgExecutionByID(ctx, ex.ID)
		req.NoError(err)
		req.Equal("failed", fetched.Status)
		req.Len(fetched.Stacktrace, 1)
		req.Equal("boom", fetched.Stacktrace[0].Error)
		req.Equal(uint64(2), fetched.Stacktrace[0].StepID)
	})

	t.Run("delete expired", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateAutomationNgExecutions(ctx))

		var (
			past   = now().Add(-time.Minute)
			future = now().Add(time.Hour)

			expired = makeNew(0, "completed")
			pending = makeNew(0, "completed")
			kept    = makeNew(0, "completed")
		)

		expired.PurgeAt = &past
		pending.PurgeAt = &future
		req.NoError(s.CreateAutomationNgExecution(ctx, expired, pending, kept))

		req.NoError(s.DeleteExpiredAutomationNgExecutions(ctx))

		_, err := s.LookupAutomationNgExecutionByID(ctx, expired.ID)
		req.EqualError(err, store.ErrNotFound.Error())

		_, err = s.LookupAutomationNgExecutionByID(ctx, pending.ID)
		req.NoError(err)

		_, err = s.LookupAutomationNgExecutionByID(ctx, kept.ID)
		req.NoError(err)
	})

	t.Run("search", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateAutomationNgExecutions(ctx))
		req.NoError(s.CreateAutomationNgExecution(ctx,
			makeNew(1001, "completed"),
			makeNew(1001, "failed"),
			makeNew(1001, "running"),
			makeNew(1002, "completed"),
		))

		set, _, err := s.SearchAutomationNgExecutions(ctx, types.NgExecutionFilter{})
		req.NoError(err)
		req.Len(set, 4)

		set, _, err = s.SearchAutomationNgExecutions(ctx, types.NgExecutionFilter{AutomationID: id.Strings(1001)})
		req.NoError(err)
		req.Len(set, 3)

		set, _, err = s.SearchAutomationNgExecutions(ctx, types.NgExecutionFilter{Status: []string{"completed", "failed"}})
		req.NoError(err)
		req.Len(set, 3)

		f := types.NgExecutionFilter{}
		f.Limit = 2
		f.IncTotal = true
		f.Sorting, err = filter.NewSorting("createdAt DESC")
		req.NoError(err)
		set, f, err = s.SearchAutomationNgExecutions(ctx, f)
		req.NoError(err)
		req.Len(set, 2)
		req.Equal(uint(4), f.Total)
		req.NotNil(f.NextPage)
	})

	t.Run("cursor walk matches one page", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateAutomationNgExecutions(ctx))

		base := time.Now().UTC()
		for i := 0; i < 5; i++ {
			ex := makeNew(1001, "completed")
			ex.CreatedAt = base.Add(time.Duration(i%3) * time.Millisecond)
			req.NoError(s.CreateAutomationNgExecution(ctx, ex))
		}

		all := types.NgExecutionFilter{}
		all.Sorting, _ = filter.NewSorting("createdAt DESC, id DESC")
		want, _, err := s.SearchAutomationNgExecutions(ctx, all)
		req.NoError(err)
		req.Len(want, 5)

		var got []uint64
		f := types.NgExecutionFilter{}
		f.Limit = 2
		f.Sorting = all.Sorting
		for i := 0; i < 5; i++ {
			var set types.NgExecutionSet
			set, f, err = s.SearchAutomationNgExecutions(ctx, f)
			req.NoError(err)
			for _, ex := range set {
				got = append(got, ex.ID)
			}
			if f.NextPage == nil {
				break
			}
			f.PageCursor, f.Sort = f.NextPage, nil
		}

		req.Equal(want.IDs(), got)
	})

	t.Run("runs merge both engines, newest first", func(t *testing.T) {
		req := require.New(t)

		var (
			sessions  = s.(store.AutomationSessions)
			workflows = s.(store.AutomationWorkflows)
			taqs      = s.(store.AutomationNgAutomations)

			base = time.Now().UTC().Truncate(time.Second)
			wf   = &types.Workflow{ID: id.Next(), Handle: "runs_wf", Meta: &types.WorkflowMeta{Name: "Nightly sync"}, CreatedAt: base}
			taq  = &types.NgAutomation{ID: id.Next(), Handle: "runs_taq", Meta: &types.NgAutomationMeta{Short: "On signup"}, CreatedAt: base}
		)

		req.NoError(s.TruncateAutomationNgExecutions(ctx))
		req.NoError(sessions.TruncateAutomationSessions(ctx))
		req.NoError(workflows.CreateAutomationWorkflow(ctx, wf))
		req.NoError(taqs.CreateAutomationNgAutomation(ctx, taq))

		// seven runs, the two engines interleaved, two pairs sharing a start time
		at := func(sec int) time.Time { return base.Add(time.Duration(sec) * time.Second) }
		session := func(sec int, st types.SessionStatus) {
			req.NoError(sessions.CreateAutomationSession(ctx, &types.Session{ID: id.Next(), WorkflowID: wf.ID, Status: st, CreatedAt: at(sec)}))
		}
		execution := func(sec int, st string) {
			req.NoError(s.CreateAutomationNgExecution(ctx, &types.NgExecution{ID: id.Next(), AutomationID: taq.ID, Status: st, EntryPoint: "on_signup", CreatedAt: at(sec)}))
		}
		session(1, types.SessionCompleted)
		execution(2, "completed")
		session(3, types.SessionPrompted)
		execution(3, "paused")
		execution(4, "failed")
		session(5, types.SessionStarted)
		execution(5, "running")

		all, f, err := s.SearchAutomationRuns(ctx, types.RunFilter{Paging: filter.Paging{IncTotal: true}})
		req.NoError(err)
		req.Len(all, 7)
		req.Equal(uint(7), f.Total)
		req.Nil(f.NextPage)
		for i := 1; i < len(all); i++ {
			a, b := all[i-1], all[i]
			req.True(a.StartedAt.After(b.StartedAt) || (a.StartedAt.Equal(b.StartedAt) && a.RunID > b.RunID), "newest first at %d", i)
		}
		kinds, statuses := map[string]bool{}, map[string]int{}
		for _, r := range all {
			kinds[r.Kind] = true
			statuses[r.Status]++
			if r.Kind == types.RunKindWorkflow {
				req.Equal("Nightly sync", r.AutomationName)
				req.Equal("runs_wf", r.AutomationHandle)
				req.Empty(r.EntryPoint)
			} else {
				req.Equal("On signup", r.AutomationName)
				req.Equal("on_signup", r.EntryPoint, "a TAQ run names the trigger it started from")
			}
		}
		req.Len(kinds, 2)
		req.Equal(map[string]int{"running": 2, "waiting": 2, "completed": 2, "failed": 1}, statuses)

		ids := func(rr types.RunSet) (out []uint64) {
			for _, r := range rr {
				out = append(out, r.RunID)
			}
			return
		}

		// forward through the encoded cursor, as a client pages; two a page
		// splits the pair started at the same second
		var (
			walked []uint64
			pages  []types.RunFilter
		)
		pf := types.RunFilter{Paging: filter.Paging{Limit: 2}}
		for i := 0; i < 5; i++ {
			var page types.RunSet
			page, pf, err = s.SearchAutomationRuns(ctx, pf)
			req.NoError(err)
			walked = append(walked, ids(page)...)
			pages = append(pages, pf)
			if pf.NextPage == nil {
				break
			}
			cur := strings.Trim(pf.NextPage.Encode(), `"`)
			pf = types.RunFilter{}
			pf.Paging, err = filter.NewPaging(2, cur)
			req.NoError(err)
		}
		req.Equal(ids(all), walked)
		req.Len(pages, 4)
		req.Nil(pages[0].PrevPage, "the first page has nothing before it")

		// back from the last page to the first
		var back []uint64
		prev := pages[3].PrevPage
		for i := 0; i < 5 && prev != nil; i++ {
			pf = types.RunFilter{}
			pf.Paging, err = filter.NewPaging(2, strings.Trim(prev.Encode(), `"`))
			req.NoError(err)
			var page types.RunSet
			page, pf, err = s.SearchAutomationRuns(ctx, pf)
			req.NoError(err)
			req.NotNil(pf.NextPage, "a page reached backward has one after it")
			back = append(ids(page), back...)
			prev = pf.PrevPage
		}
		req.Equal(ids(all)[:6], back)

		count := func(f types.RunFilter) int {
			rr, _, err := s.SearchAutomationRuns(ctx, f)
			req.NoError(err)
			return len(rr)
		}
		req.Equal(3, count(types.RunFilter{Kind: types.RunKindWorkflow}))
		req.Equal(4, count(types.RunFilter{Kind: types.RunKindTAQ}))
		req.Equal(2, count(types.RunFilter{Status: []string{types.RunWaiting}}), "prompted and paused both wait")
		req.Equal(2, count(types.RunFilter{Status: []string{types.RunRunning}}))
		req.Equal(1, count(types.RunFilter{Kind: types.RunKindTAQ, Status: []string{types.RunCompleted}}))
		req.Equal(3, count(types.RunFilter{AutomationID: wf.ID}))
		req.Equal(0, count(types.RunFilter{Status: []string{"nope"}}))
		req.Equal(1, count(types.RunFilter{RunID: all[0].RunID}))

		// a scope lets through the runs of the automations it lists, a gone
		// automation's runs by its Orphan flags, and script runs by Scripts
		req.NoError(sessions.CreateAutomationSession(ctx, &types.Session{ID: id.Next(), WorkflowID: id.Next(), Status: types.SessionFailed, CreatedAt: at(6)}))
		req.NoError(s.CreateAutomationNgExecution(ctx, &types.NgExecution{ID: id.Next(), AutomationID: id.Next(), Status: "failed", CreatedAt: at(6)}))
		scoped := func(sc types.RunScope) (int, uint) {
			rr, f, err := s.SearchAutomationRuns(ctx, types.RunFilter{Scope: &sc, Paging: filter.Paging{IncTotal: true}})
			req.NoError(err)
			return len(rr), f.Total
		}
		n, total := scoped(types.RunScope{})
		req.Equal(0, n, "an empty scope lets nothing through")
		req.Equal(uint(0), total)
		n, total = scoped(types.RunScope{Workflows: []uint64{wf.ID}})
		req.Equal(3, n)
		req.Equal(uint(3), total, "the total counts only what the scope lets through")
		n, _ = scoped(types.RunScope{NgAutomations: []uint64{taq.ID}, OrphanTAQs: true})
		req.Equal(5, n, "the TAQ's four runs and the gone TAQ's one")
		n, _ = scoped(types.RunScope{OrphanWorkflows: true, OrphanTAQs: true})
		req.Equal(2, n, "only the runs of gone automations")
		req.Equal(9, count(types.RunFilter{}), "no scope lets every run through")

		req.NoError(s.TruncateAutomationNgExecutions(ctx))
		req.NoError(sessions.TruncateAutomationSessions(ctx))
	})
}
