package service

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCatalogOperation_PagingGmailFindEmail(t *testing.T) {
	conn := loadCatalogConnector(t, "gmail-v1")

	t.Run("follows the next page and stops at the limit", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"messages":[{"id":"m1","threadId":"t1"},{"id":"m2","threadId":"t2"}],"nextPageToken":"p2","resultSizeEstimate":9}`).
			reply(200, `{"messages":[{"id":"m3","threadId":"t3"},{"id":"m4","threadId":"t4"}],"nextPageToken":"p3","resultSizeEstimate":9}`)
		out, err := runCatalogOperation(t, conn, "find-email", map[string]any{"query": "from:ana", "maxResults": "3"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		base, q := sentQuery(t, sent[0])
		require.Equal(t, "/gmail/v1/users/me/messages", base)
		require.Equal(t, "3", q.Get("maxResults"))
		require.Equal(t, "from:ana", q.Get("q"))
		require.Empty(t, q.Get("pageToken"))
		_, q = sentQuery(t, sent[1])
		require.Equal(t, "1", q.Get("maxResults"), "the second page asks only for what is left")
		require.Equal(t, "p2", q.Get("pageToken"))
		require.Equal(t, "from:ana", q.Get("q"))

		emails, ok := out["emails"].([]any)
		require.True(t, ok, "emails is %T", out["emails"])
		require.Len(t, emails, 3)
		require.Equal(t, "m3", emails[2].(map[string]any)["id"])
		require.Equal(t, "m1", out["firstMessageId"])
	})

	t.Run("asks each page for no more than Gmail serves", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"messages":[{"id":"m1"},{"id":"m2"}],"nextPageToken":"p2"}`).
			reply(200, `{"messages":[{"id":"m3"}]}`)
		out, err := runCatalogOperation(t, conn, "find-email", map[string]any{"query": "x", "maxResults": "1200"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		_, q := sentQuery(t, sent[0])
		require.Equal(t, "500", q.Get("maxResults"))
		_, q = sentQuery(t, sent[1])
		require.Equal(t, "500", q.Get("maxResults"))
		require.Len(t, out["emails"], 3)
	})

	t.Run("an empty search is an empty list", func(t *testing.T) {
		newFakeGoogle(t).reply(200, `{"resultSizeEstimate":0}`)
		out, err := runCatalogOperation(t, conn, "find-email", map[string]any{"query": "nothing"})
		require.NoError(t, err)
		require.Equal(t, []any{}, out["emails"])
		require.Nil(t, out["firstMessageId"])
	})

	t.Run("a limit below one is refused before anything is sent", func(t *testing.T) {
		g := newFakeGoogle(t)
		_, err := runCatalogOperation(t, conn, "find-email", map[string]any{"query": "x", "maxResults": "0"})
		require.ErrorContains(t, err, "whole number of at least 1")
		require.Empty(t, g.sent())
	})

	t.Run("a limit stops at the page cap without failing", func(t *testing.T) {
		g := newFakeGoogle(t)
		for i := 0; i < maxStepPages; i++ {
			g.reply(200, fmt.Sprintf(`{"messages":[{"id":"m%d"}],"nextPageToken":"p%d"}`, i, i+1))
		}
		out, err := runCatalogOperation(t, conn, "find-email", map[string]any{"query": "x", "maxResults": "100000"})
		require.NoError(t, err)
		require.Len(t, g.sent(), maxStepPages)
		require.Len(t, out["emails"], maxStepPages)
	})

	t.Run("a page Google refuses fails the operation", func(t *testing.T) {
		newFakeGoogle(t).
			reply(200, `{"messages":[{"id":"m1"}],"nextPageToken":"p2"}`).
			reply(400, `{"error":{"code":400,"message":"Invalid pageToken"}}`)
		_, err := runCatalogOperation(t, conn, "find-email", map[string]any{"query": "x", "maxResults": "5"})
		require.ErrorContains(t, err, "Invalid pageToken")
	})
}

