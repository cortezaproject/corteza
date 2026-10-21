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
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	systemTypes "github.com/crusttech/human/server/system/types"
)

type permissiveNgAutomationAccess struct{}

func (permissiveNgAutomationAccess) CanCreateNgAutomation(context.Context) bool { return true }
func (permissiveNgAutomationAccess) CanSearchNgAutomations(context.Context) bool {
	return true
}
func (permissiveNgAutomationAccess) CanReadNgAutomation(context.Context, *types.NgAutomation) bool {
	return true
}
func (permissiveNgAutomationAccess) CanUpdateNgAutomation(context.Context, *types.NgAutomation) bool {
	return true
}
func (permissiveNgAutomationAccess) CanDeleteNgAutomation(context.Context, *types.NgAutomation) bool {
	return true
}
func (permissiveNgAutomationAccess) CanUndeleteNgAutomation(context.Context, *types.NgAutomation) bool {
	return true
}
func (permissiveNgAutomationAccess) CanExecuteNgAutomation(context.Context, *types.NgAutomation) bool {
	return true
}
func (permissiveNgAutomationAccess) CanManageExecutionsOnNgAutomation(context.Context, *types.NgAutomation) bool {
	return true
}
func (permissiveNgAutomationAccess) Grant(context.Context, ...*rbac.Rule) error { return nil }
func (permissiveNgAutomationAccess) CanImpersonateUser(context.Context, *systemTypes.User) bool {
	return true
}
func (permissiveNgAutomationAccess) CanGrant(context.Context) bool { return true }

// fakeTAQBus is an eventbus that keeps the handlers registered on it.
type fakeTAQBus struct {
	next     uintptr
	live     map[uintptr]bool
	handlers map[uintptr]interface{ Match(eventbus.Event) bool }
}

func (b *fakeTAQBus) Register(fn eventbus.HandlerFn, ops ...eventbus.HandlerRegOp) uintptr {
	b.next++
	b.live[b.next] = true
	if b.handlers == nil {
		b.handlers = map[uintptr]interface{ Match(eventbus.Event) bool }{}
	}
	b.handlers[b.next] = eventbus.NewHandler(fn, ops...)
	return b.next
}

// fires reports whether the live handler at ptr matches the event.
func (b *fakeTAQBus) fires(ptr uintptr, ev eventbus.Event) bool {
	return ptr != 0 && b.live[ptr] && b.handlers[ptr].Match(ev)
}

func (b *fakeTAQBus) Unregister(ptrs ...uintptr) {
	for _, p := range ptrs {
		delete(b.live, p)
	}
}

// fakeTAQEngine is an execution engine that records registered executables.
type fakeTAQEngine struct {
	registered map[uint64]bool
	waitResult *execTypes.ExecutionResult
	stopped    []id.ID
	stopErr    error
	waitErr    error
	lastParams execTypes.ExecutionParams
}

func (e *fakeTAQEngine) DeprecateExecutable(context.Context, id.ID, int) error { return nil }
func (e *fakeTAQEngine) Execute(context.Context, id.ID, int, execTypes.ExecutionParams) (id.ID, error) {
	return id.Zero(), nil
}
func (e *fakeTAQEngine) ExecuteAndWait(_ context.Context, _ id.ID, _ int, p execTypes.ExecutionParams) (*execTypes.ExecutionResult, error) {
	e.lastParams = p
	return e.waitResult, e.waitErr
}
func (e *fakeTAQEngine) RegisterExecutable(_ context.Context, exe execTypes.Executable) error {
	e.registered[exe.ID.Num()] = true
	return nil
}
func (e *fakeTAQEngine) RemoveExecutable(_ context.Context, exeID id.ID, _ int) error {
	delete(e.registered, exeID.Num())
	return nil
}
func (e *fakeTAQEngine) GetExecutionTrace(context.Context, id.ID, int, id.ID) ([]execTypes.StackFrame, error) {
	return nil, nil
}
func (e *fakeTAQEngine) StopExecution(_ context.Context, _, execID id.ID) error {
	e.stopped = append(e.stopped, execID)
	return e.stopErr
}

