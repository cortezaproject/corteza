package types

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var slaT0 = time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)

func slaRequest(queue, priority, status string) *ProjectRequest {
	return &ProjectRequest{Queue: queue, Priority: priority, Status: status, CreatedAt: slaT0}
}

// A standard request runs its priority's targets from when it was raised; a
// statutory one the law's, from an earlier receipt; a due-date one runs to its
// due date and nothing else.
func TestProjectRequestSLA_Targets(t *testing.T) {
	r := slaRequest("first_line", "high", ProjectRequestStatusNew)
	r.ApplySLA(nil, slaT0, DeskSLASettings{})
	require.Equal(t, SLAStandard, r.Meta.SLAPolicy)
	require.Equal(t, slaT0.Add(30*time.Minute), *r.RespondBy)
	require.Equal(t, slaT0.Add(8*time.Hour), *r.ResolveBy)
	require.Nil(t, r.RespondedAt)
	require.Nil(t, r.PausedAt)

	sar := slaRequest("subject_access", "medium", ProjectRequestStatusNew)
	sar.Meta.Fields = map[string]string{"received_at": "2026-11-01T09:00"}
	sar.ApplySLA(nil, slaT0, DeskSLASettings{})
	received := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	require.Equal(t, received.Add(24*time.Hour), *sar.RespondBy)
	require.Equal(t, time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), *sar.ResolveBy, "one calendar month")

	sar.Meta.Fields["received_at"] = "2026-11-05T09:00"
	sar.ApplySLA(nil, slaT0, DeskSLASettings{})
	require.Equal(t, time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC), *sar.ResolveBy, "a receipt after it was raised is not its start")

	breach := slaRequest("breach", "low", ProjectRequestStatusNew)
	breach.ApplySLA(nil, slaT0, DeskSLASettings{})
	require.Equal(t, slaT0.Add(72*time.Hour), *breach.ResolveBy)

	due := slaT0.Add(48 * time.Hour)
	item := slaRequest("work_items", "medium", ProjectRequestStatusNew)
	item.DueAt = &due
	item.ApplySLA(nil, slaT0, DeskSLASettings{})
	require.Equal(t, SLADueDate, item.Meta.SLAPolicy)
	require.Nil(t, item.RespondBy)
	require.Equal(t, due, *item.ResolveBy)
	require.Equal(t, 48*60, item.Meta.ResolveMins)

	none := slaRequest("", "medium", ProjectRequestStatusNew)
	none.ApplySLA(nil, slaT0, DeskSLASettings{})
	require.Empty(t, none.Meta.SLAPolicy)
	require.Nil(t, none.ResolveBy)
}

// Leaving New is the first response, once; a wait stops the clocks and the
// resume moves both deadlines later by the wait.
func TestProjectRequestSLA_ResponseAndPause(t *testing.T) {
	r := slaRequest("first_line", "high", ProjectRequestStatusNew)
	r.ApplySLA(nil, slaT0, DeskSLASettings{})

	step := func(status string, at time.Time) {
		t.Helper()
		old := r.Clone()
		r.Status = status
		r.ApplySLA(old, at, DeskSLASettings{})
	}

	step("assigned", slaT0.Add(20*time.Minute))
	require.Equal(t, slaT0.Add(20*time.Minute), *r.RespondedAt)

	step("waiting_customer", slaT0.Add(time.Hour))
	require.Equal(t, slaT0.Add(time.Hour), *r.PausedAt)
	require.Equal(t, slaT0.Add(8*time.Hour), *r.ResolveBy, "a pause moves nothing until it ends")

	step("waiting_third_party", slaT0.Add(2*time.Hour))
	require.Equal(t, slaT0.Add(time.Hour), *r.PausedAt, "one wait to another is the same pause")

	step("in_progress", slaT0.Add(4*time.Hour))
	require.Nil(t, r.PausedAt)
	require.Equal(t, slaT0.Add(11*time.Hour), *r.ResolveBy)
	require.Equal(t, slaT0.Add(30*time.Minute), *r.RespondBy, "a response already given keeps its deadline")
	require.Equal(t, slaT0.Add(20*time.Minute), *r.RespondedAt, "the first response is kept")

	step("waiting_customer", slaT0.Add(5*time.Hour))
	step("resolved", slaT0.Add(6*time.Hour))
	require.Nil(t, r.PausedAt)
	require.Equal(t, slaT0.Add(12*time.Hour), *r.ResolveBy, "resolving ends a pause")

	step("in_progress", slaT0.Add(20*time.Hour))
	require.Equal(t, slaT0.Add(12*time.Hour), *r.ResolveBy, "a reopened request keeps its deadline")
}

