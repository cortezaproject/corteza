package service

import (
	"fmt"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/auth"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type taqTestEvent struct{ encodeErr error }

func (taqTestEvent) ResourceType() string                  { return "compose:record" }
func (taqTestEvent) EventType() string                     { return "afterCreate" }
func (taqTestEvent) Match(eventbus.ConstraintMatcher) bool { return true }
func (e taqTestEvent) EncodeVars() (*expr.Vars, error) {
	return &expr.Vars{}, e.encodeErr
}

// TL;DR: every error a triggered TAQ fails an event with names that TAQ, so
// the connector poll log can say which TAQ failed. Example: a TAQ whose run
// failed without a message logged no TAQ, and nobody knew which one to fix.
func TestMakeAutomationHandler_EveryFailureNamesTheTAQ(t *testing.T) {
	h := newTAQProjectHarness(t)
	prevUsers := DefaultUser
	DefaultUser = anyUser{}
	t.Cleanup(func() { DefaultUser = prevUsers })
	ctx := auth.SetIdentityToContext(h.ctx, auth.Authenticated(7001))

	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := h.seedTAQ(t, validTAQ(p.ID, "copy_rows", true))
	handler := makeAutomationHandler(h.svc, a, a.Triggers[0])

	cases := []struct {
		name    string
		ev      taqTestEvent
		result  *execTypes.ExecutionResult
		execErr error
	}{
		{"event vars do not encode", taqTestEvent{encodeErr: fmt.Errorf("bad vars")}, nil, nil},
		{"the TAQ does not start", taqTestEvent{}, nil, fmt.Errorf("engine down")},
		{"failed run without a message", taqTestEvent{}, &execTypes.ExecutionResult{Status: execTypes.StatusFailed}, nil},
		{"failed run with a message", taqTestEvent{}, &execTypes.ExecutionResult{Status: execTypes.StatusFailed, Error: "Unable to parse range"}, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h.eng.waitResult, h.eng.waitErr = c.result, c.execErr

			err := handler(ctx, c.ev)
			require.Error(t, err)

			taq, ok := types.FailedTAQOf(err)
			require.True(t, ok, "failure names a TAQ: %v", err)
			require.Equal(t, a.ID, taq.ID)
			require.Equal(t, "copy_rows", taq.Name)
		})
	}

	h.eng.waitResult, h.eng.waitErr = &execTypes.ExecutionResult{}, nil
	require.NoError(t, handler(ctx, taqTestEvent{}), "a run that did not fail is no error")
}
