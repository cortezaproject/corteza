package agentic

import (
	"context"
	"testing"
	"time"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withApprovals(t *testing.T, items []*sysTypes.ProjectApprovalItem, waiting []*sysTypes.ProjectApprovalItem) *bool {
	t.Helper()
	asked := false
	origList, origWait := deskApprovals, approvalsWaitingOnCaller
	t.Cleanup(func() { deskApprovals, approvalsWaitingOnCaller = origList, origWait })
	deskApprovals = func(context.Context) ([]*sysTypes.ProjectApprovalItem, error) { return items, nil }
	approvalsWaitingOnCaller = func(context.Context, []*sysTypes.ProjectApprovalItem) ([]*sysTypes.ProjectApprovalItem, error) {
		asked = true
		return waiting, nil
	}
	return &asked
}

func approval(id string, projectID uint64, state string) *sysTypes.ProjectApprovalItem {
	return &sysTypes.ProjectApprovalItem{
		ProjectApproval: &sysTypes.ProjectApproval{ID: id, Gate: "build", RequestedBy: 5,
			Signatures: []*sysTypes.ProjectApprovalSignature{{Role: sysTypes.ProjectMemberRoleGovernanceOwner, By: 9}}},
		State: state, ProjectID: projectID, VersionID: projectID + 10, Needed: 2,
		Signatories: []sysTypes.ProjectMemberRole{sysTypes.ProjectMemberRoleGovernanceOwner, sysTypes.ProjectMemberRoleExecutiveAuthority},
	}
}

func TestProjectApprovalLookup(t *testing.T) {
	withRequestFakes(t)
	a, b, c := approval("a", draftProjectID, "open"), approval("b", otherProjectID, "open"), approval("c", draftProjectID, "signed")
	asked := withApprovals(t, []*sysTypes.ProjectApprovalItem{a, b, c}, []*sysTypes.ProjectApprovalItem{b})
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_approval_lookup", map[string]any{})
	require.NoError(t, err)
	all := out["approvals"].([]any)
	require.Len(t, all, 3, "every project's")
	assert.False(t, *asked)
	first := all[0].(map[string]any)
	assert.Equal(t, []any{"governance-owner"}, first["signed"])
	assert.Contains(t, first["url"], "/desk/approvals?panel=11-a")

	out, err = reg.call(t, "system_project_approval_lookup", map[string]any{"waitingOnMe": true})
	require.NoError(t, err)
	assert.True(t, *asked)
	require.Len(t, out["approvals"], 1)
	assert.Equal(t, "b", out["approvals"].([]any)[0].(map[string]any)["id"])

	out, err = reg.call(t, "system_project_approval_lookup", map[string]any{"projectID": pid(activeProjectID), "state": "open"})
	require.NoError(t, err)
	require.Len(t, out["approvals"], 1, "a version names its whole project; then only the open")
	assert.Equal(t, "a", out["approvals"].([]any)[0].(map[string]any)["id"])

	out, err = reg.call(t, "system_project_approval_lookup", map[string]any{"limit": "2"})
	require.NoError(t, err)
	assert.Len(t, out["approvals"], 2)
	assert.Equal(t, true, out["truncated"])
}

func TestProjectEventLookup(t *testing.T) {
	var got sysService.ProjectEventLogFilter
	var gotProject uint64
	orig := projectEventLog
	t.Cleanup(func() { projectEventLog = orig })
	projectEventLog = func(_ context.Context, projectID uint64, f sysService.ProjectEventLogFilter) ([]*sysService.ProjectEventLogEntry, error) {
		gotProject, got = projectID, f
		return []*sysService.ProjectEventLogEntry{
			{ID: 900, Action: "update", Description: "updated policy Acceptable use", Area: "context.policies"},
			{ID: 899, Action: "create", Description: "created risk scenario"},
		}, nil
	}
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_event_lookup", map[string]any{
		"projectID": pid(activeProjectID), "from": "2026-11-03T00:00:00Z", "stage": "context", "pageCursor": "950", "limit": "2", "failed": false,
	})
	require.NoError(t, err)
	assert.Equal(t, activeProjectID, gotProject)
	assert.Equal(t, time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC), *got.From)
	assert.Equal(t, "context", got.Stage)
	assert.Equal(t, uint64(950), got.BeforeActionID, "the cursor pages back from that action")
	require.NotNil(t, got.Failed)
	assert.False(t, *got.Failed)
	assert.Len(t, out["events"], 2)
	assert.Equal(t, "899", out["nextPageCursor"], "a full page says where the next starts")

	out, err = reg.call(t, "system_project_event_lookup", map[string]any{"projectID": pid(activeProjectID)})
	require.NoError(t, err)
	assert.Nil(t, got.Failed, "failures and successes both")
	assert.Equal(t, "", out["nextPageCursor"], "a short page is the last")

	_, err = reg.call(t, "system_project_event_lookup", map[string]any{"projectID": pid(activeProjectID), "stage": "nowhere"})
	assert.Error(t, err)
	_, err = reg.call(t, "system_project_event_lookup", map[string]any{"projectID": pid(activeProjectID), "from": "last week"})
	assert.Error(t, err)
}
