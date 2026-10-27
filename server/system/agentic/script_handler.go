package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	autService "github.com/crusttech/human/server/automation/service"
	autTypes "github.com/crusttech/human/server/automation/types"
	cmpAgentic "github.com/crusttech/human/server/compose/agentic"
	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for this handler are in script_tools.go.
type (
	scriptHandler struct {
		reg toolRegistrar
		be  scriptBackend
	}

	// scriptBackend is what the script tools read and run through
	scriptBackend interface {
		canSearch(ctx context.Context) error
		canTest(ctx context.Context) error
		status() scriptCorredorStatus
		scripts(ctx context.Context, f corredor.Filter) (corredor.ScriptSet, error)

		runs(ctx context.Context, f autTypes.ScriptRunFilter) (autTypes.ScriptRunSet, autTypes.ScriptRunFilter, error)
		run(ctx context.Context, runID uint64) (*autTypes.ScriptRun, error)

		execSystem(ctx context.Context, script string, args map[string]any) (*sysService.ScriptRunResult, error)
		testSystem(ctx context.Context, script, eventType string, args map[string]any) (*sysService.ScriptRunResult, error)

		resolveRecord(ctx context.Context, namespace, module string, recordID uint64) (nsID, modID uint64, err error)
		execRecord(ctx context.Context, nsID, modID, recID uint64, script string) (*cmpTypes.Record, *corredor.RunReport, error)
		testRecord(ctx context.Context, nsID, modID, recID uint64, script, eventType string) (*cmpTypes.Record, *corredor.RunReport, error)

		namespaces(ctx context.Context, limit uint) (cmpTypes.NamespaceSet, error)
		pages(ctx context.Context, nsID uint64, limit uint) (cmpTypes.PageSet, error)
		taqs(ctx context.Context, limit uint) (autTypes.NgAutomationSet, error)
	}

	scriptCorredorStatus struct {
		Enabled     bool       `json:"enabled"`
		Connected   bool       `json:"connected"`
		RefreshedAt *time.Time `json:"refreshedAt,omitempty"`
	}

	// scriptItem is a script as the list shows it
	scriptItem struct {
		Name        string   `json:"name"`
		Label       string   `json:"label,omitempty"`
		Description string   `json:"description,omitempty"`
		Triggers    []string `json:"triggers,omitempty"`
		Iterator    string   `json:"iterator,omitempty"`
		Manual      bool     `json:"manual"`
		RunAs       string   `json:"runAs,omitempty"`
		Errors      []string `json:"errors,omitempty"`
	}

	// scriptRunItem is a run as the runs list shows it, its logs counted
	// rather than carried
	scriptRunItem struct {
		RunID        string     `json:"runID"`
		Script       string     `json:"script"`
		Label        string     `json:"label,omitempty"`
		Kind         string     `json:"kind"`
		Status       string     `json:"status"`
		EventType    string     `json:"eventType"`
		ResourceType string     `json:"resourceType"`
		TraceID      string     `json:"traceID"`
		Error        string     `json:"error,omitempty"`
		LogLines     int        `json:"logLines"`
		CreatedAt    time.Time  `json:"createdAt"`
		CompletedAt  *time.Time `json:"completedAt,omitempty"`
	}

	// scriptReferences is where one script is wired in
	scriptReferences struct {
		Pages    []scriptPageRef `json:"pages"`
		TAQs     []scriptTAQRef  `json:"taqs"`
		Scanned  scriptRefScan   `json:"scanned"`
		Complete bool            `json:"complete"`
		Note     string          `json:"note,omitempty"`
	}

	scriptRefScan struct {
		Namespaces int `json:"namespaces"`
		Pages      int `json:"pages"`
		TAQs       int `json:"taqs"`
	}

	// scriptPageRef is an Automation block button that runs the script
	scriptPageRef struct {
		NamespaceID  string `json:"namespaceID"`
		Namespace    string `json:"namespace"`
		PageID       string `json:"pageID"`
		Page         string `json:"page"`
		ModuleID     string `json:"moduleID,omitempty"`
		BlockID      string `json:"blockID,omitempty"`
		Block        string `json:"block,omitempty"`
		Button       string `json:"button"`
		ResourceType string `json:"resourceType,omitempty"`
	}

	// scriptTAQRef is a TAQ step that runs the script through corredorExec
	scriptTAQRef struct {
		AutomationID string `json:"automationID"`
		Handle       string `json:"handle"`
		Name         string `json:"name,omitempty"`
		Enabled      bool   `json:"enabled"`
		StepID       string `json:"stepID"`
		Step         string `json:"step,omitempty"`
	}

	// scriptExecResult is what a run or test did
	scriptExecResult struct {
		Mode      string               `json:"mode"`
		Script    string               `json:"script"`
		Target    string               `json:"target"`
		EventType string               `json:"eventType"`
		Result    any                  `json:"result,omitempty"`
		Record    *cmpTypes.Record     `json:"record,omitempty"`
		Run       *corredor.RunSummary `json:"run"`
	}
)

