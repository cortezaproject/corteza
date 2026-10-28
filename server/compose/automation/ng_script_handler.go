package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/jsenv"
	"github.com/crusttech/human/server/pkg/projectrun"
	systemTypes "github.com/crusttech/human/server/system/types"
)

const (
	scriptDefaultFindLimit = 100
	scriptMaxFindLimit     = 1000
)

type (
	// ScriptProjectLoader reads a project version without checking that the
	// caller may read it; what the script then touches is checked as usual
	ScriptProjectLoader func(ctx context.Context, projectID uint64) (*systemTypes.Project, error)

	ngScriptHandler struct {
		reg     constructSvc
		ns      namespaceService
		mod     moduleService
		rec     recordService
		ntf     notificationService
		users   notificationUserService
		project ScriptProjectLoader
	}

	// ScriptTester test-runs a Script step's source as a dry run
	ScriptTester interface {
		TestScript(ctx context.Context, req ScriptTestRequest) (*ScriptTestResult, error)
	}

	// ScriptTestRecord is a record loaded into the test run's args
	ScriptTestRecord struct {
		NamespaceID uint64
		ModuleID    uint64
		RecordID    uint64
	}

	ScriptTestRequest struct {
		Source    string
		Args      map[string]any
		Records   map[string]ScriptTestRecord
		Timeout   time.Duration
		ProjectID uint64
	}

	ScriptTestResult struct {
		Result     any      `json:"result"`
		Logs       []string `json:"logs"`
		Error      string   `json:"error,omitempty"`
		DurationMs int64    `json:"durationMs"`
		DryRun     bool     `json:"dryRun"`
	}

	// scriptRun is one run's view of compose: the namespace it is held to (in
	// a project) and whether writes only say what they would do
	scriptRun struct {
		h       *ngScriptHandler
		dryRun  bool
		home    *types.Namespace
		project *systemTypes.Project
		log     *jsenv.ScriptLog
		modules map[string]*types.Module
	}

	scriptOutcome struct {
		result any
		logs   []string
		err    *jsenv.ScriptError
		took   time.Duration
	}
)

// NgScriptHandler registers the scriptRun construct: JavaScript run in the
// server, with records, notifications and a log as its helpers
func NgScriptHandler(reg constructSvc, ns namespaceService, mod moduleService, rec recordService, ntf notificationService, users notificationUserService, project ScriptProjectLoader) *ngScriptHandler {
	h := &ngScriptHandler{
		reg:     reg,
		ns:      ns,
		mod:     mod,
		rec:     rec,
		ntf:     ntf,
		users:   users,
		project: project,
	}

	h.register()
	return h
}

func (h *ngScriptHandler) register() {
	h.reg.AddFunctions(
		h.Run(),
	)
}

const scriptRunDescription = "Run JavaScript in the server. The source defines async function exec(args, ctx): args holds the Arguments, " +
	"what exec returns is the step's result, and every ctx.log.info/warn/error line is in its logs. " +
	"The helpers on ctx return promises to await: ctx.Compose.findRecords(module, query?, { limit, sort }), findRecordByID(module, recordID), " +
	"saveRecord(record) and deleteRecord(record), with records as plain objects ({ recordID, module, values: { field: value } }), " +
	"and ctx.System.notify(user, { title, description, link }) for a user's ID, handle or email. " +
	"In a project, modules are named by handle and only the project's own namespace is reachable; " +
	"outside one, each call names its namespace: { namespace: 'crm' }. " +
	"There is no require, network, file system or timers. The run stops at its timeout (5 seconds unless set, at most 30); its memory is not limited."

