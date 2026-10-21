package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

// An enabled trigger needs a value for every constraint the catalogue marks
// required; a project TAQ is held to its revision's namespace and needs none.
func TestNgAutomation_RequiredTriggerConstraints(t *testing.T) {
	known := []types.ConstructTrigger{{
		ResourceType: "compose:record", EventType: "afterCreate",
		Constraints: []types.ConstructTriggerConstraint{
			{Name: "namespace", Required: true},
			{Name: "module", Required: true},
			{Name: "record"},
		},
	}}

	value := func(name, v string) types.NgTriggerConstraint {
		return types.NgTriggerConstraint{Name: name, Op: "=", Values: []types.NgTriggerConstraintValue{{Type: "ID", Value: v}}}
	}

	cases := []struct {
		name      string
		projectID uint64
		enabled   bool
		event     string
		cc        []types.NgTriggerConstraint
		want      []string
	}{
		{"none given", 0, true, "afterCreate", nil, []string{"trigger 11 needs a namespace to fire on", "trigger 11 needs a module to fire on"}},
		{"both given", 0, true, "afterCreate", []types.NgTriggerConstraint{value("namespace", "1"), value("module", "2")}, nil},
		{"an empty value", 0, true, "afterCreate", []types.NgTriggerConstraint{value("namespace", ""), value("module", "2")}, []string{"trigger 11 needs a namespace to fire on"}},
		{"a project TAQ without a namespace", 7, true, "afterCreate", []types.NgTriggerConstraint{value("module", "2")}, nil},
		{"a project TAQ without a module", 7, true, "afterCreate", nil, []string{"trigger 11 needs a module to fire on"}},
		{"a disabled trigger", 0, false, "afterCreate", nil, nil},
		{"a pair with nothing required", 0, true, "onManual", nil, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := &types.NgAutomation{ProjectID: c.projectID, Triggers: types.NgAutomationTriggerSet{{
				ID: 11, Enabled: c.enabled, ResourceType: "compose:record", EventType: c.event, Constraints: c.cc,
			}}}

			var got []string
			for _, is := range requiredConstraints(known, a) {
				require.Equal(t, types.IssueCodeTriggerConstraintRequired, is.Code)
				got = append(got, is.Message)
			}
			require.Equal(t, c.want, got)
		})
	}
}

// A TAQ saved without a required constraint is stored with the issue and is
// not registered.
func TestNgAutomation_RequiredConstraintIsAnIssue(t *testing.T) {
	h := newTAQProjectHarness(t)

	res, err := h.svc.Create(h.ctx, validTAQ(0, "required_constraint_missing", true))
	require.NoError(t, err)
	require.Len(t, res.Issues, 1)
	require.Equal(t, types.IssueCodeTriggerConstraintRequired, res.Issues[0].Code)
	require.False(t, h.registered(res))
}