// A new priority or queue sets the targets again from the same start, keeping
// the time already paused; a due date never pauses.
func TestProjectRequestSLA_Retarget(t *testing.T) {
	r := slaRequest("first_line", "medium", "in_progress")
	r.ApplySLA(nil, slaT0, DeskSLASettings{})
	require.Equal(t, slaT0, *r.RespondedAt, "raised past New, it responded when raised")

	old := r.Clone()
	r.Status = "waiting_customer"
	r.ApplySLA(old, slaT0.Add(time.Hour), DeskSLASettings{})
	old = r.Clone()
	r.Status = "in_progress"
	r.ApplySLA(old, slaT0.Add(3*time.Hour), DeskSLASettings{})
	require.Equal(t, slaT0.Add(26*time.Hour), *r.ResolveBy)

	old = r.Clone()
	r.Priority = "critical"
	r.ApplySLA(old, slaT0.Add(4*time.Hour), DeskSLASettings{})
	require.Equal(t, 240, r.Meta.ResolveMins)
	require.Equal(t, slaT0.Add(6*time.Hour), *r.ResolveBy, "P1's 4h plus the 2h already paused")

	old = r.Clone()
	r.Queue = "breach"
	r.ApplySLA(old, slaT0.Add(5*time.Hour), DeskSLASettings{})
	require.Equal(t, SLAStatutory72, r.Meta.SLAPolicy)
	require.Equal(t, slaT0.Add(74*time.Hour), *r.ResolveBy)

	due := slaT0.Add(24 * time.Hour)
	item := slaRequest("fixes", "medium", "in_progress")
	item.DueAt = &due
	item.ApplySLA(nil, slaT0, DeskSLASettings{})
	old = item.Clone()
	item.Status = "waiting_customer"
	item.ApplySLA(old, slaT0.Add(time.Hour), DeskSLASettings{})
	require.Nil(t, item.PausedAt)
	moved := due.Add(24 * time.Hour)
	old = item.Clone()
	item.DueAt = &moved
	item.ApplySLA(old, slaT0.Add(2*time.Hour), DeskSLASettings{})
	require.Equal(t, moved, *item.ResolveBy)
}

// A request raised before service levels gets the clocks it would have had,
// and a client cannot set them.
func TestProjectRequestSLA_FillAndIgnore(t *testing.T) {
	upd := slaT0.Add(3 * time.Hour)
	r := slaRequest("first_line", "low", "waiting_customer")
	r.UpdatedAt = &upd
	r.FillSLA(DeskSLASettings{})
	require.Equal(t, slaT0.Add(80*time.Hour), *r.ResolveBy)
	require.Equal(t, slaT0, *r.RespondedAt)
	require.Equal(t, upd, *r.PausedAt)

	old := r.Clone()
	forged := slaT0.Add(1000 * time.Hour)
	r.ResolveBy, r.PausedAt, r.Meta.ResolveMins = &forged, nil, 99999
	r.ApplySLA(old, slaT0.Add(4*time.Hour), DeskSLASettings{})
	require.Equal(t, slaT0.Add(80*time.Hour), *r.ResolveBy)
	require.Equal(t, upd, *r.PausedAt)
	require.Equal(t, 80*60, r.Meta.ResolveMins)
}

// The running clock warns at 75% of its target: the first response until it
// is given, then the resolution; a pause or a resolve takes the warning away.
func TestProjectRequestSLA_WarnAt(t *testing.T) {
	r := slaRequest("first_line", "high", ProjectRequestStatusNew)
	r.ApplySLA(nil, slaT0, DeskSLASettings{})
	require.Equal(t, slaT0.Add(22*time.Minute+30*time.Second), *r.SlaWarnAt, "75% of 30m")

	step := func(status string, at time.Time) {
		t.Helper()
		old := r.Clone()
		r.Status = status
		r.ApplySLA(old, at, DeskSLASettings{})
	}
	step("in_progress", slaT0.Add(10*time.Minute))
	require.Equal(t, slaT0.Add(6*time.Hour), *r.SlaWarnAt, "75% of 8h")

	step("waiting_customer", slaT0.Add(time.Hour))
	require.Nil(t, r.SlaWarnAt)
	step("in_progress", slaT0.Add(2*time.Hour))
	require.Equal(t, slaT0.Add(7*time.Hour), *r.SlaWarnAt, "moved by the hour paused")

	step("resolved", slaT0.Add(3*time.Hour))
	require.Nil(t, r.SlaWarnAt)

	old := slaRequest("first_line", "low", "assigned")
	old.Meta.SLAPolicy, old.Meta.ResolveMins = SLAStandard, 80*60
	due := slaT0.Add(80 * time.Hour)
	old.ResolveBy, old.RespondedAt = &due, &slaT0
	old.FillSLA(DeskSLASettings{})
	require.Equal(t, slaT0.Add(60*time.Hour), *old.SlaWarnAt, "a request with clocks but no warning gets one")
}

