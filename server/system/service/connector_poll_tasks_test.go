package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	automationService "github.com/crusttech/human/server/automation/service"
	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	sysEvent "github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
)

// The Tasks triggers as the app store serves them, polled against fake Google:
// the lists, or one list's tasks, read whole across pages and diffed against
// the previous check's snapshot.

const (
	tasksBefore = `{
	"kind": "tasks#tasks",
	"items": [
		{"id": "kept", "title": "Buy milk", "position": "00000000000000000000", "status": "needsAction", "updated": "2026-12-02T10:00:00.000Z"},
		{"id": "edited", "title": "Call Ana", "position": "00000000000000000001", "status": "needsAction", "updated": "2026-12-02T10:00:00.000Z"},
		{"id": "doomed", "title": "Old chore", "notes": "from last week", "position": "00000000000000000002", "status": "needsAction", "updated": "2026-12-01T09:00:00.000Z"}
	]
}`
	// A new task went on top, so every older task's position moved by one;
	// only "edited" was changed (ticked off), and "doomed" was deleted.
	tasksAfterPage1 = `{
	"kind": "tasks#tasks",
	"nextPageToken": "p2",
	"items": [
		{"id": "fresh", "title": "Book flights", "notes": "before Friday", "position": "00000000000000000000", "status": "needsAction",
		 "due": "2026-12-05T00:00:00.000Z", "webViewLink": "https://tasks.google.com/task/fresh", "updated": "2026-12-02T10:05:00.000Z"},
		{"id": "kept", "title": "Buy milk", "position": "00000000000000000001", "status": "needsAction", "updated": "2026-12-02T10:00:00.000Z"}
	]
}`
	tasksAfterPage2 = `{
	"kind": "tasks#tasks",
	"items": [
		{"id": "edited", "title": "Call Ana", "position": "00000000000000000002", "status": "completed", "completed": "2026-12-02T10:06:00.000Z",
		 "hidden": false, "updated": "2026-12-02T10:06:00.000Z"}
	]
}`
	listsBefore = `{"kind": "tasks#taskLists", "items": [
		{"id": "default", "title": "My Tasks", "updated": "2026-12-01T09:00:00.000Z"},
		{"id": "shop", "title": "Shopping", "updated": "2026-12-01T09:00:00.000Z"},
		{"id": "old", "title": "Old list", "updated": "2026-12-01T09:00:00.000Z"}
	]}`
	// "default" only had a task added (its updated moved), "shop" was renamed,
	// "old" was deleted and "trip" made.
	listsAfter = `{"kind": "tasks#taskLists", "items": [
		{"id": "default", "title": "My Tasks", "updated": "2026-12-02T10:05:00.000Z"},
		{"id": "shop", "title": "Groceries", "updated": "2026-12-02T10:04:00.000Z"},
		{"id": "trip", "title": "Trip", "updated": "2026-12-02T10:03:00.000Z"}
	]}`
)

func tasksRunner(t *testing.T, base string) connectionRunner {
	t.Helper()
	fakeSignIn(t, 9003)
	return google.NewWrapper(base, 9003)
}

// tasksBaseline takes a snapshot of body as the previous check's.
func tasksBaseline(t *testing.T, conn *types.Connection, event, body string, scope map[string]string) map[string]string {
	t.Helper()
	wh := catalogTrigger(t, conn, event)
	newFakeGoogle(t).reply(200, body)
	fire, snap, err := pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), wh.Poll, scope, nil)
	require.NoError(t, err)
	require.Empty(t, fire, "the first check fires nothing")
	return snap
}

func TestTasksPoll_TaskTriggersNeedAListAndReadItWhole(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")
	scope := map[string]string{"tasklistId": "list-1"}

	for _, event := range []string{"tasks/created", "tasks/updated", "tasks/deleted"} {
		t.Run(event, func(t *testing.T) {
			wh := catalogTrigger(t, conn, event)
			require.Equal(t, []string{"tasklistId"}, PollScopeParams(wh), "a task trigger watches one list")

			g := newFakeGoogle(t).reply(200, tasksBefore)
			_, _, err := pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), wh.Poll, scope, nil)
			require.NoError(t, err)

			sent := g.sent()
			require.Len(t, sent, 1)
			path, q := sentQuery(t, sent[0])
			require.Equal(t, "/tasks/v1/lists/list-1/tasks", path)
			require.Equal(t, "100", q.Get("maxResults"))
			require.Equal(t, "true", q.Get("showCompleted"))
			require.Equal(t, "true", q.Get("showHidden"), "a task ticked off in the Tasks app is hidden; without this it would look deleted")
		})
	}
}

