package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/automation/types"
	manager "github.com/crusttech/human/server/pkg/automation_exec/runtime_manager"
	"github.com/crusttech/human/server/pkg/id"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// stopAccess allows everything, and managing runs only when told to
type stopAccess struct {
	permissiveNgAutomationAccess
	manage bool
}

func (a stopAccess) CanManageExecutionsOnNgAutomation(context.Context, *types.NgAutomation) bool {
	return a.manage
}

// TL;DR: Stopping a TAQ's run takes "manage runs" on the TAQ, in a project of
// any status.
// Example: an admin stops the import a published project's TAQ is stuck in; a
// member who can only read the TAQ cannot.
func TestNgAutomation_StopExecution(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusPublished)
	a := h.seedTAQ(t, validTAQ(p.ID, "stoppable", true))
	run := nextID()

	h.svc.ac = stopAccess{}
	err := h.svc.StopExecution(h.ctx, a.ID, run)
	require.Equal(t, "notAllowedToManageExecutions", execRefusal(err))
	require.Empty(t, h.eng.stopped)

	h.svc.ac = stopAccess{manage: true}
	require.NoError(t, h.svc.StopExecution(h.ctx, a.ID, run))
	require.Equal(t, []id.ID{id.MustNumID(run)}, h.eng.stopped)

	h.eng.stopErr = manager.ErrExecutionNotFound
	err = h.svc.StopExecution(h.ctx, a.ID, run)
	require.Equal(t, "executionNotRunning", execRefusal(err))
}
