package service

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysTypes "github.com/crusttech/human/server/system/types"
)

type permissiveWorkflowAccess struct{}

func (permissiveWorkflowAccess) CanSearchWorkflows(context.Context) bool               { return true }
func (permissiveWorkflowAccess) CanCreateWorkflow(context.Context) bool                { return true }
func (permissiveWorkflowAccess) CanReadWorkflow(context.Context, *types.Workflow) bool { return true }
func (permissiveWorkflowAccess) CanUpdateWorkflow(context.Context, *types.Workflow) bool {
	return true
}
func (permissiveWorkflowAccess) CanDeleteWorkflow(context.Context, *types.Workflow) bool {
	return true
}
func (permissiveWorkflowAccess) CanUndeleteWorkflow(context.Context, *types.Workflow) bool {
	return true
}
func (permissiveWorkflowAccess) CanManageSessionsOnWorkflow(context.Context, *types.Workflow) bool {
	return true
}
func (permissiveWorkflowAccess) CanImpersonateUser(context.Context, *sysTypes.User) bool { return true }
func (permissiveWorkflowAccess) CanGrant(context.Context) bool                           { return true }
func (permissiveWorkflowAccess) Grant(context.Context, ...*rbac.Rule) error              { return nil }
func (permissiveWorkflowAccess) CanExecuteWorkflow(context.Context, *types.Workflow) bool {
	return true
}
func (permissiveWorkflowAccess) CanSearchTriggers(context.Context) bool { return true }
func (permissiveWorkflowAccess) CanManageTriggersOnWorkflow(context.Context, *types.Workflow) bool {
	return true
}

type wfProjectHarness struct {
	ctx context.Context
	s   store.Storer
	wf  *workflow
	trg *trigger
	bus *fakeTAQBus
}

func newWorkflowProjectHarness(t *testing.T) *wfProjectHarness {
	t.Helper()
	ctx := context.Background()
	id.Init(ctx)

	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	h := &wfProjectHarness{ctx: ctx, s: s, bus: &fakeTAQBus{live: map[uintptr]bool{}}}

	h.wf = &workflow{
		store: s,
		ac:    permissiveWorkflowAccess{},
		services: &workflowServices{
			log:       zap.NewNop(),
			opt:       options.WorkflowOpt{Register: true},
			eventbus:  h.bus,
			cache:     make(map[uint64]*wfCacheItem),
			wIndex:    make(map[wfHandleKey]uint64),
			muxCache:  &sync.RWMutex{},
			muxWIndex: &sync.RWMutex{},
			parser:    expr.NewParser(),
			reg:       Registry(),
		},
	}

	h.trg = &trigger{
		store: s,
		ac:    permissiveWorkflowAccess{},
		services: &triggerServices{
			log:      zap.NewNop(),
			opt:      options.WorkflowOpt{Register: true},
			eventbus: h.bus,
			workflow: h.wf,
			triggers: make(map[uint64]uintptr),
			reg:      make(map[uint64]map[uint64]uintptr),
			mux:      &sync.RWMutex{},
		},
	}

	h.wf.services.triggers = h.trg

	return h
}

func (h *wfProjectHarness) project(t *testing.T, status sysTypes.ProjectStatus) *sysTypes.Project {
	t.Helper()
	pid := nextID()
	p := &sysTypes.Project{ID: pid, Handle: fmt.Sprintf("wf-%s-%d", status, pid), Status: status}
	require.NoError(t, store.CreateProject(h.ctx, h.s, p))
	return p
}

// validWorkflow is a workflow the converter accepts: one termination step.
func validWorkflow(projectID uint64, handle string) *types.Workflow {
	return &types.Workflow{
		ProjectID: projectID,
		Handle:    handle,
		Enabled:   true,
		Meta:      &types.WorkflowMeta{Name: handle},
		Steps:     types.WorkflowStepSet{{ID: 21, Kind: types.WorkflowStepKindTermination}},
	}
}

