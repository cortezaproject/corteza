package agentic

import (
	"errors"
	"fmt"
	"testing"
	"time"

	autoTypes "github.com/crusttech/human/server/automation/types"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var runFns = map[string]string{"notificationSend": "Send Notification", "ngEmailSend": "Send Email", "loopSequence": "Count"}

func runFn(ref string) string { return runFns[ref] }

func taqStep(sid uint64, handle, short, kind, ref string) *autoTypes.NgAutomationStep {
	return &autoTypes.NgAutomationStep{ID: sid, Handle: handle, Kind: kind, Ref: ref, Meta: autoTypes.NgAutomationStepMeta{Short: short}}
}

// frame is a TAQ frame that ran for ms milliseconds from at.
func frame(at time.Time, step uint64, parent uint64, handle, kind string, ms int, err error) execTypes.StackFrame {
	end := at.Add(time.Duration(ms) * time.Millisecond)
	f := execTypes.StackFrame{StepID: id.MustNumID(step), Handle: handle, Kind: kind, StartedAt: at, EndedAt: &end, Error: err}
	if parent != 0 {
		f.ParentID = id.MustNumID(parent)
	}
	return f
}

func path(from, to uint64) *autoTypes.NgAutomationPath {
	return &autoTypes.NgAutomationPath{ParentID: from, ChildID: to}
}

func quoteApproval() *autoTypes.NgAutomation {
	return &autoTypes.NgAutomation{
		ID: 7, Handle: "quote_approval",
		Meta:     &autoTypes.NgAutomationMeta{Short: "Quote approval", Color: "violet", Icon: &autoTypes.NgAutomationIcon{Type: "name", Value: "pi pi-bolt"}},
		Triggers: autoTypes.NgAutomationTriggerSet{{Handle: "run", Meta: &autoTypes.NgTriggerMeta{Short: "Manual"}}},
		Steps: autoTypes.NgAutomationStepSet{
			taqStep(1, "notify_owner", "Tell the deal owner", "function", "notificationSend"),
			taqStep(2, "email_approver", "Email the approver", "function", "ngEmailSend"),
		},
		Paths: autoTypes.NgAutomationPathSet{path(1001, 1), path(1, 2)},
	}
}

func TestTaqRunViewNamesStepsAndKeepsTheError(t *testing.T) {
	at := time.Date(2026, 12, 3, 10, 11, 46, 0, time.UTC)
	trigger := frame(at, 0, 0, "run", "trigger", 0, nil)
	trigger.Input = map[string]any{"invoker": map[string]any{"@type": "User", "@value": map[string]any{"name": "Maja Novak"}}}
	fail := errors.New(`expression "approver.email" failed: no such key 'approver'`)
	end := at.Add(6 * time.Millisecond)

	v := taqRunView(quoteApproval(), &execTypes.ExecutionResult{Status: "failed", StartedAt: at, EndedAt: &end}, []execTypes.StackFrame{
		trigger,
		frame(at, 1, 0, "notify_owner", "function", 4, nil),
		frame(at, 2, 0, "email_approver", "function", 1, fail),
	}, runFn)

	assert.Equal(t, "taq", v.Kind)
	assert.Equal(t, "Quote approval", v.Name)
	assert.Equal(t, "pi pi-bolt", v.Icon)
	assert.Equal(t, "violet", v.Color)
	assert.Contains(t, v.URL, "/taq/builder/7")
	assert.Equal(t, "failed", v.Status)
	assert.Equal(t, "Maja Novak", v.StartedBy)
	assert.Equal(t, &end, v.EndedAt)
	assert.Equal(t, []runStep{
		{Name: "Manual", Kind: "trigger", Runs: 1},
		{Name: "Tell the deal owner", Kind: "function", Function: "Send Notification", Runs: 1, Ms: 4},
		{Name: "Email the approver", Kind: "function", Function: "Send Email", Runs: 1, Ms: 1, Error: fail.Error()},
	}, v.Steps)
}

func TestTaqRunViewFoldsALoopUnderItsIterator(t *testing.T) {
	at := time.Now()
	taq := &autoTypes.NgAutomation{
		ID: 8, Handle: "three_rounds",
		Steps: autoTypes.NgAutomationStepSet{
			taqStep(1, "rounds", "Three rounds", "iterator", "loopSequence"),
			taqStep(2, "ping", "", "function", "notificationSend"),
			taqStep(3, "done", "", "termination", ""),
		},
		// The iterator's first path is its body, the second its exit.
		Paths: autoTypes.NgAutomationPathSet{path(1001, 1), path(1, 2), path(1, 3)},
	}
	// A loop body's frames name a parent frame the trace never records.
	v := taqRunView(taq, nil, []execTypes.StackFrame{
		frame(at, 1, 0, "rounds", "iterator", 1, nil),
		frame(at, 2, 99, "ping", "function", 2, nil),
		frame(at, 2, 99, "ping", "function", 3, nil),
		frame(at, 2, 99, "ping", "function", 4, nil),
		frame(at, 3, 0, "done", "termination", 0, nil),
	}, runFn)

	assert.Equal(t, "three_rounds", v.Name, "a TAQ without a name goes by its handle")
	assert.Equal(t, []runStep{
		{Name: "Three rounds", Kind: "iterator", Function: "Count", Runs: 1, Ms: 1},
		{Name: "Send Notification", Kind: "function", Depth: 1, Runs: 3, Ms: 9},
		{Name: "done", Kind: "termination", Runs: 1},
	}, v.Steps, "an unnamed step goes by its function, else its handle; each pass of a loop is one row")
	assert.Empty(t, v.Status, "a run without its row and without an error has no known status")
	assert.Equal(t, at, *v.StartedAt)
}

// TL;DR: a stored run's frames name the frame before as their parent; that
// is no loop, and the steps stay at the top.
func TestTaqRunViewKeepsAStoredRunFlat(t *testing.T) {
	at := time.Now()
	first := frame(at, 1, 0, "notify_owner", "function", 3, nil)
	first.ID = id.MustNumID(70)
	v := taqRunView(quoteApproval(), nil, []execTypes.StackFrame{
		first,
		frame(at, 2, 70, "email_approver", "function", 1, errors.New("boom")),
	}, runFn)
	require.Len(t, v.Steps, 2)
	assert.Zero(t, v.Steps[1].Depth)
}

func TestLoopDepthsNestsALoopInALoop(t *testing.T) {
	taq := &autoTypes.NgAutomation{
		Steps: autoTypes.NgAutomationStepSet{
			taqStep(1, "outer", "", "iterator", "loopSequence"),
			taqStep(2, "inner", "", "iterator", "loopSequence"),
			taqStep(3, "work", "", "function", "x"),
			taqStep(4, "after_inner", "", "function", "x"),
			taqStep(5, "after_outer", "", "function", "x"),
		},
		Paths: autoTypes.NgAutomationPathSet{
			path(1001, 1), path(1, 2), path(1, 5), path(2, 3), path(2, 4),
		},
	}
	assert.Equal(t, map[uint64]int{2: 1, 3: 2, 4: 1}, loopDepths(taq))
}

func TestTaqRunViewWithoutItsRowFailsOnAnError(t *testing.T) {
	at := time.Now()
	v := taqRunView(quoteApproval(), nil, []execTypes.StackFrame{
		frame(at, 2, 0, "email_approver", "function", 1, errors.New("boom")),
	}, runFn)
	assert.Equal(t, "failed", v.Status)
}

func TestTaqRunViewWithoutFrames(t *testing.T) {
	v := taqRunView(quoteApproval(), &execTypes.ExecutionResult{Status: "completed"}, nil, runFn)
	assert.Equal(t, "completed", v.Status)
	assert.NotNil(t, v.Steps, "no steps is an empty list the page can tell apart from a missing one")
	assert.Empty(t, v.Steps)
}

func TestTaqRunViewCutsPastTheCap(t *testing.T) {
	taq := &autoTypes.NgAutomation{ID: 9}
	var frames []execTypes.StackFrame
	for i := 1; i <= runViewMaxSteps+5; i++ {
		taq.Steps = append(taq.Steps, taqStep(uint64(i), fmt.Sprintf("s%d", i), "", "function", "x"))
		frames = append(frames, frame(time.Now(), uint64(i), 0, fmt.Sprintf("s%d", i), "function", 1, nil))
	}
	v := taqRunView(taq, nil, frames, runFn)
	assert.Len(t, v.Steps, runViewMaxSteps)
	assert.Equal(t, 5, v.More)
}

func TestWorkflowRunView(t *testing.T) {
	at := time.Now()
	done := at.Add(time.Second)
	wf := &autoTypes.Workflow{
		ID: 11, Handle: "quote_flow",
		Meta: &autoTypes.WorkflowMeta{Name: "Quote flow", Icon: "pi pi-sitemap", Color: "teal"},
		Steps: autoTypes.WorkflowStepSet{
			{ID: 1, Kind: autoTypes.WorkflowStepKindFunction, Ref: "ngEmailSend", Meta: autoTypes.WorkflowStepMeta{Name: "Email the approver"}},
			{ID: 2, Kind: autoTypes.WorkflowStepKindFunction, Ref: "notificationSend"},
			{ID: 3, Kind: autoTypes.WorkflowStepKindGateway},
		},
	}
	ses := &autoTypes.Session{
		Status: autoTypes.SessionFailed, CreatedAt: at, CompletedAt: &done,
		Stacktrace: autoTypes.Stacktrace{
			{StepID: 3, StepTime: 1},
			{StepID: 2, StepTime: 5},
			{StepID: 2, StepTime: 7},
			{StepID: 1, StepTime: 2, Error: "smtp: 550 mailbox unavailable"},
		},
	}
	v := workflowRunView(wf, ses, runFn)

	require.Equal(t, "workflow", v.Kind)
	assert.Equal(t, "Quote flow", v.Name)
	assert.Equal(t, "pi pi-sitemap", v.Icon)
	assert.Contains(t, v.URL, "/workflow/11/edit")
	assert.Equal(t, "failed", v.Status)
	assert.Equal(t, &done, v.EndedAt)
	assert.Equal(t, []runStep{
		{Kind: "gateway", Runs: 1, Ms: 1},
		{Name: "Send Notification", Kind: "function", Runs: 2, Ms: 12},
		{Name: "Email the approver", Kind: "function", Function: "Send Email", Runs: 1, Ms: 2, Error: "smtp: 550 mailbox unavailable"},
	}, v.Steps)
}
