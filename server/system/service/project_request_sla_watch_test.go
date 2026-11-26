package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// A clock at its warning share tells the queue's owner and the assignee, one
// past its deadline the escalation person, each once and only whoever reads
// the request; with nobody named to escalate to, the queue's owner is told.
// Each is on the request's timeline with who it told.
func TestProjectRequest_TellSLA(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	owner, assignee, escalate, outsider := nextID(), nextID(), nextID(), nextID()
	seedProjectMember(t, s, root.ID, assignee, types.ProjectMemberRoleBuilder)
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{ChainReaders: map[string][]uint64{"manage.incidents": {owner, assignee, escalate}}}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	defer func(cur *types.AppSettings) { CurrentSettings = cur }(CurrentSettings)
	CurrentSettings = &types.AppSettings{}
	CurrentSettings.Desk.Queues = map[string]types.DeskQueueSettings{"first_line": {OwnerID: strconv.FormatUint(owner, 10)}}
	CurrentSettings.Desk.SLA.EscalateTo = strconv.FormatUint(escalate, 10)

	notes := &requestNotes{}
	log := actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeProductionPolicy())
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}, notifications: notes, actionlog: log}

	defer func(clock func() *time.Time) { now = clock }(now)
	raise := func(title, priority string, ago time.Duration) *types.ProjectRequest {
		t.Helper()
		at := time.Now().Add(-ago)
		now = func() *time.Time { v := at; return &v }
		r, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: title, Priority: priority, Status: "in_progress", AssigneeID: assignee})
		require.NoError(t, err)
		return r
	}
	told := func() map[uint64][]string {
		out := map[uint64][]string{}
		for i, n := range notes.sent {
			require.Equal(t, types.NotificationSourceRequest, n.Source)
			if notes.runs[i] == root.ID {
				out[n.Recipient] = append(out[n.Recipient], n.Config.Simple.Description)
			}
		}
		notes.sent, notes.runs = nil, nil
		return out
	}

	warned := raise("warned", "high", 7*time.Hour) // 8h: at 87%
	breached := raise("breached", "high", 10*time.Hour)
	raise("early", "low", 10*time.Hour) // 80h
	now = func() *time.Time { v := time.Now(); return &v }

	require.NoError(t, svc.TellSLA(ctx, time.Now()))
	require.Contains(t, notes.runs, root.ID, "sent as the project's own run")
	require.Equal(t, map[uint64][]string{
		owner:    {"Reached 75% of its resolution target (8h)"},
		assignee: {"Reached 75% of its resolution target (8h)"},
		escalate: {"Breached its resolution target (8h)"},
	}, told())

	require.NoError(t, svc.TellSLA(ctx, time.Now()))
	require.Empty(t, told(), "each stage is told once")

	stored, err := store.LookupProjectRequestByID(ctx, s, breached.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]string{types.SLAClockResolve: types.SLABreached}, stored.Meta.SLATold)

	// A save keeps what was told.
	stored.Title = "breached, renamed"
	_, err = svc.Update(ctx, stored)
	require.NoError(t, err)
	require.NoError(t, svc.TellSLA(ctx, time.Now()))
	require.Empty(t, told())

	tl, err := svc.Timeline(ctx, warned.ID)
	require.NoError(t, err)
	require.Equal(t, "slaWarned", tl.Entries[0].Event)
	require.Equal(t, types.SLAClockResolve, tl.Entries[0].Clock)
	require.ElementsMatch(t, []string{strconv.FormatUint(owner, 10), strconv.FormatUint(assignee, 10)}, tl.Entries[0].NotifiedIDs)
	tl, err = svc.Timeline(ctx, breached.ID)
	require.NoError(t, err)
	var events []string
	for _, e := range tl.Entries {
		events = append(events, e.Event)
	}
	require.Contains(t, events, "slaEscalated")
	require.NotContains(t, events, "slaWarned", "a breach found first is told as a breach")

	CurrentSettings.Desk.SLA.EscalateTo = ""
	raise("nobody named", "high", 10*time.Hour)
	require.NoError(t, svc.TellSLA(ctx, time.Now()))
	require.Equal(t, map[uint64][]string{owner: {"Breached its resolution target (8h)"}}, told(), "the queue's owner")

	// A notice the bell refuses is not logged as told.
	notes.refuse = escalate
	CurrentSettings.Desk.SLA.EscalateTo = strconv.FormatUint(escalate, 10)
	refused := raise("refused", "high", 10*time.Hour)
	require.NoError(t, svc.TellSLA(ctx, time.Now()))
	require.Empty(t, told())
	tl, err = svc.Timeline(ctx, refused.ID)
	require.NoError(t, err)
	require.Equal(t, "slaEscalated", tl.Entries[0].Event)
	require.Empty(t, tl.Entries[0].NotifiedIDs)
	notes.refuse = 0

	CurrentSettings.Desk.SLA.EscalateTo = strconv.FormatUint(outsider, 10)
	unread := raise("not read", "high", 10*time.Hour)
	require.NoError(t, svc.TellSLA(ctx, time.Now()))
	require.Empty(t, told(), "who does not read the request is not told")
	tl, err = svc.Timeline(ctx, unread.ID)
	require.NoError(t, err)
	require.Equal(t, "slaEscalated", tl.Entries[0].Event)
	require.Empty(t, tl.Entries[0].NotifiedIDs)
}

func TestSLAMinutes(t *testing.T) {
	for mins, want := range map[int]string{15: "15m", 90: "90m", 240: "4h", 1440: "1d", 43200: "30d", 1500: "25h"} {
		require.Equal(t, want, slaMinutes(mins))
	}
}
