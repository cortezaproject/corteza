package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"strconv"
	"strings"

	autoService "github.com/crusttech/human/server/automation/service"
	autoTypes "github.com/crusttech/human/server/automation/types"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type (
	// toolRegistrar is shared by every handler in this package; it lives here
	// rather than in a file of its own because taq is the package's first
	// handler.
	toolRegistrar interface {
		RegisterTool(tool mcp.Tool, title string, handler server.ToolHandlerFunc, opts ...hmcp.RegisterOption)
	}

	taqHandler struct {
		reg toolRegistrar
	}
)

// Declarations for these handlers are in taq_tools.go, in the same order.
func TAQHandler(reg toolRegistrar) *taqHandler {
	h := &taqHandler{reg: reg}
	h.register()
	h.registerScriptTest()
	return h
}

// taqItem is the compact projection returned by list mode. A single-item
// lookup returns the service type unchanged; a list must not, because every
// TAQ carries its full trigger, step and path graph and one graph per row
// would flood the caller's context.
type taqItem struct {
	src          toolkit.Resource
	AutomationID string   `json:"automationID"`
	Handle       string   `json:"handle"`
	Name         string   `json:"name"`
	Enabled      bool     `json:"enabled"`
	Labels       []string `json:"labels,omitempty"`
}

func (h *taqHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// Reference param is never Required, so an empty ref means "list".
	if ref := taqRef(args); ref != "" {
		taq, err := h.resolve(ctx, ref)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(taq, taqLinks(taq))
	}

	query := toolkit.Str(args, "query")

	f := autoTypes.NgAutomationFilter{Query: query, ProjectID: projectlink.From(ctx)}
	if toolkit.Bool(args, "includeDisabled") {
		f.Disabled = filter.StateInclusive
	}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := autoService.DefaultNgAutomation.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("TAQ list", err)
	}

	// The query matches the handle or the name, and handles are slugs, so a
	// human-shaped query ("my taq") can miss a TAQ its slug would find.
	if len(set) == 0 && query != "" {
		if slugQuery := strings.ReplaceAll(strings.ToLower(query), " ", "_"); slugQuery != query {
			f.Query = slugQuery
			if set, out, err = autoService.DefaultNgAutomation.Search(ctx, f); err != nil {
				return nil, toolkit.Errf("TAQ list", err)
			}
		}
	}

	items := make([]taqItem, 0, len(set))
	for _, taq := range set {
		item := taqItem{
			src:          taq,
			AutomationID: strconv.FormatUint(taq.ID, 10),
			Handle:       taq.Handle,
			Enabled:      taq.Enabled,
			Labels:       labelargs.Keys(taq.Labels),
		}
		if taq.Meta != nil {
			item.Name = taq.Meta.Short
		}
		items = append(items, item)
	}

	// The cursor value, not its String(): String is a debug rendering, while
	// parseCursor expects the base64 form MarshalJSON emits. Nil marshals to
	// null, so the last page is safe.
	return toolkit.JSONResult(map[string]any{
		"taqs":           items,
		"nextPageCursor": out.NextPage,
	})
}

// taqWriteResult is what create and update return.
//
// The service stores a TAQ whose graph does not validate — at HTTP success,
// with the defects reported in Issues — and skips registering it with the
// runtime. Echoing Issues verbatim is therefore the entire feedback loop, and a
// result that only said "created" would be actively misleading. Runnable states
// out loud what Issues implies, because the consequence is not obvious from the
// issue list: any issue at all, of any severity, means exec cannot find the
// executable.
//
// Triggers and steps come back trimmed rather than whole: the full graph is
// what automation_taq_lookup is for, and echoing it here would double the size
// of every write for nothing. The IDs are the part the caller cannot get any
// other way — a trigger ID minted by the service on create is needed to author
// a path to it later.
type taqWriteResult struct {
	AutomationID string                         `json:"automationID"`
	Handle       string                         `json:"handle"`
	Name         string                         `json:"name"`
	Enabled      bool                           `json:"enabled"`
	Labels       []string                       `json:"labels,omitempty"`
	Runnable     bool                           `json:"runnable"`
	Triggers     []taqTriggerItem               `json:"triggers"`
	Steps        []taqStepItem                  `json:"steps"`
	Issues       autoTypes.NgAutomationIssueSet `json:"issues,omitempty"`
	DroppedSteps []string                       `json:"droppedSteps,omitempty"`
	Note         string                         `json:"note,omitempty"`
}

