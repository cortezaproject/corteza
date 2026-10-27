package agentic

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	autTypes "github.com/crusttech/human/server/automation/types"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/corredor"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	pingScript     = "/server-scripts/SystemPing.js:default"
	activateScript = "/server-scripts/agent-sandbox/ContactActivate.js:default"
)

// fakeScriptBackend records what the handler asked for and answers from its
// fields
type fakeScriptBackend struct {
	searchErr, testErr error
	st                 scriptCorredorStatus
	set                corredor.ScriptSet

	gotFilter    corredor.Filter
	gotRunFilter autTypes.ScriptRunFilter
	runSet       autTypes.ScriptRunSet
	oneRun       *autTypes.ScriptRun

	sysRes  *sysService.ScriptRunResult
	sysErr  error
	gotCall string
	gotArgs map[string]any
	gotET   string

	recIDs   [3]uint64
	rec      *cmpTypes.Record
	recRun   *corredor.RunReport
	recErr   error
	tested   bool
	nss      cmpTypes.NamespaceSet
	pagesBy  map[uint64]cmpTypes.PageSet
	taqSet   autTypes.NgAutomationSet
	resolved bool
}

func (f *fakeScriptBackend) canSearch(context.Context) error { return f.searchErr }
func (f *fakeScriptBackend) canTest(context.Context) error {
	f.tested = true
	return f.testErr
}
func (f *fakeScriptBackend) status() scriptCorredorStatus { return f.st }
func (f *fakeScriptBackend) scripts(_ context.Context, flt corredor.Filter) (corredor.ScriptSet, error) {
	f.gotFilter = flt
	return f.set, nil
}
func (f *fakeScriptBackend) runs(_ context.Context, flt autTypes.ScriptRunFilter) (autTypes.ScriptRunSet, autTypes.ScriptRunFilter, error) {
	f.gotRunFilter = flt
	return f.runSet, flt, nil
}
func (f *fakeScriptBackend) run(context.Context, uint64) (*autTypes.ScriptRun, error) {
	return f.oneRun, nil
}
func (f *fakeScriptBackend) execSystem(_ context.Context, script string, args map[string]any) (*sysService.ScriptRunResult, error) {
	f.gotCall, f.gotArgs = "execSystem:"+script, args
	return f.sysRes, f.sysErr
}
func (f *fakeScriptBackend) testSystem(_ context.Context, script, et string, args map[string]any) (*sysService.ScriptRunResult, error) {
	f.gotCall, f.gotArgs, f.gotET = "testSystem:"+script, args, et
	return f.sysRes, f.sysErr
}
func (f *fakeScriptBackend) resolveRecord(_ context.Context, ns, mod string, rec uint64) (uint64, uint64, error) {
	f.resolved = true
	return 10, 20, nil
}
func (f *fakeScriptBackend) execRecord(_ context.Context, ns, mod, rec uint64, script string) (*cmpTypes.Record, *corredor.RunReport, error) {
	f.gotCall, f.recIDs = "execRecord:"+script, [3]uint64{ns, mod, rec}
	return f.rec, f.recRun, f.recErr
}
func (f *fakeScriptBackend) testRecord(_ context.Context, ns, mod, rec uint64, script, et string) (*cmpTypes.Record, *corredor.RunReport, error) {
	f.gotCall, f.recIDs, f.gotET = "testRecord:"+script, [3]uint64{ns, mod, rec}, et
	return f.rec, f.recRun, f.recErr
}
func (f *fakeScriptBackend) namespaces(context.Context, uint) (cmpTypes.NamespaceSet, error) {
	return f.nss, nil
}
func (f *fakeScriptBackend) pages(_ context.Context, nsID uint64, _ uint) (cmpTypes.PageSet, error) {
	return f.pagesBy[nsID], nil
}
func (f *fakeScriptBackend) taqs(context.Context, uint) (autTypes.NgAutomationSet, error) {
	return f.taqSet, nil
}

