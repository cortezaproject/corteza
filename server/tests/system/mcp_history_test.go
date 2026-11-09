package system

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/system/agentic"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

// mcpClient speaks just enough streamable HTTP MCP to open a session and call
// tools on it.
type mcpClient struct {
	t       *testing.T
	url     string
	session string
	nextID  int
}

func newMcpClient(t *testing.T, url, name, version string) *mcpClient {
	c := &mcpClient{t: t, url: url}
	c.rpc("initialize", map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": name, "version": version},
	})
	require.NotEmpty(t, c.session, "the server opened a session")
	c.post(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	return c
}

func (c *mcpClient) call(tool string, args map[string]any) map[string]any {
	return c.rpc("tools/call", map[string]any{"name": tool, "arguments": args})
}

func (c *mcpClient) rpc(method string, params any) map[string]any {
	c.nextID++
	body := c.post(map[string]any{"jsonrpc": "2.0", "id": c.nextID, "method": method, "params": params})
	var resp struct {
		Result map[string]any `json:"result"`
	}
	require.NoError(c.t, json.Unmarshal(body, &resp), string(body))
	return resp.Result
}

func (c *mcpClient) post(msg any) []byte {
	raw, err := json.Marshal(msg)
	require.NoError(c.t, err)
	req, err := http.NewRequest(http.MethodPost, c.url, bytes.NewReader(raw))
	require.NoError(c.t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.session != "" {
		req.Header.Set("Mcp-Session-Id", c.session)
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(c.t, err)
	defer res.Body.Close()
	if s := res.Header.Get("Mcp-Session-Id"); s != "" {
		c.session = s
	}
	body, err := io.ReadAll(res.Body)
	require.NoError(c.t, err)
	if strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		for _, l := range strings.Split(string(body), "\n") {
			if strings.HasPrefix(l, "data:") {
				return []byte(strings.TrimSpace(strings.TrimPrefix(l, "data:")))
			}
		}
	}
	return body
}

// mcpTestServer is Human's MCP server with the project tools, recording
// through the service's recorder, behind a route that names the caller.
func (h helper) mcpTestServer() *httptest.Server {
	reg := hmcp.NewRegistry()
	agentic.ProjectBuildHandler(reg, nil)
	agentic.ProjectHandler(reg)
	m := hmcp.NewMCPServer(reg, "Human MCP", "test")
	m.SetRecorder(service.DefaultMcpRecorder)

	ident := auth.GetIdentityFromContext(h.secCtx())
	router := chi.NewRouter()
	router.Route("/api/mcp", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				next.ServeHTTP(w, req.WithContext(auth.SetIdentityToContext(req.Context(), ident)))
			})
		})
		m.MountRoutes(r)
	})
	srv := httptest.NewServer(router)
	h.t.Cleanup(srv.Close)
	return srv
}

// An MCP session is recorded call by call against the project it named, and
// its writes are recorded in the action log under the session's trace.
func TestMcpHistoryRecordsASession(t *testing.T) {
	h := newHelper(t)
	h.labelTools()
	ctx := h.secCtx()
	_, draft := h.repoMakeProjectChain()
	_, other := h.repoMakeProjectChain()
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read", "update")

	srv := h.mcpTestServer()
	pid := strconv.FormatUint(draft.ID, 10)

	c := newMcpClient(t, srv.URL+"/api/mcp", "claude-code", "2.3.0")
	c.call("system_project_label_lookup", map[string]any{"projectID": pid})
	c.call("system_project_label_create", map[string]any{"projectID": pid, "name": "Intake"})
	c.call("system_project_label_update", map[string]any{"projectID": pid, "label": "missing", "name": "Other"})
	c.call("system_project_label_lookup", map[string]any{"projectID": strconv.FormatUint(other.ID, 10)})

	set, err := service.DefaultProject.McpSessions(ctx, draft.ID, 0, 0)
	h.noError(err)
	require.Len(t, set, 1)
	ses := set[0]
	require.Equal(t, types.McpSessionApplied, ses.Status)
	require.Equal(t, "claude-code", ses.ClientName)
	require.Equal(t, "2.3.0", ses.ClientVersion)
	require.Equal(t, 3, ses.CallCount, "the call into another project is not shown")
	require.Equal(t, 1, ses.OtherCallCount)
	require.Equal(t, 1, ses.WriteCount)
	require.Equal(t, []string{"system_project_label_lookup", "system_project_label_create", "system_project_label_update"}, ses.Tools)
	require.Equal(t, []string{"setup.labels"}, ses.Sections)

	got, err := service.DefaultProject.McpSession(ctx, draft.ID, ses.SessionID)
	h.noError(err)
	outcomes := []string{}
	for _, call := range got.Calls {
		outcomes = append(outcomes, call.Outcome)
	}
	require.Equal(t, []string{types.McpCallRead, types.McpCallWrite, types.McpCallFailed}, outcomes)
	require.Equal(t, hmcp.TransportHTTP, got.Transport)
	require.Equal(t, "Human MCP", got.ServerName)
	require.Equal(t, draft.ID, got.LogProjectID, "the event log of the version the write named")
	require.Contains(t, got.Calls[1].Args, `"name":"Intake"`)

	require.NotEmpty(t, got.TraceID)
	logged, _, err := service.DefaultActionlog.Find(ctx, actionlog.Filter{TraceID: got.TraceID})
	h.noError(err)
	require.NotEmpty(t, logged, "the session's write is in the action log under its trace")
	require.Len(t, got.Changes, len(logged), "what changed is the trace's entries the event log shows")

	_, err = service.DefaultProject.McpSession(ctx, other.ID, ses.SessionID)
	require.NoError(t, err, "the other project sees the session too, by its own call")
	otherSet, err := service.DefaultProject.McpSessions(ctx, other.ID, 0, 0)
	h.noError(err)
	require.Len(t, otherSet, 1)
	require.Equal(t, types.McpSessionReadOnly, otherSet[0].Status)
	require.Equal(t, 3, otherSet[0].OtherCallCount)
}

// A write the session's risk ceiling refuses is recorded as denied, and so is
// the session.
func TestMcpHistoryRecordsARefusal(t *testing.T) {
	h := newHelper(t)
	h.labelTools()
	_, draft := h.repoMakeProjectChain()
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read", "update")

	srv := h.mcpTestServer()
	c := newMcpClient(t, srv.URL+"/api/mcp?maxRisk=read", "claude-desktop", "1.4.2")
	c.call("system_project_label_create", map[string]any{"projectID": strconv.FormatUint(draft.ID, 10), "name": "Blocked"})

	set, err := service.DefaultProject.McpSessions(h.secCtx(), draft.ID, 0, 0)
	h.noError(err)
	require.Len(t, set, 1)
	require.Equal(t, types.McpSessionDenied, set[0].Status)
	require.Equal(t, 0, set[0].WriteCount)

	got, err := service.DefaultProject.McpSession(h.secCtx(), draft.ID, set[0].SessionID)
	h.noError(err)
	require.Equal(t, types.McpCallDenied, got.Calls[0].Outcome)
	require.Equal(t, "risk_capped", got.Calls[0].ErrorCode)
	require.Empty(t, got.Changes)
}