type taqTriggerItem struct {
	TriggerID    string `json:"triggerID"`
	Handle       string `json:"handle"`
	ResourceType string `json:"resourceType"`
	EventType    string `json:"eventType"`
	Enabled      bool   `json:"enabled"`
}

type taqStepItem struct {
	StepID string `json:"stepID"`
	Handle string `json:"handle"`
	Kind   string `json:"kind"`
	Ref    string `json:"ref,omitempty"`
}

func (h *taqHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	taqHandle, err := toolkit.ReqStr(args, "handle")
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	// Meta is where the name lives — Meta.Short, not a Name field — and the
	// service rejects a nil Meta or an empty Short outright.
	newTaq := &autoTypes.NgAutomation{
		Handle: taqHandle,
		Meta: &autoTypes.NgAutomationMeta{
			Short:       name,
			Description: toolkit.Str(args, "description"),
		},
		// Enabled gates both trigger registration and exec, so a TAQ created
		// without it could not even be tested. Default to live and say so in
		// the description rather than hand back something inert.
		Enabled:   true,
		ProjectID: projectlink.From(ctx),
	}
	if err = applyTaqIcon(newTaq.Meta, args); err != nil {
		return nil, err
	}
	if v, present := toolkit.OptBool(args, "enabled"); present {
		newTaq.Enabled = v
	}
	if newTaq.RunAs, err = toolkit.ID(args, "runAs"); err != nil {
		return nil, err
	}
	if newTaq.Labels, err = labelargs.Apply(ctx, args, newTaq.ProjectID, newTaq); err != nil {
		return nil, err
	}

	if _, err = toolkit.JSONArg(args, "triggers", "triggers", &newTaq.Triggers); err != nil {
		return nil, taqTriggersErr(err)
	}
	enableUnsaidTriggers(args["triggers"], newTaq.Triggers)
	if _, err = toolkit.JSONArg(args, "steps", "steps", &newTaq.Steps); err != nil {
		return nil, err
	}
	if _, err = toolkit.JSONArg(args, "paths", "paths", &newTaq.Paths); err != nil {
		return nil, err
	}

	if err = prepSteps(newTaq.Steps); err != nil {
		return nil, err
	}
	submitted := stepIDs(newTaq.Steps)

	taq, err := autoService.DefaultNgAutomation.Create(ctx, newTaq)
	if err != nil {
		return nil, toolkit.Errf("TAQ create", err)
	}

	return toolkit.JSONResultWith(taqWriteResultOf(taq, submitted), taqLinks(taq))
}