// seedWorkflow writes a workflow and a record trigger straight to the store,
// the way a revision copy does.
func (h *wfProjectHarness) seedWorkflow(t *testing.T, w *types.Workflow) (*types.Workflow, *types.Trigger) {
	t.Helper()
	w.ID = nextID()
	w.CreatedAt = time.Now()
	require.NoError(t, store.CreateAutomationWorkflow(h.ctx, h.s, w))

	tr := &types.Trigger{
		ID:           nextID(),
		ProjectID:    w.ProjectID,
		WorkflowID:   w.ID,
		StepID:       21,
		Enabled:      true,
		ResourceType: "compose:record",
		EventType:    "afterCreate",
		Meta:         &types.TriggerMeta{},
		CreatedAt:    time.Now(),
	}
	require.NoError(t, store.CreateAutomationTrigger(h.ctx, h.s, tr))
	return w, tr
}

func (h *wfProjectHarness) registered(tr *types.Trigger) bool {
	ptr := h.trg.services.reg[tr.WorkflowID][tr.ID]
	return ptr != 0 && h.bus.live[ptr]
}

const lockedMsg = "only draft projects can be modified"

// TL;DR: a workflow of a project that is not a draft cannot be created,
// edited, deleted or restored; a draft's and a global one can.
func TestWorkflowWrites_ProjectDraftLock(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	draft := h.project(t, sysTypes.ProjectStatusDraft)

	t.Run("a draft project accepts a new workflow and stamps it", func(t *testing.T) {
		res, err := h.wf.Create(h.ctx, validWorkflow(draft.ID, "draft_new"))
		require.NoError(t, err)

		got, err := store.LookupAutomationWorkflowByID(h.ctx, h.s, res.ID)
		require.NoError(t, err)
		require.Equal(t, draft.ID, got.ProjectID)
	})

	t.Run("a draft workflow can be edited, deleted and restored", func(t *testing.T) {
		w, _ := h.seedWorkflow(t, validWorkflow(draft.ID, "draft_edit"))
		upd := w.Clone()
		upd.Meta = &types.WorkflowMeta{Name: "renamed"}
		_, err := h.wf.Update(h.ctx, upd)
		require.NoError(t, err)
		require.NoError(t, h.wf.DeleteByID(h.ctx, w.ID))
		require.NoError(t, h.wf.UndeleteByID(h.ctx, w.ID))
	})

	for _, status := range []sysTypes.ProjectStatus{sysTypes.ProjectStatusActive, sysTypes.ProjectStatusDeprecated} {
		p := h.project(t, status)

		t.Run(fmt.Sprintf("a %s project refuses a new workflow", status), func(t *testing.T) {
			_, err := h.wf.Create(h.ctx, validWorkflow(p.ID, "locked_new"))
			require.ErrorContains(t, err, lockedMsg)

			set, _, err := store.SearchAutomationWorkflows(h.ctx, h.s, types.WorkflowFilter{ProjectID: p.ID, Disabled: filter.StateInclusive})
			require.NoError(t, err)
			require.Empty(t, set)
		})

		t.Run(fmt.Sprintf("a %s project's workflow refuses an edit", status), func(t *testing.T) {
			w, _ := h.seedWorkflow(t, validWorkflow(p.ID, "locked_edit"))
			upd := w.Clone()
			upd.Meta = &types.WorkflowMeta{Name: "renamed"}
			_, err := h.wf.Update(h.ctx, upd)
			require.ErrorContains(t, err, lockedMsg)

			got, err := store.LookupAutomationWorkflowByID(h.ctx, h.s, w.ID)
			require.NoError(t, err)
			require.Equal(t, "locked_edit", got.Meta.Name)
		})

		t.Run(fmt.Sprintf("a %s project's workflow refuses a delete", status), func(t *testing.T) {
			w, _ := h.seedWorkflow(t, validWorkflow(p.ID, "locked_delete"))
			require.ErrorContains(t, h.wf.DeleteByID(h.ctx, w.ID), lockedMsg)

			got, err := store.LookupAutomationWorkflowByID(h.ctx, h.s, w.ID)
			require.NoError(t, err)
			require.Nil(t, got.DeletedAt)
		})

		t.Run(fmt.Sprintf("a %s project's workflow refuses a restore", status), func(t *testing.T) {
			w := validWorkflow(p.ID, "locked_restore")
			gone := time.Now()
			w.DeletedAt = &gone
			w, _ = h.seedWorkflow(t, w)
			require.ErrorContains(t, h.wf.UndeleteByID(h.ctx, w.ID), lockedMsg)

			got, err := store.LookupAutomationWorkflowByID(h.ctx, h.s, w.ID)
			require.NoError(t, err)
			require.NotNil(t, got.DeletedAt)
		})

		t.Run(fmt.Sprintf("a %s project's trigger refuses a new trigger, an edit and a delete", status), func(t *testing.T) {
			w, tr := h.seedWorkflow(t, validWorkflow(p.ID, "locked_trigger"))

			_, err := h.trg.Create(h.ctx, &types.Trigger{WorkflowID: w.ID, Enabled: true, ResourceType: "compose:record", EventType: "afterUpdate"})
			require.ErrorContains(t, err, lockedMsg)

			upd := tr.Clone()
			upd.EventType = "afterUpdate"
			_, err = h.trg.Update(h.ctx, upd)
			require.ErrorContains(t, err, lockedMsg)

			require.ErrorContains(t, h.trg.DeleteByID(h.ctx, tr.ID), lockedMsg)
		})
	}

	t.Run("a workflow outside any project stays writable", func(t *testing.T) {
		_, err := h.wf.Create(h.ctx, validWorkflow(0, "global_wf"))
		require.NoError(t, err)
	})
}

