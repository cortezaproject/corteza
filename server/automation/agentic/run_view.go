package agentic

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"time"

	autoService "github.com/crusttech/human/server/automation/service"
	autoTypes "github.com/crusttech/human/server/automation/types"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/weburl"
)

// The page a TAQ or workflow run's trace is drawn with in the chat.
const uiRunTrace = "ui://human/automation/run"

//go:embed mcpui/run_trace.gen.html
var uiRunTraceHTML []byte

// runViewMaxSteps bounds the rows a run view carries; a run's repeats are
// already folded, so only a TAQ or workflow with more steps than this is cut.
const runViewMaxSteps = 100

type (
	uiRegistrar interface {
		RegisterUIResource(ui hmcp.UIResource)
	}

	// runView is what the run page draws: the automation, how the run went,
	// and each step that ran, in the order it first ran.
	runView struct {
		Kind      string     `json:"kind"`
		Name      string     `json:"name"`
		Icon      string     `json:"icon,omitempty"`
		Color     string     `json:"color,omitempty"`
		URL       string     `json:"url,omitempty"`
		Status    string     `json:"status,omitempty"`
		StartedAt *time.Time `json:"startedAt,omitempty"`
		EndedAt   *time.Time `json:"endedAt,omitempty"`
		StartedBy string     `json:"startedBy,omitempty"`
		Steps     []runStep  `json:"steps"`
		More      int        `json:"more,omitempty"`
	}

	// runStep is one step of a run, its repeats folded in: how often it ran,
	// their time together and the first error one of them raised. Depth is
	// how many TAQ loops the step sits inside.
	runStep struct {
		Name     string  `json:"name"`
		Kind     string  `json:"kind,omitempty"`
		Function string  `json:"function,omitempty"`
		Depth    int     `json:"depth,omitempty"`
		Runs     int     `json:"runs"`
		Ms       float64 `json:"ms"`
		Error    string  `json:"error,omitempty"`
	}
)

// registerRunView serves the run page, where the registrar serves pages.
func registerRunView(reg toolRegistrar) {
	ui, ok := reg.(uiRegistrar)
	if !ok {
		return
	}
	ui.RegisterUIResource(hmcp.UIResource{
		URI:         uiRunTrace,
		Name:        "Run",
		Description: "Draws a TAQ or workflow run step by step from its execution trace.",
		HTML:        uiRunTraceHTML,
		Chat:        true,
	})
}

// runShown is what the chat draws a run's trace as, in words for the model.
const runShown = "a timeline of every step the run took, in order, with how often and how long each ran and the error under the step that failed"

// taqRunView is a TAQ run as the run page draws it. The run's row may be
// missing (older than the runs listed); its status and times then come from
// the frames.
func taqRunView(taq *autoTypes.NgAutomation, run *execTypes.ExecutionResult, frames []execTypes.StackFrame, fnName func(ref string) string) runView {
	v := runView{Kind: "taq", URL: weburl.TAQ(taq.ID), Steps: []runStep{}}
	steps := map[uint64]*autoTypes.NgAutomationStep{}
	for _, s := range taq.Steps {
		steps[s.ID] = s
	}
	triggers := map[string]string{}
	for _, tr := range taq.Triggers {
		if tr.Meta != nil {
			triggers[tr.Handle] = tr.Meta.Short
		}
	}
	if taq.Meta != nil {
		v.Name, v.Color = taq.Meta.Short, taq.Meta.Color
		if taq.Meta.Icon != nil && taq.Meta.Icon.Type == "name" {
			v.Icon = taq.Meta.Icon.Value
		}
	}
	if v.Name == "" {
		v.Name = taq.Handle
	}

	if run != nil {
		v.Status = string(run.Status)
		v.StartedAt, v.EndedAt = &run.StartedAt, run.EndedAt
	}

	depth := loopDepths(taq)
	index := map[uint64]int{}
	failed := false
	for _, f := range frames {
		ms := 0.0
		if f.EndedAt != nil {
			ms = float64(f.EndedAt.Sub(f.StartedAt).Microseconds()) / 1000
		}
		errText := ""
		if f.Error != nil {
			errText, failed = f.Error.Error(), true
		}

		if f.Kind == "trigger" {
			v.StartedBy = invokerName(f.Input)
		}
		key := f.StepID.Num()
		if f.Kind == "trigger" {
			key = 0
		}
		if i, ok := index[key]; ok {
			v.Steps[i].Runs++
			v.Steps[i].Ms += ms
			if v.Steps[i].Error == "" {
				v.Steps[i].Error = errText
			}
			continue
		}

		row := runStep{Kind: f.Kind, Depth: depth[key], Runs: 1, Ms: ms, Error: errText}
		if f.Kind == "trigger" {
			row.Name = triggers[f.Handle]
		} else if s := steps[f.StepID.Num()]; s != nil {
			row.Name = s.Meta.Short
			if s.Kind == "function" || s.Kind == "iterator" {
				row.Function = fnName(s.Ref)
			}
		}
		if row.Name == "" {
			row.Name, row.Function = cmp.Or(row.Function, f.Handle), ""
		}
		if len(v.Steps) == runViewMaxSteps {
			v.More++
			continue
		}
		index[key] = len(v.Steps)
		v.Steps = append(v.Steps, row)
	}

	if run == nil && len(frames) > 0 {
		v.StartedAt = &frames[0].StartedAt
		v.EndedAt = frames[len(frames)-1].EndedAt
		if failed {
			v.Status = "failed"
		}
	}
	return v
}