func scriptFixtures() corredor.ScriptSet {
	return corredor.ScriptSet{
		{
			Name:        pingScript,
			Label:       "System ping (server)",
			Description: "Answers a manual system-level call",
			Triggers:    []*corredor.Trigger{{EventTypes: []string{"onManual"}, ResourceTypes: []string{"system"}}},
		},
		{
			Name:  activateScript,
			Label: "Activate contact (server)",
			Triggers: []*corredor.Trigger{{
				EventTypes:    []string{"onManual"},
				ResourceTypes: []string{"compose:record"},
				Constraints: []*corredor.TConstraint{
					{Name: "module", Value: []string{"agent-contact"}},
					{Name: "namespace", Op: "=", Value: []string{"agent-sandbox"}},
				},
			}},
			Security: &corredor.ScriptSecurity{Security: &corredor.Security{RunAs: "agent@local.dev"}},
		},
		{
			Name:   "/server-scripts/Broken.js:default",
			Errors: []string{"SyntaxError: Unexpected token"},
		},
		{
			Name:     "/server-scripts/Sweep.js:default",
			Iterator: &corredor.Iterator{ResourceType: "compose:record", Action: "update", EventType: "onInterval", Deferred: []string{"* * * * *"}},
		},
	}
}

func newScriptHandler(be *fakeScriptBackend) *scriptHandler {
	return &scriptHandler{reg: &stubRegistrar{}, be: be}
}

func callScriptTool(t *testing.T, fn func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), args map[string]any) (map[string]any, error) {
	t.Helper()

	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := fn(context.Background(), req)
	if err != nil {
		return nil, err
	}

	out := map[string]any{}
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &out))
	return out, nil
}

func TestScriptHandlerRegistersTools(t *testing.T) {
	reg := &stubRegistrar{}
	ScriptHandler(reg)
	require.Len(t, reg.tools, 2)

	lookup, ok := reg.byName("system_script_lookup")
	require.True(t, ok)
	assert.Equal(t, hmcp.RiskRead, hmcp.RiskOf(lookup))
	assert.Equal(t, []hmcp.Group{hmcp.GroupConfiguring}, hmcp.GroupsOf(lookup))
	assert.NotContains(t, lookup.InputSchema.Required, "script", "the reference param must stay optional, or list mode is unreachable")
	for _, p := range []string{"limit", "pageCursor", "runs", "run", "traceID"} {
		assert.Contains(t, lookup.InputSchema.Properties, p)
	}

	exec, ok := reg.byName("system_script_exec")
	require.True(t, ok)
	assert.Equal(t, hmcp.RiskWrite, hmcp.RiskOf(exec))
	assert.Equal(t, []hmcp.Group{hmcp.GroupUsage}, hmcp.GroupsOf(exec))
	assert.Equal(t, []string{"script"}, exec.InputSchema.Required)
	for _, p := range []string{"mode", "eventType", "args", "namespace", "module", "record"} {
		assert.Contains(t, exec.InputSchema.Properties, p)
	}
}

func TestScriptLookup_ListsServerScriptsInShortForm(t *testing.T) {
	be := &fakeScriptBackend{set: scriptFixtures(), st: scriptCorredorStatus{Enabled: true, Connected: true}}
	h := newScriptHandler(be)

	out, err := callScriptTool(t, h.lookup, map[string]any{"resourceType": "compose:record", "eventType": "onManual"})
	require.NoError(t, err)

	assert.True(t, be.gotFilter.ExcludeClientScripts, "client scripts run in the browser and are not listed")
	assert.Equal(t, []string{"compose:record"}, be.gotFilter.ResourceTypes)
	assert.Equal(t, []string{"onManual"}, be.gotFilter.EventTypes)

	assert.Equal(t, float64(4), out["total"])
	assert.Equal(t, false, out["truncated"])
	assert.Equal(t, true, out["corredor"].(map[string]any)["enabled"])

	byName := map[string]map[string]any{}
	for _, raw := range out["scripts"].([]any) {
		s := raw.(map[string]any)
		byName[s["name"].(string)] = s
	}

	act := byName[activateScript]
	require.NotNil(t, act)
	assert.Equal(t, true, act["manual"])
	assert.Equal(t, "agent@local.dev", act["runAs"])
	assert.Equal(t, []any{"onManual compose:record where module = agent-contact, namespace = agent-sandbox"}, act["triggers"])

	assert.Equal(t, []any{"SyntaxError: Unexpected token"}, byName["/server-scripts/Broken.js:default"]["errors"])
	assert.Equal(t, false, byName["/server-scripts/Broken.js:default"]["manual"])
	assert.Equal(t, "update each compose:record onInterval * * * * *", byName["/server-scripts/Sweep.js:default"]["iterator"])
}

