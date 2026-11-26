package service

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// MonitoringRelated is what else the AI system of a rule's scenario did
	// around one of its firings: events of its other components, and the
	// automation runs that touched one of them.
	MonitoringRelated struct {
		Minutes uint   `json:"minutes"`
		Scope   string `json:"scope"`

		// NoAiSystem is set when the rule's scenario names no AI system, so
		// nothing relates to the firing.
		NoAiSystem bool `json:"noAiSystem,omitempty"`

		Components []MonitoringComponent `json:"components"`

		// System holds what the components logged within Minutes of the
		// firing, the rule's own matches left out; empty for scope automation.
		System []MonitoringRelatedEvent `json:"system"`

		// Runs holds every automation run that touched a component and logged
		// within Minutes of the firing, each whole; empty for scope system.
		Runs []MonitoringRun `json:"runs"`

		// Truncated is set when the window held more than was read.
		Truncated bool `json:"truncated,omitempty"`
	}

	// MonitoringComponent is one resource an AI system is made of.
	MonitoringComponent struct {
		Ref  string `json:"ref"`
		Kind string `json:"kind"`
		Name string `json:"name,omitempty"`
	}

	MonitoringRelatedEvent struct {
		types.ProjectMonitoringRuleFiringMatch

		// Component is the ref of the component the event touches, if any.
		Component string `json:"component,omitempty"`
		Inside    bool   `json:"inside"`
	}

	// MonitoringRun is one trace a workflow or a TAQ ran in.
	MonitoringRun struct {
		TraceID string `json:"traceID"`

		// Automations holds the workflows and TAQs that finished in the
		// trace, in the order they did; empty while none has.
		Automations []MonitoringAutomation `json:"automations"`

		// Touches holds the refs of the components the run touched.
		Touches []string                 `json:"touches"`
		Outside int                      `json:"outside"`
		Events  []MonitoringRelatedEvent `json:"events"`
	}

	// MonitoringAutomation is one workflow session or TAQ execution.
	MonitoringAutomation struct {
		// Kind is workflow or taq.
		Kind         string `json:"kind"`
		AutomationID uint64 `json:"automationID,string"`
		Name         string `json:"name,omitempty"`
		RunID        uint64 `json:"runID,string,omitempty"`
	}

	// MonitoringEvidenceOptions widen a firing's evidence: Around minutes of
	// all project activity, Related minutes of its AI system's activity.
	MonitoringEvidenceOptions struct {
		Around  uint
		Related uint
		Scope   string
	}
)

const (
	MonitoringRelatedBoth       = "both"
	MonitoringRelatedSystem     = "system"
	MonitoringRelatedAutomation = "automation"

	// monitoringRelatedScan bounds the events read from the window,
	// monitoringRelatedTraces the traces read in full, monitoringRelatedRuns
	// the runs returned and monitoringRunEvents the events of each.
	monitoringRelatedScan   = 1000
	monitoringRelatedTraces = 50
	monitoringRelatedRuns   = 10
	monitoringRunEvents     = 200

	workflowRunResource     = "automation:workflow"
	ngAutomationRunResource = "automation:ng-automation"
)

func monitoringRelatedScope(s string) string {
	switch s {
	case MonitoringRelatedSystem, MonitoringRelatedAutomation:
		return s
	}
	return MonitoringRelatedBoth
}