// Run executes the source with the step's arguments
func (h *ngScriptHandler) Run() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "scriptRun",
		Kind:   "function",
		Groups: []string{"Script"},
		Labels: map[string]string{"script": "step"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Run script",
			Description: scriptRunDescription,
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "code"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "source",
				Types:        []string{"String"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Script",
					Description: "JavaScript defining async function exec(args, ctx) { … }.",
				},
			},
			{
				ArgumentName: "args",
				Types:        []string{"Vars"},
				Meta: &atypes.ParamMeta{
					Label:       "Arguments",
					Description: "Values the script receives as args; a record arrives as { recordID, module, values }.",
				},
			},
			{
				ArgumentName: "timeout",
				Types:        []string{"Integer"},
				Meta: &atypes.ParamMeta{
					Label:       "Timeout",
					Description: "Seconds the script may run, 5 when not set, at most 30.",
				},
			},
		},
		Results: []*atypes.Param{
			{
				ArgumentName: "result",
				Types:        []string{"Any"},
				Meta: &atypes.ParamMeta{
					Label:       "Result",
					Description: "What exec returned.",
				},
			},
			{
				ArgumentName: "logs",
				Types:        []string{"Array"},
				Meta: &atypes.ParamMeta{
					Label:       "Logs",
					Description: "The lines the script logged with ctx.log.",
				},
			},
		},
		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Script", Label: "Script", Argument: "source", Required: true}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Arguments", Argument: "args"}},
					{Input: atypes.SectionElementInput{Type: "Number", Label: "Timeout (seconds)", Argument: "timeout", Advanced: true, Placeholder: "5"}},
				},
			}},
		}},

		Handler: h.handle,
	}
}

func (h *ngScriptHandler) handle(ctx context.Context, in *expr.Vars) (*expr.Vars, error) {
	var (
		source  string
		args    = map[string]any{}
		timeout time.Duration
	)

	if v, err := expr.Select(in, "source"); err == nil {
		source, _ = expr.CastToString(v.Get())
	}

	if v, err := expr.Select(in, "args"); err == nil {
		if vars, ok := v.(*expr.Vars); ok {
			// read the typed values, not Dict(): Dict turns a record into its
			// RBAC dict
			_ = vars.Each(func(k string, a expr.TypedValue) error {
				args[k] = h.plainArg(ctx, a)
				return nil
			})
		}
	}

	if v, err := expr.Select(in, "timeout"); err == nil {
		secs, err := expr.CastToInteger(v.Get())
		if err != nil {
			return nil, fmt.Errorf("timeout: %w", err)
		}
		if timeout, err = scriptTimeout(secs); err != nil {
			return nil, err
		}
	}

	out, err := h.run(ctx, source, args, timeout, projectrun.From(ctx), false)
	if err != nil {
		return nil, err
	}

	if out.err != nil {
		return nil, scriptFailure(out.err, out.logs)
	}

	result, err := typedResult(out.result)
	if err != nil {
		return nil, err
	}

	logs := make([]expr.TypedValue, len(out.logs))
	for i, l := range out.logs {
		logs[i] = expr.Must(expr.NewString(l))
	}

	return expr.NewVars(map[string]expr.TypedValue{
		"result": result,
		"logs":   expr.Must(expr.NewArray(logs)),
	})
}

// TestScript runs req as a dry run: finds read for real, while saves,
// deletes and notifications only log what they would do. A script that
// fails is reported in the result, not as an error.
func (h *ngScriptHandler) TestScript(ctx context.Context, req ScriptTestRequest) (*ScriptTestResult, error) {
	if strings.TrimSpace(req.Source) == "" {
		return nil, fmt.Errorf("source is empty; it defines async function exec(args, ctx) { … }")
	}

	if req.Timeout < 0 || req.Timeout > jsenv.ScriptMaxTimeout {
		return nil, fmt.Errorf("timeout is at most %d seconds", int(jsenv.ScriptMaxTimeout/time.Second))
	}

	args := make(map[string]any, len(req.Args)+len(req.Records))
	for k, v := range req.Args {
		args[k] = v
	}

	for name, ref := range req.Records {
		r, _, err := h.rec.FindByID(ctx, ref.NamespaceID, ref.ModuleID, ref.RecordID)
		if err != nil {
			return nil, fmt.Errorf("could not load record %s for %s: %w", strconv.FormatUint(ref.RecordID, 10), name, err)
		}

		m, err := h.mod.FindByID(ctx, ref.NamespaceID, ref.ModuleID)
		if err != nil {
			return nil, fmt.Errorf("could not load the module of %s: %w", name, err)
		}

		args[name] = plainRecord(r, m)
	}

	out, err := h.run(ctx, req.Source, args, req.Timeout, req.ProjectID, true)
	if err != nil {
		return nil, err
	}

	res := &ScriptTestResult{
		Result:     out.result,
		Logs:       out.logs,
		DurationMs: out.took.Milliseconds(),
		DryRun:     true,
	}

	if res.Logs == nil {
		res.Logs = []string{}
	}

	if out.err != nil {
		res.Error = out.err.Error()
	}

	return res, nil
}

