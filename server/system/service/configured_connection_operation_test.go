package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// The harness for connector operations: a connector as the app store serves
// it (testdata/connectors/<handle>.json, refreshed by `dev/agent/connector.sh
// snapshot`), run through operationToFunction and the Google wrapper against
// fakeGoogle, which records every request at the URL it was addressed to.

type (
	// fakeGoogle stands in for Google's APIs. Each request takes the next
	// queued reply; one with no reply left fails the test.
	fakeGoogle struct {
		t        *testing.T
		mux      sync.Mutex
		requests []fakeRequest
		replies  []fakeReply
	}

	fakeRequest struct {
		Method string
		URL    string
		Header http.Header
		Body   string
	}

	fakeReply struct {
		Status      int
		ContentType string
		Body        string
		Date        string
	}

	// fakeGoogleTransport records a request, then sends it to the fake server.
	fakeGoogleTransport struct {
		fake   *fakeGoogle
		target *url.URL
		next   http.RoundTripper
	}
)

// newFakeGoogle starts the fake and routes every Google wrapper, and the token
// requests of every credential registry made after it, through it for the
// rest of the test.
func newFakeGoogle(t *testing.T) *fakeGoogle {
	t.Helper()

	f := &fakeGoogle{t: t}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)

	target, err := url.Parse(srv.URL)
	require.NoError(t, err)

	prev, prevTokens := google.Transport, cred_registry.Transport
	google.Transport = &fakeGoogleTransport{fake: f, target: target, next: srv.Client().Transport}
	cred_registry.Transport = google.Transport
	t.Cleanup(func() { google.Transport, cred_registry.Transport = prev, prevTokens })

	return f
}

// reply queues a JSON answer to the next request.
func (f *fakeGoogle) reply(status int, body string) *fakeGoogle {
	return f.replyAs(status, "application/json; charset=UTF-8", body)
}

// replyAs queues an answer of the given content type to the next request.
func (f *fakeGoogle) replyAs(status int, contentType, body string) *fakeGoogle {
	f.mux.Lock()
	defer f.mux.Unlock()
	f.replies = append(f.replies, fakeReply{Status: status, ContentType: contentType, Body: body})
	return f
}

// dated sets the Date header of the last queued reply (an HTTP date).
func (f *fakeGoogle) dated(date string) *fakeGoogle {
	f.mux.Lock()
	defer f.mux.Unlock()
	f.replies[len(f.replies)-1].Date = date
	return f
}

// sent is every request received, in order.
func (f *fakeGoogle) sent() []fakeRequest {
	f.mux.Lock()
	defer f.mux.Unlock()
	return append([]fakeRequest(nil), f.requests...)
}

func (f *fakeGoogle) serve(w http.ResponseWriter, r *http.Request) {
	f.mux.Lock()
	defer f.mux.Unlock()

	if len(f.replies) == 0 {
		f.t.Errorf("fake Google got a request with no reply queued: %s %s", r.Method, r.Header.Get("X-Fake-Google-URL"))
		w.WriteHeader(http.StatusTeapot)
		return
	}

	rep := f.replies[0]
	f.replies = f.replies[1:]
	w.Header().Set("Content-Type", rep.ContentType)
	if rep.Date != "" {
		w.Header().Set("Date", rep.Date)
	}
	w.WriteHeader(rep.Status)
	_, _ = io.WriteString(w, rep.Body)
}

func (rt *fakeGoogleTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		var err error
		if body, err = io.ReadAll(req.Body); err != nil {
			return nil, err
		}
		_ = req.Body.Close()
	}

	rt.fake.mux.Lock()
	rt.fake.requests = append(rt.fake.requests, fakeRequest{
		Method: req.Method,
		URL:    req.URL.String(),
		Header: req.Header.Clone(),
		Body:   string(body),
	})
	rt.fake.mux.Unlock()

	out := req.Clone(req.Context())
	out.Header.Set("X-Fake-Google-URL", req.URL.String())
	out.URL.Scheme = rt.target.Scheme
	out.URL.Host = rt.target.Host
	out.Host = rt.target.Host
	out.Body = io.NopCloser(bytes.NewReader(body))
	out.ContentLength = int64(len(body))
	return rt.next.RoundTrip(out)
}

// loadCatalogConnector reads a connector snapshot and converts it the way an
// install does.
func loadCatalogConnector(t *testing.T, handle string) *types.Connection {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("testdata", "connectors", handle+".json"))
	require.NoError(t, err)

	var cat appstore.Connection
	require.NoError(t, json.Unmarshal(raw, &cat))

	conn := catalogConnectionToLocal(&cat)
	require.NotZero(t, conn.ID)
	return conn
}

// runCatalogOperation runs operation opHandle of conn as a workflow step does,
// on a configured connection signed in with delegated OAuth.
func runCatalogOperation(t *testing.T, conn *types.Connection, opHandle string, args map[string]any) (map[string]any, error) {
	t.Helper()
	return runCatalogOperationWith(t, conn, opHandle, args, nil)
}

