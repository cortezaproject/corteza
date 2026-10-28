package rest

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/rest/request"
	cmpAutomation "github.com/crusttech/human/server/compose/automation"
	"github.com/stretchr/testify/require"
)

type (
	scriptTestAC struct {
		ngAutomationAccessControl
		create  bool
		builds  uint64
		checked []uint64
	}

	scriptTesterStub struct {
		got *cmpAutomation.ScriptTestRequest
	}
)

func (ac *scriptTestAC) CanCreateNgAutomation(context.Context) bool { return ac.create }

func (ac *scriptTestAC) CanBuildInProject(_ context.Context, projectID uint64) bool {
	ac.checked = append(ac.checked, projectID)
	return projectID != 0 && projectID == ac.builds
}

func (ac *scriptTestAC) CanTestScript(ctx context.Context, projectID uint64) bool {
	return ac.CanCreateNgAutomation(ctx) || ac.CanBuildInProject(ctx, projectID)
}

func (s *scriptTesterStub) TestScript(_ context.Context, req cmpAutomation.ScriptTestRequest) (*cmpAutomation.ScriptTestResult, error) {
	s.got = &req
	return &cmpAutomation.ScriptTestResult{DryRun: true}, nil
}

func scriptTestCtrl(ac *scriptTestAC) (NgAutomation, *scriptTesterStub) {
	stub := &scriptTesterStub{}
	return NgAutomation{ac: ac, scripts: func() cmpAutomation.ScriptTester { return stub }}, stub
}

// TL;DR: a project's builders may test its scripts; outside a project only
// whoever may create TAQs.
func TestNgAutomationScriptTest_Permission(t *testing.T) {
	ctx := context.Background()

	ctrl, stub := scriptTestCtrl(&scriptTestAC{builds: 5})
	_, err := ctrl.ScriptTest(ctx, &request.NgAutomationScriptTest{Source: "function exec() {}", ProjectID: 5})
	require.NoError(t, err)
	require.NotNil(t, stub.got)

	ctrl, stub = scriptTestCtrl(&scriptTestAC{builds: 5})
	_, err = ctrl.ScriptTest(ctx, &request.NgAutomationScriptTest{Source: "function exec() {}", ProjectID: 6})
	require.Error(t, err, "a builder of another project may not")
	require.Nil(t, stub.got)

	ctrl, _ = scriptTestCtrl(&scriptTestAC{builds: 5})
	_, err = ctrl.ScriptTest(ctx, &request.NgAutomationScriptTest{Source: "function exec() {}"})
	require.Error(t, err, "a project builder may not outside a project")

	ctrl, stub = scriptTestCtrl(&scriptTestAC{create: true})
	_, err = ctrl.ScriptTest(ctx, &request.NgAutomationScriptTest{Source: "function exec() {}"})
	require.NoError(t, err)
	require.NotNil(t, stub.got)
}

func TestNgAutomationScriptTest_Input(t *testing.T) {
	ctx := context.Background()
	ctrl, stub := scriptTestCtrl(&scriptTestAC{create: true})

	_, err := ctrl.ScriptTest(ctx, &request.NgAutomationScriptTest{
		Source:  "function exec() {}",
		Args:    json.RawMessage(`{"limit": 3, "who": "ann"}`),
		Records: json.RawMessage(`{"record": {"namespaceID": "1", "moduleID": 2, "recordID": "414213562373095048"}}`),
		Timeout: 2,
	})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"limit": float64(3), "who": "ann"}, stub.got.Args)
	require.Equal(t, cmpAutomation.ScriptTestRecord{NamespaceID: 1, ModuleID: 2, RecordID: 414213562373095048}, stub.got.Records["record"])
	require.Equal(t, 2*time.Second, stub.got.Timeout)

	for name, r := range map[string]*request.NgAutomationScriptTest{
		"timeout over 30":  {Source: "x", Timeout: 31},
		"args not object":  {Source: "x", Args: json.RawMessage(`[1]`)},
		"record ID absent": {Source: "x", Records: json.RawMessage(`{"r": {"namespaceID": "1", "moduleID": "2"}}`)},
		"record ID bad":    {Source: "x", Records: json.RawMessage(`{"r": {"namespaceID": "1", "moduleID": "2", "recordID": "abc"}}`)},
	} {
		_, err = ctrl.ScriptTest(ctx, r)
		require.Error(t, err, name)
	}
}
