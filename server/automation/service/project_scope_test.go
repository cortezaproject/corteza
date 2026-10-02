package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/automation/types"
	cmpEvent "github.com/crusttech/human/server/compose/service/event"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/store"
	sysEvent "github.com/crusttech/human/server/system/service/event"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// scopeFixture is a live revision and its draft branch, each with its own
// namespace holding a module of the same handle.
type scopeFixture struct {
	live, draft     *systemTypes.Project
	liveNs, draftNs *composeTypes.Namespace
}

func newScopeFixture(t *testing.T, create func(*systemTypes.Project)) scopeFixture {
	t.Helper()
	f := scopeFixture{
		liveNs:  &composeTypes.Namespace{ID: nextID(), Slug: "crm"},
		draftNs: &composeTypes.Namespace{ID: nextID(), Slug: "crm-rev2"},
	}

	liveID := nextID()
	f.live = &systemTypes.Project{ID: liveID, Handle: fmt.Sprintf("crm-%d", liveID), Status: systemTypes.ProjectStatusActive}
	f.live.Config.NamespaceID = f.liveNs.ID
	create(f.live)

	f.draft = &systemTypes.Project{ID: nextID(), Handle: fmt.Sprintf("crm-%d-rev2", liveID), Status: systemTypes.ProjectStatusDraft, ParentRevisionID: f.live.ID, Revision: 2}
	f.draft.Config.NamespaceID = f.draftNs.ID
	create(f.draft)

	return f
}

// recordIn is a record created in the namespace's "lead" module.
func recordIn(ns *composeTypes.Namespace) eventbus.Event {
	m := &composeTypes.Module{ID: nextID(), NamespaceID: ns.ID, Handle: "lead"}
	return cmpEvent.RecordAfterCreate(&composeTypes.Record{ID: nextID(), ModuleID: m.ID, NamespaceID: ns.ID}, nil, m, ns, nil, nil, nil, "")
}

// layoutIn is a page layout updated in the namespace.
func layoutIn(ns *composeTypes.Namespace) eventbus.Event {
	l := &composeTypes.PageLayout{ID: nextID(), NamespaceID: ns.ID, Handle: "lead_layout"}
	return cmpEvent.PageLayoutAfterUpdate(l, l, ns, nil)
}

func handleOnlyTAQ(projectID uint64, handle, resourceType, eventType string, cc ...types.NgTriggerConstraint) *types.NgAutomation {
	a := validTAQ(projectID, handle, true)
	a.Triggers[0].ResourceType = resourceType
	a.Triggers[0].EventType = eventType
	a.Triggers[0].Constraints = cc
	return a
}

var leadByHandle = types.NgTriggerConstraint{
	Name: "module", Op: "=", Values: []types.NgTriggerConstraintValue{{Type: "Handle", Value: "lead"}},
}

func (h *taqProjectHarness) fires(a *types.NgAutomation, ev eventbus.Event) bool {
	return h.bus.fires(h.svc.services.reg[a.ID][a.Triggers[0].ID], ev)
}

// TL;DR: a project TAQ fires for compose events from its own revision's
// namespace only, whatever its constraints say; a TAQ outside any project
// matches across namespaces, and events without a namespace are not limited.
func TestNgAutomationRegistration_ScopedToRevisionNamespace(t *testing.T) {
	h := newTAQProjectHarness(t)
	f := newScopeFixture(t, func(p *systemTypes.Project) { require.NoError(t, store.CreateProject(h.ctx, h.s, p)) })

	liveTAQ := h.seedTAQ(t, handleOnlyTAQ(f.live.ID, "on_lead", "compose:record", "afterCreate", leadByHandle))
	draftTAQ := h.seedTAQ(t, handleOnlyTAQ(f.draft.ID, "on_lead", "compose:record", "afterCreate", leadByHandle))
	globalTAQ := h.seedTAQ(t, handleOnlyTAQ(0, "on_lead", "compose:record", "afterCreate", leadByHandle))

	require.NoError(t, h.svc.SyncProject(h.ctx, f.live.ID))
	require.NoError(t, h.svc.SyncProject(h.ctx, f.draft.ID))
	require.NoError(t, h.svc.registerAutomation(h.ctx, globalTAQ))

	t.Run("a handle-only record trigger stays in its revision's namespace", func(t *testing.T) {
		require.True(t, h.fires(liveTAQ, recordIn(f.liveNs)))
		require.False(t, h.fires(liveTAQ, recordIn(f.draftNs)), "live TAQ on the draft copy's record")
		require.True(t, h.fires(draftTAQ, recordIn(f.draftNs)))
		require.False(t, h.fires(draftTAQ, recordIn(f.liveNs)), "draft TAQ on the live module's record")
	})

	t.Run("a TAQ outside any project still matches across namespaces", func(t *testing.T) {
		require.True(t, h.fires(globalTAQ, recordIn(f.liveNs)))
		require.True(t, h.fires(globalTAQ, recordIn(f.draftNs)))
	})

	t.Run("an event whose constraints are ignored is still held to the namespace", func(t *testing.T) {
		a := h.seedTAQ(t, handleOnlyTAQ(f.draft.ID, "on_layout", "compose:page-layout", "afterUpdate"))
		require.NoError(t, h.svc.registerAutomation(h.ctx, a))
		require.True(t, h.fires(a, layoutIn(f.draftNs)))
		require.False(t, h.fires(a, layoutIn(f.liveNs)))
	})

	t.Run("schedule and system events are not limited", func(t *testing.T) {
		sched := h.seedTAQ(t, handleOnlyTAQ(f.draft.ID, "on_tick", "compose", "onInterval"))
		require.NoError(t, h.svc.registerAutomation(h.ctx, sched))
		require.True(t, h.fires(sched, cmpEvent.ComposeOnInterval()))

		sys := h.seedTAQ(t, handleOnlyTAQ(f.draft.ID, "on_user", "system:user", "afterCreate"))
		require.NoError(t, h.svc.registerAutomation(h.ctx, sys))
		require.True(t, h.fires(sys, sysEvent.UserAfterCreate(&systemTypes.User{ID: nextID()}, nil)))
	})
}