// runCatalogOperationWith runs operation opHandle like runCatalogOperation, on
// a configured connection whose discovery holds the given resources.
func runCatalogOperationWith(t *testing.T, conn *types.Connection, opHandle string, args map[string]any, discovery map[string]json.RawMessage) (map[string]any, error) {
	t.Helper()
	out, err := runCatalogOperationVars(t, conn, catalogOperation(t, conn, opHandle), args, discovery)
	return out.Dict(), err
}

// runCatalogOperationTyped runs op like runCatalogOperation and returns its
// outputs with their expression types.
func runCatalogOperationTyped(t *testing.T, conn *types.Connection, op types.ConnectionOperation, args map[string]any) *expr.Vars {
	t.Helper()
	out, err := runCatalogOperationVars(t, conn, op, args, nil)
	require.NoError(t, err)
	return out
}

// catalogOperation is connector conn's operation opHandle.
func catalogOperation(t *testing.T, conn *types.Connection, opHandle string) types.ConnectionOperation {
	t.Helper()
	for _, op := range conn.Operations {
		if op.Handle == opHandle {
			return op
		}
	}
	t.Fatalf("connector %s has no operation %s", conn.Handle, opHandle)
	return types.ConnectionOperation{}
}

func runCatalogOperationVars(t *testing.T, conn *types.Connection, op types.ConnectionOperation, args map[string]any, discovery map[string]json.RawMessage) (*expr.Vars, error) {
	t.Helper()

	cc := types.ConfiguredConnection{
		ID:           9001,
		ConnectionID: conn.ID,
		Name:         "Test account",
		Status:       "active",
		Connection:   *conn,
		Config:       types.ConfiguredConnectionConfig{AuthMethod: "oauth2_authorization_code", Discovery: discovery},
	}

	fakeSignIn(t, cc.ID)
	storeConnections(t, cc)

	fn := operationToFunction(*conn, []types.ConfiguredConnection{cc}, op)

	in := map[string]any{"configurationID": cc.ID}
	for k, v := range args {
		in[k] = v
	}
	vars, err := expr.NewVars(in)
	require.NoError(t, err)

	return fn.Handler(context.Background(), vars)
}

// fakeSignIn gives configured connection ccID a bearer token for the rest of
// the test.
func fakeSignIn(t *testing.T, ccID uint64) {
	t.Helper()
	newTestRegistry(t)
	require.NoError(t, cred_registry.Default().Store(cred_registry.NewBearerCredential(ccID, "test-token"), nil))
}

// storeConnections makes a store holding configured connections ccs the
// default for the rest of the test. A row keeps no connector ID: a catalog
// snapshot's does not fit the store, and the step reads the row only for
// whether it is still there and active.
func storeConnections(t *testing.T, ccs ...types.ConfiguredConnection) {
	t.Helper()

	ctx := context.Background()
	s, closeStore, err := sqlite.ConnectScratch(ctx, fmt.Sprintf("connections-%d", nextID()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = closeStore() })
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	for _, cc := range ccs {
		cc.ConnectionID = 0
		require.NoError(t, store.CreateConfiguredConnection(ctx, s, &cc))
	}

	prev := DefaultStore
	DefaultStore = s
	t.Cleanup(func() { DefaultStore = prev })
}

// newTestRegistry makes an empty credential registry the default for the rest
// of the test.
func newTestRegistry(t *testing.T) {
	t.Helper()

	if DefaultLogger == nil {
		DefaultLogger = zap.NewNop()
		t.Cleanup(func() { DefaultLogger = nil })
	}

	reg, err := cred_registry.New(nil, zap.NewNop())
	require.NoError(t, err)
	cred_registry.SetDefault(reg)
	t.Cleanup(func() { _ = reg.Close(); cred_registry.SetDefault(nil) })
}

// serviceAccountConnection is a configured connection of conn signed in by
// the service account email, with a fresh key, and the given params.
func serviceAccountConnection(t *testing.T, conn *types.Connection, method, email string, params map[string]string) types.ConfiguredConnection {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	keyFile, err := json.Marshal(map[string]string{
		"client_email": email,
		"private_key":  string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	})
	require.NoError(t, err)

	signIn := []string{"service", "auth"}
	cc := types.ConfiguredConnection{
		ID:           9002,
		ConnectionID: conn.ID,
		Name:         "Service account",
		Status:       "active",
		Connection:   *conn,
		Config: types.ConfiguredConnectionConfig{
			AuthMethod: method,
			Params:     []types.ConfiguredConnectionParam{{Scope: signIn, Name: "serviceAccountJSON", Value: string(keyFile)}},
		},
	}
	for name, value := range params {
		cc.Config.Params = append(cc.Config.Params, types.ConfiguredConnectionParam{Scope: signIn, Name: name, Value: value})
	}
	return cc
}