type taqProjectHarness struct {
	ctx context.Context
	s   store.Storer
	svc *ngAutomation
	bus *fakeTAQBus
	eng *fakeTAQEngine
}

func newTAQProjectHarness(t *testing.T) *taqProjectHarness {
	t.Helper()
	ctx := context.Background()
	id.Init(ctx)

	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	h := &taqProjectHarness{
		ctx: ctx,
		s:   s,
		bus: &fakeTAQBus{live: map[uintptr]bool{}},
		eng: &fakeTAQEngine{registered: map[uint64]bool{}},
	}

	h.svc = &ngAutomation{
		store: s,
		ac:    permissiveNgAutomationAccess{},
		services: &ngAutomationServices{
			log:      zap.NewNop(),
			mux:      &sync.RWMutex{},
			reg:      map[uint64]map[uint64]uintptr{},
			eventbus: h.bus,
			parser:   expr.NewParser(),
		},
	}

	prev, had := scope.Default.Get(scope.Scope{})
	rt := scope.NewRuntime(scope.Scope{})
	scope.Set[executionEngine](rt.Container(), h.eng)
	scope.Default.Set(rt)
	t.Cleanup(func() {
		if had {
			scope.Default.Set(prev)
		} else {
			scope.Default.Delete(scope.Scope{})
		}
	})

	return h
}

func (h *taqProjectHarness) project(t *testing.T, status systemTypes.ProjectStatus) *systemTypes.Project {
	t.Helper()
	pid := nextID()
	p := &systemTypes.Project{ID: pid, Handle: fmt.Sprintf("taq-%s-%d", status, pid), Status: status}
	require.NoError(t, store.CreateProject(h.ctx, h.s, p))
	return p
}

// validTAQ is a TAQ the converter accepts: one record trigger leading to a
// termination step.
func validTAQ(projectID uint64, handle string, enabled bool) *types.NgAutomation {
	return &types.NgAutomation{
		ProjectID: projectID,
		Handle:    handle,
		Enabled:   enabled,
		Meta:      &types.NgAutomationMeta{Short: handle},
		Triggers: types.NgAutomationTriggerSet{{
			ID:           11,
			Handle:       "trigger_11",
			Enabled:      true,
			ResourceType: "compose:record",
			EventType:    "afterCreate",
			Constraints: []types.NgTriggerConstraint{
				{Name: "module", Op: "=", Values: []types.NgTriggerConstraintValue{{Type: "ID", Value: "1001"}}},
			},
		}},
		Steps: types.NgAutomationStepSet{{ID: 21, Handle: "step_21", Kind: "termination"}},
		Paths: types.NgAutomationPathSet{{ParentID: 11, ChildID: 21}},
	}
}

// seedTAQ writes a TAQ straight to the store, the way a revision copy does.
func (h *taqProjectHarness) seedTAQ(t *testing.T, a *types.NgAutomation) *types.NgAutomation {
	t.Helper()
	a.ID = nextID()
	a.CreatedAt = time.Now()
	require.NoError(t, store.CreateAutomationNgAutomation(h.ctx, h.s, a))
	return a
}

func (h *taqProjectHarness) registered(a *types.NgAutomation) bool {
	for _, ptr := range h.svc.services.reg[a.ID] {
		if h.bus.live[ptr] {
			return true
		}
	}
	return false
}