func TestScriptLookup_QueryAndLimitNarrowTheList(t *testing.T) {
	h := newScriptHandler(&fakeScriptBackend{set: scriptFixtures()})

	out, err := callScriptTool(t, h.lookup, map[string]any{"query": "PING"})
	require.NoError(t, err)
	require.Len(t, out["scripts"], 1)
	assert.Equal(t, pingScript, out["scripts"].([]any)[0].(map[string]any)["name"])

	out, err = callScriptTool(t, h.lookup, map[string]any{"limit": "2"})
	require.NoError(t, err)
	require.Len(t, out["scripts"], 2)
	assert.Equal(t, float64(4), out["total"])
	assert.Equal(t, true, out["truncated"])
	// sorted by name, so a cut list is the same cut every time
	assert.Equal(t, "/server-scripts/Broken.js:default", out["scripts"].([]any)[0].(map[string]any)["name"])
}

func TestScriptLookup_RefusedWithoutSearchPermission(t *testing.T) {
	h := newScriptHandler(&fakeScriptBackend{searchErr: errors.New("not allowed to search or list Corredor scripts")})

	_, err := callScriptTool(t, h.lookup, map[string]any{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")
}

func TestScriptLookup_OneScriptWithItsReferences(t *testing.T) {
	ns := &cmpTypes.Namespace{ID: 1, Slug: "agent-sandbox"}
	be := &fakeScriptBackend{
		set: scriptFixtures(),
		nss: cmpTypes.NamespaceSet{ns},
		pagesBy: map[uint64]cmpTypes.PageSet{1: {
			{ID: 7, Title: "Contact", ModuleID: 3, Blocks: cmpTypes.PageBlocks{
				{BlockID: 9, Kind: "Automation", Title: "Actions", Options: map[string]interface{}{
					"buttons": []interface{}{
						map[string]interface{}{"label": "Activate", "script": activateScript, "resourceType": "compose:record"},
						map[string]interface{}{"label": "Other", "script": pingScript},
					},
				}},
				{Kind: "Content", Options: map[string]interface{}{"body": activateScript}},
			}},
		}},
		taqSet: autTypes.NgAutomationSet{
			{ID: 5, Handle: "nightly", Enabled: true, Meta: &autTypes.NgAutomationMeta{Short: "Nightly"}, Steps: autTypes.NgAutomationStepSet{
				{ID: 6, Ref: "corredorExec", Meta: autTypes.NgAutomationStepMeta{Short: "Activate"}, Arguments: []*autTypes.Expr{
					{ArgumentName: "script", Value: activateScript},
				}},
				{ID: 8, Ref: "corredorExec", Arguments: []*autTypes.Expr{{ArgumentName: "script", Value: pingScript}}},
			}},
			{ID: 11, Handle: "by-expr", Steps: autTypes.NgAutomationStepSet{
				{ID: 12, Ref: "corredorExec", Arguments: []*autTypes.Expr{{ArgumentName: "script", Expr: `"` + activateScript + `"`}}},
			}},
		},
	}
	h := newScriptHandler(be)

	// the export suffix may be left off
	out, err := callScriptTool(t, h.lookup, map[string]any{"script": "/server-scripts/agent-sandbox/ContactActivate.js"})
	require.NoError(t, err)

	assert.Equal(t, activateScript, out["name"])
	assert.Equal(t, true, out["manual"])
	assert.Equal(t, "agent@local.dev", out["security"].(map[string]any)["runAs"])

	refs := out["references"].(map[string]any)
	assert.Equal(t, true, refs["complete"])
	assert.Equal(t, map[string]any{"namespaces": float64(1), "pages": float64(1), "taqs": float64(2)}, refs["scanned"])

	pages := refs["pages"].([]any)
	require.Len(t, pages, 1)
	assert.Equal(t, map[string]any{
		"namespaceID": "1", "namespace": "agent-sandbox", "pageID": "7", "page": "Contact", "moduleID": "3",
		"blockID": "9", "block": "Actions", "button": "Activate", "resourceType": "compose:record",
	}, pages[0])

	taqs := refs["taqs"].([]any)
	require.Len(t, taqs, 2)
	assert.Equal(t, "5", taqs[0].(map[string]any)["automationID"])
	assert.Equal(t, "6", taqs[0].(map[string]any)["stepID"])
	assert.Equal(t, "11", taqs[1].(map[string]any)["automationID"])
}

func TestScriptLookup_ReferencesSayWhenTheyStopEarly(t *testing.T) {
	nss := make(cmpTypes.NamespaceSet, scriptRefMaxNamespaces+1)
	for i := range nss {
		nss[i] = &cmpTypes.Namespace{ID: uint64(i + 1)}
	}
	h := newScriptHandler(&fakeScriptBackend{set: scriptFixtures(), nss: nss})

	out, err := callScriptTool(t, h.lookup, map[string]any{"script": pingScript})
	require.NoError(t, err)

	refs := out["references"].(map[string]any)
	assert.Equal(t, false, refs["complete"])
	assert.Contains(t, refs["note"], "first 100 namespaces")
	assert.Equal(t, float64(scriptRefMaxNamespaces), refs["scanned"].(map[string]any)["namespaces"])
}

func TestScriptLookup_UnknownScriptIsNotFound(t *testing.T) {
	h := newScriptHandler(&fakeScriptBackend{set: scriptFixtures(), st: scriptCorredorStatus{Enabled: true}})

	_, err := callScriptTool(t, h.lookup, map[string]any{"script": "/server-scripts/Nope.js:default"})
	require.Error(t, err)

	var coded toolkit.Coded
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, toolkit.CodeNotFound, coded.ToolErrorCode())
	assert.Contains(t, err.Error(), "system_script_lookup with no arguments")
}

func TestScriptLookup_RunsListWithoutLogsAndOneRunWithThem(t *testing.T) {
	done := time.Date(2026, 10, 27, 12, 0, 1, 0, time.UTC)
	be := &fakeScriptBackend{
		runSet: autTypes.ScriptRunSet{{
			ID: 42, Script: pingScript, Kind: "test", Status: "failed", TraceID: "t1",
			Logs: autTypes.ScriptRunLogs{"one", "two"}, Error: "boom",
			CreatedAt: done.Add(-time.Second), CompletedAt: &done,
		}},
		oneRun: &autTypes.ScriptRun{ID: 42, Logs: autTypes.ScriptRunLogs{"one", "two"}},
	}
	h := newScriptHandler(be)

	out, err := callScriptTool(t, h.lookup, map[string]any{
		"runs": true, "script": pingScript, "kind": "test", "status": "failed", "traceID": "t1", "limit": "5",
	})
	require.NoError(t, err)

	assert.Equal(t, pingScript, be.gotRunFilter.Script)
	assert.Equal(t, []string{"test"}, be.gotRunFilter.Kind)
	assert.Equal(t, []string{"failed"}, be.gotRunFilter.Status)
	assert.Equal(t, "t1", be.gotRunFilter.TraceID)
	assert.Equal(t, uint(5), be.gotRunFilter.Limit)

	runs := out["runs"].([]any)
	require.Len(t, runs, 1)
	run := runs[0].(map[string]any)
	assert.Equal(t, "42", run["runID"])
	assert.Equal(t, float64(2), run["logLines"])
	assert.NotContains(t, run, "logs", "a listing counts the log lines; reading one run returns them")

	out, err = callScriptTool(t, h.lookup, map[string]any{"run": "42"})
	require.NoError(t, err)
	assert.Equal(t, "42", out["runID"])
	assert.Equal(t, []any{"one", "two"}, out["logs"])

	_, err = callScriptTool(t, h.lookup, map[string]any{"run": "not-an-id"})
	require.Error(t, err)
}

func finishedRun(status, errMsg string, logs ...string) *corredor.RunReport {
	start := time.Now()
	return &corredor.RunReport{
		RunID: 77, Status: status, Error: errMsg, Logs: logs, TraceID: "trace",
		StartedAt: start, EndedAt: start.Add(15 * time.Millisecond),
	}
}

func TestScriptExec_RejectsBadArguments(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"no script", map[string]any{}, "script is required"},
		{"unknown mode", map[string]any{"script": pingScript, "mode": "dry"}, "mode must be"},
		{"run with another event", map[string]any{"script": pingScript, "mode": "run", "eventType": "beforeCreate"}, "onManual only"},
		{"half a record target", map[string]any{"script": activateScript, "namespace": "agent-sandbox", "record": "1"}, "together"},
		{"args on a record", map[string]any{"script": activateScript, "namespace": "n", "module": "m", "record": "1", "args": `{"a":1}`}, "system-level script only"},
		{"args not an object", map[string]any{"script": pingScript, "args": `[1,2]`}, "JSON object"},
		{"numeric record", map[string]any{"script": activateScript, "namespace": "n", "module": "m", "record": float64(1)}, "precision"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			be := &fakeScriptBackend{st: scriptCorredorStatus{Enabled: true}}
			_, err := callScriptTool(t, newScriptHandler(be).exec, c.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.want)
			assert.Empty(t, be.gotCall, "nothing runs when the arguments are wrong")
		})
	}
}