// A running clock warns at the warning share of its target and breaches at
// its deadline; a paused, resolved or answered clock is in no stage.
func TestProjectRequestSLA_Stages(t *testing.T) {
	sla := DeskSLASettings{}
	r := slaRequest("first_line", "high", ProjectRequestStatusNew) // 30m / 8h
	r.ApplySLA(nil, slaT0, sla)

	require.Empty(t, r.SLAStages(slaT0.Add(22*time.Minute), sla), "74% of the first response")
	require.Equal(t, map[string]string{SLAClockRespond: SLAWarned}, r.SLAStages(slaT0.Add(22*time.Minute+30*time.Second), sla))
	require.Equal(t, map[string]string{SLAClockRespond: SLABreached}, r.SLAStages(slaT0.Add(30*time.Minute), sla))
	require.Equal(t,
		map[string]string{SLAClockRespond: SLABreached, SLAClockResolve: SLAWarned},
		r.SLAStages(slaT0.Add(6*time.Hour), sla))

	answered := r.Clone()
	answered.Status = "in_progress"
	answered.ApplySLA(r, slaT0.Add(time.Hour), sla)
	require.Equal(t, map[string]string{SLAClockResolve: SLABreached}, answered.SLAStages(slaT0.Add(9*time.Hour), sla))

	paused := r.Clone()
	paused.Status = "waiting_customer"
	paused.ApplySLA(r, slaT0.Add(time.Minute), sla)
	require.Empty(t, paused.SLAStages(slaT0.Add(9*time.Hour), sla))

	resolved := answered.Clone()
	resolved.Status = ProjectRequestStatusResolved
	require.Empty(t, resolved.SLAStages(slaT0.Add(9*time.Hour), sla))

	require.Equal(t, map[string]string{SLAClockRespond: SLAWarned}, r.SLAStages(slaT0.Add(15*time.Minute), DeskSLASettings{WarnPct: 50}),
		"the desk's warning share")
}

// Each stage is told once; a breach is told after its warning, and a
// deadline moved later forgets what it no longer reaches while a pause keeps
// it.
func TestProjectRequestSLA_Told(t *testing.T) {
	sla := DeskSLASettings{}
	r := slaRequest("first_line", "high", ProjectRequestStatusNew)
	r.ApplySLA(nil, slaT0, sla)

	at := slaT0.Add(25 * time.Minute)
	require.Equal(t, map[string]string{SLAClockRespond: SLAWarned}, r.SLAToTell(at, sla))
	r.Meta.SLATold = map[string]string{SLAClockRespond: SLAWarned}
	require.Empty(t, r.SLAToTell(at, sla), "told already")
	require.Equal(t, map[string]string{SLAClockRespond: SLABreached}, r.SLAToTell(slaT0.Add(31*time.Minute), sla))

	r.Meta.SLATold = map[string]string{SLAClockRespond: SLABreached}
	edit := r.Clone()
	edit.Title, edit.Meta.SLATold = "Renamed", nil
	edit.ApplySLA(r, slaT0.Add(40*time.Minute), sla)
	require.Equal(t, map[string]string{SLAClockRespond: SLABreached}, edit.Meta.SLATold, "a save keeps what was told")

	wait := r.Clone()
	wait.Status = "waiting_customer"
	wait.ApplySLA(r, slaT0.Add(40*time.Minute), sla)
	require.Equal(t, map[string]string{SLAClockRespond: SLABreached}, wait.Meta.SLATold, "a pause keeps what was told")

	lower := r.Clone()
	lower.Priority = "low" // 8h / 80h
	lower.ApplySLA(r, slaT0.Add(40*time.Minute), sla)
	require.Nil(t, lower.Meta.SLATold, "a later deadline is told again when it gets there")
	require.Empty(t, lower.SLAToTell(slaT0.Add(40*time.Minute), sla))
	require.Equal(t, map[string]string{SLAClockRespond: SLAWarned}, lower.SLAToTell(slaT0.Add(6*time.Hour), sla))

	fresh := r.Clone()
	fresh.ApplySLA(nil, slaT0, sla)
	require.Nil(t, fresh.Meta.SLATold, "a new request has been told nothing")
}

