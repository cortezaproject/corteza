package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	"github.com/crusttech/human/server/system/types"
)

// The Gmail operations as the app store serves them, run against fake Google:
// Cc and Bcc, replies in the thread, one email read, labels, read, archive,
// delete, and the label picker.

const (
	gmailProfile = `{"emailAddress": "me@example.com", "messagesTotal": 10}`
	gmailAPI     = "https://gmail.googleapis.com/gmail/v1"
)

// gmailOriginal is a message as format=metadata returns it.
func gmailOriginal(headers map[string]string) string {
	type h struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	var list []h
	for _, name := range []string{"From", "Reply-To", "To", "Cc", "Subject", "Message-ID", "References"} {
		if v, ok := headers[name]; ok {
			list = append(list, h{name, v})
		}
	}
	b, _ := json.Marshal(map[string]any{"id": "orig-1", "threadId": "thr-1", "payload": map[string]any{"headers": list}})
	return string(b)
}

// sentMIME decodes the raw message of a send or draft request body.
func sentMIME(t *testing.T, body string) string {
	t.Helper()
	var b struct {
		Raw     string
		Message struct{ Raw string }
	}
	require.NoError(t, json.Unmarshal([]byte(body), &b))
	raw := b.Raw
	if raw == "" {
		raw = b.Message.Raw
	}
	mime, err := base64.URLEncoding.DecodeString(raw)
	require.NoError(t, err)
	return string(mime)
}

// mimeHeaders reads the header block of a message, one value per name.
func mimeHeaders(mime string) map[string]string {
	head, _, _ := strings.Cut(mime, "\r\n\r\n")
	out := map[string]string{}
	for _, line := range strings.Split(head, "\r\n") {
		if name, value, ok := strings.Cut(line, ": "); ok {
			out[name] = value
		}
	}
	return out
}

func TestCatalogOperation_GmailSendEmailCcBcc(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"msg-1","threadId":"thr-1"}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	_, err := runCatalogOperation(t, conn, "send-email", map[string]any{
		"to":      "ana@example.com",
		"cc":      "bo@example.com, Cy <cy@example.com>",
		"bcc":     "audit@example.com",
		"subject": "Quarterly numbers",
		"body":    "Attached below.",
	})
	require.NoError(t, err)

	require.Equal(t,
		"To: ana@example.com\r\nSubject: Quarterly numbers\r\nBcc: audit@example.com\r\nCc: bo@example.com, Cy <cy@example.com>\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n\r\nAttached below.",
		sentMIME(t, g.sent()[0].Body),
		"no From line without a from, and Cc and Bcc as headers")
}

func TestCatalogOperation_GmailSendEmailHeaderValues(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"msg-1"}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	_, err := runCatalogOperation(t, conn, "send-email", map[string]any{
		"to":      "ana@example.com\r\nBcc: spy@example.com",
		"subject": "Poročilo za četrtletje",
		"body":    "Line one\r\nLine two",
	})
	require.NoError(t, err)

	mime := sentMIME(t, g.sent()[0].Body)
	h := mimeHeaders(mime)
	require.Equal(t, "ana@example.com Bcc: spy@example.com", h["To"], "a line break in a value adds no header")
	require.NotContains(t, h, "Bcc")
	require.Equal(t, "=?utf-8?q?Poro=C4=8Dilo_za_=C4=8Detrtletje?=", h["Subject"])
	require.True(t, strings.HasSuffix(mime, "\r\n\r\nLine one\r\nLine two"), "the body keeps its lines")
}

func TestCatalogOperation_GmailCreateDraftCc(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"dr-1","message":{"id":"msg-1","threadId":"thr-1"}}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "create-draft", map[string]any{
		"to": "ana@example.com", "cc": "bo@example.com", "subject": "Newsletter", "body": "Draft",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Equal(t, gmailAPI+"/users/me/drafts", sent[0].URL)
	require.Equal(t, "bo@example.com", mimeHeaders(sentMIME(t, sent[0].Body))["Cc"])
	require.Equal(t, "dr-1", out["draftId"])
	require.Equal(t, "msg-1", out["messageId"])
}