const (
	scriptModeTest = "test"
	scriptModeRun  = "run"

	scriptTargetSystem = "system"
	scriptTargetRecord = "record"

	// how far the reference search reads before it stops and says so
	scriptRefMaxNamespaces uint = 100
	scriptRefMaxPages      uint = 2000
	scriptRefMaxTAQs       uint = 500

	corredorExecRef = "corredorExec"
)

func ScriptHandler(reg toolRegistrar) *scriptHandler {
	h := &scriptHandler{reg: reg, be: serviceScriptBackend{}}
	h.register()
	return h
}

func (h *scriptHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	if err = h.be.canSearch(ctx); err != nil {
		return nil, toolkit.Errf("script lookup", err)
	}

	runID, err := toolkit.ID(args, "run")
	if err != nil {
		return nil, err
	}

	switch {
	case runID > 0:
		run, err := h.be.run(ctx, runID)
		if err != nil {
			return nil, toolkit.Errf("script run lookup", err)
		}
		return toolkit.JSONResult(run)

	case toolkit.Bool(args, "runs"):
		return h.listRuns(ctx, args)

	case strings.TrimSpace(toolkit.Str(args, "script")) != "":
		return h.lookupScript(ctx, strings.TrimSpace(toolkit.Str(args, "script")))
	}

	return h.listScripts(ctx, args)
}

func (h *scriptHandler) listScripts(ctx context.Context, args map[string]any) (*mcp.CallToolResult, error) {
	f := corredor.Filter{ExcludeClientScripts: true}
	if rt := strings.TrimSpace(toolkit.Str(args, "resourceType")); rt != "" {
		f.ResourceTypes = []string{rt}
	}
	if et := strings.TrimSpace(toolkit.Str(args, "eventType")); et != "" {
		f.EventTypes = []string{et}
	}

	set, err := h.be.scripts(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("script list", err)
	}

	query := strings.ToLower(strings.TrimSpace(toolkit.Str(args, "query")))
	items := make([]scriptItem, 0, len(set))
	for _, s := range set {
		if query != "" && !scriptMatches(s, query) {
			continue
		}
		items = append(items, scriptListItem(s))
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })

	total := len(items)
	limit := int(toolkit.Page(args).Limit)
	if len(items) > limit {
		items = items[:limit]
	}

	return toolkit.JSONResult(map[string]any{
		"scripts":   items,
		"total":     total,
		"truncated": total > len(items),
		"corredor":  h.be.status(),
	})
}

func (h *scriptHandler) lookupScript(ctx context.Context, name string) (*mcp.CallToolResult, error) {
	s, err := h.findScript(ctx, name)
	if err != nil {
		return nil, err
	}

	refs := h.references(ctx, s.Name)
	return toolkit.JSONResultWithAny(s, map[string]any{
		"manual":     scriptIsManual(s),
		"references": refs,
	})
}

