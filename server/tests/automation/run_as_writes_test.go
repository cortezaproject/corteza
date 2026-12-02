package automation

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
)

// A trigger fires its workflow as the workflow's run-as user, so creating,
// changing or restoring one on such a workflow takes impersonate on them
func TestTrigger_runAsWorkflowNeedsImpersonate(t *testing.T) {
	h := newHelper(t)
	runAs := h.repoMakeRunAsUser()
	wf := h.repoMakeWorkflowRunAs(runAs.ID)
	helpers.AllowMe(h, types.WorkflowRbacResource(0), "read", "triggers.manage")

	create := func() error {
		_, err := service.DefaultTrigger.Create(h.secCtx(), &types.Trigger{
			WorkflowID: wf.ID, ResourceType: "system", EventType: "onManual", Enabled: true,
		})
		return err
	}

	tr := h.repoMakeTrigger(wf)
	tr.DeletedAt = &tr.CreatedAt
	h.noError(store.UpdateAutomationTrigger(context.Background(), service.DefaultStore, tr))

	h.a.ErrorContains(create(), "not allowed to run this")
	h.a.ErrorContains(service.DefaultTrigger.UndeleteByID(h.secCtx(), tr.ID), "not allowed to run this")

	helpers.AllowMe(h, runAs.RbacResource(), "impersonate")
	h.noError(create())
	h.noError(service.DefaultTrigger.UndeleteByID(h.secCtx(), tr.ID))
}

// Enabling or restoring a run-as workflow puts it back to running as that
// person, so it takes impersonate on them, as a change to its steps does
func TestWorkflow_enableAndRestoreRunAsNeedImpersonate(t *testing.T) {
	h := newHelper(t)
	runAs := h.repoMakeRunAsUser()
	helpers.AllowMe(h, types.WorkflowRbacResource(0), "read", "update", "undelete")

	off := h.repoMakeWorkflowRunAs(runAs.ID)
	off.Enabled = false
	h.noError(store.UpdateAutomationWorkflow(context.Background(), service.DefaultStore, off))

	gone := h.repoMakeWorkflowRunAs(runAs.ID)
	now := time.Now()
	gone.DeletedAt = &now
	h.noError(store.UpdateAutomationWorkflow(context.Background(), service.DefaultStore, gone))

	enable := func() error {
		upd := *off
		upd.Enabled = true
		upd.Meta = &types.WorkflowMeta{Name: "Run as " + rs()}
		_, err := service.DefaultWorkflow.Update(h.secCtx(), &upd)
		return err
	}

	h.a.ErrorContains(enable(), "not allowed to run this")
	h.a.ErrorContains(service.DefaultWorkflow.UndeleteByID(h.secCtx(), gone.ID), "not allowed to run this")

	helpers.AllowMe(h, runAs.RbacResource(), "impersonate")
	h.noError(enable())
	h.noError(service.DefaultWorkflow.UndeleteByID(h.secCtx(), gone.ID))
}

// Restoring a run-as TAQ takes impersonate on its run-as user
func TestNgAutomation_restoreRunAsNeedsImpersonate(t *testing.T) {
	h := newHelper(t)
	runAs := h.repoMakeRunAsUser()
	helpers.AllowMe(h, types.NgAutomationRbacResource(0), "read", "undelete")

	now := time.Now()
	atm := &types.NgAutomation{ID: id.Next(), Handle: "taq_" + rs(), RunAs: runAs.ID, CreatedAt: now, DeletedAt: &now}
	h.noError(store.CreateAutomationNgAutomation(context.Background(), service.DefaultStore, atm))

	h.a.ErrorContains(service.DefaultNgAutomation.UndeleteByID(h.secCtx(), atm.ID), "not allowed to run this")

	helpers.AllowMe(h, runAs.RbacResource(), "impersonate")
	h.noError(service.DefaultNgAutomation.UndeleteByID(h.secCtx(), atm.ID))
}
