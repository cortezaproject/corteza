package service

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	"github.com/crusttech/human/server/system/types"
)

// The Calendar triggers as the app store serves them, polled against fake
// Google: events.list with a sync token, paged, with created, updated and
// deleted told apart.

func catalogTrigger(t *testing.T, conn *types.Connection, event string) types.ConnectionWebhook {
	t.Helper()
	for _, res := range conn.Resources {
		for _, wh := range res.Webhooks {
			if wh.Event == event {
				require.NotNil(t, wh.Poll, "trigger %s has no poll", event)
				return wh
			}
		}
	}
	t.Fatalf("connector %s has no trigger %s", conn.Handle, event)
	return types.ConnectionWebhook{}
}

func calendarRunner(t *testing.T, conn *types.Connection) connectionRunner {
	t.Helper()
	fakeSignIn(t, 9001)
	return google.NewWrapper(conn.Service.BaseURL.Value, 9001)
}

func sentQuery(t *testing.T, req fakeRequest) (string, url.Values) {
	t.Helper()
	u, err := url.Parse(req.URL)
	require.NoError(t, err)
	return u.Path, u.Query()
}

func firedIDs(items []any) []string {
	ids := []string{}
	for _, it := range items {
		ids = append(ids, extractString(it, []string{"id"}))
	}
	return ids
}

const calendarChanges = `{
	"kind": "calendar#events",
	"updated": "2026-12-02T10:05:00.000Z",
	"items": [
		{"id": "new", "status": "confirmed", "summary": "Planning", "created": "2026-12-02T10:01:00.000Z", "updated": "2026-12-02T10:02:00.000Z",
		 "start": {"dateTime": "2026-12-03T09:00:00+01:00", "timeZone": "Europe/Ljubljana"}, "organizer": {"email": "me@example.com"}},
		{"id": "edited", "status": "confirmed", "summary": "Retro", "created": "2026-11-20T08:00:00.000Z", "updated": "2026-12-02T10:04:00.000Z"},
		{"id": "gone", "status": "cancelled"}
	],
	"nextSyncToken": "sync-2"
}`

func TestCalendarPoll_BaselineFollowsPagesAndFiresNothing(t *testing.T) {
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")
	wh := catalogTrigger(t, conn, "eventCreated")
	require.Equal(t, []string{"calendarId"}, PollScopeParams(wh))

	g := newFakeGoogle(t).
		reply(200, `{"items": [{"id": "a", "status": "confirmed", "created": "2026-11-01T08:00:00.000Z", "updated": "2026-11-30T08:00:00.000Z"}], "nextPageToken": "page-2"}`).
		reply(200, `{"items": [{"id": "b", "status": "confirmed", "created": "2026-11-02T08:00:00.000Z", "updated": "2026-12-01T08:00:00.000Z"}], "nextSyncToken": "sync-1"}`)

	fire, next, err := pollCursorPass(context.Background(), calendarRunner(t, conn), wh.Poll, map[string]string{"calendarId": "primary"}, pollState{})
	require.NoError(t, err)
	require.Empty(t, fire)
	require.Equal(t, pollState{cursor: "sync-1", watermark: "2026-12-01T08:00:00Z"}, next)

	sent := g.sent()
	require.Len(t, sent, 2)
	path, q := sentQuery(t, sent[0])
	require.Equal(t, "/calendar/v3/calendars/primary/events", path)
	require.Equal(t, "true", q.Get("showDeleted"))
	require.False(t, q.Has("syncToken"), "the baseline must not send an empty sync token")
	_, q = sentQuery(t, sent[1])
	require.Equal(t, "page-2", q.Get("pageToken"))
}