func (h *scriptHandler) listRuns(ctx context.Context, args map[string]any) (*mcp.CallToolResult, error) {
	f := autTypes.ScriptRunFilter{
		Script:  strings.TrimSpace(toolkit.Str(args, "script")),
		TraceID: strings.TrimSpace(toolkit.Str(args, "traceID")),
	}
	if k := strings.TrimSpace(toolkit.Str(args, "kind")); k != "" {
		f.Kind = []string{k}
	}
	if s := strings.TrimSpace(toolkit.Str(args, "status")); s != "" {
		f.Status = []string{s}
	}

	page := toolkit.Page(args)
	var err error
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, toolkit.Requiredf("invalid pageCursor: %v", err)
	}

	set, out, err := h.be.runs(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("script run list", err)
	}

	items := make([]scriptRunItem, 0, len(set))
	for _, r := range set {
		items = append(items, scriptRunItem{
			RunID:        strconv.FormatUint(r.ID, 10),
			Script:       r.Script,
			Label:        r.Label,
			Kind:         r.Kind,
			Status:       r.Status,
			EventType:    r.EventType,
			ResourceType: r.ResourceType,
			TraceID:      r.TraceID,
			Error:        r.Error,
			LogLines:     len(r.Logs),
			CreatedAt:    r.CreatedAt,
			CompletedAt:  r.CompletedAt,
		})
	}

	return toolkit.JSONResult(map[string]any{
		"runs":           items,
		"nextPageCursor": out.NextPage,
	})
}

// findScript is the script by its exact name, or by the name of its default
// export when the export suffix was left off
func (h *scriptHandler) findScript(ctx context.Context, name string) (*corredor.Script, error) {
	set, err := h.be.scripts(ctx, corredor.Filter{ExcludeClientScripts: true})
	if err != nil {
		return nil, toolkit.Errf("script lookup", err)
	}

	if s := set.FindByName(name); s != nil {
		return s, nil
	}
	if !strings.Contains(name, ":") {
		if s := set.FindByName(name + ":default"); s != nil {
			return s, nil
		}
	}

	if st := h.be.status(); !st.Enabled {
		return nil, toolkit.NotFoundf("script %q not found: Corredor is not enabled on this server, so no script can be listed or run", name)
	}

	return nil, toolkit.NotFoundf(
		"script %q not found among the %d server scripts you may run. Names look like \"/server-scripts/Name.js:default\"; "+
			"call system_script_lookup with no arguments to list them", name, len(set))
}

// references finds the Automation buttons and TAQ steps that run script,
// reading no more than the caps allow
func (h *scriptHandler) references(ctx context.Context, script string) scriptReferences {
	out := scriptReferences{
		Pages:    []scriptPageRef{},
		TAQs:     []scriptTAQRef{},
		Complete: true,
	}

	var notes []string

	nss, err := h.be.namespaces(ctx, scriptRefMaxNamespaces+1)
	if err != nil {
		out.Complete = false
		notes = append(notes, "namespaces could not be listed: "+err.Error())
	}
	if uint(len(nss)) > scriptRefMaxNamespaces {
		nss = nss[:scriptRefMaxNamespaces]
		out.Complete = false
		notes = append(notes, fmt.Sprintf("only the first %d namespaces were searched", scriptRefMaxNamespaces))
	}

	budget := scriptRefMaxPages
	for _, ns := range nss {
		if budget == 0 {
			out.Complete = false
			notes = append(notes, fmt.Sprintf("the search stopped after %d pages", scriptRefMaxPages))
			break
		}

		pp, err := h.be.pages(ctx, ns.ID, budget+1)
		if err != nil {
			// a namespace whose pages the caller may not list holds no
			// button the caller could see either
			continue
		}
		out.Scanned.Namespaces++

		if uint(len(pp)) > budget {
			pp = pp[:budget]
		}
		budget -= uint(len(pp))
		out.Scanned.Pages += len(pp)

		out.Pages = append(out.Pages, pageScriptRefs(ns, pp, script)...)
	}

	tt, err := h.be.taqs(ctx, scriptRefMaxTAQs+1)
	if err != nil {
		out.Complete = false
		notes = append(notes, "TAQs could not be listed: "+err.Error())
	}
	if uint(len(tt)) > scriptRefMaxTAQs {
		tt = tt[:scriptRefMaxTAQs]
		out.Complete = false
		notes = append(notes, fmt.Sprintf("only the first %d TAQs were searched", scriptRefMaxTAQs))
	}
	out.Scanned.TAQs = len(tt)
	out.TAQs = taqScriptRefs(tt, script)

	out.Note = strings.Join(notes, "; ")
	return out
}