// related reads what the AI system sys did within d of the firing.
func (svc *projectMonitoringRule) related(ctx context.Context, r *types.ProjectMonitoringRule, sys *types.ProjectAiSystem, f *types.ProjectMonitoringRuleFiring, d time.Duration, sc string) (*MonitoringRelated, error) {
	out := &MonitoringRelated{
		Minutes:    uint(d / time.Minute),
		Scope:      monitoringRelatedScope(sc),
		Components: []MonitoringComponent{},
		System:     []MonitoringRelatedEvent{},
		Runs:       []MonitoringRun{},
	}

	if sys == nil {
		out.NoAiSystem = true
		return out, nil
	}

	p, err := store.LookupProjectByID(ctx, svc.store, r.ProjectID)
	if err != nil {
		return nil, err
	}
	if out.Components, err = svc.aiSystemComponents(ctx, p, sys); err != nil {
		return nil, err
	}
	touched := monitoringComponentIndex(out.Components)

	root := rootProjectID(ctx, svc.store, r.ProjectID)
	from, to := f.FiredAt.Add(-d), f.FiredAt.Add(d)
	inside := func(a *actionlog.Action) bool { return !a.Timestamp.Before(from) && !a.Timestamp.After(to) }
	ours := func(a *actionlog.Action) bool {
		return (a.RootProjectID == 0 || a.RootProjectID == root) && (a.TenantID == 0 || a.TenantID == p.TenantID)
	}

	scan, _, err := svc.actionlog.Find(ctx, actionlog.Filter{
		FromTimestamp: &from,
		ToTimestamp:   &to,
		RootProjectID: root,
		Limit:         monitoringRelatedScan + 1,
	})
	if err != nil {
		return nil, err
	}
	if len(scan) > monitoringRelatedScan {
		scan, out.Truncated = scan[:monitoringRelatedScan], true
	}

	inRun := map[string]bool{}
	if out.Scope != MonitoringRelatedSystem {
		// a run's own entry carries no project: one counts here when it names
		// a component of the system
		ends, _, err := svc.actionlog.Find(ctx, actionlog.Filter{
			FromTimestamp: &from,
			ToTimestamp:   &to,
			Origin:        actionlog.RequestOrigin_Automation,
			Action:        "run",
			Limit:         monitoringRelatedScan + 1,
		})
		if err != nil {
			return nil, err
		}

		var traces []string
		seen := map[string]bool{}
		add := func(a *actionlog.Action) {
			if a.TraceID != "" && !seen[a.TraceID] {
				seen[a.TraceID] = true
				traces = append(traces, a.TraceID)
			}
		}
		for _, a := range scan {
			if a.RequestOrigin == actionlog.RequestOrigin_Automation {
				add(a)
			}
		}
		for _, a := range ends {
			if ours(a) && touched(a) != "" {
				add(a)
			}
		}
		if len(traces) > monitoringRelatedTraces {
			traces, out.Truncated = traces[:monitoringRelatedTraces], true
		}

		for _, tr := range traces {
			run, err := svc.monitoringRun(ctx, tr, ours, inside, touched)
			if err != nil {
				return nil, err
			}
			if run != nil {
				out.Runs = append(out.Runs, *run)
			}
		}
		sort.SliceStable(out.Runs, func(i, j int) bool { return out.Runs[i].Events[0].At.Before(out.Runs[j].Events[0].At) })
		if len(out.Runs) > monitoringRelatedRuns {
			out.Runs, out.Truncated = out.Runs[:monitoringRelatedRuns], true
		}
		for _, run := range out.Runs {
			inRun[run.TraceID] = true
		}
	}

	if out.Scope != MonitoringRelatedAutomation {
		matched := map[uint64]bool{}
		for _, m := range f.Meta.Matches {
			matched[m.ActionID] = true
		}
		for _, a := range scan {
			ref := touched(a)
			if ref == "" || matched[a.ID] || inRun[a.TraceID] {
				continue
			}
			out.System = append(out.System, MonitoringRelatedEvent{
				ProjectMonitoringRuleFiringMatch: monitoringSnapshot(a, a.Timestamp),
				Component:                        ref,
				Inside:                           true,
			})
		}
		sort.SliceStable(out.System, func(i, j int) bool { return out.System[i].At.Before(out.System[j].At) })
	}

	return out, nil
}

// monitoringRun reads the trace tr, one a workflow or a TAQ ran in, whole
// and returns it as a run when it logged inside the window and touched a
// component, else nil.
func (svc *projectMonitoringRule) monitoringRun(ctx context.Context, tr string, ours, inside func(*actionlog.Action) bool, touched func(*actionlog.Action) string) (*MonitoringRun, error) {
	set, _, err := svc.actionlog.Find(ctx, actionlog.Filter{TraceID: tr, Limit: monitoringRunEvents})
	if err != nil {
		return nil, err
	}

	sort.SliceStable(set, func(i, j int) bool { return set[i].Timestamp.Before(set[j].Timestamp) })

	run := &MonitoringRun{TraceID: tr, Automations: []MonitoringAutomation{}, Touches: []string{}}
	logged := false
	refs := map[string]bool{}
	for _, a := range set {
		if !ours(a) {
			continue
		}
		ref := touched(a)
		if ref != "" && !refs[ref] {
			refs[ref] = true
			run.Touches = append(run.Touches, ref)
		}

		in := inside(a)
		logged = logged || in
		if !in {
			run.Outside++
		}
		run.Events = append(run.Events, MonitoringRelatedEvent{
			ProjectMonitoringRuleFiringMatch: monitoringSnapshot(a, a.Timestamp),
			Component:                        ref,
			Inside:                           in,
		})

		if a.Action == "run" {
			switch a.Resource {
			case workflowRunResource:
				run.Automations = append(run.Automations, MonitoringAutomation{
					Kind: "workflow", AutomationID: metaUint(a.Meta, "workflowID"), RunID: metaUint(a.Meta, "sessionID"),
				})
			case ngAutomationRunResource:
				run.Automations = append(run.Automations, MonitoringAutomation{
					Kind: "taq", AutomationID: metaUint(a.Meta, "automationID"), RunID: metaUint(a.Meta, "executionID"),
				})
			}
		}
	}
	if !logged || len(run.Touches) == 0 {
		return nil, nil
	}

	for i := range run.Automations {
		au := &run.Automations[i]
		if au.Name, err = svc.automationName(ctx, au.Kind, au.AutomationID); err != nil {
			return nil, err
		}
	}
	return run, nil
}

