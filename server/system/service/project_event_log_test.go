package service

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// reportingActionlog is memoryActionlog that also groups its actions the way
// the store's report does for the event log: by day, resource type, action
// and actor, counting actions and failures.
type reportingActionlog struct{ memoryActionlog }

func (m *reportingActionlog) Report(_ context.Context, rr actionlog.ReportRequest) (actionlog.ReportRowSet, error) {
	typeOf := func(resource string) string {
		for _, t := range rr.ResourceTypes {
			r := strings.TrimPrefix(resource, "corteza::")
			if r == t || strings.HasPrefix(r, t+"/") {
				return t
			}
		}
		return ""
	}
	rows := map[string]*actionlog.ReportRow{}
	out := actionlog.ReportRowSet{}
	for _, a := range m.actions {
		if rr.ResourceRevisionID != 0 && a.ResourceRevisionID != rr.ResourceRevisionID {
			continue
		}
		if !searchMatches(a, rr.Filter) {
			continue
		}
		dims := map[string]any{
			"day":          a.Timestamp.Format("2006-01-02"),
			"resourceType": typeOf(a.Resource),
			"action":       a.Action,
			"actor":        strconv.FormatUint(a.ActorID, 10),
		}
		key := dims["day"].(string) + dims["resourceType"].(string) + a.Action + dims["actor"].(string)
		row := rows[key]
		if row == nil {
			row = &actionlog.ReportRow{Dimensions: dims, Metrics: map[string]float64{}}
			rows[key] = row
			out = append(out, row)
		}
		row.Metrics["count"]++
		if a.Error != "" {
			row.Metrics["errors"]++
		}
	}
	return out, nil
}

