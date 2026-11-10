package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A gate request waits on a person when it is open, they did not raise it,
// and a role it names that they hold has not signed.
func TestProjectApprovalItemWaitsOn(t *testing.T) {
	gov, exec := ProjectMemberRoleGovernanceOwner, ProjectMemberRoleExecutiveAuthority
	item := func(state string, by uint64, signed ...ProjectMemberRole) *ProjectApprovalItem {
		a := &ProjectApproval{RequestedBy: by}
		for _, r := range signed {
			a.Signatures = append(a.Signatures, &ProjectApprovalSignature{Role: r, By: 9})
		}
		return &ProjectApprovalItem{ProjectApproval: a, State: state, Signatories: []ProjectMemberRole{gov, exec}}
	}

	assert.True(t, item(GateRequestOpen, 5).WaitsOn(7, []ProjectMemberRole{gov}, false))
	assert.False(t, item(GateRequestOpen, 5, gov).WaitsOn(7, []ProjectMemberRole{gov}, false), "their role already signed")
	assert.True(t, item(GateRequestOpen, 5, gov).WaitsOn(7, []ProjectMemberRole{gov, exec}, false), "another role of theirs has not")
	assert.False(t, item(GateRequestOpen, 7).WaitsOn(7, []ProjectMemberRole{gov}, false), "not on the one who raised it")
	assert.False(t, item(GateRequestSigned, 5).WaitsOn(7, []ProjectMemberRole{gov}, false), "only an open one")
	assert.False(t, item(GateRequestOpen, 5).WaitsOn(7, []ProjectMemberRole{ProjectMemberRoleDataProtectionOfficer}, false), "a role it does not name")
	assert.True(t, item(GateRequestOpen, 5).WaitsOn(7, nil, true), "an organisation owner holds every role")
	assert.False(t, (*ProjectApprovalItem)(nil).WaitsOn(7, nil, true))
}
