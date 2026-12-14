package system

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"testing"

	"github.com/cortezaproject/corteza/server/tests/helpers"
	"github.com/steinfletcher/apitest"
)

// A page cursor is the server's own: one holding a key the list does not sort
// on, or missing its lists, is refused as a bad request and never reaches SQL.
func TestReminderListRefusesForeignCursor(t *testing.T) {
	h := newHelper(t)
	h.clearReminders()

	rm := h.makeReminder()

	enc := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

	for name, tc := range map[string]struct{ sort, cursor, err string }{
		"a subquery after the sort's key": {
			sort:   "id",
			cursor: fmt.Sprintf(`{"K":["id","(SELECT count(*) FROM credentials)"],"KK":[["id"],["(SELECT count(*) FROM credentials)"]],"V":[%d,0],"M":["",""],"D":[false,false],"R":false,"LT":false}`, rm.ID),
			err:    "sort incompatible with cursor",
		},
		"a subquery with no sort": {
			cursor: fmt.Sprintf(`{"K":["id","(SELECT count(*) FROM credentials)"],"KK":[["id"],["(SELECT count(*) FROM credentials)"]],"V":[%d,0],"M":["",""],"D":[false,false],"R":false,"LT":false}`, rm.ID),
			err:    "invalid page cursor",
		},
		"a quoted identifier break-out": {
			cursor: `{"K":["id","id\" IS NOT NULL OR \"id"],"KK":[["id"],["id"]],"V":[0,0],"M":["",""],"D":[false,false],"R":false,"LT":false}`,
			err:    "invalid page cursor",
		},
		"an unknown column": {
			cursor: `{"K":["nosuchcolumn"],"KK":[["nosuchcolumn"]],"V":[0],"M":[""],"D":[false],"R":false,"LT":false}`,
			err:    "invalid page cursor",
		},
		"no columns or modifiers lists": {
			cursor: `{"K":["id"],"V":[1],"D":[false],"R":false,"LT":false}`,
			err:    "invalid page cursor",
		},
	} {
		t.Run(name, func(t *testing.T) {
			req := h.apiInit().
				Get("/reminder/").
				Header("Accept", "application/json").
				Query("limit", "1").
				Query("pageCursor", enc(tc.cursor))

			if tc.sort != "" {
				req = req.Query("sort", tc.sort)
			}

			req.Expect(t).
				Status(http.StatusBadRequest).
				Assert(helpers.AssertErrorP(tc.err)).
				End()
		})
	}
}

// The reporter's proof of concept for GHSA-8j8r-v4vw-x43q, sent as they sent
// it: no token, and a cursor whose second key is a subquery on users.
func TestReminderListRefusesReportedCursorAnonymously(t *testing.T) {
	const cursor = "eyJLIjpbImlkIiwiKFNFTEVDVCBjb3VudCgqKSBGUk9NIHVzZXJzIFdIRVJFIGVtYWlsPSdhZG1pbkBleGFtcGxlLmNvbScpIl0sIktLIjpbW10sW11dLCJWIjpbNTI2NzQ4NTM3Mjc0MzY4MDAxLDBdLCJNIjpbIiIsIiJdLCJEIjpbZmFsc2UsZmFsc2VdLCJSIjpmYWxzZSwiTFQiOmZhbHNlfQ=="

	h := newHelper(t)
	h.clearReminders()
	h.makeReminderByUserID(0)

	for name, tc := range map[string]struct{ sort, err string }{
		"with the sort it was sent with": {sort: "id", err: "sort incompatible with cursor"},
		"with no sort":                   {err: "invalid page cursor"},
	} {
		t.Run(name, func(t *testing.T) {
			InitTestApp()

			req := apitest.New().
				Handler(r).
				Get("/reminder/").
				Header("Accept", "application/json").
				Query("pageCursor", cursor)

			if tc.sort != "" {
				req = req.Query("sort", tc.sort)
			}

			req.Expect(t).
				Status(http.StatusBadRequest).
				Assert(helpers.AssertErrorP(tc.err)).
				End()
		})
	}
}

// The cursor a reminders page hands back pages on unchanged.
func TestReminderListPagesWithItsOwnCursor(t *testing.T) {
	h := newHelper(t)
	h.clearReminders()

	want := map[uint64]bool{}
	for i := 0; i < 5; i++ {
		want[h.makeReminder().ID] = true
	}

	type page struct {
		Response struct {
			Filter struct {
				NextPage string `json:"nextPage"`
			} `json:"filter"`
			Set []struct {
				ID uint64 `json:"reminderID,string"`
			} `json:"set"`
		} `json:"response"`
	}

	var (
		seen   = map[uint64]int{}
		cursor string
	)

	for n := 0; n < 5; n++ {
		req := h.apiInit().
			Get("/reminder/").
			Header("Accept", "application/json").
			Query("limit", "2").
			Query("sort", "id DESC")

		if cursor != "" {
			req = req.Query("pageCursor", cursor)
		}

		var p page
		req.Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(&p)

		for _, r := range p.Response.Set {
			seen[r.ID]++
		}

		if cursor = p.Response.Filter.NextPage; cursor == "" {
			break
		}
	}

	h.a.Len(seen, len(want), "every reminder is paged over")
	for id, n := range seen {
		h.a.True(want[id])
		h.a.Equal(1, n, "reminder %d is returned once", id)
	}
}