// run prepares the run's namespace and helpers and runs the source; the error
// is for a run that could not start, a script's own failure is in the outcome
func (h *ngScriptHandler) run(ctx context.Context, source string, args map[string]any, timeout time.Duration, projectID uint64, dryRun bool) (*scriptOutcome, error) {
	r := &scriptRun{
		h:       h,
		dryRun:  dryRun,
		log:     jsenv.NewScriptLog(),
		modules: map[string]*types.Module{},
	}

	if projectID > 0 {
		if h.project == nil {
			return nil, fmt.Errorf("projects are not available to scripts")
		}

		p, err := h.project(ctx, projectID)
		if err != nil {
			return nil, fmt.Errorf("could not load project %d: %w", projectID, err)
		}

		if p.Config.NamespaceID == 0 {
			return nil, fmt.Errorf("project %s has no namespace", p.Handle)
		}

		if r.home, err = h.ns.FindByID(ctx, p.Config.NamespaceID); err != nil {
			return nil, fmt.Errorf("could not load the project's namespace: %w", err)
		}

		r.project = p
	}

	o := jsenv.RunScript(ctx, jsenv.Script{
		Source:  source,
		Args:    args,
		Ctx:     r.context(),
		Log:     r.log,
		Timeout: timeout,
	})

	return &scriptOutcome{result: o.Result, logs: o.Logs, err: o.Err, took: o.Duration}, nil
}

func scriptTimeout(secs int64) (time.Duration, error) {
	max := int64(jsenv.ScriptMaxTimeout / time.Second)
	if secs < 0 || secs > max {
		return 0, fmt.Errorf("timeout is at most %d seconds", max)
	}
	return time.Duration(secs) * time.Second, nil
}

// context is the ctx object exec receives
func (r *scriptRun) context() map[string]any {
	var ns, project any

	if r.home != nil {
		ns = map[string]any{
			"namespaceID": strconv.FormatUint(r.home.ID, 10),
			"slug":        r.home.Slug,
			"name":        r.home.Name,
		}
	}

	if r.project != nil {
		project = map[string]any{
			"projectID": strconv.FormatUint(r.project.ID, 10),
			"handle":    r.project.Handle,
		}
	}

	return map[string]any{
		"namespace": ns,
		"project":   project,
		"Compose": map[string]any{
			"findRecords":    jsenv.AsyncFunc(r.findRecords),
			"findRecordByID": jsenv.AsyncFunc(r.findRecordByID),
			"saveRecord":     jsenv.AsyncFunc(r.saveRecord),
			"deleteRecord":   jsenv.AsyncFunc(r.deleteRecord),
		},
		"System": map[string]any{
			"notify": jsenv.AsyncFunc(r.notify),
		},
	}
}