func (h *taqHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	taqRef, err := toolkit.ReqRef(args, "taq")
	if err != nil {
		return nil, err
	}

	current, err := h.resolve(ctx, taqRef)
	if err != nil {
		return nil, err
	}

	// Read-modify-write, because the service's update is only half sparse:
	// handleUpdate nil-guards Meta, Scope, Triggers, Steps, Paths and Labels but
	// assigns Handle, Enabled, KeepSessions, RunAs and OwnedBy straight across
	// from whatever it is given. A payload carrying only the fields the caller
	// named would clear the owner, the run-as user and the run retention, and
	// be rejected for an invalid empty handle. The optimistic-lock stamp is the
	// caller's 'updatedAt' argument, set below, never the loaded one.
	upd := &autoTypes.NgAutomation{
		ID:           current.ID,
		Handle:       current.Handle,
		Enabled:      current.Enabled,
		KeepSessions: current.KeepSessions,
		RunAs:        current.RunAs,
		OwnedBy:      current.OwnedBy,
		Labels:       current.Labels,
		Scope:        current.Scope,
	}

	// A copy of the stored meta, not the pointer: Update rejects a nil Meta or
	// an empty Short outright, so the current values have to be carried over,
	// and writing through the loaded pointer would mutate the object
	// handleUpdate then compares against to decide whether anything changed.
	upd.Meta = &autoTypes.NgAutomationMeta{}
	if current.Meta != nil {
		meta := *current.Meta
		upd.Meta = &meta
	}

	if v, present := toolkit.OptStr(args, "handle"); present {
		upd.Handle = v
	}
	if v, present := toolkit.OptStr(args, "name"); present {
		if v == "" {
			return nil, fmt.Errorf("name cannot be cleared: a TAQ must have a name, so omit 'name' to keep the current one")
		}
		upd.Meta.Short = v
	}
	if v, present := toolkit.OptStr(args, "description"); present {
		upd.Meta.Description = v
	}
	if err = applyTaqIcon(upd.Meta, args); err != nil {
		return nil, err
	}
	if v, present := toolkit.OptBool(args, "enabled"); present {
		upd.Enabled = v
	}
	if raw, given := args["runAs"]; given && raw != nil {
		if upd.RunAs, err = toolkit.ID(args, "runAs"); err != nil {
			return nil, err
		}
	}
	if upd.Labels, err = labelargs.Apply(ctx, args, current.ProjectID, upd); err != nil {
		return nil, err
	}

	// Absent leaves a collection alone, [] clears it (CONVENTIONS.md §8.2).
	// That is the service's own rule — handleUpdate branches on a nil slice —
	// so the two only agree if an omitted param stays nil here.
	if _, err = toolkit.JSONArg(args, "triggers", "triggers", &upd.Triggers); err != nil {
		return nil, taqTriggersErr(err)
	}
	enableUnsaidTriggers(args["triggers"], upd.Triggers)
	if _, err = toolkit.JSONArg(args, "steps", "steps", &upd.Steps); err != nil {
		return nil, err
	}
	if _, err = toolkit.JSONArg(args, "paths", "paths", &upd.Paths); err != nil {
		return nil, err
	}

	if err = prepSteps(upd.Steps); err != nil {
		return nil, err
	}
	submitted := stepIDs(upd.Steps)

	if upd.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	taq, err := autoService.DefaultNgAutomation.Update(ctx, upd)
	if err != nil {
		return nil, toolkit.Errf("TAQ update", err)
	}

	return toolkit.JSONResultWith(taqWriteResultOf(taq, submitted), taqLinks(taq))
}

// undelete takes an ID rather than the ID-or-handle 'taq' reference every other
// tool here accepts, because resolve cannot reach a deleted TAQ by handle:
// NgAutomationFilter defaults Deleted to StateExcluded, so the handle search
// would report "not found" for exactly the TAQs this tool exists to restore.
// The ID goes straight to the service, which loads deleted rows.
func (h *taqHandler) del(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// Every other operation on a live TAQ takes an ID or a handle under "taq";
	// requiring a numeric "taqID" only here made callers reach for the wrong
	// name. "taqID" stays accepted so existing callers keep working.
	taq, err := h.resolve(ctx, taqRef(args))
	if err != nil {
		return nil, err
	}

	if err := autoService.DefaultNgAutomation.DeleteByID(ctx, taq.ID); err != nil {
		return nil, toolkit.Errf("TAQ delete", err)
	}
	return toolkit.Done("TAQ %d deleted", taq.ID), nil
}

func (h *taqHandler) undelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	taqID, err := toolkit.ReqID(args, "taq")
	if err != nil {
		return nil, err
	}

	if err = autoService.DefaultNgAutomation.UndeleteByID(ctx, taqID); err != nil {
		return nil, toolkit.Errf("TAQ undelete", err)
	}
	return toolkit.Done("TAQ %d restored", taqID), nil
}

func (h *taqHandler) exec(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	taqRef, err := toolkit.ReqStr(args, "taq")
	if err != nil {
		return nil, err
	}

	taq, err := h.resolve(ctx, taqRef)
	if err != nil {
		return nil, err
	}

	params := autoTypes.NgAutomationExecParams{
		EntryPoint: toolkit.Str(args, "entryPoint"),
		Trace:      toolkit.Bool(args, "trace"),
	}

	if inputMap, err := parseInput(args["input"]); err != nil {
		return nil, err
	} else if inputMap != nil {
		inputMap, err = h.validateAndFixInput(ctx, taq, params.EntryPoint, inputMap)
		if err != nil {
			return nil, err
		}

		vars, err := expr.NewVars(inputMap)
		if err != nil {
			return nil, toolkit.Errf("input vars build", err)
		}
		params.Input = vars
	}

	result, err := autoService.DefaultNgAutomation.ExecAndWait(ctx, taq.ID, params)
	if err != nil {
		return nil, toolkit.Errf("TAQ execution", err)
	}
	return toolkit.JSONResult(result)
}