// TL;DR: a TAQ of a project that is not a draft cannot be created, edited,
// deleted or restored; a draft's can.
func TestNgAutomationWrites_ProjectDraftLock(t *testing.T) {
	h := newTAQProjectHarness(t)
	draft := h.project(t, systemTypes.ProjectStatusDraft)

	t.Run("a draft project accepts a new TAQ", func(t *testing.T) {
		res, err := h.svc.Create(h.ctx, validTAQ(draft.ID, "draft_taq", false))
		require.NoError(t, err)
		require.NotZero(t, res.ID)
	})

	t.Run("a draft TAQ can be edited, deleted and restored", func(t *testing.T) {
		a := h.seedTAQ(t, validTAQ(draft.ID, "draft_edit", false))
		upd := a.Clone()
		upd.Meta = &types.NgAutomationMeta{Short: "renamed"}
		_, err := h.svc.Update(h.ctx, upd)
		require.NoError(t, err)
		require.NoError(t, h.svc.DeleteByID(h.ctx, a.ID))
		require.NoError(t, h.svc.UndeleteByID(h.ctx, a.ID))
	})

	for _, status := range []systemTypes.ProjectStatus{systemTypes.ProjectStatusActive, systemTypes.ProjectStatusDeprecated} {
		p := h.project(t, status)

		t.Run(fmt.Sprintf("a %s project refuses a new TAQ", status), func(t *testing.T) {
			_, err := h.svc.Create(h.ctx, validTAQ(p.ID, "locked_new", false))
			require.ErrorContains(t, err, "only draft projects can be modified")

			set, _, err := store.SearchAutomationNgAutomations(h.ctx, h.s, types.NgAutomationFilter{ProjectID: p.ID, Disabled: filter.StateInclusive})
			require.NoError(t, err)
			require.Empty(t, set)
		})

		t.Run(fmt.Sprintf("a %s project's TAQ refuses an edit", status), func(t *testing.T) {
			a := h.seedTAQ(t, validTAQ(p.ID, "locked_edit", false))
			upd := a.Clone()
			upd.Meta = &types.NgAutomationMeta{Short: "renamed"}
			_, err := h.svc.Update(h.ctx, upd)
			require.ErrorContains(t, err, "only draft projects can be modified")

			got, err := store.LookupAutomationNgAutomationByID(h.ctx, h.s, a.ID)
			require.NoError(t, err)
			require.Equal(t, "locked_edit", got.Meta.Short)
		})

		t.Run(fmt.Sprintf("a %s project's TAQ refuses a delete", status), func(t *testing.T) {
			a := h.seedTAQ(t, validTAQ(p.ID, "locked_delete", false))
			require.ErrorContains(t, h.svc.DeleteByID(h.ctx, a.ID), "only draft projects can be modified")

			got, err := store.LookupAutomationNgAutomationByID(h.ctx, h.s, a.ID)
			require.NoError(t, err)
			require.Nil(t, got.DeletedAt)
		})

		t.Run(fmt.Sprintf("a %s project's TAQ refuses a restore", status), func(t *testing.T) {
			a := validTAQ(p.ID, "locked_restore", false)
			gone := time.Now()
			a.DeletedAt = &gone
			a = h.seedTAQ(t, a)
			require.ErrorContains(t, h.svc.UndeleteByID(h.ctx, a.ID), "only draft projects can be modified")

			got, err := store.LookupAutomationNgAutomationByID(h.ctx, h.s, a.ID)
			require.NoError(t, err)
			require.NotNil(t, got.DeletedAt)
		})
	}

	t.Run("a TAQ outside any project stays writable", func(t *testing.T) {
		_, err := h.svc.Create(h.ctx, validTAQ(0, "global_taq", false))
		require.NoError(t, err)
	})
}

// TL;DR: an enabled TAQ is put on the eventbus for a draft or live project and
// for no project, never for a deprecated, archived, shelved or deleted one.
func TestNgAutomationRegistration_SkipsRetiredRevisions(t *testing.T) {
	h := newTAQProjectHarness(t)

	shelved := h.project(t, systemTypes.ProjectStatusActive)
	at := time.Now()
	shelved.ArchivedAt = &at
	require.NoError(t, store.UpdateProject(h.ctx, h.s, shelved))

	deleted := h.project(t, systemTypes.ProjectStatusActive)
	deleted.DeletedAt = &at
	require.NoError(t, store.UpdateProject(h.ctx, h.s, deleted))

	cases := []struct {
		name    string
		project uint64
		want    bool
	}{
		{"draft", h.project(t, systemTypes.ProjectStatusDraft).ID, true},
		{"active", h.project(t, systemTypes.ProjectStatusActive).ID, true},
		{"no project", 0, true},
		{"deprecated", h.project(t, systemTypes.ProjectStatusDeprecated).ID, false},
		{"archived", h.project(t, systemTypes.ProjectStatusArchived).ID, false},
		{"shelved", shelved.ID, false},
		{"deleted", deleted.ID, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := h.seedTAQ(t, validTAQ(c.project, "reg_"+c.name, true))
			require.NoError(t, h.svc.registerAutomation(h.ctx, a))
			require.Equal(t, c.want, h.registered(a))
		})
	}
}

