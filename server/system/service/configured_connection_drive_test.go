package service

import (
	"encoding/json"
	"net/url"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

const driveAPI = "https://www.googleapis.com/drive/v3"

// driveQueryOf is the q parameter a Drive request sent.
func driveQueryOf(t *testing.T, rawURL string) url.Values {
	t.Helper()
	u, err := url.Parse(rawURL)
	require.NoError(t, err)
	return u.Query()
}

func TestDriveSearchQuery(t *testing.T) {
	cases := []struct {
		name, text, folder, kind, want string
	}{
		{"nothing", "", "", "any", "trashed = false"},
		{"name", "invoice", "", "", "name contains 'invoice' and trashed = false"},
		{"quote and backslash", `O'Brien \ co`, "", "any", `name contains 'O\'Brien \\ co' and trashed = false`},
		{"folder", "", "fld-1", "any", "'fld-1' in parents and trashed = false"},
		{"files", "a", "fld-1", "files", "name contains 'a' and 'fld-1' in parents and mimeType != 'application/vnd.google-apps.folder' and trashed = false"},
		{"folders", " ", "", "folders", "mimeType = 'application/vnd.google-apps.folder' and trashed = false"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, driveSearchQuery(c.text, c.folder, c.kind))
		})
	}
}

func TestCatalogOperation_DriveFindFiles(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"files":[{"id":"f-2","name":"O'Brien invoice"},{"id":"f-1","name":"Old O'Brien invoice"}]}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "find-files", map[string]any{
		"nameContains": "O'Brien",
		"folderId":     "fld-1",
		"kind":         "files",
		"maxResults":   "5",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "GET", sent[0].Method)
	q := driveQueryOf(t, sent[0].URL)
	require.Equal(t, `name contains 'O\'Brien' and 'fld-1' in parents and mimeType != 'application/vnd.google-apps.folder' and trashed = false`, q.Get("q"))
	require.Equal(t, "5", q.Get("pageSize"))
	require.Equal(t, "modifiedTime desc", q.Get("orderBy"))
	require.Equal(t, "nextPageToken,files(id,name,mimeType,parents,webViewLink,size,createdTime,modifiedTime)", q.Get("fields"))
	require.Equal(t, "f-2", out["firstFileId"])
	require.Len(t, out["files"], 2)
}

func TestCatalogOperation_DriveFindFilesWithNoInputs(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"files":[]}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "find-files", map[string]any{})
	require.NoError(t, err)

	q := driveQueryOf(t, g.sent()[0].URL)
	require.Equal(t, "trashed = false", q.Get("q"))
	require.Equal(t, "10", q.Get("pageSize"))
	require.Empty(t, out["firstFileId"])
}

func TestCatalogOperation_DriveShareFileWithAPerson(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"perm-1","type":"user","role":"writer","emailAddress":"ana@example.com"}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "share-file", map[string]any{
		"fileId":       "file-1",
		"emailAddress": "ana@example.com",
		"role":         "writer",
		"notify":       false,
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, driveAPI+"/files/file-1/permissions?fields=id%2Ctype%2Crole%2CemailAddress&sendNotificationEmail=false", sent[0].URL)
	require.JSONEq(t, `{"type":"user","role":"writer","emailAddress":"ana@example.com"}`, sent[0].Body)
	require.Equal(t, "perm-1", out["permissionId"])
}

func TestCatalogOperation_DriveShareFileWithAnyoneWithTheLink(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"anyoneWithLink","type":"anyone","role":"reader"}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "share-file", map[string]any{
		"fileId":       "file-1",
		"shareWith":    "anyone",
		"emailAddress": "ignored@example.com",
		"message":      "ignored",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, driveAPI+"/files/file-1/permissions?fields=id%2Ctype%2Crole%2CemailAddress", sent[0].URL)
	require.JSONEq(t, `{"type":"anyone","role":"reader"}`, sent[0].Body)
	require.Equal(t, "anyoneWithLink", out["permissionId"])
}

func TestCatalogOperation_DriveCopyFile(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"id":"copy-1","name":"Copy of report","webViewLink":"https://drive.google.com/file/d/copy-1/view"}`).
		reply(200, `{"id":"copy-2","name":"Report for Ana","webViewLink":"https://drive.google.com/file/d/copy-2/view"}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "copy-file", map[string]any{"fileId": "file-1"})
	require.NoError(t, err)
	require.Equal(t, "copy-1", out["fileId"])
	require.Equal(t, "Copy of report", out["fileName"])
	require.Equal(t, "https://drive.google.com/file/d/copy-1/view", out["webViewLink"])

	out, err = runCatalogOperation(t, conn, "copy-file", map[string]any{"fileId": "file-1", "name": "Report for Ana", "folderId": "fld-1"})
	require.NoError(t, err)
	require.Equal(t, "copy-2", out["fileId"])

	sent := g.sent()
	require.Len(t, sent, 2)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, driveAPI+"/files/file-1/copy?fields=id%2Cname%2CwebViewLink", sent[0].URL)
	require.JSONEq(t, `{}`, sent[0].Body)
	require.JSONEq(t, `{"name":"Report for Ana","parents":["fld-1"]}`, sent[1].Body)
}

