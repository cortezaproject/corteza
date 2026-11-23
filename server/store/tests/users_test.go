package tests

import (
	"context"
	"fmt"
	automationType "github.com/crusttech/human/server/automation/types"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	_ "github.com/joho/godotenv/autoload"
	"github.com/stretchr/testify/require"
)

func testUsers(t *testing.T, s store.Users) {
	var (
		dummyID uint64 = 0
		ctx            = context.Background()

		makeNew = func(nn ...string) *types.User {
			// minimum data set for new user
			name := strings.Join(nn, "")
			dummyID = dummyID + 1
			return &types.User{
				ID:        dummyID,
				CreatedAt: time.Now(),
				Email:     "user-crud+" + name + "@crust.test",
				Username:  "username_" + name,
				Handle:    "handle_" + name,
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.User) {
			req := require.New(t)
			req.NoError(s.TruncateUsers(ctx))
			user := makeNew()
			req.NoError(s.CreateUser(ctx, user))
			return req, user
		}

		truncAndFill = func(t *testing.T, l int) (*require.Assertions, types.UserSet) {
			req := require.New(t)
			req.NoError(s.TruncateUsers(ctx))

			set := make([]*types.User, l)

			for i := 0; i < l; i++ {
				set[i] = makeNew(string(rand.Bytes(10)))
			}

			req.NoError(s.CreateUser(ctx, set...))
			return req, set
		}

		stringifySetRange = func(set types.UserSet) string {
			if len(set) == 0 {
				return ""
			}

			var out = set[0].Handle[7:]

			if len(set) > 1 {
				out += ".." + set[len(set)-1].Handle[7:]
			}

			return out
		}

		// in case we need some quick old-school debugging
		//dbg := func(uu ...*types.User) {
		//	for i, u := range uu {
		//		fmt.Printf(" => #%2d %s\n", i+1, u.Handle)
		//	}
		//}
	)

	t.Run("create", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateUsers(ctx))
		req.NoError(store.CreateUser(ctx, s, makeNew()))
	})

	t.Run("create with duplicate email", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateUsers(ctx))

		req.NoError(s.CreateUser(ctx, makeNew("a")))
		req.EqualError(s.CreateUser(ctx, makeNew("a")), store.ErrNotUniqueOn("systemType.User", "Email").Error())
	})

	// Unlike the duplicate email above, this re-creates the same record: the
	// store's own uniqueness check skips a match on the same ID, so the
	// database raises its own constraint. What it says differs by database;
	// that it is a duplicate does not.
	t.Run("create with duplicate ID", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateUsers(ctx))
		user := makeNew("a")
		req.NoError(s.CreateUser(ctx, user))
		req.True(errors.IsKind(s.CreateUser(ctx, user), errors.KindDuplicateData))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, user := truncAndCreate(t)
		fetched, err := store.LookupUserByID(ctx, s, user.ID)
		req.NoError(err)
		req.Equal(user.Email, fetched.Email)
		req.Equal(user.Username, fetched.Username)
		req.Equal(user.Handle, fetched.Handle)
		req.Equal(user.ID, fetched.ID)
		req.NotNil(fetched.CreatedAt)
		req.Nil(fetched.UpdatedAt)
		req.Nil(fetched.DeletedAt)
		req.Nil(fetched.SuspendedAt)
	})

	t.Run("update", func(t *testing.T) {
		req, user := truncAndCreate(t)
		req.NoError(s.UpdateUser(ctx, user))
	})

	t.Run("lookup by email", func(t *testing.T) {
		req, user := truncAndCreate(t)
		fetched, err := store.LookupUserByEmail(ctx, s, user.Email)
		req.NoError(err)
		req.Equal(user.Email, fetched.Email)
	})

	t.Run("lookup by handle", func(t *testing.T) {
		req, user := truncAndCreate(t)
		fetched, err := store.LookupUserByHandle(ctx, s, user.Handle)
		req.NoError(err)
		req.Equal(user.ID, fetched.ID)
	})

	t.Run("lookup by nonexisting handle", func(t *testing.T) {
		req, _ := truncAndCreate(t)
		fetched, err := store.LookupUserByHandle(ctx, s, "no such handle")
		req.EqualError(err, "not found")
		req.Nil(fetched)
	})

	t.Run("lookup by username", func(t *testing.T) {
		req, user := truncAndCreate(t)
		fetched, err := store.LookupUserByUsername(ctx, s, user.Username)
		req.NoError(err)
		req.Equal(user.ID, fetched.ID)
	})

	t.Run("create and update deleted with existing email", func(t *testing.T) {
		req, user := truncAndCreate(t)
		deletedUser := makeNew("copy")
		deletedUser.DeletedAt = now()
		deletedUser.Email = user.Email
		req.NoError(store.CreateUser(ctx, s, deletedUser))
		req.NoError(store.UpdateUser(ctx, s, deletedUser))
	})

	t.Run("search", func(t *testing.T) {
		t.Run("by ID", func(t *testing.T) {
			req, prefill := truncAndFill(t, 5)
			set, f, err := store.SearchUsers(ctx, s, types.UserFilter{UserID: id.Strings(prefill[0].ID)})
			req.NoError(err)
			req.Equal(id.Strings(prefill[0].ID), f.UserID)
			req.Len(set, 1)
			//req.Equal(set[0].ID, user.ID)
		})

		t.Run("by email", func(t *testing.T) {
			req, prefill := truncAndFill(t, 5)
			set, _, err := store.SearchUsers(ctx, s, types.UserFilter{Email: prefill[0].Email})
			req.NoError(err)
			req.Len(set, 1)
		})

		t.Run("by username", func(t *testing.T) {
			req, prefill := truncAndFill(t, 5)
			set, _, err := store.SearchUsers(ctx, s, types.UserFilter{Username: prefill[0].Username})
			req.NoError(err)
			req.Len(set, 1)
		})

		t.Run("by query", func(t *testing.T) {
			req, prefill := truncAndFill(t, 5)
			set, _, err := store.SearchUsers(ctx, s, types.UserFilter{Query: prefill[0].Handle})
			req.NoError(err)
			req.Len(set, 1)
		})

		t.Run("by username", func(t *testing.T) {
			req, _ := truncAndFill(t, 5)
			set, _, err := store.SearchUsers(ctx, s, types.UserFilter{Username: "no such username"})
			req.NoError(err)
			req.Len(set, 0)
		})

		t.Run("with check", func(t *testing.T) {
			req, prefill := truncAndFill(t, 5)
			set, _, err := store.SearchUsers(ctx, s, types.UserFilter{
				Check: func(user *types.User) (bool, error) {
					// simple check that matches with the first user from prefill
					return user.ID == prefill[0].ID, nil
				},
			})
			req.NoError(err)
			req.Len(set, 1)
			req.Equal(prefill[0].ID, set[0].ID)
		})
	})

	t.Run("paging over a nullable sort column", func(t *testing.T) {
		// every user is returned exactly once in either direction, whether
		// or not the sort column is set on it
		req := require.New(t)
		req.NoError(s.TruncateUsers(ctx))

		const items = 12
		for i := 1; i <= items; i++ {
			u := makeNew(fmt.Sprintf("%02d", i))
			if i%2 == 0 {
				ts := time.Date(2024, 1, i, 0, 0, 0, 0, time.UTC)
				u.UpdatedAt = &ts
			}
			req.NoError(s.CreateUser(ctx, u))
		}

		for _, sort := range []string{"updatedAt", "updatedAt DESC"} {
			t.Run(sort, func(t *testing.T) {
				req := require.New(t)
				seen := make(map[uint64]int)

				f := types.UserFilter{}
				f.Limit = 5
				req.NoError(f.Sort.Set(sort))

				for page := 0; page < items; page++ {
					set, out, err := store.SearchUsers(ctx, s, f)
					req.NoError(err)
					for _, u := range set {
						seen[u.ID]++
					}

					if out.NextPage == nil {
						break
					}

					f.PageCursor = out.NextPage
				}

				req.Len(seen, items, "every user is paged over")
				for id, n := range seen {
					req.Equal(1, n, "user %d is returned once", id)
				}
			})
		}
	})

	t.Run("paging sorted by a column name", func(t *testing.T) {
		// a sort given by column name pages like one given by field name
		req := require.New(t)
		req.NoError(s.TruncateUsers(ctx))

		const items = 12
		for i := 1; i <= items; i++ {
			u := makeNew(fmt.Sprintf("%02d", i))
			u.CreatedAt = time.Date(2024, 1, i, 0, 0, 0, 0, time.UTC)
			req.NoError(s.CreateUser(ctx, u))
		}

		for _, sort := range []string{"created_at", "created_at DESC", "ID"} {
			t.Run(sort, func(t *testing.T) {
				req := require.New(t)
				seen := make(map[uint64]int)

				f := types.UserFilter{}
				f.Limit = 5
				req.NoError(f.Sort.Set(sort))

				for page := 0; ; page++ {
					req.Less(page, items, "paging ends")

					set, out, err := store.SearchUsers(ctx, s, f)
					req.NoError(err)
					for _, u := range set {
						seen[u.ID]++
					}

					if out.NextPage == nil {
						break
					}

					f.PageCursor = out.NextPage
				}

				req.Len(seen, items, "every user is paged over")
				for id, n := range seen {
					req.Equal(1, n, "user %d is returned once", id)
				}
			})
		}
	})

	t.Run("paging and sorting", func(t *testing.T) {
		require.NoError(t, s.TruncateUsers(ctx))
		require.NoError(t, s.CreateUser(ctx,
			makeNew("01"),
			makeNew("02"),
			makeNew("03"),
			makeNew("04"),
			makeNew("05"),
			makeNew("06"),
			makeNew("07"),
			makeNew("08"),
			makeNew("09"),
			makeNew("10"),
		))

		{
			tcc := []struct {
				sort string
				rval string
			}{
				{"email", "01..10"},
				{"email DESC", "10..01"},
				{"id, email", "01..10"},
				{"id DESC, email DESC", "10..01"},
				{"id DESC, email", "10..01"},
				{"id, email DESC", "01..10"},
			}

			for _, tc := range tcc {
				t.Run(tc.sort, func(t *testing.T) {
					var (
						req = require.New(t)

						f   = types.UserFilter{}
						set types.UserSet
						err error
					)

					f.Sort.Set(tc.sort)
					set, f, err = store.SearchUsers(ctx, s, f)
					req.NoError(err)
					req.Equal(tc.rval, stringifySetRange(set))
					req.Nil(f.PrevPage)
					req.Nil(f.NextPage)
				})
			}
		}

		{
			prevCur := 1
			nextCur := 2
			bothCur := prevCur | nextCur

			// tests if cursors are properly set/unset by inspecting req. bits
			testCursors := func(req *require.Assertions, b int, f types.UserFilter) {
				if b&prevCur == 0 {
					req.Nil(f.PrevPage)
				} else {
					req.NotNil(f.PrevPage)
				}

				if b&nextCur == 0 {
					req.Nil(f.NextPage)
				} else {
					req.NotNil(f.NextPage)
				}
			}

			tcc := []struct {
				// how data is sorted
				sort string

				// expected data
				rval []string

				// how cursors should be set when moving forward/backward
				curr []int
			}{
				{
					"id",
					[]string{"01..03", "04..06", "07..09", "10"},
					[]int{nextCur, bothCur, bothCur, prevCur},
				},
				{
					"id DESC",
					[]string{"10..08", "07..05", "04..02", "01"},
					[]int{nextCur, bothCur, bothCur, prevCur},
				},
				{
					"email",
					[]string{"01..03", "04..06", "07..09", "10"},
					[]int{nextCur, bothCur, bothCur, prevCur},
				},
				{
					"email DESC",
					[]string{"10..08", "07..05", "04..02", "01"},
					[]int{nextCur, bothCur, bothCur, prevCur},
				},
				{
					"id DESC, email",
					[]string{"10..08", "07..05", "04..02", "01"},
					[]int{nextCur, bothCur, bothCur, prevCur},
				},
			}

			for _, tc := range tcc {
				t.Run("crawling: "+tc.sort+"x", func(t *testing.T) {

					var (
						req = require.New(t)

						f   = types.UserFilter{}
						set types.UserSet
						err error
					)

					f.Sort.Set(tc.sort)
					f.Limit = 3 // 3, 3, 3, 1

					t.Log("going from page 1 to 4")
					for p := 0; p < 4; p++ {
						t.Logf("0123 next page cursor: %35s", f.PageCursor)
						set, f, err = store.SearchUsers(ctx, s, f)
						req.NoError(err)
						req.True(tc.sort == f.Sort.String() || strings.HasPrefix(f.Sort.String(), tc.sort+","))

						req.Equal(tc.rval[p], stringifySetRange(set))

						testCursors(req, tc.curr[p], f)

						// advance to next page
						f.PageCursor = f.NextPage
					}

					t.Log("and back from 3 to 1")
					f.PageCursor = f.PrevPage
					for p := 2; p >= 0; p-- {
						f.Sort = nil
						t.Logf("_210 next page cursor: %35s", f.PageCursor)
						set, f, err = store.SearchUsers(ctx, s, f)
						t.Log(stringifySetRange(set))
						req.NoError(err)
						//req.True(tc.sort == f.Sort.String() || strings.HasPrefix(f.Sort.String(), tc.sort+","), "search should not return altered sort on filter")

						req.Equal(tc.rval[p], stringifySetRange(set))
						testCursors(req, tc.curr[p], f)

						// reverse to previous page
						f.PageCursor = f.PrevPage
					}

					t.Log("and again all the way to 4th page")
					f.PageCursor = f.NextPage
					for p := 1; p < 4; p++ {
						set, f, err = store.SearchUsers(ctx, s, f)
						req.NoError(err)
						req.True(tc.sort == f.Sort.String() || strings.HasPrefix(f.Sort.String(), tc.sort+","))

						req.Equal(tc.rval[p], stringifySetRange(set))
						testCursors(req, tc.curr[p], f)

						// advance to next page
						f.PageCursor = f.NextPage
					}
				})
			}
		}

		t.Run("with incompatible sort", func(t *testing.T) {
			req := require.New(t)
			req.NoError(s.TruncateUsers(ctx))

			set := []*types.User{
				makeNew("01"),
				makeNew("02"),
				makeNew("03"),
				makeNew("04"),
				makeNew("05"),
			}

			req.NoError(s.CreateUser(ctx, set...))
			f := types.UserFilter{}
			f.Sort = filter.SortExprSet{&filter.SortExpr{Column: "email", Descending: true}, &filter.SortExpr{Column: "handle", Descending: true}}

			f.Limit = uint(len(set))
			set, f, err := store.SearchUsers(ctx, s, f)
			req.Len(set, int(f.Limit))
			req.NoError(err)

			f.Limit = 1
			set, f, err = store.SearchUsers(ctx, s, f)
			req.NoError(err)

			// go to next page with different sorting
			f.PageCursor = f.NextPage
			f.Sort = filter.SortExprSet{&filter.SortExpr{Column: "username", Descending: false}}
			set, f, err = store.SearchUsers(ctx, s, f)
			req.EqualError(err, filter.ErrIncompatibleSort.Error())
		})
	})

	t.Run("system stats", func(t *testing.T) {
		var (
			req = require.New(t)

			day  = time.Date(2026, 9, 20, 10, 0, 0, 0, time.UTC)
			next = day.AddDate(0, 0, 1)
			old  = day.AddDate(0, -2, 0)

			r = types.SystemStatsRange{From: day.AddDate(0, 0, -7), To: next.AddDate(0, 0, 1)}
		)

		req.NoError(s.TruncateUsers(ctx))
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: day, Email: "stats-1@crust.test"}))
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: day, Email: "stats-2@crust.test", SuspendedAt: &next}))
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: next, Email: "stats-3@crust.test", DeletedAt: &next}))
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: old, Email: "stats-4@crust.test"}))
		// system users never count
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: day, Email: "stats-sys@crust.test", Kind: types.SystemUser}))

		// TAQ runs are counted from their table, running ones included
		runs := s.(store.AutomationNgExecutions)
		req.NoError(runs.TruncateAutomationNgExecutions(ctx))
		req.NoError(runs.CreateAutomationNgExecution(ctx,
			&automationType.NgExecution{ID: id.Next(), Status: "completed", CreatedAt: day},
			&automationType.NgExecution{ID: id.Next(), Status: "failed", CreatedAt: day},
			&automationType.NgExecution{ID: id.Next(), Status: "running", CreatedAt: next},
			&automationType.NgExecution{ID: id.Next(), Status: "completed", CreatedAt: old},
		))

		raw, err := store.SystemStats(ctx, s, r)
		req.NoError(err)

		req.Equal(map[string]uint{"completed": 1, "failed": 1, "running": 1}, raw.TaqRunTotals)

		users := raw.Resources[types.SystemStatsUsers]
		req.NotNil(users)
		req.Equal(map[string]uint{"active": 2, "suspended": 1, "deleted": 1}, users.Status)
		req.Equal([]types.SystemStatsDaily{
			{Day: "2026-09-20", Count: 2},
			{Day: "2026-09-21", Count: 1},
		}, users.Created)

		// every other section answers, empty or not, on this dialect
		for _, name := range []string{types.SystemStatsRoles, types.SystemStatsWorkflows, types.SystemStatsTaqs, types.SystemStatsNamespaces, types.SystemStatsProjects} {
			req.NotNil(raw.Resources[name], name)
		}
		req.NotNil(raw.WorkflowRuns)
		req.NotNil(raw.WorkflowFailures)
		req.NotNil(raw.TaqRuns)
		req.NotNil(raw.Activity)
		req.NotNil(raw.RecentErrors)
		req.NotNil(raw.Signins)
	})

	t.Run("system stats detail", func(t *testing.T) {
		var (
			req = require.New(t)

			day  = time.Date(2026, 9, 20, 10, 0, 0, 0, time.UTC)
			next = day.AddDate(0, 0, 1)

			r = types.SystemStatsRange{From: day.AddDate(0, 0, -7), To: next.AddDate(0, 0, 1)}
		)

		req.NoError(s.TruncateUsers(ctx))
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: day, Email: "detail-1@crust.test", Name: "First"}))
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: next, UpdatedAt: &next, Email: "detail-2@crust.test"}))
		req.NoError(s.CreateUser(ctx, &types.User{ID: id.Next(), CreatedAt: next, DeletedAt: &next, Email: "detail-3@crust.test"}))

		raw, err := store.SystemStatsResourceDetail(ctx, s, types.SystemStatsUsers, r)
		req.NoError(err)
		req.Equal(map[string]uint{"active": 2, "deleted": 1}, raw.Status)
		req.Len(raw.Movement, 4)
		req.Len(raw.Recent, 3)
		// newest first; the label falls back to the email when the name is empty
		req.Equal("detail-2@crust.test", raw.Recent[0].Label)
		req.Equal("First", raw.Recent[2].Label)
		req.Equal("detail-1@crust.test", raw.Recent[2].Handle)
		for _, it := range raw.Recent {
			if it.DeletedAt != nil {
				req.Equal("deleted", it.Status)
			} else {
				req.Equal("active", it.Status)
			}
		}

		_, err = store.SystemStatsResourceDetail(ctx, s, "nope", r)
		req.Error(err)
	})

	t.Run("system stats events", func(t *testing.T) {
		var (
			req = require.New(t)
			now = time.Now()
			r   = types.SystemStatsRange{From: now.AddDate(0, 0, -7), To: now.AddDate(0, 0, 1)}
		)

		// every kind answers with empty, non-nil lists on this dialect
		for _, kind := range []string{types.SystemStatsEventsActivity, types.SystemStatsEventsSignins, types.SystemStatsEventsWorkflows, types.SystemStatsEventsTaqs} {
			raw, err := store.SystemStatsEvents(ctx, s, kind, r)
			req.NoError(err, kind)
			req.NotNil(raw.Entries, kind)
			req.NotNil(raw.Sessions, kind)
			req.NotNil(raw.Ranking, kind)
		}

		runs := s.(store.AutomationNgExecutions)
		req.NoError(runs.CreateAutomationNgExecution(ctx, &automationType.NgExecution{ID: id.Next(), Status: "running", CreatedAt: now}))
		raw, err := store.SystemStatsEvents(ctx, s, types.SystemStatsEventsTaqs, r)
		req.NoError(err)
		req.Equal(uint(1), raw.Total, "a TAQ bucket counts the stored runs, finished or not")
		req.NoError(runs.TruncateAutomationNgExecutions(ctx))

		_, err = store.SystemStatsEvents(ctx, s, "nope", r)
		req.Error(err)
	})

	t.Run("count", func(t *testing.T) {
		var (
			req = require.New(t)

			f      = types.UserFilter{}
			c1, c2 uint
			err    error
			user   = &types.User{ID: id.Next(), CreatedAt: time.Now(), Email: fmt.Sprintf("user-crud+%s@crust.test", time.Now().String())}
		)

		c1, err = store.CountUsers(ctx, s, f)
		req.NoError(err)

		req.NoError(s.CreateUser(ctx, user))

		c2, err = store.CountUsers(ctx, s, f)
		req.NoError(err)
		req.Equal(c1+1, c2)

		req.NoError(s.DeleteUserByID(ctx, user.ID))

		c2, err = store.CountUsers(ctx, s, f)
		req.NoError(err)
		req.Equal(c1, c2)
	})

}