func (h *taqHandler) executions(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	taqRef, err := toolkit.ReqStr(args, "taq")
	if err != nil {
		return nil, err
	}

	taq, err := h.resolve(ctx, taqRef)
	if err != nil {
		return nil, err
	}

	results, err := autoService.DefaultNgAutomation.GetExecutions(ctx, taq.ID)
	if err != nil {
		return nil, toolkit.Errf("TAQ execution list", err)
	}
	return toolkit.JSONResult(results)
}

func (h *taqHandler) executionTrace(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	taqRef, err := toolkit.ReqStr(args, "taq")
	if err != nil {
		return nil, err
	}

	taq, err := h.resolve(ctx, taqRef)
	if err != nil {
		return nil, err
	}

	execID, err := toolkit.ReqID(args, "executionID")
	if err != nil {
		return nil, err
	}

	trace, err := autoService.DefaultNgAutomation.GetExecutionTrace(ctx, taq.ID, execID, 0)
	if err != nil {
		return nil, toolkit.Errf("TAQ execution trace", err)
	}
	res, err := toolkit.JSONResult(newTaqTraceResult(trace))
	if err != nil {
		return nil, err
	}
	return hmcp.WithViewShown(hmcp.WithViewData(res, taqRunView(taq, taqRun(ctx, taq.ID, execID), trace, taqFunctionName)), runShown), nil
}

// taqRun is the listed run with this ID, or nil when it is older than the
// runs listed or the list cannot be read.
func taqRun(ctx context.Context, taqID, execID uint64) *execTypes.ExecutionResult {
	runs, err := autoService.DefaultNgAutomation.GetExecutions(ctx, taqID)
	if err != nil {
		return nil
	}
	for _, r := range runs {
		if r.ExecutionID.Num() == execID {
			return r
		}
	}
	return nil
}

// taqTraceResult lifts step failures out of the frame list.
//
// A frame records the failure verbatim under "error" — the expression that did
// not evaluate, the parameter that was unknown — and the run is marked failed.
// What stays quiet is the other side: the write that triggered it succeeded and
// returned normally, so the failure is only ever visible to someone who comes
// looking here. The frames are long enough that an error nested in one is easy
// to scroll past, so the failed steps are named up front.
type taqTraceResult struct {
	Frames []execTypes.StackFrame `json:"frames"`
	Failed []taqTraceFailure      `json:"failedSteps,omitempty"`
	Note   string                 `json:"note,omitempty"`
}

type taqTraceFailure struct {
	// id.ID marshals itself to the same quoted form the frame uses; stringifying
	// it by hand yields a value with its quotes baked into the text.
	StepID id.ID  `json:"stepID"`
	Handle string `json:"handle,omitempty"`
	Kind   string `json:"kind,omitempty"`
	Error  string `json:"error"`
}

func newTaqTraceResult(frames []execTypes.StackFrame) taqTraceResult {
	out := taqTraceResult{Frames: frames}

	for _, f := range frames {
		if f.Error == nil {
			continue
		}
		out.Failed = append(out.Failed, taqTraceFailure{
			StepID: f.StepID,
			Handle: f.Handle,
			Kind:   f.Kind,
			Error:  f.Error.Error(),
		})
	}

	switch {
	case len(out.Failed) > 0:
		out.Note = "A step failed, so this run is marked failed — but whatever triggered it did " +
			"not fail with it: a record write that fires a failing automation still saves and returns " +
			"normally, so nothing surfaces this to whoever made the change. Each message under " +
			"failedSteps is the exact failure; a step that could not resolve its arguments also has " +
			"\"args\": null."
	case len(frames) == 0:
		out.Note = "No frames: the run was not traced, the trace has expired, or nothing ran. Only a " +
			"run started with 'trace' keeps every step, in memory for 30 minutes; a failed run keeps its " +
			"last steps; any other run keeps none. Re-run it with 'trace' to see its steps."
	default:
		out.Note = "No step reported an error. A frame proves the step ran with the arguments under " +
			"\"args\", not that it had its effect — verify any visible effect separately."
	}

	return out
}