// jwtClaims reads the claims of the JWT assertion in a token request's form
// body, without checking its signature.
func jwtClaims(t *testing.T, body string) map[string]any {
	t.Helper()

	form, err := url.ParseQuery(body)
	require.NoError(t, err)
	require.Equal(t, "urn:ietf:params:oauth:grant-type:jwt-bearer", form.Get("grant_type"))

	parts := strings.Split(form.Get("assertion"), ".")
	require.Len(t, parts, 3)
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err)

	var claims map[string]any
	require.NoError(t, json.Unmarshal(raw, &claims))
	return claims
}

func TestCatalogOperation_GmailSendEmail(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"msg-1","threadId":"thr-1","labelIds":["SENT"]}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "send-email", map[string]any{
		"from":    "me@example.com",
		"to":      "ana@example.com",
		"subject": "Quarterly numbers",
		"body":    "Attached below.",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, "https://gmail.googleapis.com/gmail/v1/users/me/messages/send", sent[0].URL)
	require.Equal(t, "Bearer test-token", sent[0].Header.Get("Authorization"))

	var body struct{ Raw string }
	require.NoError(t, json.Unmarshal([]byte(sent[0].Body), &body))
	mime, err := base64.URLEncoding.DecodeString(body.Raw)
	require.NoError(t, err)
	require.Equal(t,
		"From: me@example.com\r\nTo: ana@example.com\r\nSubject: Quarterly numbers\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nAttached below.",
		string(mime))

	require.Equal(t, "msg-1", out["messageId"])
}

func TestCatalogOperation_GmailServiceAccountActsAsSubject(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"access_token":"sa-token","token_type":"Bearer","expires_in":3600}`).
		reply(200, `{"id":"msg-1","threadId":"thr-1","labelIds":["SENT"]}`)
	conn := loadCatalogConnector(t, "gmail-v1")
	cc := serviceAccountConnection(t, conn, "google_service_account", "robot@acme.iam.gserviceaccount.com",
		map[string]string{"subject": "ana@acme.example"})
	newTestRegistry(t)
	storeConnections(t, cc)

	fn := operationToFunction(*conn, []types.ConfiguredConnection{cc}, catalogOperation(t, conn, "send-email"))
	in, err := expr.NewVars(map[string]any{
		"configurationID": cc.ID,
		"to":              "bob@example.com",
		"subject":         "Hello",
		"body":            "Hi.",
	})
	require.NoError(t, err)
	_, err = fn.Handler(context.Background(), in)
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 2)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, "https://oauth2.googleapis.com/token", sent[0].URL)
	claims := jwtClaims(t, sent[0].Body)
	require.Equal(t, "ana@acme.example", claims["sub"])
	require.Equal(t, "robot@acme.iam.gserviceaccount.com", claims["iss"])
	require.Equal(t, "https://mail.google.com/", claims["scope"])

	require.Equal(t, "https://gmail.googleapis.com/gmail/v1/users/me/messages/send", sent[1].URL)
	require.Equal(t, "Bearer sa-token", sent[1].Header.Get("Authorization"))
}

// runGmailAsServiceAccount runs Gmail operation opHandle as a workflow step
// does, on a service-account connection acting as boss@acme.example whose
// mailbox setting is ana@acme.example, and returns the requests it sent.
func runGmailAsServiceAccount(t *testing.T, g *fakeGoogle, conn *types.Connection, op types.ConnectionOperation, args map[string]any) []fakeRequest {
	t.Helper()

	cc := serviceAccountConnection(t, conn, "google_service_account", "robot@acme.iam.gserviceaccount.com",
		map[string]string{"subject": "boss@acme.example"})
	cc.Config.Params = append(cc.Config.Params, types.ConfiguredConnectionParam{Scope: []string{"service"}, Name: "mailbox", Value: "ana@acme.example"})
	newTestRegistry(t)
	storeConnections(t, cc)

	vars := map[string]any{"configurationID": cc.ID}
	for k, v := range args {
		vars[k] = v
	}
	in, err := expr.NewVars(vars)
	require.NoError(t, err)
	_, err = operationToFunction(*conn, []types.ConfiguredConnection{cc}, op).Handler(context.Background(), in)
	require.NoError(t, err)
	return g.sent()
}

func TestCatalogOperation_GmailServiceAccountUserIsNoSubject(t *testing.T) {
	var (
		token    = `{"access_token":"sa-token","token_type":"Bearer","expires_in":3600}`
		original = gmailOriginal(map[string]string{"From": "ana@example.com", "To": "me@example.com", "Subject": "Quote", "Message-ID": "<q1@x>"})
		draft    = `{"id":"dr-1","message":{"id":"msg-1","threadId":"thr-1"}}`
		message  = `{"id":"msg-1","threadId":"thr-1"}`
	)
	cases := []struct {
		op      string
		args    map[string]any
		replies []string
		subject string
	}{
		{"create-draft", map[string]any{"to": "bob@example.com", "body": "Hi."}, []string{token, draft}, ""},
		{"create-draft-reply", map[string]any{"messageId": "orig-1", "body": "Hi."}, []string{token, gmailProfile, original, draft}, "Re: Quote"},
		{"reply-to-email", map[string]any{"messageId": "orig-1", "body": "Hi."}, []string{token, gmailProfile, original, message}, "Re: Quote"},
		{"create-draft-reply", map[string]any{"messageId": "orig-1", "subject": "Our quote", "body": "Hi."}, []string{token, gmailProfile, original, draft}, "Our quote"},
	}
	for _, c := range cases {
		t.Run(c.op+" "+c.subject, func(t *testing.T) {
			g := newFakeGoogle(t)
			for _, r := range c.replies {
				g.reply(200, r)
			}
			conn := loadCatalogConnector(t, "gmail-v1")

			sent := runGmailAsServiceAccount(t, g, conn, catalogOperation(t, conn, c.op), c.args)
			require.Len(t, sent, len(c.replies))
			require.Equal(t, "boss@acme.example", jwtClaims(t, sent[0].Body)["sub"])
			mime := sentMIME(t, sent[len(sent)-1].Body)
			require.Equal(t, c.subject, mimeHeaders(mime)["Subject"])
			require.NotContains(t, mime, "boss@acme.example")
		})
	}
}

func TestCatalogOperation_ConnectionSettingFillsAPath(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"access_token":"sa-token","token_type":"Bearer","expires_in":3600}`).
		reply(204, "")
	conn := loadCatalogConnector(t, "gmail-v1")
	conn.Service.Params = append(conn.Service.Params, types.ConnectionPlaceholder{Name: "mailbox"})
	op := catalogOperation(t, conn, "delete-email-permanently")
	op.Steps[0].HTTP.Path.Value = "users/{{mailbox}}/messages/{{messageId}}"

	sent := runGmailAsServiceAccount(t, g, conn, op, map[string]any{"messageId": "msg-1"})
	require.Len(t, sent, 2)
	require.Equal(t, "DELETE", sent[1].Method)
	require.Equal(t, gmailAPI+"/users/ana@acme.example/messages/msg-1", sent[1].URL)
}

