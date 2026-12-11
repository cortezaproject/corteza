package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

func TestValidateScopeRefs_deletedStepScope(t *testing.T) {
	req := require.New(t)

	steps := types.NgAutomationStepSet{
		{ID: 3, Handle: "step3", Arguments: []*types.Expr{
			{ArgumentName: "in", Scope: "step2", Source: "out"},
		}},
	}

	issues := validateScopeRefs(steps, nil)

	req.Len(issues, 1)
	req.Equal(types.IssueCodeScopeUnknown, issues[0].Code)
	req.Equal(types.NgAutomationSeverityError, issues[0].Severity)
	req.Contains(issues[0].Message, `unknown scope "step2"`)
	req.Len(issues[0].Details, 1)

	d := issues[0].Details[0].MissingReference
	req.NotNil(d)
	req.Equal("scope", d.RefKind)
	req.Equal("step2", d.Ref)
	req.Equal(uint64(3), d.StepID)
	req.Equal("arguments", d.Field)
	req.Equal(0, d.FieldIndex)
}

func TestScheduledTriggers(t *testing.T) {
	scheduled := func(event string, enabled bool, runAs uint64, values ...string) *types.NgAutomation {
		vv := make([]types.NgTriggerConstraintValue, len(values))
		for i, v := range values {
			vv[i] = types.NgTriggerConstraintValue{Type: "String", Value: v}
		}
		return &types.NgAutomation{RunAs: runAs, Triggers: types.NgAutomationTriggerSet{{
			ID: 11, ResourceType: "system", EventType: event, Enabled: enabled,
			Constraints: []types.NgTriggerConstraint{{Name: "", Values: vv}},
		}}}
	}

	codes := func(a *types.NgAutomation) (out []string) {
		for _, i := range append(scheduledTriggers(a), systemFiredTriggers(a)...) {
			out = append(out, i.Code)
		}
		return
	}

	for _, tc := range []struct {
		name string
		a    *types.NgAutomation
		want []string
	}{
		{"interval with run-as", scheduled("onInterval", true, 5, "*/5 * * * *"), nil},
		{"timestamp with run-as", scheduled("onTimestamp", true, 5, "2026-10-21T10:00:00Z"), nil},
		{"interval without run-as", scheduled("onInterval", true, 0, "@daily"), []string{types.IssueCodeTriggerRunAsRequired}},
		{"timestamp without run-as", scheduled("onTimestamp", true, 0, "2026-10-21T10:00:00Z"), []string{types.IssueCodeTriggerRunAsRequired}},
		{"disabled without run-as", scheduled("onInterval", false, 0, "@daily"), nil},
		{"bad interval", scheduled("onInterval", true, 5, "every minute"), []string{types.IssueCodeTriggerInvalidInterval}},
		{"bad timestamp", scheduled("onTimestamp", true, 5, "tomorrow"), []string{types.IssueCodeTriggerInvalidTimestamp}},
		{"disabled bad interval", scheduled("onInterval", false, 5, "every minute"), []string{types.IssueCodeTriggerInvalidInterval}},
		{"no value", scheduled("onInterval", true, 5), []string{types.IssueCodeTriggerValueRequired}},
		{"record trigger", &types.NgAutomation{Triggers: types.NgAutomationTriggerSet{{ID: 1, ResourceType: "compose:record", EventType: "afterCreate", Enabled: true}}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, codes(tc.a))
		})
	}
}
