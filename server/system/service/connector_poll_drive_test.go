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

// The Drive triggers as the app store serves them, polled against fake
// Google: changes.list from a start page token, paged, with created, updated,
// deleted and folder-created told apart.

const (
	driveChangesPage1 = `{
	"kind": "drive#changeList",
	"nextPageToken": "101",
	"changes": [
		{"changeType": "file", "fileId": "new", "removed": false, "time": "2026-12-02T10:02:00.000Z",
		 "file": {"id": "new", "name": "Report.pdf", "mimeType": "application/pdf", "parents": ["dir-a"], "trashed": false,
		          "createdTime": "2026-12-02T10:01:00.000Z", "modifiedTime": "2026-12-02T10:02:00.000Z", "size": "2048",
		          "webViewLink": "https://drive.google.com/file/d/new/view", "lastModifyingUser": {"emailAddress": "me@example.com"}}},
		{"changeType": "file", "fileId": "edited", "removed": false, "time": "2026-12-02T10:03:00.000Z",
		 "file": {"id": "edited", "name": "Notes", "mimeType": "application/vnd.google-apps.document", "parents": ["dir-b"], "trashed": false,
		          "createdTime": "2026-11-20T08:00:00.000Z", "modifiedTime": "2026-12-02T10:03:00.000Z"}},
		{"changeType": "file", "fileId": "viewed", "removed": false, "time": "2026-12-02T10:03:30.000Z",
		 "file": {"id": "viewed", "name": "Old.txt", "mimeType": "text/plain", "parents": ["dir-a"], "trashed": false,
		          "createdTime": "2026-11-20T08:00:00.000Z", "modifiedTime": "2026-11-25T08:00:00.000Z"}}
	]
}`
	driveChangesPage2 = `{
	"kind": "drive#changeList",
	"newStartPageToken": "105",
	"changes": [
		{"changeType": "file", "fileId": "binned", "removed": false, "time": "2026-12-02T10:04:00.000Z",
		 "file": {"id": "binned", "name": "Draft.txt", "mimeType": "text/plain", "parents": ["dir-a"], "trashed": true,
		          "createdTime": "2026-11-20T08:00:00.000Z", "modifiedTime": "2026-12-02T10:04:00.000Z"}},
		{"changeType": "file", "fileId": "gone", "removed": true, "time": "2026-12-02T10:04:30.000Z"},
		{"changeType": "file", "fileId": "newdir", "removed": false, "time": "2026-12-02T10:05:00.000Z",
		 "file": {"id": "newdir", "name": "Invoices", "mimeType": "application/vnd.google-apps.folder", "parents": ["root-id"], "trashed": false,
		          "createdTime": "2026-12-02T10:05:00.000Z", "modifiedTime": "2026-12-02T10:05:00.000Z"}},
		{"changeType": "file", "fileId": "olddir", "removed": false, "time": "2026-12-02T10:05:10.000Z",
		 "file": {"id": "olddir", "name": "Archive", "mimeType": "application/vnd.google-apps.folder", "parents": ["root-id"], "trashed": true,
		          "createdTime": "2026-10-01T08:00:00.000Z", "modifiedTime": "2026-12-02T10:05:10.000Z"}},
		{"changeType": "drive", "driveId": "shared-1", "removed": true, "time": "2026-12-02T10:05:20.000Z"}
	]
}`
)

func driveRunner(t *testing.T, base string) connectionRunner {
	t.Helper()
	fakeSignIn(t, 9002)
	return google.NewWrapper(base, 9002)
}

func firedFileIDs(items []any) []string {
	ids := []string{}
	for _, it := range items {
		ids = append(ids, extractString(it, []string{"fileId"}))
	}
	return ids
}