func TestTasksPoll_EachTaskTriggerFiresItsOwnChanges(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")
	scope := map[string]string{"tasklistId": "list-1"}

	for event, want := range map[string][]string{
		"tasks/created": {"fresh"},
		"tasks/updated": {"edited"}, // not "kept", whose position alone moved
		"tasks/deleted": {"doomed"},
	} {
		t.Run(event, func(t *testing.T) {
			old := tasksBaseline(t, conn, event, tasksBefore, scope)
			wh := catalogTrigger(t, conn, event)
			g := newFakeGoogle(t).reply(200, tasksAfterPage1).reply(200, tasksAfterPage2)

			fire, next, err := pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), wh.Poll, scope, old)
			require.NoError(t, err)
			require.Equal(t, want, firedIDs(fire))
			require.Len(t, next, 3, "both pages are in the snapshot")

			sent := g.sent()
			require.Len(t, sent, 2)
			_, q := sentQuery(t, sent[1])
			require.Equal(t, "p2", q.Get("pageToken"))
		})
	}
}

func TestTasksPoll_AFailedPageKeepsThePreviousSnapshot(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")
	scope := map[string]string{"tasklistId": "list-1"}
	old := tasksBaseline(t, conn, "tasks/deleted", tasksBefore, scope)

	wh := catalogTrigger(t, conn, "tasks/deleted")
	newFakeGoogle(t).reply(200, tasksAfterPage1).reply(500, `{"error": {"code": 500, "message": "backend error"}}`)
	fire, _, err := pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), wh.Poll, scope, old)
	require.Error(t, err)
	require.Empty(t, fire, "tasks on the unread page must not look deleted")
}

func TestTasksPoll_EventsCarryTheTaskAndTheList(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")
	scope := map[string]string{"tasklistId": "list-1"}

	created := catalogTrigger(t, conn, "tasks/created")
	old := tasksBaseline(t, conn, "tasks/created", tasksBefore, scope)
	newFakeGoogle(t).reply(200, tasksAfterPage1).reply(200, tasksAfterPage2)
	fire, _, err := pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), created.Poll, scope, old)
	require.NoError(t, err)
	vars := pollEventVars(fire[0], 9003, created, scope)
	require.Equal(t, "list-1", vars["tasklistId"])
	require.Equal(t, "fresh", vars["taskId"])
	require.Equal(t, "Book flights", vars["title"])
	require.Equal(t, "before Friday", vars["notes"])
	require.Equal(t, "2026-12-05T00:00:00.000Z", vars["due"])
	require.Equal(t, "https://tasks.google.com/task/fresh", vars["webViewLink"])
	require.Equal(t, "", vars["parent"], "a top-level task has no parent")

	deleted := catalogTrigger(t, conn, "tasks/deleted")
	old = tasksBaseline(t, conn, "tasks/deleted", tasksBefore, scope)
	newFakeGoogle(t).reply(200, tasksAfterPage1).reply(200, tasksAfterPage2)
	fire, _, err = pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), deleted.Poll, scope, old)
	require.NoError(t, err)
	gone := pollEventVars(fire[0], 9003, deleted, scope)
	require.Equal(t, "doomed", gone["taskId"])
	require.Equal(t, "Old chore", gone["title"], "a deleted task is handed on as it was")
	require.Equal(t, "from last week", gone["notes"])

	ev := sysEvent.ConnectionWebhookEvent(1, 9003, "tasks/deleted", gone)
	require.True(t, ev.Match(eventbus.MustMakeConstraint("taskId", "eq", "doomed")))
	require.True(t, ev.Match(eventbus.MustMakeConstraint("tasklistId", "eq", "list-1")))
}