func TestCatalogOperation_PagingTasks(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	t.Run("Find Task finds a task on the second page", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"items":[{"id":"t1","title":"Other"}],"nextPageToken":"p2"}`).
			reply(200, `{"items":[{"id":"t105","title":"Task 105","status":"needsAction"}]}`)
		out, err := runCatalogOperation(t, conn, "find-task", map[string]any{"tasklist": "list-1", "title": "task 105"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		base, q := sentQuery(t, sent[0])
		require.Equal(t, "/tasks/v1/lists/list-1/tasks", base)
		require.Equal(t, "100", q.Get("maxResults"))
		_, q = sentQuery(t, sent[1])
		require.Equal(t, "p2", q.Get("pageToken"))
		require.Equal(t, "100", q.Get("maxResults"))
		require.Equal(t, "true", q.Get("showCompleted"))

		require.Equal(t, "t105", out["taskId"])
		require.Equal(t, "needsAction", out["status"])
	})

	t.Run("Find or Create Task finds it on the second page and creates nothing", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"items":[{"id":"t1","title":"Other"}],"nextPageToken":"p2"}`).
			reply(200, `{"items":[{"id":"t105","title":"Task 105"}]}`).
			reply(200, `{"id":"t105","title":"Task 105","status":"needsAction"}`)
		out, err := runCatalogOperation(t, conn, "find-or-create-task", map[string]any{"taskListId": "list-1", "title": "Task 105"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 3)
		for _, r := range sent {
			require.Equal(t, "GET", r.Method, "nothing is created")
		}
		require.Equal(t, tasksAPI+"/lists/list-1/tasks/t105", sent[2].URL)
		require.Equal(t, true, out["found"])
		require.Equal(t, "t105", out["taskId"])
	})

	t.Run("a search past the page cap fails rather than missing the task", func(t *testing.T) {
		g := newFakeGoogle(t)
		for i := 0; i < maxStepPages; i++ {
			g.reply(200, fmt.Sprintf(`{"items":[{"id":"t%d","title":"Other"}],"nextPageToken":"p%d"}`, i, i+1))
		}
		_, err := runCatalogOperation(t, conn, "find-or-create-task", map[string]any{"taskListId": "list-1", "title": "Task 105"})
		require.ErrorContains(t, err, fmt.Sprintf("past %d pages", maxStepPages))
		require.Len(t, g.sent(), maxStepPages, "no task is created")
	})

	t.Run("Get Tasks by List reads up to its default of 100", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"items":[{"id":"t1"},{"id":"t2"}],"nextPageToken":"p2"}`).
			reply(200, `{"items":[{"id":"t3"}]}`)
		out, err := runCatalogOperation(t, conn, "get-tasks-by-list", map[string]any{"taskListId": "list-1"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		_, q := sentQuery(t, sent[0])
		require.Equal(t, "100", q.Get("maxResults"))
		_, q = sentQuery(t, sent[1])
		require.Equal(t, "98", q.Get("maxResults"))
		require.Len(t, out["tasks"], 3)
	})

	t.Run("Get Task Lists reads every page", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"items":[{"id":"l1","title":"One"}],"nextPageToken":"p2"}`).
			reply(200, `{"items":[{"id":"l2","title":"Two"}]}`)
		out, err := runCatalogOperation(t, conn, "get-task-lists", map[string]any{})
		require.NoError(t, err)
		require.Len(t, g.sent(), 2)
		require.Len(t, out["taskLists"], 2)
	})

	t.Run("Find Task List finds a list on the second page", func(t *testing.T) {
		newFakeGoogle(t).
			reply(200, `{"items":[{"id":"l1","title":"One"}],"nextPageToken":"p2"}`).
			reply(200, `{"items":[{"id":"l2","title":"Two"}]}`)
		out, err := runCatalogOperation(t, conn, "find-task-list", map[string]any{"title": "two"})
		require.NoError(t, err)
		require.Equal(t, "l2", out["taskListId"])
	})
}

func TestCatalogOperation_PagingDriveFindFiles(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"files":[{"id":"f1","name":"a"},{"id":"f2","name":"b"}],"nextPageToken":"p2"}`).
		reply(200, `{"files":[{"id":"f3","name":"c"}]}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "find-files", map[string]any{"maxResults": "5"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 2)
	base, q := sentQuery(t, sent[0])
	require.Equal(t, "/drive/v3/files", base)
	require.Equal(t, "5", q.Get("pageSize"))
	require.True(t, strings.HasPrefix(q.Get("fields"), "nextPageToken,"), "fields %q must ask for the token", q.Get("fields"))
	_, q = sentQuery(t, sent[1])
	require.Equal(t, "3", q.Get("pageSize"))
	require.Equal(t, "p2", q.Get("pageToken"))

	require.Len(t, out["files"], 3)
	require.Equal(t, "f1", out["firstFileId"])
}

func TestCatalogOperation_PagingCalendarFindEvents(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"items":[{"id":"e1"}],"nextPageToken":"p2","nextSyncToken":""}`).
		reply(200, `{"items":[{"id":"e2"},{"id":"e3"}]}`)
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")

	out, err := runCatalogOperation(t, conn, "find-events", map[string]any{"calendarId": "primary", "maxResults": "2"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 2)
	base, q := sentQuery(t, sent[0])
	require.Equal(t, "/calendar/v3/calendars/primary/events", base)
	require.Equal(t, "2", q.Get("maxResults"))
	_, q = sentQuery(t, sent[1])
	require.Equal(t, "1", q.Get("maxResults"))
	require.Equal(t, "p2", q.Get("pageToken"))
	require.Equal(t, "startTime", q.Get("orderBy"))

	require.Len(t, out["events"], 2)
	require.Equal(t, "e1", out["firstEventId"])
}

func TestPagingHelpers(t *testing.T) {
	require.Equal(t, 500, pageSize(500, 0, 0), "no limit asks for the largest page")
	require.Equal(t, 10, pageSize(500, 10, 0))
	require.Equal(t, 3, pageSize(500, 10, 7))
	require.Equal(t, 500, pageSize(500, 1200, 600))
	require.Equal(t, 4, pageSize(0, 4, 0), "no provider maximum asks for what is left")

	p, err := withQuery(":batchGet?ranges=A1", map[string]string{"pageToken": "x y"})
	require.NoError(t, err)
	require.Equal(t, ":batchGet?pageToken=x+y&ranges=A1", p)
	p, err = withQuery("users/me/messages", nil)
	require.NoError(t, err)
	require.Equal(t, "users/me/messages", p)
}
