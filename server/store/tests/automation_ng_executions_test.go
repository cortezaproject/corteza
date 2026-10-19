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
}
