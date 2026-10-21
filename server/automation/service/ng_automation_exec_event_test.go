package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	intAuth "github.com/crusttech/human/server/pkg/auth"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A run is recorded under the event of the trigger it starts from, unless the
// caller names the event itself.
func TestNgAutomation_ExecRecordsTheTriggerEvent(t *testing.T) {
	h := newTAQProjectHarness(t)
	h.eng.waitResult = &execTypes.ExecutionResult{}
	prevUsers := DefaultUser
	DefaultUser = anyUser{}
	t.Cleanup(func() { DefaultUser = prevUsers })
	ctx := intAuth.SetIdentityToContext(h.ctx, intAuth.Authenticated(7001))

	p := h.project(t, systemTypes.ProjectStatusDraft)
	a := validTAQ(p.ID, "two_triggers", true)
	a.Triggers = append(a.Triggers, &types.NgAutomationTrigger{
		ID: 12, Handle: "agent", Enabled: true,
		ResourceType: "automation:trigger:agentic", EventType: "onAgentic",
	})
	a = h.seedTAQ(t, a)

	cases := []struct {
		name            string
		params          types.NgAutomationExecParams
		resource, event string
	}{
		{"first trigger by default", types.NgAutomationExecParams{}, "compose:record", "afterCreate"},
		{"the named entry point", types.NgAutomationExecParams{EntryPoint: "agent"}, "automation:trigger:agentic", "onAgentic"},
		{"the caller's own event", types.NgAutomationExecParams{EventType: "beforeUpdate", ResourceType: "compose:record"}, "compose:record", "beforeUpdate"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := h.svc.ExecAndWait(ctx, a.ID, c.params)
			require.NoError(t, err)
			require.Equal(t, c.resource, h.eng.lastParams.ResourceType)
			require.Equal(t, c.event, h.eng.lastParams.EventType)
		})
	}
}
