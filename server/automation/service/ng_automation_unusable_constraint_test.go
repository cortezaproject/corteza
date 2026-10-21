package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

// An enabled trigger with a constraint registration would refuse carries an
// issue naming the constraint and why; a disabled one is not checked.
func TestNgAutomation_UnusableTriggerConstraints(t *testing.T) {
	typed := func(name, op string, vv ...types.NgTriggerConstraintValue) types.NgTriggerConstraint {
		return types.NgTriggerConstraint{Name: name, Op: op, Values: vv}
	}
	val := func(typ, v string) types.NgTriggerConstraintValue {
		return types.NgTriggerConstraintValue{Type: typ, Value: v}
	}

	cases := []struct {
		name     string
		enabled  bool
		resource string
		cc       []types.NgTriggerConstraint
		want     []string
	}{
		{"an ID and a handle", true, "compose:record",
			[]types.NgTriggerConstraint{typed("namespace", "=", val("ID", "1")), typed("module", "eq", val("Handle", "tickets"))}, nil},
		{"an Integer value", true, "compose:record",
			[]types.NgTriggerConstraint{typed("namespace", "=", val("ID", "1")), typed("module", "=", val("Integer", "2"))},
			[]string{`trigger 11's module constraint cannot be used: unknown constraint type "Integer" (expected ID, Handle or String)`}},
		{"values of two types", true, "compose:record",
			[]types.NgTriggerConstraint{typed("module", "=", val("ID", "2"), val("Handle", "tickets"))},
			[]string{"trigger 11's module constraint cannot be used: its values must all be of one type"}},
		{"an unsupported operator", true, "compose:record",
			[]types.NgTriggerConstraint{typed("module", "gt", val("ID", "2"))},
			[]string{`trigger 11's module constraint cannot be used: operator "gt" is not supported`}},
		{"a disabled trigger", false, "compose:record",
			[]types.NgTriggerConstraint{typed("module", "=", val("Integer", "2"))}, nil},
		{"an agentic trigger", true, "automation:trigger:agentic",
			[]types.NgTriggerConstraint{typed("module", "=", val("Integer", "2"))}, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := &types.NgAutomation{Triggers: types.NgAutomationTriggerSet{{
				ID: 11, Enabled: c.enabled, ResourceType: c.resource, EventType: "afterCreate", Constraints: c.cc,
			}}}

			var got []string
			for _, is := range unusableConstraints(a) {
				require.Equal(t, types.IssueCodeTriggerConstraintInvalid, is.Code)
				got = append(got, is.Message)
			}
			require.Equal(t, c.want, got)
		})
	}
}

// A TAQ saved with a constraint registration would refuse is stored with the
// issue and is not registered.
func TestNgAutomation_UnusableConstraintIsAnIssue(t *testing.T) {
	h := newTAQProjectHarness(t)

	a := validTAQ(0, "unusable_constraint", true)
	a.Triggers[0].Constraints = []types.NgTriggerConstraint{
		{Name: "namespace", Op: "=", Values: []types.NgTriggerConstraintValue{{Type: "ID", Value: "1000"}}},
		{Name: "module", Op: "=", Values: []types.NgTriggerConstraintValue{{Type: "Integer", Value: "1001"}}},
	}

	res, err := h.svc.Create(h.ctx, a)
	require.NoError(t, err)
	require.Len(t, res.Issues, 1)
	require.Equal(t, types.IssueCodeTriggerConstraintInvalid, res.Issues[0].Code)
	require.False(t, h.registered(res))
}
