package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"sync"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

// fakeFiles stands in for the @Human attachment store: it opens files by ID
// and keeps what operations save, each saved file coming back as itself.
type fakeFiles struct {
	mux   sync.Mutex
	byID  map[string]ConnectorFile
	saved []ConnectorFile
}

func newFakeFiles(t *testing.T, byID map[string]ConnectorFile) *fakeFiles {
	f := &fakeFiles{byID: byID}
	prev := connectorFiles
	SetConnectorFiles(f)
	t.Cleanup(func() { SetConnectorFiles(prev) })
	return f
}

func (f *fakeFiles) Save(_ context.Context, file ConnectorFile) (expr.TypedValue, error) {
	f.mux.Lock()
	defer f.mux.Unlock()
	f.saved = append(f.saved, file)
	return expr.NewAny(file)
}

func (f *fakeFiles) Open(_ context.Context, v any) (out []ConnectorFile, err error) {
	for _, id := range strings.Split(fmt.Sprint(v), ",") {
		file, ok := f.byID[strings.TrimSpace(id)]
		if !ok {
			return nil, fmt.Errorf("no file %s", id)
		}
		out = append(out, file)
	}
	return out, nil
}

func pdfFile(name string, size int) ConnectorFile {
	content := []byte("%PDF-1.7\n" + strings.Repeat("\x00\xff binary ", size/10+1))[:size]
	return ConnectorFile{Name: name, MimeType: "application/pdf", Content: content}
}

func TestCatalogOperation_DriveDownloadFile(t *testing.T) {
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	t.Run("a stored file", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		pdf := pdfFile("Contract.pdf", 300)
		g := newFakeGoogle(t).
			reply(200, `{"name":"Contract.pdf","mimeType":"application/pdf"}`).
			replyAs(200, "application/pdf", string(pdf.Content))

		out, err := runCatalogOperation(t, conn, "download-file", map[string]any{"fileId": "file-1"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, "https://www.googleapis.com/drive/v3/files/file-1?fields=name%2CmimeType", sent[0].URL)
		require.Equal(t, "https://www.googleapis.com/drive/v3/files/file-1?alt=media", sent[1].URL)
		require.Equal(t, []ConnectorFile{pdf}, files.saved)
		require.Equal(t, pdf, out["file"])
		require.Equal(t, "Contract.pdf", out["fileName"])
		require.Equal(t, "application/pdf", out["mimeType"])
	})

	t.Run("a Google Doc", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		g := newFakeGoogle(t).reply(200, `{"name":"Quarterly plan","mimeType":"application/vnd.google-apps.document"}`)

		_, err := runCatalogOperation(t, conn, "download-file", map[string]any{"fileId": "doc-1"})
		require.EqualError(t, err, `"Quarterly plan" is a Google Docs file and has no download: use Export File with a format such as PDF`)
		require.Len(t, g.sent(), 1)
		require.Empty(t, files.saved)
	})

	t.Run("a file over 25 MB", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		newFakeGoogle(t).
			reply(200, `{"name":"video.mp4","mimeType":"video/mp4"}`).
			replyAs(200, "video/mp4", strings.Repeat("v", connectorFileMax+1))

		_, err := runCatalogOperation(t, conn, "download-file", map[string]any{"fileId": "file-2"})
		require.EqualError(t, err, `"video.mp4" is 25.0 MB, and connector operations take files of at most 25 MB`)
		require.Empty(t, files.saved)
	})
}

func TestCatalogOperation_DriveExportFile(t *testing.T) {
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	t.Run("a text format", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		g := newFakeGoogle(t).
			reply(200, `{"name":"Quarterly numbers","mimeType":"application/vnd.google-apps.document"}`).
			replyAs(200, "text/plain", "Quarterly numbers\r\n")

		out, err := runCatalogOperation(t, conn, "export-file", map[string]any{"fileId": "doc-1", "mimeType": "text/plain"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, "https://www.googleapis.com/drive/v3/files/doc-1?fields=name%2CmimeType", sent[0].URL)
		require.Equal(t, "https://www.googleapis.com/drive/v3/files/doc-1/export?mimeType=text%2Fplain", sent[1].URL)
		require.Equal(t, "Quarterly numbers\r\n", out["content"])
		require.Equal(t, "text/plain", out["contentType"])
		require.Equal(t, []ConnectorFile{{Name: "Quarterly numbers.txt", MimeType: "text/plain", Content: []byte("Quarterly numbers\r\n")}}, files.saved)
	})

	t.Run("a binary format", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		pdf := pdfFile("", 120)
		newFakeGoogle(t).
			reply(200, `{"name":"Quarterly plan v1.2","mimeType":"application/vnd.google-apps.document"}`).
			replyAs(200, "application/pdf", string(pdf.Content))

		out, err := runCatalogOperation(t, conn, "export-file", map[string]any{"fileId": "doc-1", "mimeType": "application/pdf"})
		require.NoError(t, err)
		require.Equal(t, "application/pdf", out["contentType"])
		require.Nil(t, out["content"])
		require.Equal(t, []ConnectorFile{{Name: "Quarterly plan v1.2.pdf", MimeType: "application/pdf", Content: pdf.Content}}, files.saved)
		require.Equal(t, files.saved[0], out["file"])
	})
}