// findRecords(module, query?, { limit, sort, namespace })
func (r *scriptRun) findRecords(ctx context.Context, args []any) (any, error) {
	var (
		query string
		opts  map[string]any
	)

	switch q := arg(args, 1).(type) {
	case nil:
	case string:
		query = q
	case map[string]any:
		opts = q
	default:
		return nil, fmt.Errorf("findRecords: the query is a string, like \"status = 'open'\"")
	}

	if o, ok := arg(args, 2).(map[string]any); ok {
		opts = o
	}

	ns, err := r.namespace(ctx, opts, nil)
	if err != nil {
		return nil, err
	}

	m, err := r.module(ctx, ns, arg(args, 0), nil)
	if err != nil {
		return nil, err
	}

	f := types.RecordFilter{NamespaceID: ns.ID, ModuleID: m.ID, Query: query}
	f.Limit = scriptDefaultFindLimit

	if l, ok := opts["limit"]; ok && l != nil {
		n, err := expr.CastToInteger(l)
		if err != nil || n < 1 || n > scriptMaxFindLimit {
			return nil, fmt.Errorf("findRecords: limit is a number from 1 to %d", scriptMaxFindLimit)
		}
		f.Limit = uint(n)
	}

	if s, ok := opts["sort"].(string); ok && s != "" {
		if err = f.Sort.Set(s); err != nil {
			return nil, fmt.Errorf("findRecords: sort: %w", err)
		}
	}

	rr, _, err := r.h.rec.Search(ctx, f)
	if err != nil {
		return nil, err
	}

	out := make([]any, len(rr))
	for i, rec := range rr {
		out[i] = plainRecord(rec, m)
	}

	return out, nil
}

// findRecordByID(module, recordID, { namespace })
func (r *scriptRun) findRecordByID(ctx context.Context, args []any) (any, error) {
	opts, _ := arg(args, 2).(map[string]any)

	ns, err := r.namespace(ctx, opts, nil)
	if err != nil {
		return nil, err
	}

	m, err := r.module(ctx, ns, arg(args, 0), nil)
	if err != nil {
		return nil, err
	}

	id, ok := toID(arg(args, 1))
	if !ok {
		return nil, fmt.Errorf("findRecordByID: the record ID is required")
	}

	rec, _, err := r.h.rec.FindByID(ctx, ns.ID, m.ID, id)
	if err != nil {
		return nil, err
	}

	return plainRecord(rec, m), nil
}

// saveRecord(record | { module, values, namespace }): creates a record
// without a recordID, otherwise sets the given values on the stored one
func (r *scriptRun) saveRecord(ctx context.Context, args []any) (any, error) {
	in, ok := arg(args, 0).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("saveRecord: pass a record, or { module, values }")
	}

	ns, err := r.namespace(ctx, in, in)
	if err != nil {
		return nil, err
	}

	m, err := r.module(ctx, ns, in["module"], in["moduleID"])
	if err != nil {
		return nil, err
	}

	values, err := recordValues(in["values"])
	if err != nil {
		return nil, fmt.Errorf("saveRecord: %w", err)
	}

	var rec *types.Record

	if id, has := toID(in["recordID"]); has {
		if rec, _, err = r.h.rec.FindByID(ctx, ns.ID, m.ID, id); err != nil {
			return nil, err
		}

		for name, vv := range values {
			rec.Values = rec.Values.Replace(name, vv...)
		}
	} else {
		rec = &types.Record{NamespaceID: ns.ID, ModuleID: m.ID}
		for name, vv := range values {
			rec.Values = rec.Values.Replace(name, vv...)
		}
	}

	if r.dryRun {
		if _, err = wrapRecordValueErrorSet(rec, nil, r.h.rec.Validate(ctx, rec)); err != nil {
			return nil, err
		}

		given, _ := json.Marshal(in["values"])
		if rec.ID == 0 {
			r.log.Info(fmt.Sprintf("would save a new %s record: %s", moduleName(m), given))
		} else {
			r.log.Info(fmt.Sprintf("would save %s record %d: %s", moduleName(m), rec.ID, given))
		}

		return plainRecord(rec, m), nil
	}

	if rec.ID == 0 {
		rec, err = wrapRecordValueErrorSet(r.h.rec.Create(ctx, rec))
	} else {
		rec, err = wrapRecordValueErrorSet(r.h.rec.Update(ctx, rec))
	}

	if err != nil {
		return nil, err
	}

	return plainRecord(rec, m), nil
}