// TestEventLogListsWhatHappened — everything recorded against the version,
// records and failures included and reads left out, newest first; each entry
// only for those who read the section showing it, the log only for those who
// read Manage › Event log.
func TestEventLogListsWhatHappened(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &reportingActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "eventlog")
	other := seedRevisionProject(t, s, "eventlog-other")

	reader, noData, noLog := nextID(), nextID(), nextID()
	projectaccess.SetLookup(func(id uint64) projectaccess.Access {
		return projectaccess.Access{
			Members: []uint64{reader, noData, noLog},
			SectionReaders: map[string][]uint64{
				"manage.eventLog":  {reader, noData},
				"manage.incidents": {reader},
				"build.dataLayer":  {reader, noLog},
				"build.agents":     {reader, noData, noLog},
				"context.policies": {reader, noData, noLog},
			},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	day1 := time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC)
	day2 := day1.Add(24 * time.Hour)
	add := func(id, rev, actor uint64, at time.Time, resource, action, errText string) {
		log.actions = append(log.actions, &actionlog.Action{
			ID: id, ResourceRevisionID: rev, ActorID: actor, Timestamp: at,
			Resource: resource, Action: action, Error: errText, Description: action + " " + resource,
		})
	}
	add(1, p.ID, reader, day1, "corteza::system:project-policy/2", "create", "")
	add(2, p.ID, reader, day1, "corteza::compose:record/4/5/6", "create", "")
	add(3, p.ID, reader, day1, "corteza::compose:record/4/5/6", "lookup", "")
	add(4, p.ID, noData, day1, "system:agent/7", "run", "agent execution timed out")
	add(5, other.ID, reader, day1, "corteza::compose:record/4/5/9", "create", "")
	add(6, p.ID, 0, day2, "corteza::system:project/1", "update", "")
	add(7, p.ID, reader, day2, "corteza::compose:record/4/5/6", "delete", "")
	add(8, p.ID, reader, day2, "corteza::system:project-request/9", "create", "")

	ids := func(entries []*ProjectEventLogEntry) []uint64 {
		out := make([]uint64, len(entries))
		for i, e := range entries {
			out[i] = e.ID
		}
		return out
	}

	all, err := svc.EventLog(asUser(reader), p.ID, ProjectEventLogFilter{})
	require.NoError(t, err)
	require.Equal(t, []uint64{8, 7, 6, 4, 2, 1}, ids(all), "records and failures kept; no read, no other version")
	require.Equal(t, "agent execution timed out", all[3].Error)
	require.Equal(t, "manage", all[0].Area, "a request is shown under Manage, whatever its category")
	require.Equal(t, "build.dataLayer", all[1].Area)
	require.Equal(t, "setup", all[2].Area, "the project's own actions are shown under Setup")

	page, err := svc.EventLog(asUser(reader), p.ID, ProjectEventLogFilter{BeforeActionID: 6, Limit: 2})
	require.NoError(t, err)
	require.Equal(t, []uint64{4, 2}, ids(page), "the next page starts below the last entry")

	theirs, err := svc.EventLog(asUser(noData), p.ID, ProjectEventLogFilter{})
	require.NoError(t, err)
	require.Equal(t, []uint64{6, 4, 1}, ids(theirs), "records are hidden without the data layer")

	_, err = svc.EventLog(asUser(noLog), p.ID, ProjectEventLogFilter{})
	require.Error(t, err, "a member who does not read the event log is refused")
	_, err = svc.EventLogCounts(asUser(noLog), p.ID, ProjectEventLogFilter{})
	require.Error(t, err)

	failed, succeeded := true, false
	onlyFailed, err := svc.EventLog(asUser(reader), p.ID, ProjectEventLogFilter{Failed: &failed})
	require.NoError(t, err)
	require.Equal(t, []uint64{4}, ids(onlyFailed))
	wentThrough, err := svc.EventLog(asUser(reader), p.ID, ProjectEventLogFilter{Failed: &succeeded})
	require.NoError(t, err)
	require.Equal(t, []uint64{8, 7, 6, 2, 1}, ids(wentThrough))

	build, err := svc.EventLog(asUser(reader), p.ID, ProjectEventLogFilter{Stage: "build"})
	require.NoError(t, err)
	require.Equal(t, []uint64{7, 4, 2}, ids(build))

	counts, err := svc.EventLogCounts(asUser(reader), p.ID, ProjectEventLogFilter{})
	require.NoError(t, err)
	require.Equal(t, uint(6), counts.Events, "the counts leave out what the list does")
	require.Equal(t, uint(1), counts.Errors)
	require.ElementsMatch(t, actorIDs(reader, noData), counts.Actors, "the system is no one")
	require.Len(t, counts.Days, 2)
	require.Equal(t, ProjectEventLogDay{Day: "2026-10-22", Events: 3, Errors: 1}, *counts.Days[0])
	require.Equal(t, ProjectEventLogDay{Day: "2026-10-23", Events: 3}, *counts.Days[1])

	theirCounts, err := svc.EventLogCounts(asUser(noData), p.ID, ProjectEventLogFilter{})
	require.NoError(t, err)
	require.Equal(t, uint(3), theirCounts.Events, "hidden records are not counted")

	failedCounts, err := svc.EventLogCounts(asUser(reader), p.ID, ProjectEventLogFilter{Failed: &failed})
	require.NoError(t, err)
	require.Equal(t, uint(1), failedCounts.Events)
	require.Equal(t, []string{strconv.FormatUint(noData, 10)}, failedCounts.Actors)

	buildCounts, err := svc.EventLogCounts(asUser(reader), p.ID, ProjectEventLogFilter{Stage: "build"})
	require.NoError(t, err)
	require.Equal(t, uint(3), buildCounts.Events)
}

func actorIDs(ids ...uint64) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.FormatUint(id, 10)
	}
	return out
}

// The counts tell apart every kind a section gates, and the project itself.
func TestEventAreaPutsTheProjectsOwnUnderSetup(t *testing.T) {
	require.Equal(t, "setup", eventArea("corteza::system:project", nil))
	require.Equal(t, "setup", eventArea("corteza::compose:namespace", nil), "the namespace a draft is copied into")
	require.Equal(t, "", eventArea("corteza::system:user", nil))
}

func TestEventLogCountsTellKindsApart(t *testing.T) {
	require.Contains(t, eventLogTypes(), "compose:record")
	require.Contains(t, eventLogTypes(), "system:project")
	require.Contains(t, eventLogTypes(), "system:agent")
	require.Contains(t, eventLogTypes(), "system:label-definition")
}

func TestEventLogFilesLabelChangesUnderSetupLabels(t *testing.T) {
	areas, ok := eventSections("corteza::system:label-definition", "create")
	require.True(t, ok)
	require.Equal(t, []string{"setup.labels"}, areas)
}