func TestCatalogOperation_GmailReplyToEmail(t *testing.T) {
	original := gmailOriginal(map[string]string{
		"From":       "Ana <ana@example.com>",
		"To":         "me@example.com, bo@example.com",
		"Cc":         "Cy <cy@example.com>, ana@example.com",
		"Subject":    "Quarterly numbers",
		"Message-ID": "<m2@mail.example.com>",
		"References": "<m1@mail.example.com>",
	})

	cases := []struct {
		name     string
		original string
		args     map[string]any
		to, cc   string
		subject  string
	}{
		{
			name:     "to the sender",
			original: original,
			args:     map[string]any{"cc": "dee@example.com"},
			to:       "Ana <ana@example.com>",
			cc:       "dee@example.com",
			subject:  "Re: Quarterly numbers",
		},
		{
			name:     "reply all leaves out me and the To address",
			original: original,
			args:     map[string]any{"replyAll": true, "cc": "dee@example.com"},
			to:       "Ana <ana@example.com>",
			cc:       `dee@example.com, bo@example.com, "Cy" <cy@example.com>`,
			subject:  "Re: Quarterly numbers",
		},
		{
			name: "to Reply-To, no Re: stacked",
			original: gmailOriginal(map[string]string{
				"From": "ana@example.com", "Reply-To": "support@example.com", "To": "me@example.com",
				"Subject": "Re: Quarterly numbers", "Message-ID": "<m2@mail.example.com>", "References": "<m1@mail.example.com>",
			}),
			args:    map[string]any{},
			to:      "support@example.com",
			subject: "Re: Quarterly numbers",
		},
		{
			name: "my own original goes to its To",
			original: gmailOriginal(map[string]string{
				"From": "Me <ME@example.com>", "To": "ana@example.com, me@example.com", "Cc": "bo@example.com",
				"Subject": "Quarterly numbers", "Message-ID": "<m2@mail.example.com>", "References": "<m1@mail.example.com>",
			}),
			args:    map[string]any{"replyAll": true},
			to:      "ana@example.com",
			cc:      "bo@example.com",
			subject: "Re: Quarterly numbers",
		},
		{
			name: "my own original to myself goes back to me",
			original: gmailOriginal(map[string]string{
				"From": "me@example.com", "To": "me@example.com", "Subject": "Note to self", "Message-ID": "<m2@mail.example.com>", "References": "<m1@mail.example.com>",
			}),
			args:    map[string]any{"replyAll": true},
			to:      "me@example.com",
			subject: "Re: Note to self",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newFakeGoogle(t).reply(200, gmailProfile).reply(200, c.original).reply(200, `{"id":"msg-9","threadId":"thr-1"}`)
			conn := loadCatalogConnector(t, "gmail-v1")

			args := map[string]any{"messageId": "orig-1", "body": "Thanks, received."}
			for k, v := range c.args {
				args[k] = v
			}
			out, err := runCatalogOperation(t, conn, "reply-to-email", args)
			require.NoError(t, err)

			sent := g.sent()
			require.Len(t, sent, 3)
			require.Equal(t, gmailAPI+"/users/me/profile", sent[0].URL)
			path, q := sentQuery(t, sent[1])
			require.Equal(t, "/gmail/v1/users/me/messages/orig-1", path)
			require.Equal(t, "metadata", q.Get("format"))
			require.Subset(t, q["metadataHeaders"], []string{"From", "Reply-To", "To", "Cc", "Subject", "Message-ID", "References"})

			require.Equal(t, "POST", sent[2].Method)
			require.Equal(t, gmailAPI+"/users/me/messages/send", sent[2].URL)
			var body struct{ ThreadID string }
			require.NoError(t, json.Unmarshal([]byte(sent[2].Body), &body))
			require.Equal(t, "thr-1", body.ThreadID)

			h := mimeHeaders(sentMIME(t, sent[2].Body))
			require.Equal(t, c.to, h["To"])
			require.Equal(t, c.cc, h["Cc"])
			require.Equal(t, c.subject, h["Subject"])
			require.Equal(t, "<m2@mail.example.com>", h["In-Reply-To"])
			require.Equal(t, "<m1@mail.example.com> <m2@mail.example.com>", h["References"])
			require.NotContains(t, h, "From")

			require.Equal(t, "msg-9", out["messageId"])
			require.Equal(t, "thr-1", out["threadId"])
		})
	}
}