func TestEnsureCredential_CalendarServiceAccountActsAsSubject(t *testing.T) {
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")
	cc := serviceAccountConnection(t, conn, "oauth2_client_credentials", "robot@acme.iam.gserviceaccount.com",
		map[string]string{"subject": "ana@acme.example"})
	newTestRegistry(t)

	require.NoError(t, ensureCredential(context.Background(), nil, &cc, conn))
	cred, err := cred_registry.Default().Get(cc.ID)
	require.NoError(t, err)
	sa, ok := cred.(*cred_registry.GoogleServiceAccountCredential)
	require.True(t, ok, "a %T", cred)
	require.Equal(t, "ana@acme.example", sa.Subject)
}

func TestCatalogOperation_CalendarCreateDetailedEvent(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"evt-1","htmlLink":"https://www.google.com/calendar/event?eid=evt-1"}`)
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")

	out, err := runCatalogOperation(t, conn, "create-detailed-event", map[string]any{
		"calendarId": "primary",
		"summary":    "Planning",
		"startTime":  "2026-12-03T09:00:00Z",
		"endTime":    "2026-12-03T10:00:00Z",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, "https://www.googleapis.com/calendar/v3/calendars/primary/events", sent[0].URL)

	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(sent[0].Body), &body), sent[0].Body)
	require.Equal(t, "Planning", body["summary"])
	require.Equal(t, map[string]any{"dateTime": "2026-12-03T09:00:00Z", "timeZone": "UTC"}, body["start"])
	require.Equal(t, map[string]any{"dateTime": "2026-12-03T10:00:00Z", "timeZone": "UTC"}, body["end"])

	require.Equal(t, "evt-1", out["eventId"])
	require.Equal(t, "https://www.google.com/calendar/event?eid=evt-1", out["eventLink"])
}

func TestCatalogOperation_CalendarFindEvents(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"kind":"calendar#events","items":[`+
		`{"id":"evt-1_20261207T080000Z","summary":"Board review","start":{"dateTime":"2026-12-07T09:00:00+01:00"}},`+
		`{"id":"evt-2","summary":"Board review follow-up","start":{"dateTime":"2026-12-08T09:00:00+01:00"}}]}`)
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")

	out, err := runCatalogOperation(t, conn, "find-events", map[string]any{
		"calendarId": "primary",
		"query":      "Board review",
		"timeMin":    "2026-12-07T00:00:00",
		"timeMax":    "2026-12-14T00:00:00Z",
		"timeZone":   "Europe/Ljubljana",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "GET", sent[0].Method)
	u, err := url.Parse(sent[0].URL)
	require.NoError(t, err)
	require.Equal(t, "https://www.googleapis.com/calendar/v3/calendars/primary/events", u.Scheme+"://"+u.Host+u.Path)
	require.Equal(t, url.Values{
		"q":            {"Board review"},
		"timeMin":      {"2026-12-07T00:00:00+01:00"},
		"timeMax":      {"2026-12-14T00:00:00Z"},
		"timeZone":     {"Europe/Ljubljana"},
		"maxResults":   {"10"},
		"singleEvents": {"true"},
		"orderBy":      {"startTime"},
	}, u.Query())

	require.Len(t, out["events"], 2)
	require.Equal(t, "evt-1_20261207T080000Z", out["firstEventId"])
}

