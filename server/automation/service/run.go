package service

import (
	"context"
	"fmt"
	"slices"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
)

type (
	// run lists the runs of both engines, TAQ executions and workflow
	// sessions, as one log
	run struct {
		store runStore
		ac    runAccessController
	}

	runStore interface {
		SearchAutomationRuns(ctx context.Context, f types.RunFilter) (types.RunSet, types.RunFilter, error)
		SearchAutomationWorkflows(ctx context.Context, f types.WorkflowFilter) (types.WorkflowSet, types.WorkflowFilter, error)
		SearchAutomationNgAutomations(ctx context.Context, f types.NgAutomationFilter) (types.NgAutomationSet, types.NgAutomationFilter, error)
	}

	runAccessController interface {
		CanSearchSessions(context.Context) bool
		CanManageSessionsOnWorkflow(context.Context, *types.Workflow) bool
		CanManageExecutionsOnNgAutomation(context.Context, *types.NgAutomation) bool
		CanManageSessionsOnEveryWorkflow(context.Context) bool
		CanManageExecutionsOnEveryNgAutomation(context.Context) bool
		CanSearchCorredorScripts(context.Context) bool
	}
)

const (
	// runs a page holds when the caller names no limit, and at most
	runDefaultLimit = 50
	runMaxLimit     = 500
)

func Run(s runStore, ac runAccessController) *run {
	return &run{store: s, ac: ac}
}

// Search lists runs newest first; it takes the permission to search
// workflow sessions, which the runs log has always been, and lists only the
// runs the caller may read (scope)
func (svc *run) Search(ctx context.Context, f types.RunFilter) (types.RunSet, types.RunFilter, error) {
	if !svc.ac.CanSearchSessions(ctx) {
		return nil, f, SessionErrNotAllowedToSearch()
	}

	if f.Kind != "" && f.Kind != types.RunKindTAQ && f.Kind != types.RunKindWorkflow && f.Kind != types.RunKindScript {
		return nil, f, fmt.Errorf("unknown run kind %q: use %q, %q or %q", f.Kind, types.RunKindTAQ, types.RunKindWorkflow, types.RunKindScript)
	}

	for _, st := range f.Status {
		if !slices.Contains(types.RunStatuses, st) {
			return nil, f, fmt.Errorf("unknown run status %q: use one of %v", st, types.RunStatuses)
		}
	}

	if f.Limit == 0 {
		f.Limit = runDefaultLimit
	}
	f.Limit = min(f.Limit, runMaxLimit)

	scope, err := svc.scope(ctx)
	if err != nil {
		return nil, f, err
	}

	f.Scope = scope
	set, f, err := svc.store.SearchAutomationRuns(ctx, f)
	f.Scope = nil
	return set, f, err
}

// scope is the runs the caller may read, as each engine's own list of runs
// decides it: a workflow's with sessions.manage on it, a TAQ's with
// executions.manage, deleted ones included, and script runs with
// corredor-scripts.search. A run whose workflow or TAQ no longer exists goes
// to whoever holds the operation on every one.
func (svc *run) scope(ctx context.Context) (*types.RunScope, error) {
	scope := &types.RunScope{
		OrphanWorkflows: svc.ac.CanManageSessionsOnEveryWorkflow(ctx),
		OrphanTAQs:      svc.ac.CanManageExecutionsOnEveryNgAutomation(ctx),
		Scripts:         svc.ac.CanSearchCorredorScripts(ctx),
	}

	wfs, _, err := svc.store.SearchAutomationWorkflows(ctx, types.WorkflowFilter{
		Deleted:     filter.StateInclusive,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
		Check: func(wf *types.Workflow) (bool, error) {
			return svc.ac.CanManageSessionsOnWorkflow(ctx, wf), nil
		},
	})
	if err != nil {
		return nil, err
	}

	for _, wf := range wfs {
		scope.Workflows = append(scope.Workflows, wf.ID)
	}

	atms, _, err := svc.store.SearchAutomationNgAutomations(ctx, types.NgAutomationFilter{
		Deleted:  filter.StateInclusive,
		Disabled: filter.StateInclusive,
		Check: func(atm *types.NgAutomation) (bool, error) {
			return svc.ac.CanManageExecutionsOnNgAutomation(ctx, atm), nil
		},
	})
	if err != nil {
		return nil, err
	}

	for _, atm := range atms {
		scope.NgAutomations = append(scope.NgAutomations, atm.ID)
	}

	return scope, nil
}

// LookupByID returns one run of either engine
func (svc *run) LookupByID(ctx context.Context, runID uint64) (*types.Run, error) {
	set, _, err := svc.Search(ctx, types.RunFilter{RunID: runID})
	if err != nil {
		return nil, err
	}

	if len(set) == 0 {
		return nil, store.ErrNotFound
	}

	return set[0], nil
}