// An event's chain holds every event of its trace, reads left out and what
// they caused hung from their own cause; what the caller's view of the log
// does not hold stays in it as a blank link. An event the caller's log does
// not list has no chain to read.
func TestEventChainKeepsWhatTheCallerCannotSeeAsBlanks(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &reportingActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "eventchain")
	other := seedRevisionProject(t, s, "eventchain-other")

	reader, noData := nextID(), nextID()
	projectaccess.SetLookup(func(id uint64) projectaccess.Access {
		return projectaccess.Access{
			Members: []uint64{reader, noData},
			SectionReaders: map[string][]uint64{
				"manage.eventLog": {reader, noData},
				"build.dataLayer": {reader},
				"build.agents":    {reader, noData},
			},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	at := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)
	add := func(id, rev, parent uint64, trace, resource, action string) {
		log.actions = append(log.actions, &actionlog.Action{
			ID: id, ResourceRevisionID: rev, ParentActionID: parent, TraceID: trace,
			Timestamp: at.Add(time.Duration(id) * time.Millisecond),
			Resource:  resource, Action: action, Description: action + " " + resource,
		})
	}
	add(1, p.ID, 0, "t", "corteza::compose:record/4/5/6", "create")
	add(2, p.ID, 1, "t", "system:agent/7", "run")
	add(3, p.ID, 2, "t", "corteza::compose:record/4/5/6", "lookup")
	add(4, p.ID, 3, "t", "corteza::compose:record/4/5/6", "update")
	add(5, other.ID, 4, "t", "corteza::compose:record/4/5/9", "create")
	add(6, 0, 0, "t", "system:auth", "authenticate")
	add(7, p.ID, 0, "elsewhere", "corteza::compose:record/4/5/6", "delete")
	add(8, p.ID, 0, "", "corteza::compose:record/4/5/6", "delete")

	type link struct {
		parent uint64
		hidden bool
	}
	links := func(c *ProjectEventChain) map[uint64]link {
		out := map[uint64]link{}
		for _, e := range c.Set {
			out[e.ID] = link{e.ParentActionID, e.Hidden}
		}
		return out
	}

	chain, err := svc.EventChain(asUser(reader), p.ID, 4)
	require.NoError(t, err)
	require.True(t, chain.Traced)
	require.Equal(t, map[uint64]link{
		1: {0, false},
		2: {1, false},
		4: {2, false},
		5: {4, true},
		6: {0, true},
	}, links(chain), "the read is gone and the update hangs from the run; another version and the sign-in are blanks")
	for _, e := range chain.Set {
		if e.Hidden {
			require.Empty(t, e.Resource+e.Action+e.Description, "a blank says nothing of what happened")
			require.Zero(t, e.ActorID)
			require.Nil(t, e.Severity)
		}
	}

	theirs, err := svc.EventChain(asUser(noData), p.ID, 2)
	require.NoError(t, err)
	require.Equal(t, map[uint64]link{
		1: {0, true},
		2: {1, false},
		4: {2, true},
		5: {4, true},
		6: {0, true},
	}, links(theirs), "records are blanks without the data layer")

	_, err = svc.EventChain(asUser(noData), p.ID, 4)
	require.Error(t, err, "an event the caller's log does not list has no chain")
	_, err = svc.EventChain(asUser(reader), p.ID, 5)
	require.Error(t, err, "an event of another version is not this one's")
	_, err = svc.EventChain(asUser(reader), p.ID, 3)
	require.Error(t, err, "a read is not in the log")

	untraced, err := svc.EventChain(asUser(reader), p.ID, 8)
	require.NoError(t, err)
	require.False(t, untraced.Traced)
	require.Equal(t, map[uint64]link{8: {0, false}}, links(untraced))
}

// TestEventLogTellsWhoAServiceLevelReached — a request's warning or breach
// carries its clock, who was told and the request, nobody when no one was;
// other entries carry none.
func TestEventLogTellsWhoAServiceLevelReached(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &reportingActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "eventlog-sla")

	at := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	add := func(id uint64, action string, meta actionlog.Meta) {
		log.actions = append(log.actions, &actionlog.Action{
			ID: id, ResourceRevisionID: p.ID, Timestamp: at.Add(time.Duration(id) * time.Minute),
			Resource: "corteza::system:project-request/9", Action: action, Meta: meta,
		})
	}
	add(1, "create", actionlog.Meta{"projectRequest.title": "Login slow"})
	add(2, "slaWarned", actionlog.Meta{"slaClock": "respond", "notifiedIDs": "11,12", "projectRequest.title": "Login slow"})
	add(3, "slaBreached", actionlog.Meta{"slaClock": "resolve", "notifiedIDs": "", "projectRequest.title": "Login slow"})

	set, err := svc.EventLog(asUser(nextID()), p.ID, ProjectEventLogFilter{})
	require.NoError(t, err)
	require.Len(t, set, 3)
	require.Equal(t, &ProjectEventSLA{Clock: "resolve", NotifiedIDs: []string{}, Request: "Login slow"}, set[0].SLA,
		"a breach nobody was told of says so")
	require.Equal(t, &ProjectEventSLA{Clock: "respond", NotifiedIDs: []string{"11", "12"}, Request: "Login slow"}, set[1].SLA)
	require.Nil(t, set[2].SLA, "only warnings and breaches carry a service level")

	chain := chainEntry(asUser(nextID()), p.ID, log.actions[2], 0)
	require.Equal(t, set[0].SLA, chain.SLA, "a chain words it the same")
}