func parseInput(raw interface{}) (map[string]interface{}, error) {
	if raw == nil {
		return nil, nil
	}
	switch v := raw.(type) {
	case string:
		if v == "" {
			return nil, nil
		}
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(v), &m); err != nil {
			return nil, fmt.Errorf("invalid input JSON: %w", err)
		}
		return m, nil
	case map[string]interface{}:
		return v, nil
	default:
		return nil, fmt.Errorf("invalid input: expected JSON string or object")
	}
}

// prepSteps checks a submitted step set before anything is written.
//
// Kind is a plain string on the generated type where Workflow has a typed enum,
// so nothing downstream stops a workflow kind being stored: it converts to
// nothing, the step drops out of the executable graph, and what the caller gets
// back is an issue about a step they thought was fine. Rejecting here turns
// that into a refused call naming the six kinds that do exist, which matters
// because a caller who has just authored a workflow will reach for
// "expressions".
//
// Results are dropped because the converter overwrites them from the function
// definition on the very object it then persists — anything a caller sends is
// silently replaced, so the tool does not offer the field and does not carry it.
func prepSteps(steps autoTypes.NgAutomationStepSet) error {
	for i, s := range steps {
		if s == nil {
			return fmt.Errorf("step %d is null", i)
		}

		if !autoTypes.IsValidNgAutomationStepKind(s.Kind) {
			return fmt.Errorf(
				"step %d has unsupported kind %q: a TAQ step kind is one of %s. TAQ and workflow step kinds are not interchangeable — \"expressions\" in particular exists only on a workflow",
				i, s.Kind, strings.Join(autoTypes.NgAutomationStepKinds, ", "),
			)
		}

		s.Results = nil
	}

	return nil
}

func stepIDs(steps autoTypes.NgAutomationStepSet) []string {
	out := make([]string, 0, len(steps))
	for _, s := range steps {
		if s != nil {
			out = append(out, strconv.FormatUint(s.ID, 10))
		}
	}
	return out
}

// taqWriteResultOf projects what the service returned, and diffs the steps that
// came back against the ones that went in.
//
// The diff is a second net rather than the primary one. A step that fails
// conversion is now reported as a step.invalid issue, which is the real signal;
// the service also echoes the submitted set today, so in practice this finds
// nothing. It stays because a step silently vanishing from a TAQ was invisible
// for a long time and cost real hours, and the check is three lines.
func taqWriteResultOf(taq *autoTypes.NgAutomation, submitted []string) taqWriteResult {
	out := taqWriteResult{
		AutomationID: strconv.FormatUint(taq.ID, 10),
		Handle:       taq.Handle,
		Enabled:      taq.Enabled,
		Labels:       labelargs.Keys(taq.Labels),
		Issues:       taq.Issues,
		Runnable:     taq.Enabled && len(taq.Issues) == 0,
		Triggers:     make([]taqTriggerItem, 0, len(taq.Triggers)),
		Steps:        make([]taqStepItem, 0, len(taq.Steps)),
	}

	if taq.Meta != nil {
		out.Name = taq.Meta.Short
	}

	for _, t := range taq.Triggers {
		if t == nil {
			continue
		}
		out.Triggers = append(out.Triggers, taqTriggerItem{
			TriggerID:    strconv.FormatUint(t.ID, 10),
			Handle:       t.Handle,
			ResourceType: t.ResourceType,
			EventType:    t.EventType,
			Enabled:      t.Enabled,
		})
	}

	stored := make(map[string]bool, len(taq.Steps))
	for _, s := range taq.Steps {
		if s == nil {
			continue
		}
		id := strconv.FormatUint(s.ID, 10)
		stored[id] = true
		out.Steps = append(out.Steps, taqStepItem{
			StepID: id,
			Handle: s.Handle,
			Kind:   s.Kind,
			Ref:    s.Ref,
		})
	}

	for _, id := range submitted {
		if !stored[id] {
			out.DroppedSteps = append(out.DroppedSteps, id)
		}
	}

	var notes []string
	if len(out.DroppedSteps) > 0 {
		notes = append(notes, fmt.Sprintf(
			"steps %s were submitted but are not in the stored TAQ.",
			strings.Join(out.DroppedSteps, ", "),
		))
	}

	switch {
	case len(taq.Issues) > 0:
		notes = append(notes, "Stored, but NOT registered with the automation runtime: any issue at all, "+
			"of any severity, blocks registration, so automation_taq_exec refuses it, listing the issues, "+
			"until every issue above is resolved. Fix them with automation_taq_update.")
		notes = append(notes, catalogueHints(taq.Issues)...)
	case !taq.Enabled:
		notes = append(notes, "Stored and valid, but disabled: its triggers are not listening and "+
			"automation_taq_exec refuses it unless the run is traced. Test it with automation_taq_exec and "+
			"'trace', then set enabled to true to make it live.")
	default:
		notes = append(notes, "Registered with the automation runtime. Storing is not proof of working: run it "+
			"with automation_taq_exec and 'trace', then read automation_taq_execution_trace, because exec reports the status "+
			"and what the End returned, not what each step did. A \"completed\" status with no step frames in the trace — nothing, or only the trigger "+
			"frame — means no step ran. A frame carries the arguments it resolved under \"args\" and its "+
			"results under \"output\": read \"args\" to confirm an expression evaluated to what you "+
			"meant. It proves the step ran, not that it had its effect, so verify any visible effect "+
			"separately. An iterator that matched nothing still records a frame; only the absence of "+
			"body frames after it shows it looped zero times.")
	}

	out.Note = strings.Join(notes, " ")

	return out
}