func (h *scriptHandler) exec(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	script, err := toolkit.ReqStr(args, "script")
	if err != nil {
		return nil, err
	}
	script = strings.TrimSpace(script)

	mode := strings.ToLower(strings.TrimSpace(toolkit.Str(args, "mode")))
	switch mode {
	case "":
		mode = scriptModeTest
	case scriptModeTest, scriptModeRun:
	default:
		return nil, toolkit.Requiredf("mode must be \"test\" or \"run\", not %q", mode)
	}

	eventType := strings.TrimSpace(toolkit.Str(args, "eventType"))
	if mode == scriptModeRun && eventType != "" && eventType != "onManual" {
		return nil, toolkit.Requiredf("run fires the script's manual trigger and takes eventType onManual only, not %q; use mode test to give a script another event", eventType)
	}

	scriptArgs, err := scriptExecArgs(args)
	if err != nil {
		return nil, err
	}

	namespace := strings.TrimSpace(toolkit.Str(args, "namespace"))
	module := strings.TrimSpace(toolkit.Str(args, "module"))
	recID, err := toolkit.ID(args, "record")
	if err != nil {
		return nil, err
	}

	target := scriptTargetSystem
	if namespace != "" || module != "" || recID > 0 {
		if namespace == "" || module == "" || recID == 0 {
			return nil, toolkit.Requiredf("a record target needs 'namespace', 'module' and 'record' together; leave all three out to target the system")
		}
		if len(scriptArgs) > 0 {
			return nil, toolkit.Requiredf("'args' are passed to a system-level script only; a record script receives the record")
		}
		target = scriptTargetRecord
	}

	if !h.be.status().Enabled {
		return nil, fmt.Errorf("script %s failed: Corredor is not enabled on this server", mode)
	}

	if mode == scriptModeTest {
		if err = h.be.canTest(ctx); err != nil {
			return nil, toolkit.Errf("script test", err)
		}
	}

	if eventType == "" {
		eventType = "onManual"
	}

	out := scriptExecResult{
		Mode:      mode,
		Script:    script,
		Target:    target,
		EventType: eventType,
	}

	var run *corredor.RunReport

	if target == scriptTargetSystem {
		var res *sysService.ScriptRunResult
		if mode == scriptModeRun {
			res, err = h.be.execSystem(ctx, script, scriptArgs)
		} else {
			res, err = h.be.testSystem(ctx, script, eventType, scriptArgs)
		}

		if res != nil {
			run = res.Run
			if err == nil {
				out.Result = res.Args
			}
		}
	} else {
		nsID, modID, rerr := h.be.resolveRecord(ctx, namespace, module, recID)
		if rerr != nil {
			return nil, rerr
		}

		var rec *cmpTypes.Record
		if mode == scriptModeRun {
			rec, run, err = h.be.execRecord(ctx, nsID, modID, recID, script)
		} else {
			rec, run, err = h.be.testRecord(ctx, nsID, modID, recID, script, eventType)
		}

		if err == nil {
			out.Record = rec
		}
	}

	// a script that ran and failed is the answer; one that never started is
	// the call's failure
	if out.Run = run.Summary(); out.Run == nil {
		if err == nil {
			err = fmt.Errorf("the script did not run")
		}
		return nil, toolkit.Errf("script "+mode, err)
	}

	return toolkit.JSONResult(out)
}

// scriptExecArgs reads 'args' as an object, sent either as one or as its JSON
// text
func scriptExecArgs(args map[string]any) (map[string]any, error) {
	switch v := args["args"].(type) {
	case nil:
		return map[string]any{}, nil
	case map[string]any:
		return v, nil
	case string:
		if strings.TrimSpace(v) == "" {
			return map[string]any{}, nil
		}
		out := map[string]any{}
		if err := json.Unmarshal([]byte(v), &out); err != nil {
			return nil, toolkit.Requiredf("args must be a JSON object, such as {\"ping\": \"me\"}: %v", err)
		}
		return out, nil
	default:
		return nil, toolkit.Requiredf("args must be a JSON object, got %T", v)
	}
}

func scriptMatches(s *corredor.Script, lowerQuery string) bool {
	for _, v := range []string{s.Name, s.Label, s.Description} {
		if strings.Contains(strings.ToLower(v), lowerQuery) {
			return true
		}
	}
	return false
}

func scriptListItem(s *corredor.Script) scriptItem {
	item := scriptItem{
		Name:        s.Name,
		Label:       s.Label,
		Description: s.Description,
		Manual:      scriptIsManual(s),
		Errors:      s.Errors,
	}

	for _, t := range s.Triggers {
		if t != nil {
			item.Triggers = append(item.Triggers, shortTrigger(t))
		}
	}

	if s.Iterator != nil {
		item.Iterator = shortIterator(s.Iterator)
	}

	if s.Security != nil && s.Security.Security != nil {
		item.RunAs = s.Security.RunAs
	}

	return item
}