func TestScriptExec_RefusedWhenCorredorIsOffOrTestingIsNotAllowed(t *testing.T) {
	be := &fakeScriptBackend{}
	_, err := callScriptTool(t, newScriptHandler(be).exec, map[string]any{"script": pingScript})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not enabled")

	be = &fakeScriptBackend{st: scriptCorredorStatus{Enabled: true}, testErr: errors.New("not allowed to test Corredor scripts")}
	_, err = callScriptTool(t, newScriptHandler(be).exec, map[string]any{"script": pingScript})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed to test")
	assert.Empty(t, be.gotCall)
}

func TestScriptExec_SystemTestReturnsResultAndRun(t *testing.T) {
	be := &fakeScriptBackend{
		st: scriptCorredorStatus{Enabled: true},
		sysRes: &sysService.ScriptRunResult{
			Args: map[string]interface{}{"ping": "me", "pong": "pong for me"},
			Run:  finishedRun(corredor.RunCompleted, "", "hello"),
		},
	}
	h := newScriptHandler(be)

	out, err := callScriptTool(t, h.exec, map[string]any{"script": pingScript, "args": `{"ping":"me"}`, "eventType": "onInterval"})
	require.NoError(t, err)

	assert.True(t, be.tested, "a test checks the test permission")
	assert.Equal(t, "testSystem:"+pingScript, be.gotCall)
	assert.Equal(t, "onInterval", be.gotET)
	assert.Equal(t, map[string]any{"ping": "me"}, be.gotArgs)

	assert.Equal(t, "test", out["mode"])
	assert.Equal(t, "system", out["target"])
	assert.Equal(t, map[string]any{"ping": "me", "pong": "pong for me"}, out["result"])
	assert.NotContains(t, out, "record")

	run := out["run"].(map[string]any)
	assert.Equal(t, "77", run["runID"])
	assert.Equal(t, "completed", run["status"])
	assert.Equal(t, []any{"hello"}, run["logs"])
	assert.Equal(t, float64(15), run["durationMs"])
}