// catalogueHints points at the construct catalogue for an unknown function or
// trigger; the issue itself only names the near misses
func catalogueHints(ii autoTypes.NgAutomationIssueSet) (out []string) {
	var fn, trg bool
	for _, is := range ii {
		if is == nil {
			continue
		}
		fn = fn || is.Code == autoTypes.IssueCodeFunctionUnknown
		trg = trg || is.Code == autoTypes.IssueCodeTriggerUnknown
	}

	if fn {
		out = append(out, "automation_taq_construct_lookup with catalogue \"functions\" lists every ref a TAQ step may name.")
	}
	if trg {
		out = append(out, "automation_taq_construct_lookup with catalogue \"triggers\" lists every resourceType/eventType pair.")
	}
	return out
}

// resolve accepts a TAQ ID or a handle, because both are stable identifiers a
// caller may hold. There is no FindByAny on this service.
// taqRef reads the TAQ reference under the name it was sent.
//
// "taq" is the documented one, but a caller holding an automationID reaches for
// that word instead — and an unread argument is dropped in silence, so a lookup
// meant for one TAQ answered with a LIST, which has a different shape and reads
// as an empty or broken result rather than a wrong argument name.
func taqRef(args map[string]any) string {
	for _, k := range []string{"taq", "taqID", "automation", "automationID"} {
		if v := toolkit.Str(args, k); v != "" {
			return v
		}
	}
	return ""
}

func (h *taqHandler) resolve(ctx context.Context, refStr string) (*autoTypes.NgAutomation, error) {
	if refStr == "" {
		return nil, fmt.Errorf("taq identifier required")
	}

	if id, err := strconv.ParseUint(refStr, 10, 64); err == nil {
		return autoService.DefaultNgAutomation.FindByID(ctx, id)
	}

	// Disabled TAQs are addressable by handle, matching the ID path above:
	// NgAutomationFilter defaults Disabled to StateExcluded, so without this a
	// disabled TAQ resolved by ID but reported "not found" by handle — and
	// "not found" is exactly the wrong answer for someone working out why their
	// TAQ is not firing.
	set, _, err := autoService.DefaultNgAutomation.Search(ctx, autoTypes.NgAutomationFilter{
		Handle:   refStr,
		Disabled: filter.StateInclusive,
	})
	if err != nil {
		return nil, toolkit.Errf("TAQ lookup", err)
	}
	return pickByHandle(ctx, set, func(a *autoTypes.NgAutomation) uint64 { return a.ProjectID }, "TAQ", refStr)
}