func TestDrivePoll_BaselineTakesTheStartTokenAndGooglesTime(t *testing.T) {
	conn := loadCatalogConnector(t, "google-drive-individual-v3")
	wh := catalogTrigger(t, conn, "fileCreated")
	require.Empty(t, PollScopeParams(wh), "the Drive triggers poll the whole Drive")

	g := newFakeGoogle(t).reply(200, `{"kind": "drive#startPageToken", "startPageToken": "100"}`).dated("Wed, 02 Dec 2026 10:00:00 GMT")

	fire, next, err := pollCursorPass(context.Background(), driveRunner(t, conn.Service.BaseURL.Value), wh.Poll, nil, pollState{})
	require.NoError(t, err)
	require.Empty(t, fire)
	require.Equal(t, pollState{cursor: "100", watermark: "2026-12-02T10:00:00Z"}, next)

	sent := g.sent()
	require.Len(t, sent, 1)
	path, q := sentQuery(t, sent[0])
	require.Equal(t, "/drive/v3/changes/startPageToken", path)
	require.Empty(t, q)
}

func TestDrivePoll_EachTriggerFiresItsOwnChanges(t *testing.T) {
	conn := loadCatalogConnector(t, "google-drive-individual-v3")
	prev := pollState{cursor: "100", watermark: "2026-12-02T10:00:00Z"}

	for event, want := range map[string][]string{
		"fileCreated":   {"new"},
		"fileUpdated":   {"edited"},
		"fileDeleted":   {"binned", "gone"},
		"folderCreated": {"newdir"},
	} {
		// File Deleted tells nothing apart by time, so it keeps no watermark.
		watermark := "2026-12-02T10:05:20Z"
		if event == "fileDeleted" {
			watermark = ""
		}
		t.Run(event, func(t *testing.T) {
			wh := catalogTrigger(t, conn, event)
			g := newFakeGoogle(t).reply(200, driveChangesPage1).reply(200, driveChangesPage2)

			fire, next, err := pollCursorPass(context.Background(), driveRunner(t, conn.Service.BaseURL.Value), wh.Poll, nil, prev)
			require.NoError(t, err)
			require.Equal(t, want, firedFileIDs(fire))
			require.Equal(t, pollState{cursor: "105", watermark: watermark}, next)

			sent := g.sent()
			require.Len(t, sent, 2)
			path, q := sentQuery(t, sent[0])
			require.Equal(t, "/drive/v3/changes", path)
			require.Equal(t, "100", q.Get("pageToken"))
			require.Equal(t, "true", q.Get("includeRemoved"))
			require.Contains(t, q.Get("fields"), "newStartPageToken")
			require.Contains(t, q.Get("fields"), "parents")
			_, q = sentQuery(t, sent[1])
			require.Equal(t, "101", q.Get("pageToken"))
		})
	}
}

func TestDrivePoll_EventsCarryTheFileAndMissingFieldsNeverMatch(t *testing.T) {
	conn := loadCatalogConnector(t, "google-drive-individual-v3")
	prev := pollState{cursor: "100", watermark: "2026-12-02T10:00:00Z"}

	created := catalogTrigger(t, conn, "fileCreated")
	newFakeGoogle(t).reply(200, driveChangesPage1).reply(200, driveChangesPage2)
	fire, _, err := pollCursorPass(context.Background(), driveRunner(t, conn.Service.BaseURL.Value), created.Poll, nil, prev)
	require.NoError(t, err)
	vars := pollEventVars(fire[0], 9002, created, nil)
	require.Equal(t, "new", vars["fileId"])
	require.Equal(t, "Report.pdf", vars["fileName"])
	require.Equal(t, "application/pdf", vars["mimeType"])
	require.Equal(t, "dir-a", vars["parentId"])
	require.Equal(t, "2048", vars["size"])
	require.Equal(t, "me@example.com", vars["modifiedByEmail"])

	deleted := catalogTrigger(t, conn, "fileDeleted")
	newFakeGoogle(t).reply(200, driveChangesPage1).reply(200, driveChangesPage2)
	fire, _, err = pollCursorPass(context.Background(), driveRunner(t, conn.Service.BaseURL.Value), deleted.Poll, nil, prev)
	require.NoError(t, err)
	require.Len(t, fire, 2)
	binned := pollEventVars(fire[0], 9002, deleted, nil)
	gone := pollEventVars(fire[1], 9002, deleted, nil)
	require.Equal(t, false, binned["deletedForGood"])
	require.Equal(t, true, gone["deletedForGood"])
	require.Equal(t, "", gone["parentId"], "a file deleted for good carries no folder")

	inDirA := eventbus.MustMakeConstraint("parentId", "eq", "dir-a")
	forGood := eventbus.MustMakeConstraint("deletedForGood", "eq", "true")
	binnedEv := sysEvent.ConnectionWebhookEvent(1, 9002, "fileDeleted", binned)
	goneEv := sysEvent.ConnectionWebhookEvent(1, 9002, "fileDeleted", gone)
	require.True(t, binnedEv.Match(inDirA))
	require.False(t, goneEv.Match(inDirA), "a folder-narrowed trigger ignores files gone for good")
	require.False(t, binnedEv.Match(forGood))
	require.True(t, goneEv.Match(forGood))
}