// deleteRecord(record | { module, recordID, namespace })
func (r *scriptRun) deleteRecord(ctx context.Context, args []any) (any, error) {
	in, ok := arg(args, 0).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("deleteRecord: pass a record, or { module, recordID }")
	}

	ns, err := r.namespace(ctx, in, in)
	if err != nil {
		return nil, err
	}

	m, err := r.module(ctx, ns, in["module"], in["moduleID"])
	if err != nil {
		return nil, err
	}

	id, has := toID(in["recordID"])
	if !has {
		return nil, fmt.Errorf("deleteRecord: the record has no recordID")
	}

	rec, _, err := r.h.rec.FindByID(ctx, ns.ID, m.ID, id)
	if err != nil {
		return nil, err
	}

	if r.dryRun {
		r.log.Info(fmt.Sprintf("would delete %s record %d", moduleName(m), rec.ID))
		return plainRecord(rec, m), nil
	}

	if err = r.h.rec.DeleteByID(ctx, ns.ID, m.ID, rec.ID); err != nil {
		return nil, err
	}

	return plainRecord(rec, m), nil
}

// notify(user, { title, description, link })
func (r *scriptRun) notify(ctx context.Context, args []any) (any, error) {
	opts, _ := arg(args, 1).(map[string]any)

	title, _ := opts["title"].(string)
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("notify: a title is required: notify(user, { title })")
	}

	description, _ := opts["description"].(string)
	link, _ := opts["link"].(string)

	var (
		u   *systemTypes.User
		err error
		who = arg(args, 0)
	)

	if id, ok := toID(who); ok {
		u, err = r.h.users.FindByID(ctx, id)
	} else if s, ok := who.(string); ok && strings.Contains(s, "@") {
		u, err = r.h.users.FindByEmail(ctx, s)
	} else if ok && s != "" {
		u, err = r.h.users.FindByHandle(ctx, s)
	} else {
		return nil, fmt.Errorf("notify: name the user by ID, handle or email")
	}

	if err != nil {
		return nil, err
	}

	if u == nil {
		return nil, fmt.Errorf("notify: user %v not found", who)
	}

	recipient := map[string]any{"userID": strconv.FormatUint(u.ID, 10), "title": title}

	if r.dryRun {
		r.log.Info(fmt.Sprintf("would notify %s: %s", userName(u), title))
		return recipient, nil
	}

	_, err = r.h.ntf.Create(ctx, &systemTypes.Notification{
		Kind:      systemTypes.NotificationKindSimple,
		Recipient: u.ID,
		Config: systemTypes.NotificationConfig{
			Simple: systemTypes.SimpleNotificationConfig{Title: title, Description: description, Link: link},
		},
	})
	if err != nil {
		return nil, err
	}

	return recipient, nil
}

// namespace is the namespace a helper call works in: the project's own in a
// project, otherwise the one the call names (by handle, or through the
// record it passes)
func (r *scriptRun) namespace(ctx context.Context, opts map[string]any, rec map[string]any) (*types.Namespace, error) {
	named := opts["namespace"]
	if s, ok := named.(string); ok && s == "" {
		named = nil
	}

	recNs, hasRecNs := toID(rec["namespaceID"])

	if r.home != nil {
		if named != nil {
			return nil, fmt.Errorf("a script in a project reaches only the project's namespace (%s); leave namespace out", r.home.Slug)
		}

		if hasRecNs && recNs != r.home.ID {
			return nil, fmt.Errorf("record is not in the project's namespace (%s)", r.home.Slug)
		}

		return r.home, nil
	}

	switch {
	case named != nil:
		if id, ok := toID(named); ok {
			return r.h.ns.FindByID(ctx, id)
		}

		if s, ok := named.(string); ok {
			return r.h.ns.FindByHandle(ctx, s)
		}

		return nil, fmt.Errorf("namespace is a handle, like { namespace: 'crm' }")

	case hasRecNs:
		return r.h.ns.FindByID(ctx, recNs)
	}

	return nil, fmt.Errorf("outside a project, name the namespace: { namespace: '<handle>' }")
}

