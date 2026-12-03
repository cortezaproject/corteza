package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

type fakeRunStore struct {
	got  types.RunFilter
	wfs  types.WorkflowSet
	atms types.NgAutomationSet
}

func (s *fakeRunStore) SearchAutomationRuns(_ context.Context, f types.RunFilter) (types.RunSet, types.RunFilter, error) {
	s.got = f
	if f.RunID == 404 {
		return types.RunSet{}, f, nil
	}
	return types.RunSet{{RunID: f.RunID}}, f, nil
}

func (s *fakeRunStore) SearchAutomationWorkflows(_ context.Context, f types.WorkflowFilter) (out types.WorkflowSet, _ types.WorkflowFilter, _ error) {
	for _, wf := range s.wfs {
		if ok, _ := f.Check(wf); ok {
			out = append(out, wf)
		}
	}
	return out, f, nil
}

func (s *fakeRunStore) SearchAutomationNgAutomations(_ context.Context, f types.NgAutomationFilter) (out types.NgAutomationSet, _ types.NgAutomationFilter, _ error) {
	for _, atm := range s.atms {
		if ok, _ := f.Check(atm); ok {
			out = append(out, atm)
		}
	}
	return out, f, nil
}

type runAccess bool

func (a runAccess) CanSearchSessions(context.Context) bool { return bool(a) }
func (a runAccess) CanManageSessionsOnWorkflow(context.Context, *types.Workflow) bool {
	return bool(a)
}
func (a runAccess) CanManageExecutionsOnNgAutomation(context.Context, *types.NgAutomation) bool {
	return bool(a)
}
func (a runAccess) CanManageSessionsOnEveryWorkflow(context.Context) bool       { return bool(a) }
func (a runAccess) CanManageExecutionsOnEveryNgAutomation(context.Context) bool { return bool(a) }
func (a runAccess) CanSearchCorredorScripts(context.Context) bool               { return bool(a) }

// runManager manages the runs of the listed workflows and TAQs (ID 0 stands
// for every one) and may or may not read script runs
type runManager struct {
	workflows, taqs map[uint64]bool
	scripts         bool
}

func (runManager) CanSearchSessions(context.Context) bool { return true }
func (m runManager) CanManageSessionsOnWorkflow(_ context.Context, wf *types.Workflow) bool {
	return m.workflows[wf.ID]
}
func (m runManager) CanManageExecutionsOnNgAutomation(_ context.Context, atm *types.NgAutomation) bool {
	return m.taqs[atm.ID]
}
func (m runManager) CanManageSessionsOnEveryWorkflow(context.Context) bool {
	return m.workflows[0]
}
func (m runManager) CanManageExecutionsOnEveryNgAutomation(context.Context) bool {
	return m.taqs[0]
}
func (m runManager) CanSearchCorredorScripts(context.Context) bool { return m.scripts }

// TL;DR: the runs log takes the permission to search sessions, rejects a kind or status it does not know, and never pages unbounded.
// Example: an admin filters by "waiting" and gets prompted workflows and paused TAQs; a typo'd "paused" is an error, not an empty page.
func TestRun_Search(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	st := &fakeRunStore{}

	_, _, err := Run(nil, runAccess(false)).Search(ctx, types.RunFilter{})
	req.Error(err, "the runs log needs sessions.search")

	svc := &run{store: st, ac: runAccess(true)}

	_, _, err = svc.Search(ctx, types.RunFilter{Kind: "corredor"})
	req.ErrorContains(err, "unknown run kind")

	_, _, err = svc.Search(ctx, types.RunFilter{Status: []string{"paused"}})
	req.ErrorContains(err, "unknown run status")

	_, _, err = svc.Search(ctx, types.RunFilter{Status: []string{types.RunWaiting}})
	req.NoError(err)
	req.Equal(uint(runDefaultLimit), st.got.Limit)

	f := types.RunFilter{}
	f.Limit = 100000
	_, _, err = svc.Search(ctx, f)
	req.NoError(err)
	req.Equal(uint(runMaxLimit), st.got.Limit)

	r, err := svc.LookupByID(ctx, 7)
	req.NoError(err)
	req.Equal(uint64(7), r.RunID)

	_, err = svc.LookupByID(ctx, 404)
	req.ErrorIs(err, store.ErrNotFound)
}

// TL;DR: the runs log asks the store only for the runs of the workflows and TAQs the caller manages, script runs only with script search, and a gone automation's runs only to whoever manages every one.
// Example: a builder managing one workflow sees its sessions and nothing of a colleague's TAQ, and no Corredor script run.
func TestRun_SearchScope(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	st := &fakeRunStore{
		wfs:  types.WorkflowSet{{ID: 1}, {ID: 2}},
		atms: types.NgAutomationSet{{ID: 10}, {ID: 20}},
	}

	svc := Run(st, runManager{workflows: map[uint64]bool{1: true}, taqs: map[uint64]bool{20: true}})
	_, f, err := svc.Search(ctx, types.RunFilter{})
	req.NoError(err)
	req.Nil(f.Scope, "the scope stays out of the filter handed back")
	req.Equal(&types.RunScope{Workflows: []uint64{1}, NgAutomations: []uint64{20}}, st.got.Scope)

	all := map[uint64]bool{0: true, 1: true, 2: true, 10: true, 20: true}
	svc = Run(st, runManager{workflows: all, taqs: all, scripts: true})
	_, _, err = svc.Search(ctx, types.RunFilter{})
	req.NoError(err)
	req.Equal(&types.RunScope{
		Workflows:       []uint64{1, 2},
		NgAutomations:   []uint64{10, 20},
		OrphanWorkflows: true,
		OrphanTAQs:      true,
		Scripts:         true,
	}, st.got.Scope)
}