func (h *wfProjectHarness) fires(tr *types.Trigger, ev eventbus.Event) bool {
	return h.bus.fires(h.trg.services.reg[tr.WorkflowID][tr.ID], ev)
}

// seedTriggered seeds a workflow whose trigger is retyped and constrained.
func (h *wfProjectHarness) seedTriggered(t *testing.T, projectID uint64, handle, resourceType, eventType string, cc ...*types.TriggerConstraint) (*types.Workflow, *types.Trigger) {
	t.Helper()
	w, tr := h.seedWorkflow(t, validWorkflow(projectID, handle))
	tr.ResourceType, tr.EventType, tr.Constraints = resourceType, eventType, cc
	require.NoError(t, store.UpdateAutomationTrigger(h.ctx, h.s, tr))
	return w, tr
}

// TL;DR: a project workflow fires for compose events from its own revision's
// namespace only, whatever its constraints say; a workflow outside any project
// matches across namespaces, and events without a namespace are not limited.
func TestWorkflowRegistration_ScopedToRevisionNamespace(t *testing.T) {
	h := newWorkflowProjectHarness(t)
	f := newScopeFixture(t, func(p *systemTypes.Project) { require.NoError(t, store.CreateProject(h.ctx, h.s, p)) })
	lead := &types.TriggerConstraint{Name: "module", Op: "=", Values: []string{"lead"}}

	_, liveT := h.seedTriggered(t, f.live.ID, "on_lead", "compose:record", "afterCreate", lead)
	_, draftT := h.seedTriggered(t, f.draft.ID, "on_lead", "compose:record", "afterCreate", lead)
	_, layoutT := h.seedTriggered(t, f.draft.ID, "on_layout", "compose:page-layout", "afterUpdate")
	_, sysT := h.seedTriggered(t, f.draft.ID, "on_user", "system:user", "afterCreate")
	global, globalT := h.seedTriggered(t, 0, "on_lead_global", "compose:record", "afterCreate", lead)

	require.NoError(t, h.wf.SyncProject(h.ctx, f.live.ID))
	require.NoError(t, h.wf.SyncProject(h.ctx, f.draft.ID))
	_, err := h.wf.validateWorkflow(h.ctx, global)
	require.NoError(t, err)
	require.NoError(t, h.trg.registerWorkflows(h.ctx, global))

	// A scheduled trigger needs a run-as user to pass validation, so it is put
	// on the bus directly with the draft's scope.
	tick, tickT := h.seedTriggered(t, f.draft.ID, "on_tick", "compose", "onInterval")
	draftScope, err := loadProjectScope(h.ctx, h.s, f.draft.ID)
	require.NoError(t, err)
	h.trg.registerTriggers(tick, draftScope, tickT)

	t.Run("a handle-only record trigger stays in its revision's namespace", func(t *testing.T) {
		require.True(t, h.fires(liveT, recordIn(f.liveNs)))
		require.False(t, h.fires(liveT, recordIn(f.draftNs)), "live workflow on the draft copy's record")
		require.True(t, h.fires(draftT, recordIn(f.draftNs)))
		require.False(t, h.fires(draftT, recordIn(f.liveNs)), "draft workflow on the live module's record")
	})

	t.Run("a workflow outside any project still matches across namespaces", func(t *testing.T) {
		require.True(t, h.fires(globalT, recordIn(f.liveNs)))
		require.True(t, h.fires(globalT, recordIn(f.draftNs)))
	})

	t.Run("an event whose constraints are ignored is still held to the namespace", func(t *testing.T) {
		require.True(t, h.fires(layoutT, layoutIn(f.draftNs)))
		require.False(t, h.fires(layoutT, layoutIn(f.liveNs)))
	})

	t.Run("schedule and system events are not limited", func(t *testing.T) {
		require.True(t, h.fires(tickT, cmpEvent.ComposeOnInterval()))
		require.True(t, h.fires(sysT, sysEvent.UserAfterCreate(&systemTypes.User{ID: nextID()}, nil)))
	})
}
