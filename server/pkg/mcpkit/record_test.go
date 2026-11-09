package mcpkit

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type traceKey struct{}

type fakeRecorder struct {
	calls    []RecordedCall
	outcomes []CallOutcome
	sawTrace []string
}

func (f *fakeRecorder) Begin(ctx context.Context, call RecordedCall) (context.Context, func(CallOutcome)) {
	f.calls = append(f.calls, call)
	return context.WithValue(ctx, traceKey{}, "trace-1"), func(o CallOutcome) { f.outcomes = append(f.outcomes, o) }
}

func recordTestServer(t *testing.T) (*MCPServer, *fakeRecorder) {
	t.Helper()

	reg := NewRegistry()
	reg.RegisterTool(mcp.NewTool("thing_lookup", InGroup(GroupUsage), WithRisk(RiskRead)), "Lookup",
		func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(`{"things":[1,2,3],"nextPageCursor":""}`), nil
		})

	rec := &fakeRecorder{}
	reg.RegisterTool(mcp.NewTool("thing_create", InGroup(GroupUsage), WithRisk(RiskWrite),
		mcp.WithString("name"), mcp.WithString("apiKey"), mcp.WithObject("config")), "Create",
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			rec.sawTrace = append(rec.sawTrace, ctx.Value(traceKey{}).(string))
			return mcp.NewToolResultText(`{"thingID":"7","name":"Intake"}`), nil
		})
	reg.RegisterTool(mcp.NewTool("thing_update", InGroup(GroupUsage), WithRisk(RiskWrite)), "Update",
		func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return nil, toolkit.NotFoundf("no thing with thingID 99")
		})
	reg.RegisterTool(mcp.NewTool("thing_delete", InGroup(GroupUsage), WithRisk(RiskDestructive)), "Delete",
		func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return nil, toolkit.WithCode(errors.New("not allowed to delete thing"), toolkit.CodeForbidden, "")
		})

	m := NewMCPServer(reg, "@Human MCP", "2026.11")
	m.SetRecorder(rec)
	return m, rec
}

func callTool(t *testing.T, ctx context.Context, m *MCPServer, name string, args map[string]any) {
	t.Helper()
	req, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args}})
	require.NoError(t, err)
	m.server.HandleMessage(ctx, req)
}

func TestRecordCallsOutcomes(t *testing.T) {
	m, rec := recordTestServer(t)
	ctx := context.Background()

	callTool(t, ctx, m, "thing_lookup", nil)
	callTool(t, ctx, m, "thing_create", map[string]any{"name": "Intake", "apiKey": "sk-123", "config": map[string]any{"clientSecret": "s", "maxTokens": 5}})
	callTool(t, ctx, m, "thing_update", nil)
	callTool(t, ctx, m, "thing_delete", nil)
	callTool(t, WithScope(ctx, Scope{MaxRisk: RiskRead}), m, "thing_create", map[string]any{"name": "x"})
	callTool(t, ctx, m, toolSearchName, map[string]any{"query": "thing"})

	require.Len(t, rec.calls, 5, "the catalogue meta-tool is not recorded")
	require.Len(t, rec.outcomes, 5)

	kinds := make([]string, 0, 5)
	for _, o := range rec.outcomes {
		kinds = append(kinds, o.Kind)
	}
	assert.Equal(t, []string{CallRead, CallWrite, CallFailed, CallDenied, CallDenied}, kinds)

	assert.Equal(t, "3 returned", rec.outcomes[0].Result)
	assert.Equal(t, `Done · "Intake"`, rec.outcomes[1].Result)
	assert.Equal(t, "not_found", rec.outcomes[2].ErrorCode)
	assert.Equal(t, "no thing with thingID 99", rec.outcomes[2].Result)
	assert.Equal(t, "forbidden", rec.outcomes[3].ErrorCode)
	assert.Equal(t, "risk_capped", rec.outcomes[4].ErrorCode)

	assert.Equal(t, RiskWrite, rec.calls[1].Risk)
	assert.Equal(t, "@Human MCP", rec.calls[1].Session.ServerName)
	assert.Equal(t, "2026.11", rec.calls[1].Session.ServerVersion)
	assert.Equal(t, TransportStdio, rec.calls[1].Session.Transport)
	assert.Equal(t, []string{"trace-1"}, rec.sawTrace, "the call runs under the context Begin returns")
}

func TestRecordMasksSecrets(t *testing.T) {
	m, rec := recordTestServer(t)
	callTool(t, context.Background(), m, "thing_create", map[string]any{
		"name": "Intake", "apiKey": "sk-123", "config": map[string]any{"clientSecret": "s", "maxTokens": 5},
	})

	require.Len(t, rec.calls, 1)
	args := rec.calls[0].Args
	assert.Equal(t, "Intake", args["name"])
	assert.Equal(t, "•••", args["apiKey"])
	assert.Equal(t, "•••", args["config"].(map[string]any)["clientSecret"])
	assert.EqualValues(t, 5, args["config"].(map[string]any)["maxTokens"], "a number under a secret-looking key is no secret")
	assert.NotContains(t, rec.calls[0].ArgsJSON, "sk-123")
}

func TestCapArgs(t *testing.T) {
	assert.Equal(t, "{}", capArgs(nil))

	long := capArgs(map[string]any{"text": strings.Repeat("ž", MaxRecordedArgs)})
	assert.LessOrEqual(t, len(long), MaxRecordedArgs)
	assert.True(t, strings.HasSuffix(long, "…"))
	assert.True(t, json.Valid([]byte(`"`+strings.TrimSuffix(strings.TrimPrefix(long, `{"text":"`), "…")+`"`)), "cut on a character boundary")
}

func TestSummarise(t *testing.T) {
	cases := []struct {
		text string
		read bool
		want string
	}{
		{"", true, "Returned"},
		{"", false, "Done"},
		{`[1,2]`, true, "2 returned"},
		{`{"cdns":[1,2,3],"cdnjsUsedBy":[],"nextPageCursor":""}`, true, "3 returned"},
		{`{"cdnID":"1","name":"jsDelivr","assets":[1,2]}`, true, `Returned · "jsDelivr"`},
		{`{"projectID":"1","cdnjs":true}`, false, "Done"},
		{"content delivery network 5 deleted from project 9", false, "content delivery network 5 deleted from project 9"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, summarise(c.text, c.read), c.text)
	}
}