func TestDrivePoll_ScopeValuesStillReachAnItemThatLacksThem(t *testing.T) {
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")
	wh := catalogTrigger(t, conn, "eventUpdated")
	vars := pollEventVars(map[string]any{"id": "e1", "status": "confirmed"}, 9001, wh, map[string]string{"calendarId": "primary"})
	require.Equal(t, "primary", vars["calendarId"])
	require.Equal(t, "", vars["organizerEmail"])
}

func TestDriveDiscovery_ListsMyDriveThenFoldersAcrossPages(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"id": "root-id"}`).
		reply(200, `{"files": [{"id": "dir-a", "name": "Archive"}], "nextPageToken": "p2"}`).
		reply(200, `{"files": [{"id": "dir-b", "name": "Invoices"}]}`)

	folders, err := listDriveFolders(context.Background(), driveRunner(t, "https://www.googleapis.com/drive/v3"))
	require.NoError(t, err)
	require.Len(t, folders, 3)
	require.Equal(t, "root-id", folders[0].Value)
	require.Equal(t, "My Drive", folders[0].Label)
	require.Equal(t, "Archive", folders[1].Label)
	require.Equal(t, "dir-b", folders[2].Value)

	sent := g.sent()
	path, q := sentQuery(t, sent[1])
	require.Equal(t, "/drive/v3/files", path)
	require.Equal(t, "mimeType='application/vnd.google-apps.folder' and trashed=false", q.Get("q"))
	_, q = sentQuery(t, sent[2])
	require.Equal(t, "p2", q.Get("pageToken"))
}

func TestDriveTriggerForm_PicksAFolderAndDeletedForGood(t *testing.T) {
	conn := loadCatalogConnector(t, "google-drive-individual-v3")
	conn.ID = 9100
	folders, _ := json.Marshal([]atypes.SelectItem{{Value: "root-id", Label: "My Drive"}, {Value: "dir-a", Label: "Invoices"}})
	cc := types.ConfiguredConnection{ID: 9101, ConnectionID: conn.ID, Name: "Test drive", Connection: *conn}
	cc.Config.Discovery = map[string]json.RawMessage{"folders": folders}

	svc := &configuredConnection{}
	svc.registerWebhookTriggers(cc, []types.ConfiguredConnection{cc})
	t.Cleanup(func() { automationService.ConstructLibrary().RemoveTriggers(connectionWebhookResourceType(conn.ID)) })

	var deleted *atypes.ConstructTrigger
	for _, tr := range automationService.ConstructLibrary().Triggers() {
		if tr.ResourceType == connectionWebhookResourceType(conn.ID) && tr.EventType == "fileDeleted" {
			deleted = &tr
		}
	}
	require.NotNil(t, deleted)

	ctypes := map[string][]string{}
	for _, c := range deleted.Constraints {
		ctypes[c.Name] = c.Types
	}
	// A trigger constraint is an ID, Handle or String; a Boolean one is refused.
	require.Equal(t, []string{"String"}, ctypes["deletedForGood"])
	require.NotContains(t, ctypes, "fileName", "output-only fields are not filters")

	inputs := map[string]atypes.SectionElementInput{}
	for _, seg := range deleted.Segments {
		for _, sec := range seg.Sections {
			for _, el := range sec.Elements {
				inputs[el.Input.Argument] = el.Input
			}
		}
	}
	require.Equal(t, "Select", inputs["parentId"].Type)
	require.Equal(t, "My Drive", inputs["parentId"].Options[0].Label)
	require.Equal(t, "Select", inputs["deletedForGood"].Type)
	require.Equal(t, "true", inputs["deletedForGood"].Options[0].Value)
}