// module resolves a module by handle (or ID) in ns
func (r *scriptRun) module(ctx context.Context, ns *types.Namespace, ref, refID any) (*types.Module, error) {
	if ref == nil || ref == "" {
		ref = refID
	}

	key := fmt.Sprintf("%d:%v", ns.ID, ref)
	if m, ok := r.modules[key]; ok {
		return m, nil
	}

	var (
		m   *types.Module
		err error
	)

	if id, ok := toID(ref); ok {
		m, err = r.h.mod.FindByID(ctx, ns.ID, id)
	} else if s, ok := ref.(string); ok && s != "" {
		m, err = r.h.mod.FindByHandle(ctx, ns.ID, s)
	} else {
		return nil, fmt.Errorf("name the module by its handle")
	}

	if err != nil {
		return nil, fmt.Errorf("module %v: %w", ref, err)
	}

	if m == nil || m.NamespaceID != ns.ID {
		return nil, fmt.Errorf("module %v is not in namespace %s", ref, ns.Slug)
	}

	r.modules[key] = m
	return m, nil
}

// plainRecord is a record as a script sees it: IDs as strings, and values by
// field name, a multi-value field's as an array
func plainRecord(rec *types.Record, m *types.Module) map[string]any {
	var (
		multi  = map[string]bool{}
		values = map[string]any{}
		vv     = make(types.RecordValueSet, 0, len(rec.Values))
	)

	if m != nil {
		for _, f := range m.Fields {
			multi[f.Name] = f.Multi
		}
	}

	for _, v := range rec.Values {
		if v != nil && v.DeletedAt == nil {
			vv = append(vv, v)
		}
	}

	sort.SliceStable(vv, func(i, j int) bool { return vv[i].Place < vv[j].Place })

	for _, v := range vv {
		if multi[v.Name] {
			list, _ := values[v.Name].([]any)
			values[v.Name] = append(list, v.Value)
		} else {
			values[v.Name] = v.Value
		}
	}

	out := map[string]any{
		"moduleID":    strconv.FormatUint(rec.ModuleID, 10),
		"namespaceID": strconv.FormatUint(rec.NamespaceID, 10),
		"values":      values,
	}

	if m != nil && m.Handle != "" {
		out["module"] = m.Handle
	}

	if rec.ID > 0 {
		out["recordID"] = strconv.FormatUint(rec.ID, 10)
	}

	if rec.OwnedBy > 0 {
		out["ownedBy"] = strconv.FormatUint(rec.OwnedBy, 10)
	}

	if rec.CreatedBy > 0 {
		out["createdBy"] = strconv.FormatUint(rec.CreatedBy, 10)
	}

	if !rec.CreatedAt.IsZero() {
		out["createdAt"] = rec.CreatedAt.UTC().Format(time.RFC3339)
	}

	if rec.UpdatedAt != nil {
		out["updatedAt"] = rec.UpdatedAt.UTC().Format(time.RFC3339)
	}

	if rec.UpdatedBy > 0 {
		out["updatedBy"] = strconv.FormatUint(rec.UpdatedBy, 10)
	}

	return out
}

// recordValues reads { field: value | [values] | null }; null clears a field
func recordValues(in any) (map[string][]string, error) {
	if in == nil {
		return nil, nil
	}

	m, ok := in.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("values is an object: { field: value }")
	}

	out := make(map[string][]string, len(m))
	for name, v := range m {
		switch v := v.(type) {
		case nil:
			out[name] = nil
		case []any:
			out[name] = make([]string, 0, len(v))
			for _, item := range v {
				s, err := valueString(name, item)
				if err != nil {
					return nil, err
				}
				out[name] = append(out[name], s)
			}
		default:
			s, err := valueString(name, v)
			if err != nil {
				return nil, err
			}
			out[name] = []string{s}
		}
	}

	return out, nil
}

func valueString(field string, v any) (string, error) {
	switch v := v.(type) {
	case string:
		return v, nil
	case bool:
		if v {
			return "1", nil
		}
		return "0", nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case time.Time:
		return v.UTC().Format(time.RFC3339), nil
	}

	return "", fmt.Errorf("field %s: a value is a string, number, boolean or date, not %T", field, v)
}