func (h *taqHandler) validateAndFixInput(ctx context.Context, taq *autoTypes.NgAutomation, entryPoint string, inputMap map[string]interface{}) (map[string]interface{}, error) {
	if inputMap == nil {
		return nil, nil
	}

	var trigger *autoTypes.NgAutomationTrigger
	if entryPoint != "" {
		for _, t := range taq.Triggers {
			if t.Handle == entryPoint {
				trigger = t
				break
			}
		}
	} else if len(taq.Triggers) > 0 {
		trigger = taq.Triggers[0]
	}

	if trigger == nil {
		return inputMap, nil
	}

	// Programmatically refactor casing mapping
	correctedMap := fixInputCasing(inputMap, trigger.InputSchema)

	// Validate required schema properties
	var missing []string
	for _, schemaParam := range trigger.InputSchema {
		if schemaParam.Required {
			if val, exists := correctedMap[schemaParam.Name]; !exists || val == nil {
				missing = append(missing, schemaParam.Name)
			}
		}
	}

	if len(missing) > 0 {
		var provided []string
		for k := range correctedMap {
			provided = append(provided, k)
		}
		return nil, fmt.Errorf("Schema validation failed. Missing required parameters: [%s]. (Provided keys: [%s]). Please re-evaluate the schema and provide the missing parameters.", strings.Join(missing, ", "), strings.Join(provided, ", "))
	}

	return correctedMap, nil
}

func fixInputCasing(inputMap map[string]interface{}, schema autoTypes.NgAutomationTriggerSchema) map[string]interface{} {
	correctedMap := make(map[string]interface{}, len(inputMap))
	for k, v := range inputMap {
		matched := false
		for _, schemaParam := range schema {
			if strings.EqualFold(k, schemaParam.Name) {
				correctedMap[schemaParam.Name] = v
				matched = true
				break
			}
		}
		if !matched {
			correctedMap[k] = v
		}
	}
	return correctedMap
}

// taqTriggerConstraintShape is a trigger's constraints as the TAQ stores them.
const taqTriggerConstraintShape = `"constraints":[{"name":"namespace","values":[{"@type":"ID","@value":"<namespace ID>"}]},` +
	`{"name":"module","values":[{"@type":"ID","@value":"<module ID>"}]}]`

// taqTriggersErr explains a triggers argument that did not decode; a constraint
// value is a typed object, which a plain string is not.
func taqTriggersErr(err error) error {
	if strings.Contains(err.Error(), "NgTriggerConstraint") {
		return toolkit.WithCode(fmt.Errorf(
			"triggers: every constraint value is an object {\"@type\":\"ID\",\"@value\":\"<ID>\"} "+
				"(or \"@type\":\"Handle\" with a handle), never a bare string, e.g. %s (%w)",
			taqTriggerConstraintShape, err,
		), toolkit.CodeInvalidArgument, "")
	}
	return err
}

// enableUnsaidTriggers turns on every trigger the caller sent without an
// "enabled": a trigger is armed with its TAQ unless it says otherwise. Decoded
// alone, a missing flag is false, and the TAQ then stores as runnable and never
// fires.
func enableUnsaidTriggers(raw any, tt autoTypes.NgAutomationTriggerSet) {
	var buf []byte
	switch v := raw.(type) {
	case nil:
		return
	case string:
		buf = []byte(v)
	default:
		buf, _ = json.Marshal(v)
	}

	var sent []map[string]json.RawMessage
	if json.Unmarshal(buf, &sent) != nil || len(sent) != len(tt) {
		return
	}
	for i, t := range sent {
		if _, said := t["enabled"]; !said && tt[i] != nil {
			tt[i].Enabled = true
		}
	}
}

// applyTaqIcon sets a TAQ's icon and colour from the arguments given, as
// iconargs.Apply does. A TAQ stores its icon named by its class; an icon it
// already has of another type (an image, a brand) is replaced only when an
// icon is given.
func applyTaqIcon(meta *autoTypes.NgAutomationMeta, args map[string]any) error {
	class := ""
	if err := iconargs.Apply(args, &class, &meta.Color); err != nil {
		return err
	}
	if _, given := toolkit.OptStr(args, "icon"); !given {
		return nil
	}
	if class == "" {
		meta.Icon = nil
	} else {
		meta.Icon = &autoTypes.NgAutomationIcon{Type: "name", Value: class}
	}
	return nil
}

func (i taqItem) ItemSource() toolkit.Resource { return i.src }
