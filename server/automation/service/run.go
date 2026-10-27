package service

import (
	"context"
	"fmt"
	"slices"

	"github.com/crusttech/human/server/automation/types"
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
	}

	runAccessController interface {
		CanSearchSessions(context.Context) bool
	}
)

const (
	// runs a page holds when the caller names no limit, and at most
	runDefaultLimit = 50
	runMaxLimit     = 500
)

func Run(s store.Storer, ac runAccessController) *run {
	return &run{store: s, ac: ac}
}

// Search lists runs newest first; it takes the permission to search
// workflow sessions, which the runs log has always been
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

	return svc.store.SearchAutomationRuns(ctx, f)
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