// TestEventLogSearchesWhatTheServerHolds — a search keeps the entries whose
// description, action, resource or error holds it, or made by a person whose
// name holds it, and the counts count those alone.
func TestEventLogSearchesWhatTheServerHolds(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &reportingActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "eventlog-search")

	ada := nextID()
	require.NoError(t, store.CreateUser(context.Background(), s, &types.User{
		ID: ada, Name: "Ada Lovelace", Email: "ada@search.test", Handle: "ada_search", CreatedAt: time.Now(),
	}))

	at := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	add := func(id, actor uint64, resource, action, description, errText string) {
		log.actions = append(log.actions, &actionlog.Action{
			ID: id, ResourceRevisionID: p.ID, ActorID: actor, Timestamp: at.Add(time.Duration(id) * time.Minute),
			Resource: resource, Action: action, Description: description, Error: errText,
		})
	}
	add(1, 0, "corteza::system:project-policy/2", "create", "policy Retention created", "")
	add(2, ada, "corteza::system:project-request/3", "create", "request Outage created", "")
	add(3, 0, "corteza::system:project-request/3", "update", "request Outage updated", "SLA store unavailable")

	ids := func(f ProjectEventLogFilter) []uint64 {
		set, err := svc.EventLog(asUser(nextID()), p.ID, f)
		require.NoError(t, err)
		out := make([]uint64, len(set))
		for i, e := range set {
			out[i] = e.ID
		}
		return out
	}
	require.Equal(t, []uint64{1}, ids(ProjectEventLogFilter{Search: "retention"}), "the description, ignoring case")
	require.Equal(t, []uint64{1}, ids(ProjectEventLogFilter{Search: "policy"}), "the resource")
	require.Equal(t, []uint64{3}, ids(ProjectEventLogFilter{Search: "unavailable"}), "the error")
	require.Equal(t, []uint64{2}, ids(ProjectEventLogFilter{Search: "Lovelace"}), "the person, by name")
	require.Equal(t, []uint64{2}, ids(ProjectEventLogFilter{Search: "ada@search"}), "the person, by email")

	counts, err := svc.EventLogCounts(asUser(nextID()), p.ID, ProjectEventLogFilter{Search: "outage"})
	require.NoError(t, err)
	require.Equal(t, uint(2), counts.Events, "the counts count what the search keeps")
	require.Equal(t, uint(1), counts.Errors)
}

// TestEventLogPageSaysWhereToGoOn — a scan that stops before its page fills,
// with older actions left, says where the next page starts; that page holds
// what the first could not reach.
func TestEventLogPageSaysWhereToGoOn(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &reportingActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "eventlog-next")

	at := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	for id := uint64(1); id <= changelogScanLimit+200; id++ {
		action := "lookup"
		if id == 1 {
			action = "create"
		}
		log.actions = append(log.actions, &actionlog.Action{
			ID: id, ResourceRevisionID: p.ID, Timestamp: at.Add(time.Duration(id) * time.Second),
			Resource: "corteza::system:project-policy/2", Action: action,
		})
	}

	ctx := asUser(nextID())
	first, next, err := svc.EventLogPage(ctx, p.ID, ProjectEventLogFilter{})
	require.NoError(t, err)
	require.Empty(t, first, "the scan ends among reads")
	require.NotZero(t, next, "and says where to go on")

	second, last, err := svc.EventLogPage(ctx, p.ID, ProjectEventLogFilter{BeforeActionID: next})
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.Equal(t, uint64(1), second[0].ID)
	require.Zero(t, last, "nothing older is left")
}