// A one-month request is due on the same date a calendar month after its
// receipt, or on the last day of that month when it has no such date.
func TestProjectRequestSLA_CalendarMonth(t *testing.T) {
	for _, c := range []struct{ received, due string }{
		{"2027-01-31T09:00", "2027-02-28T09:00"},
		{"2028-01-31T09:00", "2028-02-29T09:00"},
		{"2027-03-15T09:00", "2027-04-15T09:00"},
		{"2027-03-31T16:30", "2027-04-30T16:30"},
		{"2027-12-31T09:00", "2028-01-31T09:00"},
	} {
		raised, _ := parseFieldTime(c.received)
		r := &ProjectRequest{Queue: "subject_access", Priority: "medium", Status: ProjectRequestStatusNew, CreatedAt: raised}
		r.ApplySLA(nil, raised, DeskSLASettings{})
		due, _ := parseFieldTime(c.due)
		require.Equal(t, due, *r.ResolveBy, "received %s", c.received)
	}
}

// A breach's 72 hours never stop; a one-month request stops only while it
// waits on the data subject; a standard request stops for either wait.
func TestProjectRequestSLA_StatutoryPauses(t *testing.T) {
	for _, c := range []struct {
		queue, status string
		paused        bool
	}{
		{"breach", "waiting_customer", false},
		{"breach", "waiting_third_party", false},
		{"subject_access", "waiting_customer", true},
		{"subject_access", "waiting_third_party", false},
		{"erasure", "waiting_third_party", false},
		{"first_line", "waiting_third_party", true},
	} {
		r := slaRequest(c.queue, "high", ProjectRequestStatusNew)
		r.ApplySLA(nil, slaT0, DeskSLASettings{})
		old := r.Clone()
		r.Status = c.status
		r.ApplySLA(old, slaT0.Add(time.Hour), DeskSLASettings{})
		require.Equal(t, c.paused, r.PausedAt != nil, "%s on %s", c.queue, c.status)
	}
}

// An incident's awareness is its detection, a privacy request's its receipt,
// when either is earlier than the request was raised.
func TestProjectRequest_AwareAt(t *testing.T) {
	inc := &ProjectRequest{Type: ProjectRequestIncident, CreatedAt: slaT0, Meta: ProjectRequestMeta{Fields: map[string]string{"detected_at": "2026-11-01T08:00", "received_at": "2026-10-01T08:00"}}}
	require.Equal(t, time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC), inc.AwareAt())
	inc.Meta.Fields["detected_at"] = "2026-11-04T08:00"
	require.Equal(t, slaT0, inc.AwareAt(), "a detection after it was raised is not its awareness")

	prv := &ProjectRequest{Type: ProjectRequestPrivacy, CreatedAt: slaT0, Meta: ProjectRequestMeta{Fields: map[string]string{"received_at": "2026-11-02T10:00"}}}
	require.Equal(t, time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC), prv.AwareAt())
}

// A serious incident names its Art. 73 case before it is resolved; a "no", or
// a request whose type asks nothing, needs nothing more.
func TestProjectRequest_RegulatoryAnswered(t *testing.T) {
	inc := func(f map[string]string) ProjectRequest {
		return ProjectRequest{Type: ProjectRequestIncident, Meta: ProjectRequestMeta{Fields: f}}
	}
	require.False(t, inc(nil).RegulatoryAnswered())
	require.True(t, inc(map[string]string{SeriousIncidentField: "no"}).RegulatoryAnswered())
	require.False(t, inc(map[string]string{SeriousIncidentField: "yes"}).RegulatoryAnswered())
	require.True(t, inc(map[string]string{SeriousIncidentField: "yes", SeriousIncidentCaseField: "death"}).RegulatoryAnswered())
	require.True(t, ProjectRequest{Type: ProjectRequestTask}.RegulatoryAnswered())
}