// loopDepths is how many loops each step of a TAQ sits inside. An iterator's
// first path leads into its body and its second out of the loop, so a step is
// inside the loop when the body reaches it and the exit does not. A frame's
// parent cannot say this: a loop body's frames name a frame the trace never
// records, and a stored run's frames name the step before.
func loopDepths(taq *autoTypes.NgAutomation) map[uint64]int {
	next := map[uint64][]uint64{}
	for _, p := range taq.Paths {
		if p != nil {
			next[p.ParentID] = append(next[p.ParentID], p.ChildID)
		}
	}
	reach := func(from, skip uint64) map[uint64]bool {
		seen := map[uint64]bool{}
		todo := []uint64{from}
		for len(todo) > 0 {
			at := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if at == skip || seen[at] {
				continue
			}
			seen[at] = true
			todo = append(todo, next[at]...)
		}
		return seen
	}

	depth := map[uint64]int{}
	for _, s := range taq.Steps {
		out := next[s.ID]
		if s.Kind != "iterator" || len(out) == 0 {
			continue
		}
		body := reach(out[0], s.ID)
		if len(out) > 1 {
			for id := range reach(out[1], s.ID) {
				delete(body, id)
			}
		}
		for id := range body {
			depth[id]++
		}
	}
	return depth
}

// workflowRunView is a workflow run as the run page draws it. A workflow's
// frames say neither how its trigger fired nor which loop a step ran in, so
// it has no start row and its steps stay at one level.
func workflowRunView(wf *autoTypes.Workflow, ses *autoTypes.Session, fnName func(ref string) string) runView {
	v := runView{Kind: "workflow", URL: weburl.Workflow(wf.ID), Steps: []runStep{}}
	if wf.Meta != nil {
		v.Name, v.Icon, v.Color = wf.Meta.Name, wf.Meta.Icon, wf.Meta.Color
	}
	if v.Name == "" {
		v.Name = wf.Handle
	}
	v.Status = ses.Status.String()
	v.StartedAt, v.EndedAt = &ses.CreatedAt, ses.CompletedAt

	steps := map[uint64]*autoTypes.WorkflowStep{}
	for _, s := range wf.Steps {
		steps[s.ID] = s
	}

	index := map[uint64]int{}
	for _, f := range ses.Stacktrace {
		if f == nil {
			continue
		}
		if i, ok := index[f.StepID]; ok {
			v.Steps[i].Runs++
			v.Steps[i].Ms += float64(f.StepTime)
			if v.Steps[i].Error == "" {
				v.Steps[i].Error = f.Error
			}
			continue
		}

		row := runStep{Runs: 1, Ms: float64(f.StepTime), Error: f.Error}
		if s := steps[f.StepID]; s != nil {
			row.Kind, row.Name = string(s.Kind), s.Meta.Name
			if s.Kind == autoTypes.WorkflowStepKindFunction || s.Kind == autoTypes.WorkflowStepKindIterator {
				row.Function = fnName(s.Ref)
			}
		}
		if row.Name == "" {
			row.Name, row.Function = row.Function, ""
		}
		if len(v.Steps) == runViewMaxSteps {
			v.More++
			continue
		}
		index[f.StepID] = len(v.Steps)
		v.Steps = append(v.Steps, row)
	}
	return v
}

// invokerName is who started a TAQ run, from its trigger frame's input: the
// engine's typed values, or the JSON a stored frame was read back from.
func invokerName(input any) string {
	var in struct {
		Invoker struct {
			Value struct {
				Name string `json:"name"`
			} `json:"@value"`
		} `json:"invoker"`
	}
	raw, err := json.Marshal(input)
	if err != nil || json.Unmarshal(raw, &in) != nil {
		return ""
	}
	return in.Invoker.Value.Name
}

// taqFunctionName is a TAQ function's name as the builder shows it.
func taqFunctionName(ref string) string {
	if fn, ok := autoService.ConstructLibrary().Function(ref); ok && fn.Meta != nil {
		return fn.Meta.Short
	}
	return ""
}

// workflowFunctionName is a workflow function's name as the editor shows it.
func workflowFunctionName(ref string) string {
	if fn := autoService.Registry().Function(ref); fn != nil && fn.Meta != nil {
		return fn.Meta.Short
	}
	return ""
}