func TestCatalogOperation_DriveUploadFile(t *testing.T) {
	conn := loadCatalogConnector(t, "google-drive-individual-v3")
	report := pdfFile("report.pdf", 200)

	t.Run("the file's own name and type", func(t *testing.T) {
		newFakeFiles(t, map[string]ConnectorFile{"101": report})
		g := newFakeGoogle(t).reply(200, `{"id":"file-1","name":"report.pdf","webViewLink":"https://drive.google.com/file/d/file-1/view"}`)

		out, err := runCatalogOperation(t, conn, "upload-file", map[string]any{"file": "101", "folderId": "fld-1"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		require.Equal(t, "https://www.googleapis.com/upload/drive/v3/files?fields=id%2Cname%2CmimeType%2CwebViewLink&uploadType=multipart", sent[0].URL)
		require.Equal(t, "--human-upload-boundary\r\n"+
			"Content-Type: application/json; charset=UTF-8\r\n\r\n"+
			`{"name":"report.pdf","parents":["fld-1"]}`+"\r\n"+
			"--human-upload-boundary\r\n"+
			"Content-Type: application/pdf\r\nContent-Transfer-Encoding: base64\r\n\r\n"+
			base64.StdEncoding.EncodeToString(report.Content)+"\r\n"+
			"--human-upload-boundary--", sent[0].Body)
		require.Equal(t, "file-1", out["fileId"])
	})

	t.Run("a name and type given", func(t *testing.T) {
		newFakeFiles(t, map[string]ConnectorFile{"101": report})
		g := newFakeGoogle(t).reply(200, `{"id":"file-2"}`)

		_, err := runCatalogOperation(t, conn, "upload-file", map[string]any{"file": "101", "fileName": "Q3.pdf", "mimeType": "application/pdf"})
		require.NoError(t, err)
		require.Contains(t, g.sent()[0].Body, `{"mimeType":"application/pdf","name":"Q3.pdf"}`)
	})

	t.Run("a JSON file with no folder is sent as it is", func(t *testing.T) {
		settings := ConnectorFile{Name: "settings.json", MimeType: "application/json", Content: []byte("{ \"b\": 1,\n  \"a\": 2 }\n")}
		newFakeFiles(t, map[string]ConnectorFile{"103": settings})
		g := newFakeGoogle(t).reply(200, `{"id":"file-3"}`)

		_, err := runCatalogOperation(t, conn, "upload-file", map[string]any{"file": "103"})
		require.NoError(t, err)

		parts := multipart.NewReader(strings.NewReader(g.sent()[0].Body), "human-upload-boundary")
		_, err = parts.NextPart()
		require.NoError(t, err)
		upload, err := parts.NextPart()
		require.NoError(t, err)
		require.Equal(t, "application/json", upload.Header.Get("Content-Type"))
		content, err := io.ReadAll(upload)
		require.NoError(t, err)
		decoded, err := base64.StdEncoding.DecodeString(string(content))
		require.NoError(t, err)
		require.Equal(t, settings.Content, decoded)
	})

	t.Run("a file type with a line break is refused", func(t *testing.T) {
		newFakeFiles(t, map[string]ConnectorFile{"104": {Name: "notes.txt", MimeType: "text/plain\r\nX-Extra: 1", Content: []byte("hello")}})
		g := newFakeGoogle(t)

		_, err := runCatalogOperation(t, conn, "upload-file", map[string]any{"file": "104"})
		require.EqualError(t, err, "bodyTemplate: fileType: a value in a part's header lines cannot hold a line break")
		require.Empty(t, g.sent())
	})

	t.Run("a file over 25 MB", func(t *testing.T) {
		newFakeFiles(t, map[string]ConnectorFile{"102": {Name: "big.bin", Content: make([]byte, connectorFileMax+1)}})
		newFakeGoogle(t)

		_, err := runCatalogOperation(t, conn, "upload-file", map[string]any{"file": "102"})
		require.EqualError(t, err, `"big.bin" is 25.0 MB, and connector operations take files of at most 25 MB`)
	})
}

func TestCatalogOperation_GmailSendEmailWithAttachments(t *testing.T) {
	report := pdfFile("Quarterly report.pdf", 500)
	notes := ConnectorFile{Name: "Zápisnik.txt", Content: []byte("first line\nsecond line")}
	newFakeFiles(t, map[string]ConnectorFile{"101": report, "102": notes})
	g := newFakeGoogle(t).reply(200, `{"id":"msg-1","threadId":"thr-1"}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	_, err := runCatalogOperation(t, conn, "send-email", map[string]any{
		"to":          "ana@example.com",
		"subject":     "Quarterly numbers",
		"body":        "Both attached.",
		"attachments": "101, 102",
	})
	require.NoError(t, err)

	var body struct{ Raw string }
	require.NoError(t, json.Unmarshal([]byte(g.sent()[0].Body), &body))
	raw, err := base64.URLEncoding.DecodeString(body.Raw)
	require.NoError(t, err)

	msg, err := mail.ReadMessage(strings.NewReader(string(raw)))
	require.NoError(t, err)
	require.Equal(t, "1.0", msg.Header.Get("MIME-Version"))
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "multipart/mixed", mediaType)

	type part struct{ contentType, filename, content string }
	var parts []part
	mr := multipart.NewReader(msg.Body, params["boundary"])
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		content, err := io.ReadAll(p)
		require.NoError(t, err)
		if p.Header.Get("Content-Transfer-Encoding") == "base64" {
			content, err = base64.StdEncoding.DecodeString(strings.ReplaceAll(string(content), "\r\n", ""))
			require.NoError(t, err)
		}
		parts = append(parts, part{p.Header.Get("Content-Type"), p.FileName(), string(content)})
	}
	require.Equal(t, []part{
		{"text/plain; charset=UTF-8", "", "Both attached."},
		{`application/pdf; name="Quarterly report.pdf"`, "Quarterly report.pdf", string(report.Content)},
		{"text/plain; charset=utf-8; name*=utf-8''Z%C3%A1pisnik.txt", "Zápisnik.txt", "first line\nsecond line"},
	}, parts)
}

func TestBuildMIMEEmailAttachmentLines(t *testing.T) {
	raw, err := buildMIMEEmail("", "to@example.com", "Files", "", "<p>See <b>both</b>.</p>", nil, pdfFile("a.pdf", 400))
	require.NoError(t, err)
	decoded, err := base64.URLEncoding.DecodeString(raw)
	require.NoError(t, err)

	msg, err := mail.ReadMessage(strings.NewReader(string(decoded)))
	require.NoError(t, err)
	_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	require.NoError(t, err)
	mr := multipart.NewReader(msg.Body, params["boundary"])

	first, err := mr.NextPart()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(first.Header.Get("Content-Type"), "multipart/alternative; boundary="))

	second, err := mr.NextPart()
	require.NoError(t, err)
	content, err := io.ReadAll(second)
	require.NoError(t, err)
	for _, l := range strings.Split(strings.TrimSuffix(string(content), "\r\n"), "\r\n") {
		require.LessOrEqual(t, len(l), 76)
	}
}

// gmailMessageWithAttachments is a message read with format=full: a text
// body, a signature logo shown inline, a PDF fetched by attachment ID inside a
// nested multipart, and a small CSV carried inline in the part.
const gmailMessageWithAttachments = `{"id":"msg-1","payload":{"mimeType":"multipart/mixed","parts":[
	{"mimeType":"multipart/related","parts":[
		{"mimeType":"text/plain","body":{"data":"SGk"}},
		{"mimeType":"image/png","filename":"logo.png","headers":[{"name":"Content-Disposition","value":"inline; filename=\"logo.png\""},{"name":"Content-ID","value":"<logo@x>"}],"body":{"attachmentId":"att-logo","size":120}}]},
	{"mimeType":"multipart/mixed","parts":[
		{"mimeType":"application/pdf","filename":"invoice.pdf","headers":[{"name":"Content-Disposition","value":"attachment; filename=\"invoice.pdf\""}],"body":{"attachmentId":"att-pdf","size":9}}]},
	{"mimeType":"text/csv","filename":"rows.csv","headers":[{"name":"Content-Disposition","value":"attachment"}],"body":{"data":"YSxiCjEsMg","size":7}}]}}`

func TestCatalogOperation_GmailGetEmailListsAttachments(t *testing.T) {
	newFakeGoogle(t).reply(200, gmailMessageWithAttachments)
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "get-email", map[string]any{"messageId": "msg-1"})
	require.NoError(t, err)
	require.Equal(t, []any{
		map[string]any{"name": "invoice.pdf", "mimeType": "application/pdf", "size": int64(9)},
		map[string]any{"name": "rows.csv", "mimeType": "text/csv", "size": int64(7)},
	}, out["attachments"])
}

func TestCatalogOperation_GmailGetAttachment(t *testing.T) {
	conn := loadCatalogConnector(t, "gmail-v1")

	t.Run("by name, fetched by its ID", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		g := newFakeGoogle(t).
			reply(200, gmailMessageWithAttachments).
			reply(200, `{"size":9,"data":"JVBERi0xLjcK_-8"}`)

		out, err := runCatalogOperation(t, conn, "get-attachment-by-filename", map[string]any{"messageId": "msg-1", "filename": "invoice.pdf"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, "https://gmail.googleapis.com/gmail/v1/users/me/messages/msg-1?format=full", sent[0].URL)
		require.Equal(t, "https://gmail.googleapis.com/gmail/v1/users/me/messages/msg-1/attachments/att-pdf", sent[1].URL)
		want := ConnectorFile{Name: "invoice.pdf", MimeType: "application/pdf", Content: []byte("%PDF-1.7\n\xff\xef")}
		require.Equal(t, []ConnectorFile{want}, files.saved)
		require.Equal(t, want, out["file"])
		require.Equal(t, true, out["found"])
	})

	t.Run("an inline image asked for by name", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		newFakeGoogle(t).reply(200, gmailMessageWithAttachments).reply(200, `{"data":"iVBORw"}`)

		_, err := runCatalogOperation(t, conn, "get-attachment-by-filename", map[string]any{"messageId": "msg-1", "filename": "logo.png"})
		require.NoError(t, err)
		require.Len(t, files.saved, 1)
		require.Equal(t, "logo.png", files.saved[0].Name)
	})

	t.Run("a name the email does not have", func(t *testing.T) {
		files := newFakeFiles(t, nil)
		g := newFakeGoogle(t).reply(200, gmailMessageWithAttachments)

		out, err := runCatalogOperation(t, conn, "get-attachment-by-filename", map[string]any{"messageId": "msg-1", "filename": "missing.pdf"})
		require.NoError(t, err)
		require.Len(t, g.sent(), 1)
		require.Empty(t, files.saved)
		require.Nil(t, out["file"])
		require.Equal(t, false, out["found"])
	})
}

func TestCatalogOperation_GmailGetAllAttachments(t *testing.T) {
	files := newFakeFiles(t, nil)
	g := newFakeGoogle(t).
		reply(200, gmailMessageWithAttachments).
		reply(200, `{"size":9,"data":"JVBERi0xLjcK_-8"}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "get-all-attachments", map[string]any{"messageId": "msg-1"})
	require.NoError(t, err)

	require.Len(t, g.sent(), 2)
	want := []ConnectorFile{
		{Name: "invoice.pdf", MimeType: "application/pdf", Content: []byte("%PDF-1.7\n\xff\xef")},
		{Name: "rows.csv", MimeType: "text/csv", Content: []byte("a,b\n1,2")},
	}
	require.Equal(t, want, files.saved)
	require.Equal(t, []any{want[0], want[1]}, out["files"])
	require.Equal(t, int64(2), out["count"])
}

func TestEmailReceivedPayloadListsAttachments(t *testing.T) {
	// The poll decodes items with UseNumber, so sizes arrive as json.Number.
	var message any
	dec := json.NewDecoder(strings.NewReader(gmailMessageWithAttachments))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&message))
	require.Equal(t, []any{
		map[string]any{"name": "invoice.pdf", "mimeType": "application/pdf", "size": int64(9)},
		map[string]any{"name": "rows.csv", "mimeType": "text/csv", "size": int64(7)},
	}, payloadValue(message, []string{"$attachments"}))
}

func TestFileInputsAreTheAttachFilesField(t *testing.T) {
	for _, c := range []struct{ connector, op, input, element string }{
		{"gmail-v1", "send-email", "attachments", "AttachmentUpload"},
		{"gmail-v1", "reply-to-email", "attachments", "AttachmentUpload"},
		{"google-drive-individual-v3", "upload-file", "file", "AttachmentUploadSingle"},
	} {
		conn := loadCatalogConnector(t, c.connector)
		var fn *atypes.ConstructFunction
		for _, op := range conn.Operations {
			if op.Handle == c.op {
				f := operationToFunction(*conn, nil, op)
				fn = &f
			}
		}
		require.NotNil(t, fn, c.op)

		var types []string
		for _, p := range fn.Parameters {
			if p.ArgumentName == c.input {
				types = p.Types
			}
		}
		require.Equal(t, []string{"String", "Attachment", "Array"}, types, c.op)

		var element string
		for _, e := range fn.Segments[0].Sections[0].Elements {
			if e.Input.Argument == c.input {
				element = e.Input.Type
			}
		}
		require.Equal(t, c.element, element, c.op)
	}
}