// plainArg is a step argument as a script sees it
func (h *ngScriptHandler) plainArg(ctx context.Context, v any) any {
	switch v := v.(type) {
	case expr.TypedValue:
		return h.plainArg(ctx, v.Get())
	case *types.Record:
		if v == nil {
			return nil
		}
		m := v.GetModule()
		if m == nil && h.mod != nil {
			m, _ = h.mod.FindByID(ctx, v.NamespaceID, v.ModuleID)
		}
		return plainRecord(v, m)
	case types.RecordSet:
		out := make([]any, len(v))
		for i, r := range v {
			out[i] = h.plainArg(ctx, r)
		}
		return out
	case *types.Module:
		if v == nil {
			return nil
		}
		return map[string]any{
			"moduleID":    strconv.FormatUint(v.ID, 10),
			"namespaceID": strconv.FormatUint(v.NamespaceID, 10),
			"handle":      v.Handle,
			"name":        v.Name,
		}
	case *types.Namespace:
		if v == nil {
			return nil
		}
		return map[string]any{
			"namespaceID": strconv.FormatUint(v.ID, 10),
			"slug":        v.Slug,
			"name":        v.Name,
		}
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = h.plainArg(ctx, item)
		}
		return out
	case map[string]expr.TypedValue:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = h.plainArg(ctx, item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = h.plainArg(ctx, item)
		}
		return out
	case []expr.TypedValue:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = h.plainArg(ctx, item)
		}
		return out
	case uint64:
		return strconv.FormatUint(v, 10)
	case *time.Time:
		if v == nil {
			return nil
		}
		return v.UTC().Format(time.RFC3339)
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	}

	return v
}

// typedResult is a script's result as typed values later steps can read
func typedResult(v any) (expr.TypedValue, error) {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]expr.TypedValue, len(v))
		for k, item := range v {
			tv, err := typedResult(item)
			if err != nil {
				return nil, err
			}
			out[k] = tv
		}
		return expr.NewVars(out)
	case []any:
		out := make([]expr.TypedValue, len(v))
		for i, item := range v {
			tv, err := typedResult(item)
			if err != nil {
				return nil, err
			}
			out[i] = tv
		}
		return expr.NewArray(out)
	case float64:
		if v == math.Trunc(v) && math.Abs(v) < 1<<53 {
			return expr.NewInteger(int64(v))
		}
		return expr.NewFloat(v)
	case nil:
		return expr.NewAny(nil)
	}

	return expr.Typify(v)
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return nil
}

// toID reads an ID given as a numeric string or a number
func toID(v any) (uint64, bool) {
	switch v := v.(type) {
	case string:
		id, err := strconv.ParseUint(v, 10, 64)
		return id, err == nil && id > 0
	case int64:
		return uint64(v), v > 0
	case float64:
		return uint64(v), v > 0 && v == math.Trunc(v) && v < 1<<53
	case uint64:
		return v, v > 0
	}
	return 0, false
}

func moduleName(m *types.Module) string {
	if m.Handle != "" {
		return m.Handle
	}
	return strconv.FormatUint(m.ID, 10)
}

func userName(u *systemTypes.User) string {
	switch {
	case u.Handle != "":
		return u.Handle
	case u.Email != "":
		return u.Email
	}
	return strconv.FormatUint(u.ID, 10)
}

// scriptFailedLogLines is how many of its last log lines a failed step's
// error carries
const scriptFailedLogLines = 20

// scriptFailure is the error a failed step ends with: the script's error and
// the last lines it logged, since a failed step keeps nothing else
func scriptFailure(err error, logs []string) error {
	if len(logs) == 0 {
		return fmt.Errorf("script failed: %s", err.Error())
	}

	shown, note := logs, "it logged"
	if len(logs) > scriptFailedLogLines {
		shown = logs[len(logs)-scriptFailedLogLines:]
		note = fmt.Sprintf("the last %d of its %d log lines", scriptFailedLogLines, len(logs))
	}

	return fmt.Errorf("script failed: %s; %s:\n%s", err.Error(), note, strings.Join(shown, "\n"))
}