func TestCatalogOperation_CalendarFindEventsLeavesOutEmptyInputs(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"kind":"calendar#events","items":[]}`)
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")

	out, err := runCatalogOperation(t, conn, "find-events", map[string]any{
		"calendarId": "team@group.calendar.google.com",
		"query":      "",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	u, err := url.Parse(sent[0].URL)
	require.NoError(t, err)
	require.Equal(t, "/calendar/v3/calendars/team@group.calendar.google.com/events", u.Path)
	require.Equal(t, url.Values{
		"timeZone":     {"UTC"},
		"maxResults":   {"10"},
		"singleEvents": {"true"},
		"orderBy":      {"startTime"},
	}, u.Query())

	require.Empty(t, out["events"])
	require.Nil(t, out["firstEventId"])
}

func TestCatalogOperation_CalendarFindEventsRefusesBadTimes(t *testing.T) {
	newFakeGoogle(t)
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")

	_, err := runCatalogOperation(t, conn, "find-events", map[string]any{"calendarId": "primary", "timeMin": "next week"})
	require.ErrorContains(t, err, `timeMin "next week" is not a date and time`)

	_, err = runCatalogOperation(t, conn, "find-events", map[string]any{
		"calendarId": "primary",
		"timeMax":    "2026-12-14T00:00",
		"timeZone":   "Mars/Olympus",
	})
	require.ErrorContains(t, err, `timeZone "Mars/Olympus" is not a time zone`)
}

func TestCatalogOperation_CalendarGetEvent(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"kind":"calendar#event","id":"evt-1","status":"confirmed",`+
		`"htmlLink":"https://www.google.com/calendar/event?eid=evt-1","summary":"Offsite","location":"Bled",`+
		`"start":{"date":"2026-12-10"},"end":{"date":"2026-12-11"},"organizer":{"email":"me@example.com"},`+
		`"attendees":[{"email":"ana@example.com","responseStatus":"accepted"}]}`)
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")

	out, err := runCatalogOperation(t, conn, "get-event", map[string]any{"calendarId": "primary", "eventId": "evt-1"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "GET", sent[0].Method)
	require.Equal(t, "https://www.googleapis.com/calendar/v3/calendars/primary/events/evt-1", sent[0].URL)

	require.Equal(t, "evt-1", out["eventId"])
	require.Equal(t, "Offsite", out["summary"])
	require.Equal(t, "Bled", out["location"])
	require.Equal(t, "2026-12-10", out["startDate"])
	require.Nil(t, out["startDateTime"])
	require.Equal(t, "me@example.com", out["organizerEmail"])
	require.Len(t, out["attendees"], 1)
}