// scriptIsManual reports whether the script has an onManual trigger, which is
// what a button, a TAQ step or system_script_exec run fires
func scriptIsManual(s *corredor.Script) bool {
	for _, t := range s.Triggers {
		if t == nil {
			continue
		}
		for _, et := range t.EventTypes {
			if et == "onManual" {
				return true
			}
		}
	}
	return false
}

// shortTrigger is a trigger on one line: its events, its resources and its
// constraints
func shortTrigger(t *corredor.Trigger) string {
	var b strings.Builder
	b.WriteString(strings.Join(t.EventTypes, "/"))
	if len(t.ResourceTypes) > 0 {
		b.WriteString(" ")
		b.WriteString(strings.Join(t.ResourceTypes, ","))
	}

	cc := make([]string, 0, len(t.Constraints))
	for _, c := range t.Constraints {
		if c == nil {
			continue
		}
		op := c.Op
		if op == "" {
			op = "="
		}
		cc = append(cc, fmt.Sprintf("%s %s %s", c.Name, op, strings.Join(c.Value, "|")))
	}
	if len(cc) > 0 {
		b.WriteString(" where ")
		b.WriteString(strings.Join(cc, ", "))
	}

	return b.String()
}

// shortIterator is an iterator on one line: what it does to which resources,
// and when
func shortIterator(it *corredor.Iterator) string {
	action := it.Action
	if action == "" {
		action = "read"
	}

	out := fmt.Sprintf("%s each %s", action, it.ResourceType)
	if it.EventType != "" {
		out += " " + it.EventType
	}
	if len(it.Deferred) > 0 {
		out += " " + strings.Join(it.Deferred, ", ")
	}

	return out
}

// pageScriptRefs are the Automation block buttons on pages that name script
func pageScriptRefs(ns *cmpTypes.Namespace, pp cmpTypes.PageSet, script string) []scriptPageRef {
	var out []scriptPageRef

	for _, p := range pp {
		for _, b := range p.Blocks {
			if b.Kind != "Automation" {
				continue
			}

			bb, _ := b.Options["buttons"].([]interface{})
			for _, raw := range bb {
				btn, _ := raw.(map[string]interface{})
				if s, _ := btn["script"].(string); s != script {
					continue
				}

				ref := scriptPageRef{
					NamespaceID: strconv.FormatUint(ns.ID, 10),
					Namespace:   ns.Slug,
					PageID:      strconv.FormatUint(p.ID, 10),
					Page:        p.Title,
					Block:       b.Title,
				}
				ref.Button, _ = btn["label"].(string)
				ref.ResourceType, _ = btn["resourceType"].(string)
				if p.ModuleID > 0 {
					ref.ModuleID = strconv.FormatUint(p.ModuleID, 10)
				}
				if b.BlockID > 0 {
					ref.BlockID = strconv.FormatUint(b.BlockID, 10)
				}

				out = append(out, ref)
			}
		}
	}

	return out
}

// taqScriptRefs are the corredorExec steps of TAQs that run script
func taqScriptRefs(tt autTypes.NgAutomationSet, script string) []scriptTAQRef {
	out := []scriptTAQRef{}

	for _, t := range tt {
		for _, s := range t.Steps {
			if s == nil || s.Ref != corredorExecRef || !stepRunsScript(s, script) {
				continue
			}

			ref := scriptTAQRef{
				AutomationID: strconv.FormatUint(t.ID, 10),
				Handle:       t.Handle,
				Enabled:      t.Enabled,
				StepID:       strconv.FormatUint(s.ID, 10),
				Step:         s.Meta.Short,
			}
			if t.Meta != nil {
				ref.Name = t.Meta.Short
			}

			out = append(out, ref)
		}
	}

	return out
}

// stepRunsScript reports whether a corredorExec step's script argument names
// script, as a literal or inside an expression
func stepRunsScript(s *autTypes.NgAutomationStep, script string) bool {
	for _, a := range s.Arguments {
		if a == nil || a.ArgumentName != "script" {
			continue
		}

		switch v := a.Value.(type) {
		case string:
			if v == script {
				return true
			}
		case map[string]any:
			if inner, _ := v["@value"].(string); inner == script {
				return true
			}
		}

		if a.Expr != "" && strings.Contains(a.Expr, script) {
			return true
		}
	}

	return false
}