// TL;DR: a trigger stored before triggers carried a project is locked by its
// workflow's project.
func TestTriggerWrites_LockedByTheWorkflowsProject(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	live := h.project(t, sysTypes.ProjectStatusActive)

	_, tr := h.seedWorkflow(t, validWorkflow(live.ID, "legacy_trigger"))
	tr.ProjectID = 0
	require.NoError(t, store.UpdateAutomationTrigger(h.ctx, h.s, tr))

	require.ErrorContains(t, h.trg.DeleteByID(h.ctx, tr.ID), lockedMsg)
}

// TL;DR: a handle is unique within a project: two projects (and a project and
// the global scope) may share one, a second in the same scope is refused.
func TestWorkflowHandles_UniquePerProject(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	a := h.project(t, sysTypes.ProjectStatusDraft)
	b := h.project(t, sysTypes.ProjectStatusDraft)

	_, err := h.wf.Create(h.ctx, validWorkflow(a.ID, "shared_handle"))
	require.NoError(t, err)

	_, err = h.wf.Create(h.ctx, validWorkflow(b.ID, "shared_handle"))
	require.NoError(t, err, "another project may hold the same handle")

	_, err = h.wf.Create(h.ctx, validWorkflow(0, "shared_handle"))
	require.NoError(t, err, "a global workflow may hold a project's handle")

	_, err = h.wf.Create(h.ctx, validWorkflow(a.ID, "shared_handle"))
	require.Error(t, err, "the same project may not hold it twice")

	_, err = h.wf.Create(h.ctx, validWorkflow(0, "shared_handle"))
	require.Error(t, err, "global workflows stay unique among themselves")

	t.Run("a rename into a taken handle is refused within the project only", func(t *testing.T) {
		w, err := h.wf.Create(h.ctx, validWorkflow(b.ID, "other_handle"))
		require.NoError(t, err)

		upd := w.Clone()
		upd.Handle = "shared_handle"
		_, err = h.wf.Update(h.ctx, upd)
		require.Error(t, err)
	})
}