// TL;DR: boot registers a draft's enabled TAQ and leaves a deprecated
// revision's off the eventbus.
func TestNgAutomationLoad_SkipsRetiredRevisions(t *testing.T) {
	h := newTAQProjectHarness(t)

	live := h.seedTAQ(t, validTAQ(h.project(t, systemTypes.ProjectStatusDraft).ID, "boot_draft", true))
	old := h.seedTAQ(t, validTAQ(h.project(t, systemTypes.ProjectStatusDeprecated).ID, "boot_old", true))

	require.NoError(t, h.svc.onLoad(h.ctx, nil))
	require.True(t, h.registered(live))
	require.False(t, h.registered(old))
}

// TL;DR: boot loads a disabled TAQ into the engine, off the eventbus.
// Example: after a restart, the builder's Run on a TAQ that is turned off
// still runs it; no record save fires it.
func TestNgAutomationLoad_KeepsDisabledRunnable(t *testing.T) {
	h := newTAQProjectHarness(t)
	off := h.seedTAQ(t, validTAQ(h.project(t, systemTypes.ProjectStatusDraft).ID, "boot_off", false))

	require.NoError(t, h.svc.onLoad(h.ctx, nil))
	require.True(t, h.eng.registered[off.ID], "the engine has the disabled TAQ")
	require.False(t, h.registered(off), "the disabled TAQ is not on the eventbus")
}

// TL;DR: syncing a project takes a TAQ deleted with it off the eventbus.
func TestNgAutomationSyncProject_DropsDeleted(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)

	a := h.seedTAQ(t, validTAQ(p.ID, "sync_deleted", true))
	require.NoError(t, h.svc.SyncProject(h.ctx, p.ID))
	require.True(t, h.registered(a))

	at := time.Now()
	a.DeletedAt = &at
	require.NoError(t, store.UpdateAutomationNgAutomation(h.ctx, h.s, a))
	require.NoError(t, h.svc.SyncProject(h.ctx, p.ID))
	require.False(t, h.registered(a))
}

// TL;DR: syncing a project registers its enabled TAQs (and their executables)
// while it is a draft or live, and takes them all off, registering nothing,
// once it is retired.
func TestNgAutomationSyncProject(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)

	on := h.seedTAQ(t, validTAQ(p.ID, "sync_on", true))
	off := h.seedTAQ(t, validTAQ(p.ID, "sync_off", false))
	other := h.seedTAQ(t, validTAQ(h.project(t, systemTypes.ProjectStatusDraft).ID, "sync_other", true))

	require.NoError(t, h.svc.SyncProject(h.ctx, p.ID))
	require.True(t, h.registered(on))
	require.True(t, h.eng.registered[on.ID], "a copied TAQ needs its executable for a manual run")
	require.False(t, h.registered(off))
	require.False(t, h.registered(other), "only the named project's TAQs are synced")

	p.Status = systemTypes.ProjectStatusDeprecated
	require.NoError(t, store.UpdateProject(h.ctx, h.s, p))

	require.NoError(t, h.svc.SyncProject(h.ctx, p.ID))
	require.False(t, h.registered(on))

	old := h.seedTAQ(t, validTAQ(p.ID, "sync_old", true))
	require.NoError(t, h.svc.SyncProject(h.ctx, p.ID))
	require.False(t, h.eng.registered[old.ID], "a retired revision's TAQ gets no executable")

	require.NoError(t, h.svc.SyncProject(h.ctx, 0), "project 0 is not every project")
	require.False(t, h.registered(other))
}

func (permissiveNgAutomationAccess) CanBuildInProject(context.Context, uint64) bool { return true }