// serviceScriptBackend is scriptBackend on the running services
type serviceScriptBackend struct{}

func (serviceScriptBackend) canSearch(ctx context.Context) error {
	return sysService.DefaultCorredorScript.CanSearch(ctx)
}

func (serviceScriptBackend) canTest(ctx context.Context) error {
	return sysService.DefaultCorredorScript.CanTest(ctx)
}

func (serviceScriptBackend) status() (st scriptCorredorStatus) {
	if svc := corredor.Service(); svc != nil {
		st.Enabled, st.Connected, st.RefreshedAt = svc.Status()
	}
	return
}

func (serviceScriptBackend) scripts(ctx context.Context, f corredor.Filter) (corredor.ScriptSet, error) {
	svc := corredor.Service()
	if svc == nil {
		return nil, nil
	}

	set, _, err := svc.Find(ctx, f)
	return set, err
}

func (serviceScriptBackend) runs(ctx context.Context, f autTypes.ScriptRunFilter) (autTypes.ScriptRunSet, autTypes.ScriptRunFilter, error) {
	return sysService.DefaultCorredorScript.Runs(ctx, f)
}

func (serviceScriptBackend) run(ctx context.Context, runID uint64) (*autTypes.ScriptRun, error) {
	return sysService.DefaultCorredorScript.Run(ctx, runID)
}

func (serviceScriptBackend) execSystem(ctx context.Context, script string, args map[string]any) (*sysService.ScriptRunResult, error) {
	return sysService.DefaultCorredorScript.Exec(ctx, script, args)
}

func (serviceScriptBackend) testSystem(ctx context.Context, script, eventType string, args map[string]any) (*sysService.ScriptRunResult, error) {
	return sysService.DefaultCorredorScript.Test(ctx, script, eventType, args)
}

func (serviceScriptBackend) resolveRecord(ctx context.Context, namespace, module string, recordID uint64) (nsID, modID uint64, err error) {
	return cmpAgentic.NsModResolver().Resolve(ctx, namespace, module)
}

// execRecord fires the script's manual trigger on the record as stored, the
// way a page button sends the record it shows; the record is not saved
func (serviceScriptBackend) execRecord(ctx context.Context, nsID, modID, recID uint64, script string) (*cmpTypes.Record, *corredor.RunReport, error) {
	ctx, run := corredor.CaptureRun(ctx)

	stored, _, err := cmpService.DefaultRecord.FindByID(ctx, nsID, modID, recID)
	if err != nil {
		return nil, run, err
	}

	_, rec, err := cmpService.DefaultRecord.TriggerScript(ctx, nsID, modID, recID, stored.Values, script)
	return rec, run, err
}

func (serviceScriptBackend) testRecord(ctx context.Context, nsID, modID, recID uint64, script, eventType string) (*cmpTypes.Record, *corredor.RunReport, error) {
	ctx, run := corredor.CaptureRun(ctx)
	_, rec, err := cmpService.DefaultRecord.TestScript(ctx, nsID, modID, recID, nil, script, eventType)
	return rec, run, err
}

func (serviceScriptBackend) namespaces(ctx context.Context, limit uint) (cmpTypes.NamespaceSet, error) {
	f := cmpTypes.NamespaceFilter{}
	f.Limit = limit

	set, _, err := cmpService.DefaultNamespace.Find(ctx, f)
	return set, err
}

func (serviceScriptBackend) pages(ctx context.Context, nsID uint64, limit uint) (cmpTypes.PageSet, error) {
	f := cmpTypes.PageFilter{NamespaceID: nsID}
	f.Limit = limit

	set, _, err := cmpService.DefaultPage.Find(ctx, f)
	return set, err
}

func (serviceScriptBackend) taqs(ctx context.Context, limit uint) (autTypes.NgAutomationSet, error) {
	f := autTypes.NgAutomationFilter{
		ProjectID: projectlink.From(ctx),
		Disabled:  filter.StateInclusive,
	}
	f.Limit = limit

	set, _, err := autService.DefaultNgAutomation.Search(ctx, f)
	return set, err
}