func TestTasksPoll_ListTriggersFireOnNameChangesOnly(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	for event, want := range map[string][]string{
		"tasklists/created": {"trip"},
		"tasklists/updated": {"shop"}, // not "default", whose tasks alone changed
		"tasklists/deleted": {"old"},
	} {
		t.Run(event, func(t *testing.T) {
			wh := catalogTrigger(t, conn, event)
			require.Empty(t, PollScopeParams(wh), "the list triggers watch every list")
			old := tasksBaseline(t, conn, event, listsBefore, nil)
			g := newFakeGoogle(t).reply(200, listsAfter)

			fire, _, err := pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), wh.Poll, nil, old)
			require.NoError(t, err)
			require.Equal(t, want, firedIDs(fire))

			path, q := sentQuery(t, g.sent()[0])
			require.Equal(t, "/tasks/v1/users/@me/lists", path)
			require.Equal(t, "1000", q.Get("maxResults"))
		})
	}

	deleted := catalogTrigger(t, conn, "tasklists/deleted")
	old := tasksBaseline(t, conn, "tasklists/deleted", listsBefore, nil)
	newFakeGoogle(t).reply(200, listsAfter)
	fire, _, err := pollSnapshotPass(context.Background(), tasksRunner(t, conn.Service.BaseURL.Value), deleted.Poll, nil, old)
	require.NoError(t, err)
	vars := pollEventVars(fire[0], 9003, deleted, nil)
	require.Equal(t, "old", vars["tasklistId"])
	require.Equal(t, "Old list", vars["title"])
}

func TestTasksDiscovery_ListsTheTaskListsAcrossPages(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"items": [{"id": "default", "title": "My Tasks"}], "nextPageToken": "p2"}`).
		reply(200, `{"items": [{"id": "shop", "title": "Shopping"}]}`)

	lists, err := listTaskLists(context.Background(), tasksRunner(t, "https://tasks.googleapis.com/tasks/v1"))
	require.NoError(t, err)
	require.Equal(t, []atypes.SelectItem{{Value: "default", Label: "My Tasks"}, {Value: "shop", Label: "Shopping"}}, lists)

	sent := g.sent()
	path, _ := sentQuery(t, sent[0])
	require.Equal(t, "/tasks/v1/users/@me/lists", path)
	_, q := sentQuery(t, sent[1])
	require.Equal(t, "p2", q.Get("pageToken"))
}

func TestTasksTriggerForm_PicksATaskList(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")
	conn.ID = 9200
	lists, _ := json.Marshal([]atypes.SelectItem{{Value: "default", Label: "My Tasks"}, {Value: "shop", Label: "Shopping"}})
	cc := types.ConfiguredConnection{ID: 9201, ConnectionID: conn.ID, Name: "Test account", Connection: *conn}
	cc.Config.Discovery = map[string]json.RawMessage{"tasklists": lists}

	svc := &configuredConnection{}
	svc.registerWebhookTriggers(cc, []types.ConfiguredConnection{cc})
	t.Cleanup(func() { automationService.ConstructLibrary().RemoveTriggers(connectionWebhookResourceType(conn.ID)) })

	forms := map[string]atypes.ConstructTrigger{}
	for _, tr := range automationService.ConstructLibrary().Triggers() {
		if tr.ResourceType == connectionWebhookResourceType(conn.ID) {
			forms[tr.EventType] = tr
		}
	}
	require.Len(t, forms, 6)

	inputsOf := func(tr atypes.ConstructTrigger) map[string]atypes.SectionElementInput {
		inputs := map[string]atypes.SectionElementInput{}
		for _, seg := range tr.Segments {
			for _, sec := range seg.Sections {
				for _, el := range sec.Elements {
					inputs[el.Input.Argument] = el.Input
				}
			}
		}
		return inputs
	}

	for event, want := range map[string][]string{
		"tasks/created":     {"configurationID", "tasklistId"},
		"tasks/updated":     {"configurationID", "tasklistId", "taskId"},
		"tasks/deleted":     {"configurationID", "tasklistId", "taskId"},
		"tasklists/created": {"configurationID"},
		"tasklists/updated": {"configurationID", "tasklistId"},
		"tasklists/deleted": {"configurationID", "tasklistId"},
	} {
		inputs := inputsOf(forms[event])
		got := []string{}
		for name := range inputs {
			got = append(got, name)
		}
		require.ElementsMatch(t, want, got, event)
		if in, ok := inputs["tasklistId"]; ok {
			require.Equal(t, "Select", in.Type, event)
			require.Equal(t, "My Tasks", in.Options[0].Label, event)
		}
	}
}