func TestCatalogOperation_GmailCreateDraftReply(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, gmailProfile).
		reply(200, gmailOriginal(map[string]string{"From": "ana@example.com", "To": "me@example.com", "Subject": "Quote", "Message-ID": "<q1@x>"})).
		reply(200, `{"id":"dr-2","message":{"id":"msg-2","threadId":"thr-1"}}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "create-draft-reply", map[string]any{"messageId": "orig-1", "body": "Draft answer"})
	require.NoError(t, err)

	sent := g.sent()
	require.Equal(t, gmailAPI+"/users/me/drafts", sent[2].URL)
	var body struct{ Message struct{ ThreadID string } }
	require.NoError(t, json.Unmarshal([]byte(sent[2].Body), &body))
	require.Equal(t, "thr-1", body.Message.ThreadID)
	h := mimeHeaders(sentMIME(t, sent[2].Body))
	require.Equal(t, "ana@example.com", h["To"])
	require.Equal(t, "Re: Quote", h["Subject"])
	require.Equal(t, "<q1@x>", h["In-Reply-To"])
	require.Equal(t, "<q1@x>", h["References"])
	require.Equal(t, map[string]any{"draftId": "dr-2", "messageId": "msg-2", "threadId": "thr-1"}, out)
}

func TestCatalogOperation_GmailGetEmail(t *testing.T) {
	g := newFakeGoogle(t).reply(200, gmailFullMessage(`{"mimeType": "multipart/mixed", "headers": [
			{"name": "From", "value": "Ana <ana@example.com>"}, {"name": "To", "value": "me@example.com"},
			{"name": "Cc", "value": "bo@example.com"}, {"name": "Subject", "value": "Hello"},
			{"name": "Date", "value": "Thu, 3 Dec 2026 10:00:00 +0100"}, {"name": "Message-Id", "value": "<h1@x>"}],
			"parts": [
				{"mimeType": "text/plain", "filename": "notes.txt", "body": {"size": 5, "data": "bm90ZXM"}},
				{"mimeType": "text/plain", "filename": "", "body": {"attachmentId": "att-1", "size": 9, "data": "YXR0YWNoZWQ"}},
				{"mimeType": "message/rfc822", "parts": [`+gmailPart("text/html", "<p>forwarded</p>")+`]},
				{"mimeType": "multipart/alternative", "parts": [`+gmailPart("text/plain", "Dear Bo,\r\n\r\nInvoice attached. čšž")+`,
					{"mimeType": "multipart/related", "parts": [`+gmailPart("text/html", "<div>Dear Bo,</div><div><br></div><div>Invoice attached. čšž</div>")+`]}]}]}`))
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "get-email", map[string]any{"messageId": "m-1"})
	require.NoError(t, err)

	path, q := sentQuery(t, g.sent()[0])
	require.Equal(t, "/gmail/v1/users/me/messages/m-1", path)
	require.Equal(t, "full", q.Get("format"))

	require.Equal(t, "t-1", out["threadId"])
	require.Equal(t, "Ana <ana@example.com>", out["from"])
	require.Equal(t, "me@example.com", out["to"])
	require.Equal(t, "bo@example.com", out["cc"])
	require.Equal(t, "Hello", out["subject"])
	require.Equal(t, "Thu, 3 Dec 2026 10:00:00 +0100", out["date"])
	require.Equal(t, "<h1@x>", out["internetMessageId"], "the header name matches whatever its case")
	require.Equal(t, "Hello there", out["snippet"])
	require.Equal(t, []any{"INBOX", "UNREAD"}, out["labelIds"])
	require.Equal(t, "Dear Bo,\n\nInvoice attached. čšž", out["bodyText"], "the text part, not the attached notes")
	require.Equal(t, "<div>Dear Bo,</div><div><br></div><div>Invoice attached. čšž</div>", out["bodyHtml"], "the nested HTML part, not the forwarded message's")
}

func TestCatalogOperation_GmailGetEmailSentAsHTMLOnly(t *testing.T) {
	newFakeGoogle(t).reply(200, gmailFullMessage(`{"mimeType": "text/html", "headers": [{"name": "Subject", "value": "News"}],
		"body": {"size": 99, "data": "`+base64.URLEncoding.EncodeToString([]byte("<html><head><style>p{}</style></head><body><h1>News</h1><p>One &amp; two</p><ul><li>first</li><li>second</li></ul></body></html>"))+`"}}`))
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "get-email", map[string]any{"messageId": "m-1"})
	require.NoError(t, err)
	require.Equal(t, "News\n\nOne & two\n\n- first\n- second", out["bodyText"], "the HTML as text, padded base64url decoded")
	require.Contains(t, out["bodyHtml"], "<h1>News</h1>")
}

func TestCatalogOperation_GmailGetEmailSentAsTextOnly(t *testing.T) {
	newFakeGoogle(t).reply(200, gmailFullMessage(`{"mimeType": "text/plain", "headers": [], "body": {"size": 5, "data": "`+base64.RawURLEncoding.EncodeToString([]byte("Hi\xff there"))+`"}}`))
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "get-email", map[string]any{"messageId": "m-1"})
	require.NoError(t, err)
	require.Equal(t, "Hi there", out["bodyText"], "a byte that is not UTF-8 is dropped")
	require.Equal(t, "", out["bodyHtml"])
}

func TestCatalogOperation_GmailSendEmailHTML(t *testing.T) {
	for name, tc := range map[string]struct{ body, wantText string }{
		"text given":         {"Hello team,\nsee below.", "Hello team,\nsee below."},
		"text from the HTML": {"", "Hello team,\nsee below.\n\n- one\n- two"},
	} {
		t.Run(name, func(t *testing.T) {
			html := `<p>Hello <b>team</b>,<br>see below.</p><ul><li>one</li><li>two</li></ul>` + strings.Repeat("<span>long line</span>", 80)
			if tc.body == "" {
				html = `<p>Hello <b>team</b>,<br>see below.</p><ul><li>one</li><li>two</li></ul>`
			}
			g := newFakeGoogle(t).reply(200, `{"id":"msg-1","threadId":"thr-1"}`)
			conn := loadCatalogConnector(t, "gmail-v1")

			_, err := runCatalogOperation(t, conn, "send-email", map[string]any{
				"to": "ana@example.com", "subject": "Plan", "body": tc.body, "htmlBody": html,
			})
			require.NoError(t, err)

			text, gotHTML := readAlternative(t, sentMIME(t, g.sent()[0].Body))
			require.Equal(t, tc.wantText, text)
			require.Equal(t, html, gotHTML)
		})
	}
}

// gmailFullMessage is message m-1 as format=full returns it, with payload as
// its MIME tree.
func gmailFullMessage(payload string) string {
	return `{"id": "m-1", "threadId": "t-1", "labelIds": ["INBOX", "UNREAD"], "snippet": "Hello there", "payload": ` + payload + `}`
}

// gmailPart is a leaf MIME part with its content in base64url, unpadded.
func gmailPart(mimeType, content string) string {
	return `{"mimeType": "` + mimeType + `", "filename": "", "body": {"size": ` + strconv.Itoa(len(content)) +
		`, "data": "` + base64.RawURLEncoding.EncodeToString([]byte(content)) + `"}}`
}

// readAlternative parses a multipart/alternative message into its decoded
// text and HTML parts.
func readAlternative(t *testing.T, raw string) (text, html string) {
	t.Helper()
	msg, err := mail.ReadMessage(strings.NewReader(raw))
	require.NoError(t, err)
	require.Equal(t, "1.0", msg.Header.Get("MIME-Version"))
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "multipart/alternative", mediaType)

	mr := multipart.NewReader(msg.Body, params["boundary"])
	var types []string
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		b, err := io.ReadAll(p) // the reader undoes quoted-printable
		require.NoError(t, err)
		ct := p.Header.Get("Content-Type")
		types = append(types, ct)
		switch ct {
		case "text/plain; charset=UTF-8":
			text = strings.ReplaceAll(string(b), "\r\n", "\n") // text lines end in CRLF on the wire
		case "text/html; charset=UTF-8":
			html = string(b)
		}
	}
	require.Equal(t, []string{"text/plain; charset=UTF-8", "text/html; charset=UTF-8"}, types, "text first, so a client shows the HTML")
	for _, line := range strings.Split(raw, "\r\n") {
		require.LessOrEqual(t, len(line), 998, "no line over the RFC 5322 limit")
	}
	return text, html
}

func TestHTMLToText(t *testing.T) {
	for src, want := range map[string]string{
		"<div>Line one</div><div>Line two</div><div><br></div><div>After a gap</div>": "Line one\nLine two\n\nAfter a gap",
		"Hello <b>World</b>,  <i>again</i>\n and more":                                "Hello World, again and more",
		"<p>A</p><p>B</p>":                             "A\n\nB",
		"a<br>b<br><br><br>c":                          "a\nb\n\nc",
		"<table><tr><td>x</td><td>y</td></tr></table>": "x y",
		"<script>alert(1)</script>Tom &amp; Ana":       "Tom & Ana",
	} {
		require.Equal(t, want, htmlToText(src), src)
	}
}

func TestCatalogOperation_GmailLabelsReadArchiveDelete(t *testing.T) {
	labels, _ := json.Marshal([]atypes.SelectItem{{Value: "Label_7", Label: "Invoices"}})
	discovery := map[string]json.RawMessage{"labels": labels}

	cases := []struct {
		op     string
		args   map[string]any
		method string
		url    string
		body   string
	}{
		{"add-label-to-email", map[string]any{"messageId": "m-1", "labelId": "Label_7"}, "POST", "/users/me/messages/m-1/modify", `{"addLabelIds": ["Label_7"]}`},
		{"add-label-to-email", map[string]any{"messageId": "m-1", "labelId": "invoices"}, "POST", "/users/me/messages/m-1/modify", `{"addLabelIds": ["Label_7"]}`},
		{"add-label-to-email", map[string]any{"messageId": "m-1", "labelId": "Starred"}, "POST", "/users/me/messages/m-1/modify", `{"addLabelIds": ["STARRED"]}`},
		{"remove-label-from-email", map[string]any{"messageId": "m-1", "labelId": "Label_7"}, "POST", "/users/me/messages/m-1/modify", `{"removeLabelIds": ["Label_7"]}`},
		{"remove-label-from-conversation", map[string]any{"threadId": "t-1", "labelId": "Invoices"}, "POST", "/users/me/threads/t-1/modify", `{"removeLabelIds": ["Label_7"]}`},
		{"mark-email-as-read", map[string]any{"messageId": "m-1"}, "POST", "/users/me/messages/m-1/modify", `{"removeLabelIds": ["UNREAD"]}`},
		{"archive-email", map[string]any{"messageId": "m-1"}, "POST", "/users/me/messages/m-1/modify", `{"removeLabelIds": ["INBOX"]}`},
		{"delete-email", map[string]any{"messageId": "m-1"}, "POST", "/users/me/messages/m-1/trash", `{}`},
		{"delete-email-permanently", map[string]any{"messageId": "m-1"}, "DELETE", "/users/me/messages/m-1", ``},
		{"create-label", map[string]any{"name": "Clients/Acme"}, "POST", "/users/me/labels", `{"name": "Clients/Acme"}`},
	}
	for _, c := range cases {
		t.Run(c.op+" "+c.url, func(t *testing.T) {
			g := newFakeGoogle(t).reply(200, `{"id": "x-1", "name": "Clients/Acme", "labelIds": ["Label_7"]}`)
			conn := loadCatalogConnector(t, "gmail-v1")

			_, err := runCatalogOperationWith(t, conn, c.op, c.args, discovery)
			require.NoError(t, err)

			sent := g.sent()
			require.Len(t, sent, 1)
			require.Equal(t, c.method, sent[0].Method)
			require.Equal(t, gmailAPI+c.url, sent[0].URL)
			if c.body == "" {
				require.Empty(t, sent[0].Body)
			} else {
				require.JSONEq(t, c.body, sent[0].Body)
			}
		})
	}
}

func TestCatalogOperation_GmailDeletePermanentlyTakesNoContent(t *testing.T) {
	newFakeGoogle(t).replyAs(204, "text/plain", "")
	conn := loadCatalogConnector(t, "gmail-v1")

	_, err := runCatalogOperation(t, conn, "delete-email-permanently", map[string]any{"messageId": "m-1"})
	require.NoError(t, err)
}

func TestGmailDiscovery_ListsOwnLabelsThenSystemOnes(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"labels": [
		{"id": "INBOX", "name": "INBOX", "type": "system"}, {"id": "SENT", "name": "SENT", "type": "system"},
		{"id": "Label_2", "name": "waiting on reply", "type": "user"}, {"id": "UNREAD", "name": "UNREAD", "type": "system"},
		{"id": "Label_1", "name": "Clients", "type": "user"}, {"id": "CATEGORY_UPDATES", "name": "CATEGORY_UPDATES", "type": "system"}]}`)
	fakeSignIn(t, 9005)

	labels, err := listGmailLabels(context.Background(), google.NewWrapper(gmailAPI, 9005))
	require.NoError(t, err)
	require.Equal(t, []atypes.SelectItem{
		{Value: "Label_1", Label: "Clients"},
		{Value: "Label_2", Label: "waiting on reply"},
		{Value: "INBOX", Label: "Inbox"},
		{Value: "UNREAD", Label: "Unread"},
		{Value: "CATEGORY_UPDATES", Label: "Category: Updates"},
	}, labels)
	require.Equal(t, gmailAPI+"/users/me/labels", g.sent()[0].URL)
}

