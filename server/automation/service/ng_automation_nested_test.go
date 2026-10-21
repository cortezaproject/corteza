package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/automation/types"
	manager "github.com/crusttech/human/server/pkg/automation_exec/runtime_manager"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// TL;DR: A TAQ that keeps firing itself is refused with the call stack error.
// Example: a TAQ updates the record that triggers it; the save that would go
// one level too deep fails with "This TAQ called itself too many times".
func TestNgAutomation_CallStackRefusal(t *testing.T) {
	h := newTAQProjectHarness(t)
	prevUsers := DefaultUser
	DefaultUser = anyUser{}
	t.Cleanup(func() { DefaultUser = prevUsers })

	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := h.seedTAQ(t, validTAQ(p.ID, "loops", true))
	h.eng.waitErr = manager.ErrCallStackExceeded

	_, err := h.svc.ExecTriggered(h.ctx, a.ID, types.NgAutomationExecParams{EntryPoint: "trigger_11"})
	require.Equal(t, "maximumCallStackSizeExceeded", execRefusal(err))
}