func TestScriptExec_SystemRunTakesArgsAsAnObject(t *testing.T) {
	be := &fakeScriptBackend{
		st:     scriptCorredorStatus{Enabled: true},
		sysRes: &sysService.ScriptRunResult{Args: map[string]interface{}{}, Run: finishedRun(corredor.RunCompleted, "")},
	}

	out, err := callScriptTool(t, newScriptHandler(be).exec, map[string]any{
		"script": pingScript, "mode": "run", "args": map[string]any{"ping": "obj"},
	})
	require.NoError(t, err)

	assert.False(t, be.tested, "a run is the script's own security's call, not the test permission's")
	assert.Equal(t, "execSystem:"+pingScript, be.gotCall)
	assert.Equal(t, map[string]any{"ping": "obj"}, be.gotArgs)
	assert.Equal(t, "onManual", out["eventType"])
}

// A script that throws is the answer the caller needs, not a failed call: the
// run carries its logs, error and stack.
func TestScriptExec_FailingScriptIsNotAToolError(t *testing.T) {
	run := finishedRun(corredor.RunFailed, "Error: boom", "before boom")
	run.Stack = "at exec (Probe.js:4)"
	be := &fakeScriptBackend{
		st:     scriptCorredorStatus{Enabled: true},
		sysRes: &sysService.ScriptRunResult{Args: map[string]interface{}{"boom": true}, Run: run},
		sysErr: errors.New("Error: boom"),
	}

	out, err := callScriptTool(t, newScriptHandler(be).exec, map[string]any{"script": "/server-scripts/audit/Probe.js:default", "args": `{"boom":true}`})
	require.NoError(t, err)

	assert.NotContains(t, out, "result", "a failed run applied nothing and has no result")
	got := out["run"].(map[string]any)
	assert.Equal(t, "failed", got["status"])
	assert.Equal(t, "Error: boom", got["error"])
	assert.Equal(t, "at exec (Probe.js:4)", got["stack"])
	assert.Equal(t, []any{"before boom"}, got["logs"])
}

