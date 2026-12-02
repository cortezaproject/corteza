package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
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
		Status int
		Body   string
	}

	// fakeGoogleTransport records a request, then sends it to the fake server.
	fakeGoogleTransport struct {
		fake   *fakeGoogle
		target *url.URL
		next   http.RoundTripper
	}
)

// newFakeGoogle starts the fake and routes every Google wrapper through it
// for the rest of the test.
func newFakeGoogle(t *testing.T) *fakeGoogle {
	t.Helper()

	f := &fakeGoogle{t: t}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)

	target, err := url.Parse(srv.URL)
	require.NoError(t, err)

	prev := google.Transport
	google.Transport = &fakeGoogleTransport{fake: f, target: target, next: srv.Client().Transport}
	t.Cleanup(func() { google.Transport = prev })

	return f
}

// reply queues the answer to the next request.
func (f *fakeGoogle) reply(status int, body string) *fakeGoogle {
	f.mux.Lock()
	defer f.mux.Unlock()
	f.replies = append(f.replies, fakeReply{Status: status, Body: body})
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
	w.Header().Set("Content-Type", "application/json")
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

	var op *types.ConnectionOperation
	for i := range conn.Operations {
		if conn.Operations[i].Handle == opHandle {
			op = &conn.Operations[i]
			break
		}
	}
	require.NotNil(t, op, "connector %s has no operation %s", conn.Handle, opHandle)

	cc := types.ConfiguredConnection{
		ID:           9001,
		ConnectionID: conn.ID,
		Name:         "Test account",
		Status:       "active",
		Connection:   *conn,
		Config:       types.ConfiguredConnectionConfig{AuthMethod: "oauth2_authorization_code"},
	}

	if DefaultLogger == nil {
		DefaultLogger = zap.NewNop()
		t.Cleanup(func() { DefaultLogger = nil })
	}

	reg, err := cred_registry.New(nil, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, reg.Store(cred_registry.NewBearerCredential(cc.ID, "test-token"), nil))
	cred_registry.SetDefault(reg)
	t.Cleanup(func() { _ = reg.Close(); cred_registry.SetDefault(nil) })

	fn := operationToFunction(*conn, []types.ConfiguredConnection{cc}, *op)

	in := map[string]any{"configurationID": cc.ID}
	for k, v := range args {
		in[k] = v
	}
	vars, err := expr.NewVars(in)
	require.NoError(t, err)

	out, err := fn.Handler(context.Background(), vars)
	return out.Dict(), err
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