func TestCatalogOperation_CalendarDeleteEvent(t *testing.T) {
	g := newFakeGoogle(t).reply(204, ``)
	conn := loadCatalogConnector(t, "google-calendar-individual-v3")

	out, err := runCatalogOperation(t, conn, "delete-event", map[string]any{"calendarId": "primary", "eventId": "evt-1"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "DELETE", sent[0].Method)
	require.Equal(t, "https://www.googleapis.com/calendar/v3/calendars/primary/events/evt-1", sent[0].URL)
	require.Empty(t, out)
}

func TestCatalogOperation_DriveRemoveFilePermission(t *testing.T) {
	g := newFakeGoogle(t).reply(204, ``)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	_, err := runCatalogOperation(t, conn, "remove-file-permission", map[string]any{
		"fileId":       "file-1",
		"permissionId": "perm-1",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "DELETE", sent[0].Method)
	require.Equal(t, "https://www.googleapis.com/drive/v3/files/file-1/permissions/perm-1", sent[0].URL)
	require.Empty(t, sent[0].Body)
}

func TestCatalogOperation_TasksGetTasksByList(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"kind":"tasks#tasks","items":[{"id":"t-1","title":"Buy milk"}]}`)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "get-tasks-by-list", map[string]any{"taskListId": "@default"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "GET", sent[0].Method)
	require.Equal(t, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks?maxResults=100&showCompleted=false&showHidden=false", sent[0].URL)
	require.Equal(t, []string{"application/json"}, sent[0].Header.Values("Content-Type"))
	require.Len(t, out["tasks"], 1)
}

func TestCatalogOperation_TasksCreateTask(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"t-1","title":"Buy milk","status":"needsAction"}`)
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	out, err := runCatalogOperation(t, conn, "create-task", map[string]any{"taskListId": "@default", "title": "Buy milk"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks", sent[0].URL)
	require.JSONEq(t, `{"title":"Buy milk"}`, sent[0].Body)
	require.Equal(t, "t-1", out["taskId"])
}

func TestCatalogOperation_TasksFindTask(t *testing.T) {
	list := `{"items":[
		{"id":"t-1","title":"Call Ana","status":"needsAction"},
		{"id":"t-2","title":"Buy milk","notes":"two litres","status":"completed","due":"2026-12-03T00:00:00.000Z"}]}`
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	t.Run("a title in the list", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, list)
		out, err := runCatalogOperation(t, conn, "find-task", map[string]any{"tasklist": "@default", "title": "buy MILK"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		require.Equal(t, "GET", sent[0].Method)
		require.Equal(t, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks?maxResults=100&showCompleted=true", sent[0].URL)

		require.Equal(t, "t-2", out["taskId"])
		require.Equal(t, "Buy milk", out["title"])
		require.Equal(t, "two litres", out["notes"])
		require.Equal(t, "completed", out["status"])
		require.Equal(t, "2026-12-03T00:00:00.000Z", out["due"])
	})

	t.Run("a title not in the list", func(t *testing.T) {
		newFakeGoogle(t).reply(200, list)
		out, err := runCatalogOperation(t, conn, "find-task", map[string]any{"tasklist": "@default", "title": "Walk the dog"})
		require.NoError(t, err)
		require.Nil(t, out["taskId"])
	})
}

func TestCatalogOperation_TasksFindOrCreateTask(t *testing.T) {
	list := `{"items":[
		{"id":"t-1","title":"Call Ana","status":"needsAction"},
		{"id":"t-2","title":"Buy milk","notes":"two litres","status":"needsAction","due":"2026-12-03T00:00:00.000Z"}]}`
	const listURL = "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks?maxResults=100&showCompleted=false"
	conn := loadCatalogConnector(t, "google-tasks-individual-v1")

	t.Run("an open task has the title", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, list).
			reply(200, `{"id":"t-2","title":"Buy milk","notes":"two litres","status":"needsAction","due":"2026-12-03T00:00:00.000Z"}`)
		out, err := runCatalogOperation(t, conn, "find-or-create-task", map[string]any{"taskListId": "@default", "title": "buy MILK", "notes": "unused"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, "GET", sent[0].Method)
		require.Equal(t, listURL, sent[0].URL)
		require.Equal(t, "GET", sent[1].Method)
		require.Equal(t, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks/t-2", sent[1].URL)

		require.Equal(t, true, out["found"])
		require.Equal(t, "t-2", out["taskId"])
		require.Equal(t, "Buy milk", out["title"])
		require.Equal(t, "two litres", out["notes"])
		require.Equal(t, "needsAction", out["status"])
		require.Equal(t, "2026-12-03T00:00:00.000Z", out["due"])
	})

	t.Run("no open task has the title", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, list).
			reply(200, `{"id":"t-3","title":"Walk the dog","status":"needsAction"}`).
			reply(200, `{"id":"t-3","title":"Walk the dog","notes":"after lunch","status":"needsAction"}`)
		out, err := runCatalogOperation(t, conn, "find-or-create-task", map[string]any{"taskListId": "@default", "title": "Walk the dog", "notes": "after lunch"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 3)
		require.Equal(t, listURL, sent[0].URL)
		require.Equal(t, "POST", sent[1].Method)
		require.Equal(t, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks", sent[1].URL)
		require.JSONEq(t, `{"title":"Walk the dog","notes":"after lunch"}`, sent[1].Body)
		require.Equal(t, "GET", sent[2].Method)
		require.Equal(t, "https://tasks.googleapis.com/tasks/v1/lists/@default/tasks/t-3", sent[2].URL)

		require.Equal(t, false, out["found"])
		require.Equal(t, "t-3", out["taskId"])
		require.Equal(t, "after lunch", out["notes"])
	})
}

func TestCatalogOperation_GmailFindOrSendEmail(t *testing.T) {
	const query = "in:sent to:ana@example.com subject:launch"
	listURL := "https://gmail.googleapis.com/gmail/v1/users/me/messages?maxResults=1&q=" + url.QueryEscape(query)
	args := map[string]any{"query": query, "to": "ana@example.com", "subject": "Launch", "body": "It is out."}
	conn := loadCatalogConnector(t, "gmail-v1")

	t.Run("the search matches an email", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"messages":[{"id":"msg-1","threadId":"thr-1"}],"resultSizeEstimate":1}`).
			reply(200, `{"id":"msg-1","threadId":"thr-1","labelIds":["SENT"]}`)
		out, err := runCatalogOperation(t, conn, "find-or-send-email", args)
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, "GET", sent[0].Method)
		require.Equal(t, listURL, sent[0].URL)
		require.Equal(t, "GET", sent[1].Method)
		require.Equal(t, "https://gmail.googleapis.com/gmail/v1/users/me/messages/msg-1?format=minimal", sent[1].URL)

		require.Equal(t, true, out["found"])
		require.Equal(t, "msg-1", out["emailId"])
		require.Equal(t, "thr-1", out["threadId"])
	})

	t.Run("the search matches none", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, `{"resultSizeEstimate":0}`).
			reply(200, `{"id":"msg-2","threadId":"thr-2","labelIds":["SENT"]}`).
			reply(200, `{"id":"msg-2","threadId":"thr-2","labelIds":["SENT"]}`)
		out, err := runCatalogOperation(t, conn, "find-or-send-email", args)
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 3)
		require.Equal(t, listURL, sent[0].URL)
		require.Equal(t, "POST", sent[1].Method)
		require.Equal(t, "https://gmail.googleapis.com/gmail/v1/users/me/messages/send", sent[1].URL)
		var body struct{ Raw string }
		require.NoError(t, json.Unmarshal([]byte(sent[1].Body), &body))
		mime, err := base64.URLEncoding.DecodeString(body.Raw)
		require.NoError(t, err)
		require.Equal(t,
			"To: ana@example.com\r\nSubject: Launch\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nIt is out.",
			string(mime))
		require.Equal(t, "https://gmail.googleapis.com/gmail/v1/users/me/messages/msg-2?format=minimal", sent[2].URL)

		require.Equal(t, false, out["found"])
		require.Equal(t, "msg-2", out["emailId"])
		require.Equal(t, "thr-2", out["threadId"])
	})
}

func TestCatalogOperation_DriveCreateFolder(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"kind":"drive#file","id":"fld-1","name":"Invoices","mimeType":"application/vnd.google-apps.folder"}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "create-folder", map[string]any{"folderName": "Invoices"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, "https://www.googleapis.com/drive/v3/files", sent[0].URL)
	require.JSONEq(t, `{"name":"Invoices","mimeType":"application/vnd.google-apps.folder"}`, sent[0].Body)
	require.Equal(t, "fld-1", out["folderId"])
	require.Equal(t, "Invoices", out["folderName"])
}

func TestCatalogOperation_DriveMoveFile(t *testing.T) {
	g := newFakeGoogle(t).
		reply(200, `{"parents":["fld-old"]}`).
		reply(200, `{"kind":"drive#file","id":"file-1","name":"report.txt"}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "move-file", map[string]any{"fileId": "file-1", "newParentId": "fld-new"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 2)
	require.Equal(t, "GET", sent[0].Method)
	require.Equal(t, "https://www.googleapis.com/drive/v3/files/file-1?fields=parents", sent[0].URL)
	require.Equal(t, "PATCH", sent[1].Method)
	require.Equal(t, "https://www.googleapis.com/drive/v3/files/file-1?addParents=fld-new&removeParents=fld-old", sent[1].URL)
	require.JSONEq(t, `{}`, sent[1].Body)
	require.Equal(t, "file-1", out["fileId"])
}

func TestCatalogOperation_DriveCreateFileFromText(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"id":"file-1","name":"notes.txt","webViewLink":"https://drive.google.com/file/d/file-1/view"}`)
	conn := loadCatalogConnector(t, "google-drive-individual-v3")

	out, err := runCatalogOperation(t, conn, "create-file-from-text", map[string]any{
		"fileName":    "notes.txt",
		"fileContent": "first line\nsecond line",
		"folderId":    "fld-1",
	})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.Equal(t, "https://www.googleapis.com/upload/drive/v3/files?fields=id%2Cname%2CmimeType%2CwebViewLink&uploadType=multipart", sent[0].URL)
	require.Equal(t, []string{"multipart/related; boundary=human-upload-boundary"}, sent[0].Header.Values("Content-Type"))
	require.Equal(t, "--human-upload-boundary\r\n"+
		"Content-Type: application/json; charset=UTF-8\r\n\r\n"+
		`{"name": "notes.txt", "parents": ["fld-1"], "mimeType": "text/plain"}`+"\r\n"+
		"--human-upload-boundary\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n"+
		"first line\nsecond line\r\n"+
		"--human-upload-boundary--", sent[0].Body)

	require.Equal(t, "file-1", out["fileId"])
}

// The chosen type goes in the metadata, which is what Drive stores and what
// makes it import a Google type; the upload part is the text itself: plain
// text, or CSV for a Google Sheet.
func TestCatalogOperation_DriveCreateFileFromTextTypes(t *testing.T) {
	for name, tc := range map[string]struct{ mimeType, uploadedAs string }{
		"a Google Doc":   {"application/vnd.google-apps.document", "text/plain; charset=UTF-8"},
		"a Google Sheet": {"application/vnd.google-apps.spreadsheet", "text/csv; charset=UTF-8"},
		"a CSV file":     {"text/csv", "text/plain; charset=UTF-8"},
	} {
		t.Run(name, func(t *testing.T) {
			g := newFakeGoogle(t).reply(200, `{"id":"file-1"}`)
			conn := loadCatalogConnector(t, "google-drive-individual-v3")

			content := "name,city\nČrt,Škofja Loka"
			_, err := runCatalogOperation(t, conn, "create-file-from-text", map[string]any{
				"fileName":    "people",
				"fileContent": content,
				"mimeType":    tc.mimeType,
			})
			require.NoError(t, err)

			sent := g.sent()
			require.Len(t, sent, 1)
			parts := multipart.NewReader(strings.NewReader(sent[0].Body), "human-upload-boundary")

			metadata, err := parts.NextPart()
			require.NoError(t, err)
			var file map[string]any
			require.NoError(t, json.NewDecoder(metadata).Decode(&file))
			require.Equal(t, map[string]any{"name": "people", "mimeType": tc.mimeType}, file)

			upload, err := parts.NextPart()
			require.NoError(t, err)
			require.Equal(t, tc.uploadedAs, upload.Header.Get("Content-Type"))
			text, err := io.ReadAll(upload)
			require.NoError(t, err)
			require.Equal(t, content, string(text))
		})
	}
}

func TestCatalogOperation_GmailFindEmailFirstMessageId(t *testing.T) {
	newFakeGoogle(t).reply(200, `{"messages":[{"id":"m-1","threadId":"th-1"},{"id":"m-2","threadId":"th-2"}],"resultSizeEstimate":2}`)
	conn := loadCatalogConnector(t, "gmail-v1")

	out, err := runCatalogOperation(t, conn, "find-email", map[string]any{"query": "from:ana@example.com"})
	require.NoError(t, err)
	require.Equal(t, "m-1", out["firstMessageId"])
	require.Len(t, out["emails"], 2)
}

// A value reaches Google with the characters it was given, in a JSON body and
// in both parts of a multipart one.
func TestCatalogOperation_BodyValuesArriveAsGiven(t *testing.T) {
	t.Run("a task's title and notes", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, `{"id":"t-1","status":"needsAction"}`)
		conn := loadCatalogConnector(t, "google-tasks-individual-v1")

		title := `Call "Ana" back about C:\new\reports`
		notes := "line one\nline two\ttabbed, and a typed \\n"
		_, err := runCatalogOperation(t, conn, "create-task", map[string]any{"taskListId": "@default", "title": title, "notes": notes})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		var body map[string]any
		require.NoError(t, json.Unmarshal([]byte(sent[0].Body), &body), sent[0].Body)
		require.Equal(t, map[string]any{"title": title, "notes": notes}, body)
	})

	t.Run("a Drive file's name and content", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, `{"id":"file-1"}`)
		conn := loadCatalogConnector(t, "google-drive-individual-v3")

		name := `my "notes" \ draft.txt`
		content := "she said \"hi\"\nC:\\new\\reports"
		_, err := runCatalogOperation(t, conn, "create-file-from-text", map[string]any{"fileName": name, "fileContent": content, "folderId": "fld-1"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		require.Equal(t, "--human-upload-boundary\r\n"+
			"Content-Type: application/json; charset=UTF-8\r\n\r\n"+
			`{"name": "my \"notes\" \\ draft.txt", "parents": ["fld-1"], "mimeType": "text/plain"}`+"\r\n"+
			"--human-upload-boundary\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n\r\n"+
			content+"\r\n"+
			"--human-upload-boundary--", sent[0].Body)

		parts := multipart.NewReader(strings.NewReader(sent[0].Body), "human-upload-boundary")
		metadata, err := parts.NextPart()
		require.NoError(t, err)
		var file struct{ Name string }
		require.NoError(t, json.NewDecoder(metadata).Decode(&file))
		require.Equal(t, name, file.Name)
	})

	t.Run("an email's subject and body", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, `{"id":"msg-1","threadId":"thr-1"}`)
		conn := loadCatalogConnector(t, "gmail-v1")

		_, err := runCatalogOperation(t, conn, "send-email", map[string]any{
			"from":    "me@example.com",
			"to":      "ana@example.com",
			"subject": `Re: "Q4" \ numbers`,
			"body":    "He said \"ok\".\nC:\\new",
		})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		var body struct{ Raw string }
		require.NoError(t, json.Unmarshal([]byte(sent[0].Body), &body), sent[0].Body)
		mime, err := base64.URLEncoding.DecodeString(body.Raw)
		require.NoError(t, err)
		require.Equal(t,
			"From: me@example.com\r\nTo: ana@example.com\r\nSubject: Re: \"Q4\" \\ numbers\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nHe said \"ok\".\nC:\\new",
			string(mime))
	})

	t.Run("a sheet row's cells", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, `{"spreadsheetId":"sheet-1","updatedRange":"'Orders 2026'!A4:C4","updatedCells":3}`)
		conn := loadCatalogConnector(t, "google-sheets-v4")

		cells := []any{`say "hi"`, `C:\new`, "two\nlines"}
		_, err := runCatalogOperation(t, conn, "update-spreadsheet-row", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "rowNumber": 4,
			"values": []any{cells}})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		var body map[string]any
		require.NoError(t, json.Unmarshal([]byte(sent[0].Body), &body), sent[0].Body)
		require.Equal(t, map[string]any{"values": []any{cells}}, body)
	})
}
