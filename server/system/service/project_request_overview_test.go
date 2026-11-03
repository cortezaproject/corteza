package service

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// chainAC reads only the requests of one chain.
type chainAC struct {
	requestAC
	root uint64
}

func (ac chainAC) CanReadProjectRequest(_ context.Context, r *types.ProjectRequest) bool {
	return r.ProjectID == ac.root
}

// The overview counts each queue's open requests the caller reads, those
// unassigned, near breach and breached, and of those resolved in the last 30
// days how many met their service level; a test request is not counted.
func TestProjectRequest_DeskOverview(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	assignee := nextID()
	seedProjectMember(t, s, root.ID, assignee, types.ProjectMemberRoleBuilder)
	svc := &projectRequest{store: s, ac: chainAC{requestAC: requestAC{edit: true}, root: root.ID}}

	defer func(clock func() *time.Time) { now = clock }(now)
	at := time.Now()
	clock := func(ago time.Duration) { v := at.Add(-ago); now = func() *time.Time { return &v } }
	raise := func(priority, status string, ago time.Duration, assigned bool) *types.ProjectRequest {
		t.Helper()
		clock(ago)
		r := &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: priority, Priority: priority, Status: status}
		if assigned {
			r.AssigneeID = assignee
		}
		r, err := svc.Create(ctx, r)
		require.NoError(t, err)
		return r
	}
	resolve := func(r *types.ProjectRequest, ago time.Duration) {
		t.Helper()
		clock(ago)
		upd := r.Clone()
		upd.Status, upd.Meta.Resolution = types.ProjectRequestStatusResolved, "Fixed"
		upd.Meta.Fields = map[string]string{"serious_incident_art73": "no"}
		_, err := svc.Update(ctx, upd)
		require.NoError(t, err)
	}

	raise("high", "in_progress", 7*time.Hour, true) // 8h: near breach
	raise("high", "new", 10*time.Hour, false)       // breached, both clocks
	raise("low", "in_progress", time.Hour, false)   // 80h: on track
	resolve(raise("high", "in_progress", 3*time.Hour, true), time.Hour)
	resolve(raise("high", "in_progress", 12*time.Hour, true), time.Hour)          // 3h late
	resolve(raise("high", "in_progress", 41*24*time.Hour, true), 40*24*time.Hour) // before the window
	resolve(raise("high", "new", 3*time.Hour, true), time.Hour)                   // answered 2h late

	clock(0)
	draft := &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "test", Priority: "high", Status: "new"}
	draft, err := svc.Create(ctx, draft)
	require.NoError(t, err)
	draft.Test = true
	require.NoError(t, store.UpdateProjectRequest(ctx, s, draft))

	overview, err := svc.DeskOverview(ctx, at)
	require.NoError(t, err)
	require.Equal(t, &DeskQueueOverview{Open: 3, Unassigned: 2, NearBreach: 1, Breached: 1, Resolved: 3, Met: 1}, overview["first_line"])
	require.Equal(t, &DeskQueueOverview{}, overview["breach"], "every queue is counted")
}