// TL;DR: a project-filtered search returns only that project's workflows and
// triggers.
func TestWorkflowSearch_FiltersByProject(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	a := h.project(t, sysTypes.ProjectStatusDraft)
	b := h.project(t, sysTypes.ProjectStatusDraft)

	wa, ta := h.seedWorkflow(t, validWorkflow(a.ID, "filter_a"))
	h.seedWorkflow(t, validWorkflow(b.ID, "filter_b"))
	h.seedWorkflow(t, validWorkflow(0, "filter_global"))

	ww, _, err := h.wf.Search(h.ctx, types.WorkflowFilter{ProjectID: a.ID})
	require.NoError(t, err)
	require.Len(t, ww, 1)
	require.Equal(t, wa.ID, ww[0].ID)

	tt, _, err := h.trg.Search(h.ctx, types.TriggerFilter{ProjectID: a.ID})
	require.NoError(t, err)
	require.Len(t, tt, 1)
	require.Equal(t, ta.ID, tt[0].ID)
}

// TL;DR: a new trigger takes its workflow's project; naming another project, or
// moving the trigger to another project's workflow, is refused.
func TestTrigger_BelongsToItsWorkflowsProject(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	a := h.project(t, sysTypes.ProjectStatusDraft)
	b := h.project(t, sysTypes.ProjectStatusDraft)

	wa, _ := h.seedWorkflow(t, validWorkflow(a.ID, "own_a"))
	wa2, _ := h.seedWorkflow(t, validWorkflow(a.ID, "own_a2"))
	wb, _ := h.seedWorkflow(t, validWorkflow(b.ID, "own_b"))

	newTrigger := func(workflowID, projectID uint64) *types.Trigger {
		return &types.Trigger{
			WorkflowID: workflowID, ProjectID: projectID, StepID: 21, Enabled: true,
			ResourceType: "compose:record", EventType: "afterUpdate",
		}
	}

	t.Run("inherits the workflow's project", func(t *testing.T) {
		res, err := h.trg.Create(h.ctx, newTrigger(wa.ID, 0))
		require.NoError(t, err)

		got, err := store.LookupAutomationTriggerByID(h.ctx, h.s, res.ID)
		require.NoError(t, err)
		require.Equal(t, a.ID, got.ProjectID)
	})

	t.Run("refuses another project", func(t *testing.T) {
		_, err := h.trg.Create(h.ctx, newTrigger(wa.ID, b.ID))
		require.ErrorContains(t, err, "cannot be placed in another project")
	})

	t.Run("moves within the project, not out of it", func(t *testing.T) {
		res, err := h.trg.Create(h.ctx, newTrigger(wa.ID, 0))
		require.NoError(t, err)

		upd := res.Clone()
		upd.WorkflowID = wb.ID
		_, err = h.trg.Update(h.ctx, upd)
		require.ErrorContains(t, err, "cannot be placed in another project")

		got, err := store.LookupAutomationTriggerByID(h.ctx, h.s, res.ID)
		require.NoError(t, err)
		require.Equal(t, wa.ID, got.WorkflowID)

		upd = got.Clone()
		upd.WorkflowID = wa2.ID
		_, err = h.trg.Update(h.ctx, upd)
		require.NoError(t, err)

		got, err = store.LookupAutomationTriggerByID(h.ctx, h.s, res.ID)
		require.NoError(t, err)
		require.Equal(t, wa2.ID, got.WorkflowID)
	})

	t.Run("an update that omits the workflow keeps it", func(t *testing.T) {
		res, err := h.trg.Create(h.ctx, newTrigger(wa.ID, 0))
		require.NoError(t, err)

		upd := res.Clone()
		upd.WorkflowID = 0
		_, err = h.trg.Update(h.ctx, upd)
		require.NoError(t, err)

		got, err := store.LookupAutomationTriggerByID(h.ctx, h.s, res.ID)
		require.NoError(t, err)
		require.Equal(t, wa.ID, got.WorkflowID)
	})
}

