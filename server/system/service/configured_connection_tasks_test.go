package service

import (
	"encoding/json"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

const tasksAPI = "https://tasks.googleapis.com/tasks/v1"

const tasksDone = `{"kind":"tasks#task","id":"t-1","title":"Buy milk","notes":"two litres",
	"status":"completed","due":"2026-12-31T00:00:00.000Z","completed":"2026-12-03T10:00:00.000Z"}`

func TestCatalogOperation_TasksUpdateTask(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	t.Run("sends only the fields filled in", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, tasksDone)
		out, err := runCatalogOperation(t, conn, "update-task", map[string]any{
			"taskListId": "list-1", "taskId": "t-1", "notes": "two litres", "status": "completed"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		require.Equal(t, "PATCH", sent[0].Method)
		require.Equal(t, tasksAPI+"/lists/list-1/tasks/t-1", sent[0].URL)
		require.JSONEq(t, `{"notes":"two litres","status":"completed"}`, sent[0].Body)

		require.Equal(t, "t-1", out["taskId"])
		require.Equal(t, "Buy milk", out["title"])
		require.Equal(t, "completed", out["status"])
		require.Equal(t, "2026-12-03T10:00:00.000Z", out["completed"])
	})

	t.Run("reopens a task", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, `{"id":"t-1","title":"Buy milk","status":"needsAction"}`)
		out, err := runCatalogOperation(t, conn, "update-task", map[string]any{
			"taskListId": "list-1", "taskId": "t-1", "status": "needsAction"})
		require.NoError(t, err)
		require.JSONEq(t, `{"status":"needsAction"}`, g.sent()[0].Body)
		require.Equal(t, "needsAction", out["status"])
	})
}

func TestCatalogOperation_TasksCompleteTask(t *testing.T) {
	g := newFakeGoogle(t).reply(200, tasksDone)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "complete-task", map[string]any{"taskListId": "list-1", "taskId": "t-1"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "PATCH", sent[0].Method)
	require.Equal(t, tasksAPI+"/lists/list-1/tasks/t-1", sent[0].URL)
	require.JSONEq(t, `{"status":"completed"}`, sent[0].Body)
	require.Equal(t, "completed", out["status"])
}

func TestCatalogOperation_TasksDeleteTask(t *testing.T) {
	g := newFakeGoogle(t).reply(204, ``)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "delete-task", map[string]any{"taskListId": "list-1", "taskId": "t-1"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "DELETE", sent[0].Method)
	require.Equal(t, tasksAPI+"/lists/list-1/tasks/t-1", sent[0].URL)
	require.Empty(t, out)
}

func TestCatalogOperation_TasksCreateTaskList(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"kind":"tasks#taskList","id":"list-2","title":"Launch"}`)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "create-task-list", map[string]any{"title": "Launch"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, tasksAPI+"/users/@me/lists", sent[0].URL)
	require.JSONEq(t, `{"title":"Launch"}`, sent[0].Body)
	require.Equal(t, "list-2", out["taskListId"])
	require.Equal(t, "Launch", out["title"])
}

const taskLists = `{"kind":"tasks#taskLists","items":[
	{"id":"list-1","title":"My Tasks"},
	{"id":"list-2","title":"Launch"}]}`

func TestCatalogOperation_TasksGetTaskLists(t *testing.T) {
	g := newFakeGoogle(t).reply(200, taskLists)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "get-task-lists", map[string]any{})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "GET", sent[0].Method)
	require.Equal(t, tasksAPI+"/users/@me/lists?maxResults=1000", sent[0].URL)
	require.Len(t, out["taskLists"], 2)
}

func TestCatalogOperation_TasksFindTaskList(t *testing.T) {
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	t.Run("a name the account has", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, taskLists)
		out, err := runCatalogOperation(t, conn, "find-task-list", map[string]any{"title": "launch"})
		require.NoError(t, err)
		require.Equal(t, tasksAPI+"/users/@me/lists?maxResults=1000", g.sent()[0].URL)
		require.Equal(t, "list-2", out["taskListId"])
		require.Equal(t, "Launch", out["title"])
	})

	t.Run("a name it does not have", func(t *testing.T) {
		newFakeGoogle(t).reply(200, taskLists)
		out, err := runCatalogOperation(t, conn, "find-task-list", map[string]any{"title": "Holidays"})
		require.NoError(t, err)
		require.Nil(t, out["taskListId"])
	})
}

func TestCatalogOperation_TasksRenameTaskList(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"list-2","title":"Launch 2027"}`)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "rename-task-list", map[string]any{"taskListId": "list-2", "title": "Launch 2027"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "PATCH", sent[0].Method)
	require.Equal(t, tasksAPI+"/users/@me/lists/list-2", sent[0].URL)
	require.JSONEq(t, `{"title":"Launch 2027"}`, sent[0].Body)
	require.Equal(t, "Launch 2027", out["title"])
}

func TestCatalogOperation_TasksDeleteTaskList(t *testing.T) {
	g := newFakeGoogle(t).reply(204, ``)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "delete-task-list", map[string]any{"taskListId": "list-2"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "DELETE", sent[0].Method)
	require.Equal(t, tasksAPI+"/users/@me/lists/list-2", sent[0].URL)
	require.Empty(t, out)
}

// tasksOperationForm is the form of a Tasks operation on a connection whose
// discovery found the given task lists.
func tasksOperationForm(t *testing.T, handle string, lists []atypes.SelectItem) map[string]atypes.SectionElementInput {
	t.Helper()
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")
	var op types.ConnectionOperation
	for _, o := range conn.Operations {
		if o.Handle == handle {
			op = o
		}
	}
	require.Equal(t, handle, op.Handle)

	raw, _ := json.Marshal(lists)
	cc := types.ConfiguredConnection{ID: 9008, ConnectionID: conn.ID, Name: "Test account", Connection: *conn}
	cc.Config.Discovery = map[string]json.RawMessage{"tasklists": raw}

	fn := operationToFunction(*conn, []types.ConfiguredConnection{cc}, op)
	fields := map[string]atypes.SectionElementInput{}
	for _, el := range fn.Segments[0].Sections[0].Elements {
		fields[el.Input.Argument] = el.Input
	}
	return fields
}

func TestTasksOperationForm_ListFieldsPickADiscoveredList(t *testing.T) {
	lists := []atypes.SelectItem{{Value: "list-1", Label: "My Tasks"}, {Value: "list-2", Label: "Launch"}}
	for handle, argument := range map[string]string{
		"create-task":         "taskListId",
		"update-task":         "taskListId",
		"complete-task":       "taskListId",
		"delete-task":         "taskListId",
		"find-task":           "tasklist",
		"find-or-create-task": "taskListId",
		"get-tasks-by-list":   "taskListId",
		"rename-task-list":    "taskListId",
		"delete-task-list":    "taskListId",
	} {
		t.Run(handle, func(t *testing.T) {
			in := tasksOperationForm(t, handle, lists)[argument]
			require.Equal(t, "Select", in.Type)
			require.Equal(t, lists, in.Options)
		})
	}

	update := tasksOperationForm(t, "update-task", lists)
	require.Equal(t, "Task list", update["taskListId"].Label)
	require.Equal(t, []atypes.SelectItem{
		{Value: "needsAction", Label: "Open"},
		{Value: "completed", Label: "Completed"},
	}, update["status"].Options)
}