// ruleAiSystem is the one AI system the rule's scenario is linked to, nil
// when it is linked to none or to several.
func (svc *projectMonitoringRule) ruleAiSystem(ctx context.Context, r *types.ProjectMonitoringRule) (*types.ProjectAiSystem, error) {
	if r.RiskScenarioID == 0 {
		return nil, nil
	}
	scn, err := store.LookupProjectFriaScenarioByID(ctx, svc.store, r.RiskScenarioID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if scn == nil || scn.DeletedAt != nil || scn.ProjectID != r.ProjectID || scn.SoleAiSystemID() == 0 {
		return nil, nil
	}

	sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, scn.SoleAiSystemID())
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if sys == nil || sys.DeletedAt != nil || sys.ProjectID != r.ProjectID {
		return nil, nil
	}
	return sys, nil
}

// aiSystemComponents lists the system's entries, each named after the
// project resource it refers to.
func (svc *projectMonitoringRule) aiSystemComponents(ctx context.Context, p *types.Project, sys *types.ProjectAiSystem) ([]MonitoringComponent, error) {
	ee, _, err := store.SearchProjectAiSystemEntrys(ctx, svc.store, types.ProjectAiSystemEntryFilter{ProjectAiSystemID: sys.ID})
	if err != nil {
		return nil, err
	}
	out := make([]MonitoringComponent, 0, len(ee))
	if len(ee) == 0 {
		return out, nil
	}

	ctx = scope.SetScopeToContext(ctx, scope.Scope{TenantID: p.TenantID, ProjectID: p.ID})
	sources, err := ProjectGraph(svc.store).loadSources(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, src := range sources {
		names[src.ResourceType+"/"+strconv.FormatUint(src.ID, 10)] = src.Name
	}

	for _, e := range ee {
		kind, _, _ := strings.Cut(e.ResourceRef, "/")
		out = append(out, MonitoringComponent{
			Ref:  e.ResourceRef,
			Kind: kind,
			Name: names[kind+"/"+monitoringRefID(e.ResourceRef)],
		})
	}
	return out, nil
}

// automationName names the workflow or TAQ a run ran, "" when unknown.
func (svc *projectMonitoringRule) automationName(ctx context.Context, kind string, automationID uint64) (string, error) {
	if automationID == 0 {
		return "", nil
	}
	switch kind {
	case "workflow":
		wf, err := store.LookupAutomationWorkflowByID(ctx, svc.store, automationID)
		if errors.IsNotFound(err) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if wf.Meta != nil && wf.Meta.Name != "" {
			return wf.Meta.Name, nil
		}
		return wf.Handle, nil
	case "taq":
		au, err := store.LookupAutomationNgAutomationByID(ctx, svc.store, automationID)
		if errors.IsNotFound(err) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if au.Meta != nil && au.Meta.Short != "" {
			return au.Meta.Short, nil
		}
		return au.Handle, nil
	}
	return "", nil
}

// monitoringComponentIndex returns what tells the component an action
// touches: the one whose ID is a segment of the action's resource path, or
// the workflow or TAQ a run entry names; "" for none.
func monitoringComponentIndex(cc []MonitoringComponent) func(*actionlog.Action) string {
	byID := map[string]string{}
	for _, c := range cc {
		if id := monitoringRefID(c.Ref); id != "" {
			byID[id] = c.Ref
		}
	}
	return func(a *actionlog.Action) string {
		if a.Action == "run" {
			for _, k := range []string{"workflowID", "automationID"} {
				if ref := byID[metaString(a.Meta, k)]; ref != "" {
					return ref
				}
			}
		}
		_, path, ok := strings.Cut(a.Resource, "/")
		if !ok {
			return ""
		}
		for _, seg := range strings.Split(path, "/") {
			if ref := byID[seg]; ref != "" {
				return ref
			}
		}
		return ""
	}
}

// monitoringRefID is the ID a component ref ends with.
func monitoringRefID(ref string) string {
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[i+1:]
	}
	return ""
}

func metaString(m actionlog.Meta, k string) string {
	switch v := m[k].(type) {
	case string:
		return v
	case uint64:
		return strconv.FormatUint(v, 10)
	}
	return ""
}

func metaUint(m actionlog.Meta, k string) uint64 {
	v, _ := strconv.ParseUint(metaString(m, k), 10, 64)
	return v
}