// TL;DR: an enabled workflow's triggers are put on the eventbus for a draft or
// live project and for no project, never for a deprecated, archived or shelved
// one.
func TestWorkflowRegistration_SkipsRetiredRevisions(t *testing.T) {
	h := newWorkflowProjectHarness(t)

	shelved := h.project(t, sysTypes.ProjectStatusActive)
	at := time.Now()
	shelved.ArchivedAt = &at
	require.NoError(t, store.UpdateProject(h.ctx, h.s, shelved))

	cases := []struct {
		name    string
		project uint64
		want    bool
	}{
		{"draft", h.project(t, sysTypes.ProjectStatusDraft).ID, true},
		{"active", h.project(t, sysTypes.ProjectStatusActive).ID, true},
		{"no project", 0, true},
		{"deprecated", h.project(t, sysTypes.ProjectStatusDeprecated).ID, false},
		{"archived", h.project(t, sysTypes.ProjectStatusArchived).ID, false},
		{"shelved", shelved.ID, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w, tr := h.seedWorkflow(t, validWorkflow(c.project, "reg_"+c.name))
			_, err := h.wf.validateWorkflow(h.ctx, w)
			require.NoError(t, err)
			require.Empty(t, w.Issues)

			require.NoError(t, h.trg.registerWorkflows(h.ctx, w))
			require.Equal(t, c.want, h.registered(tr))
		})
	}
}

// TL;DR: syncing a project registers its workflows' triggers while it is a
// draft or live and takes them off once it is retired; boot does the same.
func TestWorkflowSyncProject(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	p := h.project(t, sysTypes.ProjectStatusDraft)
	other := h.project(t, sysTypes.ProjectStatusDraft)

	w, on := h.seedWorkflow(t, validWorkflow(p.ID, "sync_on"))
	off := validWorkflow(p.ID, "sync_off")
	off.Enabled = false
	_, offT := h.seedWorkflow(t, off)
	_, otherT := h.seedWorkflow(t, validWorkflow(other.ID, "sync_other"))

	require.NoError(t, h.wf.SyncProject(h.ctx, p.ID))
	require.True(t, h.registered(on))
	require.NotNil(t, h.wf.services.cache[w.ID], "a copied workflow is executable")
	require.False(t, h.registered(offT))
	require.False(t, h.registered(otherT), "only the named project's workflows are synced")

	p.Status = sysTypes.ProjectStatusDeprecated
	require.NoError(t, store.UpdateProject(h.ctx, h.s, p))

	require.NoError(t, h.wf.SyncProject(h.ctx, p.ID))
	require.False(t, h.registered(on))

	require.NoError(t, h.wf.SyncProject(h.ctx, 0), "project 0 is not every project")
	require.False(t, h.registered(otherT))

	require.NoError(t, h.wf.Load(h.ctx))
	require.False(t, h.registered(on), "boot leaves a retired revision's workflow off")
	require.True(t, h.registered(otherT), "boot registers a draft's workflow")
}

// TL;DR: an exec-workflow step naming a handle reaches the workflow of its own
// project first, then a global one, never another project's.
func TestWorkflowHandleToID_PrefersOwnProject(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	a := h.project(t, sysTypes.ProjectStatusDraft)
	b := h.project(t, sysTypes.ProjectStatusDraft)

	wa, _ := h.seedWorkflow(t, validWorkflow(a.ID, "sub"))
	wb, _ := h.seedWorkflow(t, validWorkflow(b.ID, "sub"))
	wg, _ := h.seedWorkflow(t, validWorkflow(0, "global_sub"))

	require.NoError(t, h.wf.Load(h.ctx))

	require.Equal(t, wa.ID, h.wf.handleToID(a.ID, "sub"))
	require.Equal(t, wb.ID, h.wf.handleToID(b.ID, "sub"))
	require.Zero(t, h.wf.handleToID(0, "sub"), "a global caller does not reach a project's workflow")
	require.Equal(t, wg.ID, h.wf.handleToID(a.ID, "global_sub"))
}

func (permissiveWorkflowAccess) CanBuildInProject(context.Context, uint64) bool { return true }