func TestGmailOperationForm_PicksALabel(t *testing.T) {
	conn := loadCatalogConnector(t, "gmail-v1")
	var op types.ConnectionOperation
	for _, o := range conn.Operations {
		if o.Handle == "add-label-to-email" {
			op = o
		}
	}
	labels, _ := json.Marshal([]atypes.SelectItem{{Value: "Label_1", Label: "Clients"}, {Value: "INBOX", Label: "Inbox"}})
	cc := types.ConfiguredConnection{ID: 9006, ConnectionID: conn.ID, Name: "Test account", Connection: *conn}
	cc.Config.Discovery = map[string]json.RawMessage{"labels": labels}

	fn := operationToFunction(*conn, []types.ConfiguredConnection{cc}, op)

	var found bool
	for _, el := range fn.Segments[0].Sections[0].Elements {
		if el.Input.Argument == "labelId" {
			found = true
			require.Equal(t, "Select", el.Input.Type)
			require.Equal(t, "Label", el.Input.Label)
			require.Equal(t, []atypes.SelectItem{{Value: "Label_1", Label: "Clients"}, {Value: "INBOX", Label: "Inbox"}}, el.Input.Options)
		}
	}
	require.True(t, found, "the form has a label field")
}

func TestGmailPoll_EmailReceivedCarriesRecipientsDateMessageIDAndBody(t *testing.T) {
	conn := loadCatalogConnector(t, "gmail-v1")
	wh := catalogTrigger(t, conn, "emailReceived")

	g := newFakeGoogle(t).
		reply(200, `{"history": [{"id": "101", "messagesAdded": [{"message": {"id": "m-1", "threadId": "t-1", "labelIds": ["INBOX", "UNREAD"]}}]}], "historyId": "102"}`).
		reply(200, gmailFullMessage(`{"mimeType": "multipart/alternative", "headers": [
			{"name": "From", "value": "Ana <ana@example.com>"}, {"name": "To", "value": "me@example.com"},
			{"name": "Cc", "value": "bo@example.com"}, {"name": "Subject", "value": "Hello"},
			{"name": "Date", "value": "Thu, 3 Dec 2026 10:00:00 +0100"}, {"name": "Message-ID", "value": "<h1@x>"}],
			"parts": [`+gmailPart("text/plain", "Hello Bo,\r\nthe full text.")+`, `+gmailPart("text/html", "<p>Hello Bo,<br>the <b>full</b> text.</p>")+`]}`))
	fakeSignIn(t, 9001)

	fire, next, err := pollCursorPass(context.Background(), google.NewWrapper(conn.Service.BaseURL.Value, 9001), wh.Poll, nil, pollState{cursor: "100"})
	require.NoError(t, err)
	require.Len(t, fire, 1)
	require.Equal(t, "102", next.cursor)

	path, q := sentQuery(t, g.sent()[1])
	require.Equal(t, "/gmail/v1/users/me/messages/m-1", path)
	require.Equal(t, "full", q.Get("format"), "each new message is read with its body")

	vars := pollItemVars(fire[0], 9001, wh.Payload)
	require.Equal(t, "m-1", vars["messageId"])
	require.Equal(t, "t-1", vars["threadId"])
	require.Equal(t, "Ana <ana@example.com>", vars["from"])
	require.Equal(t, "me@example.com", vars["to"])
	require.Equal(t, "bo@example.com", vars["cc"])
	require.Equal(t, "Thu, 3 Dec 2026 10:00:00 +0100", vars["date"])
	require.Equal(t, "<h1@x>", vars["internetMessageId"])
	require.Equal(t, "Hello Bo,\nthe full text.", vars["bodyText"])
	require.Equal(t, "<p>Hello Bo,<br>the <b>full</b> text.</p>", vars["bodyHtml"])
}
