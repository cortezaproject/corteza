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

// TL;DR: every run a caller starts takes read and execute on the TAQ —
// REST, the MCP tool and agents alike; only a TAQ's own triggers and chatbot
// hooks run without them.
func TestNgAutomation_ExecNeedsReadAndExecute(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	// disabled, so a run that gets past access stops before the engine
	a := h.seedTAQ(t, validTAQ(p.ID, "on_demand", false))

	entries := map[string]func() error{
		"ExecAndWait": func() error {
			_, err := h.svc.ExecAndWait(h.ctx, a.ID, types.NgAutomationExecParams{})
			return err
		},
		"Exec": func() error {
			_, err := h.svc.Exec(h.ctx, a.ID, types.NgAutomationExecParams{})
			return err
		},
	}

	for entry, exec := range entries {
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
			t.Run(entry+"/"+tc.name, func(t *testing.T) {
				h.svc.ac = ngAutomationExecAccess{read: tc.read, execute: tc.execute}
				require.Equal(t, tc.refusal, execRefusal(exec()), entry)
			})
		}
	}
}

func TestNgAutomation_ExecTriggeredSkipsAccess(t *testing.T) {
	h := newTAQProjectHarness(t)
	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := h.seedTAQ(t, validTAQ(p.ID, "triggered", false))

	h.svc.ac = ngAutomationExecAccess{}
	_, err := h.svc.ExecTriggered(h.ctx, a.ID, types.NgAutomationExecParams{})
	require.Equal(t, "disabled", execRefusal(err), "%v", err)
}

func (ngAutomationExecAccess) CanBuildInProject(context.Context, uint64) bool { return true }
