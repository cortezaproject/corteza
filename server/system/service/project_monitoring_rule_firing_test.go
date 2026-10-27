package service

import (
	"context"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type (
	// mrReadAC lets a caller read monitoring rules, or not.
	mrReadAC struct{ read bool }

	// mrLog is an action log that keeps what it is handed, the way production
	// keeps Notice and worse.
	mrLog struct{ kept actionlog.ActionSet }
)

func (mrReadAC) CanCreateProjectMonitoringRule(context.Context) bool             { return true }
func (mrReadAC) CanEditSectionInProject(context.Context, uint64, ...string) bool { return true }
func (mrReadAC) CanSearchProjectMonitoringRules(context.Context) bool            { return true }
func (ac mrReadAC) CanReadProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool {
	return ac.read
}
func (mrReadAC) CanUpdateProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool {
	return true
}
func (mrReadAC) CanDeleteProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool {
	return true
}

func (l *mrLog) Record(_ context.Context, a *actionlog.Action) {
	if a.Severity <= actionlog.Notice {
		l.kept = append(l.kept, a)
	}
}

func (l *mrLog) Find(_ context.Context, f actionlog.Filter) (actionlog.ActionSet, actionlog.Filter, error) {
	var out actionlog.ActionSet
	for _, a := range l.kept {
		switch {
		case f.RootProjectID != 0 && a.RootProjectID != f.RootProjectID,
			f.FromTimestamp != nil && a.Timestamp.Before(*f.FromTimestamp),
			f.ToTimestamp != nil && a.Timestamp.After(*f.ToTimestamp),
			f.TraceID != "" && a.TraceID != f.TraceID,
			f.Origin != "" && a.RequestOrigin != f.Origin,
			f.Action != "" && a.Action != f.Action:
			continue
		}
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if f.Limit > 0 && uint(len(out)) > f.Limit {
		out = out[:f.Limit]
	}
	return out, f, nil
}

func (l *mrLog) Report(context.Context, actionlog.ReportRequest) (actionlog.ReportRowSet, error) {
	return nil, nil
}

// A firing keeps the events that completed it whole, so its evidence holds
// for an event the log never stored; it is read through its rule.
func TestMonitoringFiring_KeepsItsEvidence(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)

	user := &types.User{ID: nextID(), Handle: "ana", Email: "ana@example.test", CreatedAt: time.Now()}
	require.NoError(t, store.CreateUser(ctx, s, user))

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "count", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{WindowN: 1, WindowUnit: "hours", Count: 2, Steps: mrSteps(mrRead)},
	}
	other := &types.ProjectMonitoringRule{ID: nextID(), ProjectID: rev.ID, Status: "draft", Pattern: "single", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule, other))

	log := &mrLog{}
	ac := &mrReadAC{read: true}
	svc := &projectMonitoringRule{store: s, ac: ac, actionlog: log}
	e := &monitoringEvaluator{
		store: s, log: zap.NewNop(), now: time.Now, fire: svc.fired,
		queue: make(chan *actionlog.Action, 8),
	}
	require.NoError(t, e.reload(ctx))

	t0 := time.Now().Add(-10 * time.Minute).Truncate(time.Second)
	read := func(at time.Time) *actionlog.Action {
		return &actionlog.Action{
			ID: nextID(), Timestamp: at, Event: mrRead, Resource: "corteza::compose:record/1/2/3", Action: "lookup",
			ResourceProjectID: rev.ID, ResourceRevisionID: rev.ID, RootProjectID: rev.ProjectID,
			Severity: actionlog.Info, Description: "looked-up for a record", ActorID: user.ID,
		}
	}
	nearby := &actionlog.Action{
		ID: nextID(), Timestamp: t0.Add(3 * time.Minute), Resource: "corteza::compose:record/1/2/9", Action: "delete",
		RootProjectID: rev.ProjectID, Severity: actionlog.Notice, Description: "deleted record",
	}
	log.Record(ctx, nearby)

	// Info events: evaluated, never kept by the log.
	first, second := read(t0), read(t0.Add(time.Minute))
	for _, a := range []*actionlog.Action{first, second} {
		log.Record(ctx, a)
		e.Listen(a)
		e.step(ctx, <-e.queue)
	}

	firings, err := svc.Firings(ctx, rule.ID, 0)
	require.NoError(t, err)
	require.Len(t, firings, 1)
	f := firings[0]
	require.Equal(t, 2, f.Events)
	require.True(t, f.FiredAt.Equal(second.Timestamp), "a firing is at its latest event")

	fires, err := svc.Fires(ctx, rev.ID)
	require.NoError(t, err)
	require.Equal(t, map[uint64]int{rule.ID: 1}, fires, "a rule's fires are its stored firings")

	var fire *actionlog.Action
	for _, a := range log.kept {
		if a.Action == "fire" {
			fire = a
		}
	}
	require.NotNil(t, fire, "the firing was not logged")
	require.Equal(t, strconv.FormatUint(f.ID, 10), fire.Meta["firingID"])

	ev, err := svc.Evidence(ctx, rule.ID, f.ID, MonitoringEvidenceOptions{})
	require.NoError(t, err)
	require.Len(t, ev.Firing.Meta.Matches, 2)
	for i, a := range []*actionlog.Action{first, second} {
		m := ev.Firing.Meta.Matches[i]
		require.Equal(t, a.ID, m.ActionID)
		require.Equal(t, mrRead, m.Event)
		require.Equal(t, "looked-up for a record", m.Description)
		require.Equal(t, "info", m.Severity)
	}
	require.Empty(t, ev.Around, "around was not asked for")
	require.Equal(t, map[string]string{strconv.FormatUint(user.ID, 10): "ana"}, ev.Actors, "named by handle, never by email")

	ev, err = svc.Evidence(ctx, rule.ID, f.ID, MonitoringEvidenceOptions{Around: 5})
	require.NoError(t, err)
	require.Equal(t, uint(5), ev.Minutes)
	require.Len(t, ev.Around, 1, "only what the log kept, within the window")
	require.Equal(t, nearby.ID, ev.Around[0].ActionID)
	require.Equal(t, "compose:record.delete", ev.Around[0].Event)
	require.False(t, ev.Around[0].Matched)

	ev, err = svc.Evidence(ctx, rule.ID, f.ID, MonitoringEvidenceOptions{Around: 1})
	require.NoError(t, err)
	require.Empty(t, ev.Around, "an event outside the window")

	_, err = svc.Evidence(ctx, other.ID, f.ID, MonitoringEvidenceOptions{})
	requireErrMessage(t, err, "monitoring rule firing not found")

	ac.read = false
	_, err = svc.Firings(ctx, rule.ID, 0)
	require.Error(t, err, "firings listed without reading the rule")
	_, err = svc.Evidence(ctx, rule.ID, f.ID, MonitoringEvidenceOptions{Around: 5})
	require.Error(t, err, "evidence read without reading the rule")
}