func TestCalendarPoll_EachTriggerFiresItsOwnEvents(t *testing.T) {
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")
	prev := pollState{cursor: "sync-1", watermark: "2026-12-01T08:00:00Z"}

	for event, want := range map[string][]string{
		"eventCreated": {"new"},
		"eventUpdated": {"edited"},
		"eventDeleted": {"gone"},
	} {
		t.Run(event, func(t *testing.T) {
			wh := catalogTrigger(t, conn, event)
			g := newFakeGoogle(t).reply(200, calendarChanges)

			fire, next, err := pollCursorPass(context.Background(), calendarRunner(t, conn), wh.Poll, map[string]string{"calendarId": "primary"}, prev)
			require.NoError(t, err)
			require.Equal(t, want, firedIDs(fire))
			require.Equal(t, "sync-2", next.cursor)

			_, q := sentQuery(t, g.sent()[0])
			require.Equal(t, "sync-1", q.Get("syncToken"))
			require.Equal(t, "true", q.Get("showDeleted"))
		})
	}

	// The event made since the last poll arrives with its fields.
	created := catalogTrigger(t, conn, "eventCreated")
	newFakeGoogle(t).reply(200, calendarChanges)
	fire, next, err := pollCursorPass(context.Background(), calendarRunner(t, conn), created.Poll, map[string]string{"calendarId": "primary"}, prev)
	require.NoError(t, err)
	require.Equal(t, "2026-12-02T10:04:00Z", next.watermark)
	vars := pollItemVars(fire[0], 9001, created.Payload)
	require.Equal(t, "new", vars["eventId"])
	require.Equal(t, "Planning", vars["summary"])
	require.Equal(t, "2026-12-03T09:00:00+01:00", vars["startDateTime"])
	require.Equal(t, "me@example.com", vars["organizerEmail"])
}

func TestCalendarPoll_ExpiredSyncTokenReseeds(t *testing.T) {
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")
	wh := catalogTrigger(t, conn, "eventUpdated")

	g := newFakeGoogle(t).
		reply(410, `{"error": {"code": 410, "message": "Sync token is no longer valid, a full sync is required.", "errors": [{"reason": "fullSyncRequired"}]}}`).
		reply(200, `{"items": [{"id": "a", "status": "confirmed", "created": "2026-11-01T08:00:00.000Z", "updated": "2026-12-02T11:00:00.000Z"}], "nextSyncToken": "sync-9"}`)

	fire, next, err := pollCursorPass(context.Background(), calendarRunner(t, conn), wh.Poll, map[string]string{"calendarId": "primary"},
		pollState{cursor: "sync-old", watermark: "2026-12-01T08:00:00Z"})
	require.NoError(t, err)
	require.Empty(t, fire, "a reseed fires nothing")
	require.Equal(t, pollState{cursor: "sync-9", watermark: "2026-12-02T11:00:00Z"}, next)
	_, q := sentQuery(t, g.sent()[1])
	require.False(t, q.Has("syncToken"))
}

func TestCalendarPoll_FirstChangeAfterAnEmptyBaseline(t *testing.T) {
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")
	created := catalogTrigger(t, conn, "eventCreated")
	updated := catalogTrigger(t, conn, "eventUpdated")

	// An empty calendar's baseline keeps a cursor and, as its watermark, the
	// time Google answered.
	newFakeGoogle(t).reply(200, `{"items": [], "nextSyncToken": "sync-1"}`).dated("Wed, 02 Dec 2026 10:00:00 GMT")
	_, base, err := pollCursorPass(context.Background(), calendarRunner(t, conn), created.Poll, map[string]string{"calendarId": "primary"}, pollState{})
	require.NoError(t, err)
	require.Equal(t, pollState{cursor: "sync-1", watermark: "2026-12-02T10:00:00Z"}, base)

	// An event made after it is new; one made before it was changed.
	newFakeGoogle(t).reply(200, calendarChanges)
	fire, _, err := pollCursorPass(context.Background(), calendarRunner(t, conn), created.Poll, map[string]string{"calendarId": "primary"}, base)
	require.NoError(t, err)
	require.Equal(t, []string{"new"}, firedIDs(fire))

	newFakeGoogle(t).reply(200, calendarChanges)
	fire, _, err = pollCursorPass(context.Background(), calendarRunner(t, conn), updated.Poll, map[string]string{"calendarId": "primary"}, base)
	require.NoError(t, err)
	require.Equal(t, []string{"edited"}, firedIDs(fire))
}
