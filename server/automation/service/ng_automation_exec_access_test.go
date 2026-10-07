package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/errors"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// ngAutomationExecAccess allows everything but what it is told to refuse.
type ngAutomationExecAccess struct {
	permissiveNgAutomationAccess
	read, execute bool
}

func (a ngAutomationExecAccess) CanReadNgAutomation(context.Context, *types.NgAutomation) bool {
	return a.read
}

func (a ngAutomationExecAccess) CanExecuteNgAutomation(context.Context, *types.NgAutomation) bool {
	return a.execute
}

func execRefusal(err error) string {
	var e *errors.Error
	if errors.As(err, &e) {
		if v, ok := e.MetaValue("type"); ok {
			return fmt.Sprint(v)
		}
	}
	return ""
}

// TL;DR: running a TAQ by hand takes read and execute on it.
func TestNgAutomation_ExecOnDemandNeedsReadAndExecute(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	// disabled, so a run that gets past access stops before the engine
	a := h.seedTAQ(t, validTAQ(p.ID, "on_demand", false))

	for _, tc := range []struct {
		name          string
		read, execute bool
		refusal       string
	}{
		{"neither", false, false, "notAllowedToRead"},
		{"read only", true, false, "notAllowedToExecute"},
		{"execute only", false, true, "notAllowedToRead"},
		{"both", true, true, "disabled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h.svc.ac = ngAutomationExecAccess{read: tc.read, execute: tc.execute}
			_, err := h.svc.ExecOnDemand(h.ctx, a.ID, types.NgAutomationExecParams{})
			require.Equal(t, tc.refusal, execRefusal(err), "%v", err)
		})
	}
}

func (ngAutomationExecAccess) CanBuildInProject(context.Context, uint64) bool { return true }