func TestCatalogOperation_DriveDeleteFileMovesItToTheBin(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"kind":"drive#file","id":"file-1","name":"report.txt"}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "delete-file", map[string]any{"fileId": "file-1"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "PATCH", sent[0].Method)
	require.Equal(t, driveAPI+"/files/file-1", sent[0].URL)
	require.JSONEq(t, `{"trashed":true}`, sent[0].Body)
	require.Equal(t, "file-1", out["fileId"])
}

func TestCatalogOperation_DriveDeleteFilePermanently(t *testing.T) {
	g := newFakeGoogle(t).reply(204, ``)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "delete-file-permanently", map[string]any{"fileId": "file-1"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "DELETE", sent[0].Method)
	require.Equal(t, driveAPI+"/files/file-1", sent[0].URL)
	require.Empty(t, out)
}

// driveOperationForm is the form of a Drive operation on a connection whose
// discovery found the given folders.
func driveOperationForm(t *testing.T, handle string, folders []atypes.SelectItem) map[string]atypes.SectionElementInput {
	t.Helper()
	conn := loadCatalogConnector(t, "google-drive-individual-v3")
	var op types.ConnectionOperation
	for _, o := range conn.Operations {
		if o.Handle == handle {
			op = o
		}
	}
	require.Equal(t, handle, op.Handle)

	raw, _ := json.Marshal(folders)
	cc := types.ConfiguredConnection{ID: 9007, ConnectionID: conn.ID, Name: "Test drive", Connection: *conn}
	cc.Config.Discovery = map[string]json.RawMessage{"folders": raw}

	fn := operationToFunction(*conn, []types.ConfiguredConnection{cc}, op)
	fields := map[string]atypes.SectionElementInput{}
	for _, el := range fn.Segments[0].Sections[0].Elements {
		fields[el.Input.Argument] = el.Input
	}
	return fields
}

func TestDriveOperationForm_FolderFieldsPickADiscoveredFolder(t *testing.T) {
	folders := []atypes.SelectItem{{Value: "root-1", Label: "My Drive"}, {Value: "fld-1", Label: "Invoices"}}
	for handle, argument := range map[string]string{
		"move-file":             "newParentId",
		"create-folder":         "parentFolderId",
		"upload-file":           "folderId",
		"create-file-from-text": "folderId",
		"copy-file":             "folderId",
		"find-files":            "folderId",
	} {
		t.Run(handle, func(t *testing.T) {
			in := driveOperationForm(t, handle, folders)[argument]
			require.Equal(t, "Select", in.Type)
			require.Equal(t, folders, in.Options)
		})
	}

	move := driveOperationForm(t, "move-file", folders)
	require.Equal(t, "New folder", move["newParentId"].Label)
	require.Equal(t, "File ID", move["fileId"].Label)
	require.Equal(t, "New name", move["newName"].Label)
}

func TestDriveOperationForm_OptionLabelsAndPlaceholder(t *testing.T) {
	find := driveOperationForm(t, "find-files", nil)
	require.Equal(t, "Anywhere", find["folderId"].Placeholder)
	require.Equal(t, "Name contains", find["nameContains"].Label)
	require.Equal(t, "Select", find["kind"].Type)
	require.Equal(t, []atypes.SelectItem{
		{Value: "any", Label: "Files and folders"},
		{Value: "files", Label: "Files"},
		{Value: "folders", Label: "Folders"},
	}, find["kind"].Options)
	require.Equal(t, "any", find["kind"].Default)

	share := driveOperationForm(t, "share-file", nil)
	require.Equal(t, []atypes.SelectItem{
		{Value: "reader", Label: "Viewer"},
		{Value: "commenter", Label: "Commenter"},
		{Value: "writer", Label: "Editor"},
	}, share["role"].Options)
	require.Equal(t, []atypes.SelectItem{
		{Value: "user", Label: "Person"},
		{Value: "group", Label: "Group"},
		{Value: "anyone", Label: "Anyone with the link"},
	}, share["shareWith"].Options)
}