// A script that never started — unknown, denied, not manual — has no run to
// show, and that is the call's failure.
func TestScriptExec_ScriptThatNeverStartedIsAToolError(t *testing.T) {
	be := &fakeScriptBackend{
		st:     scriptCorredorStatus{Enabled: true},
		sysRes: &sysService.ScriptRunResult{Args: map[string]interface{}{}, Run: &corredor.RunReport{}},
		sysErr: errors.New("unregistered explicit script \"x\" for resource \"system\""),
	}

	_, err := callScriptTool(t, newScriptHandler(be).exec, map[string]any{"script": "x", "mode": "run"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "script run failed: unregistered explicit script")

	be = &fakeScriptBackend{st: scriptCorredorStatus{Enabled: true}, sysErr: errors.New("permission to execute x denied")}
	_, err = callScriptTool(t, newScriptHandler(be).exec, map[string]any{"script": "x"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "permission to execute x denied")
}

func TestScriptExec_RecordTargetResolvesAndReturnsTheRecord(t *testing.T) {
	rec := &cmpTypes.Record{ID: 30, ModuleID: 20, NamespaceID: 10, Values: cmpTypes.RecordValueSet{{Name: "status", Value: "active"}}}
	be := &fakeScriptBackend{
		st:     scriptCorredorStatus{Enabled: true},
		rec:    rec,
		recRun: finishedRun(corredor.RunCompleted, ""),
	}
	h := newScriptHandler(be)

	out, err := callScriptTool(t, h.exec, map[string]any{
		"script": activateScript, "mode": "run", "namespace": "agent-sandbox", "module": "agent-contact", "record": "30",
	})
	require.NoError(t, err)

	assert.True(t, be.resolved)
	assert.Equal(t, "execRecord:"+activateScript, be.gotCall)
	assert.Equal(t, [3]uint64{10, 20, 30}, be.recIDs)
	assert.Equal(t, "record", out["target"])
	assert.NotContains(t, out, "result")

	got := out["record"].(map[string]any)
	assert.Equal(t, "30", got["recordID"])
	assert.Equal(t, "active", got["values"].([]any)[0].(map[string]any)["value"])

	_, err = callScriptTool(t, h.exec, map[string]any{
		"script": activateScript, "namespace": "agent-sandbox", "module": "agent-contact", "record": "30", "eventType": "beforeUpdate",
	})
	require.NoError(t, err)
	assert.Equal(t, "testRecord:"+activateScript, be.gotCall)
	assert.Equal(t, "beforeUpdate", be.gotET)
}

func TestScriptExec_FailedRecordRunHasNoRecord(t *testing.T) {
	be := &fakeScriptBackend{
		st:     scriptCorredorStatus{Enabled: true},
		rec:    &cmpTypes.Record{ID: 30},
		recRun: finishedRun(corredor.RunFailed, "TypeError"),
		recErr: errors.New("TypeError"),
	}

	out, err := callScriptTool(t, newScriptHandler(be).exec, map[string]any{
		"script": activateScript, "namespace": "n", "module": "m", "record": "30",
	})
	require.NoError(t, err)
	assert.NotContains(t, out, "record")
	assert.Equal(t, "failed", out["run"].(map[string]any)["status"])
}