// TL;DR: a trigger switched off, or removed from the TAQ, stops firing at once.
// Example: an admin unticks the record trigger of a two-trigger TAQ and saves;
// creating a record no longer runs it, while the other trigger still does.
func TestNgAutomationRegister_DropsDisabledAndRemovedTriggers(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := validTAQ(p.ID, "two_triggers", true)
	second := *a.Triggers[0]
	second.ID, second.Handle = 12, "trigger_12"
	a.Triggers = append(a.Triggers, &second)
	a.Paths = append(a.Paths, &types.NgAutomationPath{ParentID: 12, ChildID: 21})
	a = h.seedTAQ(t, a)

	require.NoError(t, h.svc.registerAutomation(h.ctx, a))
	first, other := h.svc.services.reg[a.ID][11], h.svc.services.reg[a.ID][12]
	require.True(t, h.bus.live[first])
	require.True(t, h.bus.live[other])

	a.Triggers[1].Enabled = false
	require.NoError(t, h.svc.registerAutomation(h.ctx, a))
	require.False(t, h.bus.live[other], "a disabled trigger is unregistered")
	require.NotContains(t, h.svc.services.reg[a.ID], uint64(12))
	require.True(t, h.bus.live[h.svc.services.reg[a.ID][11]], "the enabled trigger stays")

	a.Triggers = a.Triggers[1:]
	a.Paths = a.Paths[1:]
	a.Triggers[0].Enabled = true
	require.NoError(t, h.svc.registerAutomation(h.ctx, a))
	require.NotContains(t, h.svc.services.reg[a.ID], uint64(11), "a removed trigger is unregistered")
	for ptr := range h.bus.live {
		require.NotEqual(t, first, ptr)
	}
	require.True(t, h.bus.live[h.svc.services.reg[a.ID][12]])
}

// TL;DR: renaming a project's TAQ to a handle another TAQ of that project has
// is refused, whatever project the update payload names.
func TestNgAutomationUpdate_HandleUniqueInProject(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	h.seedTAQ(t, validTAQ(p.ID, "taken", false))
	b := h.seedTAQ(t, validTAQ(p.ID, "free", false))

	upd := b.Clone()
	upd.ProjectID = 0
	upd.Handle = "taken"
	_, err := h.svc.Update(h.ctx, upd)
	require.Equal(t, "handleNotUnique", execRefusal(err), "%v", err)

	other := h.project(t, systemTypes.ProjectStatusDraft)
	c := h.seedTAQ(t, validTAQ(other.ID, "elsewhere", false))
	upd = c.Clone()
	upd.ProjectID = 0
	upd.Handle = "taken"
	_, err = h.svc.Update(h.ctx, upd)
	require.NoError(t, err, "a handle is unique within its project only")
}

// TL;DR: a handle names the TAQ of the caller's project, else one outside any
// project; another project's TAQ is reached by ID only.
func TestNgAutomationLookupByHandle_ScopedToProject(t *testing.T) {
	h := newTAQProjectHarness(t)
	p1 := h.project(t, systemTypes.ProjectStatusDraft)
	p2 := h.project(t, systemTypes.ProjectStatusDraft)
	in1 := h.seedTAQ(t, validTAQ(p1.ID, "shared_handle", false))
	in2 := h.seedTAQ(t, validTAQ(p2.ID, "shared_handle", false))
	global := h.seedTAQ(t, validTAQ(0, "shared_handle", false))
	h.seedTAQ(t, validTAQ(p1.ID, "only_in_p1", false))

	got, err := h.svc.LookupByHandle(h.ctx, p2.ID, "shared_handle")
	require.NoError(t, err)
	require.Equal(t, in2.ID, got.ID)

	got, err = h.svc.LookupByHandle(h.ctx, p1.ID, "shared_handle")
	require.NoError(t, err)
	require.Equal(t, in1.ID, got.ID)

	got, err = h.svc.LookupByHandle(h.ctx, 0, "shared_handle")
	require.NoError(t, err)
	require.Equal(t, global.ID, got.ID)

	_, err = h.svc.LookupByHandle(h.ctx, 0, "only_in_p1")
	require.Equal(t, "notFound", execRefusal(err), "%v", err)

	_, err = h.svc.LookupByHandle(h.ctx, p2.ID, "only_in_p1")
	require.Equal(t, "notFound", execRefusal(err), "%v", err)
}
