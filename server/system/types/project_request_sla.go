package types

import (
	"maps"
	"slices"
	"strings"
	"time"
)

// Service level policies a queue works to.
const (
	// SLAStandard runs a first response and a resolution target by priority.
	SLAStandard = "standard"
	// SLAStatutory30 and SLAStatutory72 run the targets the law sets.
	SLAStatutory30 = "statutory_30d"
	SLAStatutory72 = "statutory_72h"
	// SLADueDate runs to the due date set on the item, with no first response.
	SLADueDate = "due_date"
)

// A request's clocks, and the stages a running one reaches.
const (
	SLAClockRespond = "respond"
	SLAClockResolve = "resolve"

	// SLAWarned is at the warning share of its target, SLABreached past its
	// deadline.
	SLAWarned   = "warned"
	SLABreached = "breached"
)

var (
	// ProjectRequestQueuePolicies are the service level each queue works to.
	ProjectRequestQueuePolicies = map[string]string{
		"first_line":            SLAStandard,
		"ai_behaviour":          SLAStandard,
		"problems":              SLAStandard,
		"feature_requests":      SLAStandard,
		"operational_tasks":     SLAStandard,
		"oversight_reviews":     SLAStandard,
		"post_incident_reviews": SLAStandard,
		"subject_access":        SLAStatutory30,
		"erasure":               SLAStatutory30,
		"breach":                SLAStatutory72,
		"complaints":            SLAStandard,
		"corrective_actions":    SLADueDate,
		"fixes":                 SLADueDate,
		"work_items":            SLADueDate,
	}

	// ProjectRequestSLATargets are a policy's first response and resolution
	// targets in minutes; the standard policy's by priority.
	ProjectRequestSLATargets = map[string][2]int{
		"critical":     {15, 4 * 60},
		"high":         {30, 8 * 60},
		"medium":       {4 * 60, 24 * 60},
		"low":          {8 * 60, 80 * 60},
		SLAStatutory30: {24 * 60, 30 * 24 * 60},
		SLAStatutory72: {60, 72 * 60},
	}

	// ProjectRequestSLAWarn is the share of a target after which a clock is
	// near its breach.
	ProjectRequestSLAWarn = 0.75

	// ComplaintAckMins is the longest a data protection complaint waits for
	// its acknowledgement: 30 days (UK DPA 2018 s.164A).
	ComplaintAckMins = 30 * 24 * 60

	// SLAClocks are a request's clocks, in the order they run out.
	SLAClocks = []string{SLAClockRespond, SLAClockResolve}

	// ProjectRequestPausedStatuses stop a request's clocks.
	ProjectRequestPausedStatuses = []string{"waiting_customer", "waiting_third_party"}
)

// Target is a policy's first response and resolution targets in minutes:
// the standard policy's by priority as the desk sets them, the law's fixed.
func (s DeskSLASettings) Target(key string) ([2]int, bool) {
	if t, ok := s.Targets[key]; ok && t[0] > 0 && t[1] > 0 && slices.Contains(ProjectRequestPriorities, key) {
		return t, true
	}
	t, ok := ProjectRequestSLATargets[key]
	return t, ok
}

// Warn is the share of a target after which a clock is near its breach.
func (s DeskSLASettings) Warn() float64 {
	return float64(s.WarnPercent()) / 100
}

// WarnPercent is Warn as a whole percent.
func (s DeskSLASettings) WarnPercent() int {
	if s.WarnPct < 1 || s.WarnPct > 99 {
		return int(ProjectRequestSLAWarn * 100)
	}
	return s.WarnPct
}

// Pauses reports whether a status stops the clocks: each wait does unless
// the desk turned it off.
func (s DeskSLASettings) Pauses(status string) bool {
	switch status {
	case "waiting_customer":
		return s.PauseCustomer == nil || *s.PauseCustomer
	case "waiting_third_party":
		return s.PauseThirdParty == nil || *s.PauseThirdParty
	}
	return false
}

// SLAPaused reports whether its clocks are stopped: it waits on someone else
// under a policy that runs a clock, and the desk pauses for that wait. A due
// date does not move, a breach's 72 hours never stop (GDPR Art. 33(1)), and
// a one-month request stops only while it waits on the data subject.
func (r ProjectRequest) SLAPaused(sla DeskSLASettings) bool {
	switch ProjectRequestQueuePolicies[r.Queue] {
	case "", SLADueDate, SLAStatutory72:
		return false
	case SLAStatutory30:
		return r.Status == "waiting_customer" && sla.Pauses(r.Status)
	}
	return sla.Pauses(r.Status)
}

// FillSLA gives a request raised before service levels the clocks it would
// have had: targets from when it was raised, a first response when it left
// New, and a pause from when it last changed while it waits.
func (r *ProjectRequest) FillSLA(sla DeskSLASettings) {
	defer r.SetSLAWarnAt(sla)
	if r.Meta.SLAPolicy != "" || ProjectRequestQueuePolicies[r.Queue] == "" {
		return
	}
	r.setSLATargets(sla, 0, 0)
	if r.RespondedAt == nil && r.Status != ProjectRequestStatusNew {
		at := r.CreatedAt
		r.RespondedAt = &at
	}
	if r.PausedAt == nil && r.SLAPaused(sla) {
		at := r.CreatedAt
		if r.UpdatedAt != nil {
			at = *r.UpdatedAt
		}
		r.PausedAt = &at
	}
}

// RestateStatutory brings an open statutory request timed under earlier
// rules onto the law's: a calendar month from receipt, three once extended,
// keeping the time it already stood paused; a breach's 72 hours from
// awareness, never paused. A one-month request paused on a third party runs
// again with nothing added. It reports whether its clocks changed.
func (r *ProjectRequest) RestateStatutory(sla DeskSLASettings) bool {
	policy := ProjectRequestQueuePolicies[r.Queue]
	if r.Resolved() || r.Meta.SLAPolicy != policy || (policy != SLAStatutory30 && policy != SLAStatutory72) {
		return false
	}
	was := r.Clone()
	respondShift, resolveShift := r.slaShifts()
	if policy == SLAStatutory72 {
		respondShift, resolveShift = 0, 0
	}
	if !r.SLAPaused(sla) {
		r.PausedAt = nil
	}
	r.setSLATargets(sla, respondShift, resolveShift)
	r.syncStatutoryDue()
	r.SetSLAWarnAt(sla)
	return !sameTime(r.RespondBy, was.RespondBy) || !sameTime(r.ResolveBy, was.ResolveBy) ||
		!sameTime(r.PausedAt, was.PausedAt) || !sameTime(r.SlaWarnAt, was.SlaWarnAt) ||
		r.Meta.RespondMins != was.Meta.RespondMins || r.Meta.ResolveMins != was.Meta.ResolveMins ||
		r.Meta.Fields["statutory_due_at"] != was.Meta.Fields["statutory_due_at"]
}

// ApplySLA brings its clocks up to date with the change from old at now: a
// resume moves its deadlines later by the pause, the first status after New
// is its first response, and a new queue, priority, due date, receipt time or
// extension sets its targets again, keeping the time it already stood paused.
// A statutory request's due date is written to its statutory_due_at field.
func (r *ProjectRequest) ApplySLA(old *ProjectRequest, now time.Time, sla DeskSLASettings) {
	defer r.syncStatutoryDue()
	defer r.SetSLAWarnAt(sla)
	if old == nil {
		r.Meta.SLAPolicy, r.RespondBy, r.ResolveBy, r.RespondedAt, r.PausedAt = "", nil, nil, nil, nil
		r.Meta.SLATold = nil
		r.FillSLA(sla)
		return
	}
	old = old.Clone()
	old.FillSLA(sla)
	r.Meta.SLAPolicy, r.Meta.RespondMins, r.Meta.ResolveMins = old.Meta.SLAPolicy, old.Meta.RespondMins, old.Meta.ResolveMins
	r.Meta.SLATold = maps.Clone(old.Meta.SLATold)
	defer r.settleSLATold(now, sla)
	r.RespondBy, r.ResolveBy, r.RespondedAt, r.PausedAt = old.RespondBy, old.ResolveBy, old.RespondedAt, old.PausedAt

	// A clock stands paused until a status that does not pause, whatever the
	// desk has changed since.
	switch was, is := old.PausedAt != nil, r.SLAPaused(sla); {
	case was && !is && r.PausedAt != nil:
		d := now.Sub(*r.PausedAt)
		if d > 0 {
			if r.RespondedAt == nil {
				r.RespondBy = later(r.RespondBy, d)
			}
			r.ResolveBy = later(r.ResolveBy, d)
		}
		r.PausedAt = nil
	case !was && is:
		r.PausedAt = &now
	case !is:
		r.PausedAt = nil
	}

	if r.RespondedAt == nil && r.Status != ProjectRequestStatusNew {
		r.RespondedAt = &now
	}

	if r.Queue != old.Queue || r.Priority != old.Priority || !sameTime(r.DueAt, old.DueAt) ||
		r.Meta.Fields["received_at"] != old.Meta.Fields["received_at"] || r.Extended() != old.Extended() {
		// Measured under the old targets, including a pause that just ended.
		served := *old
		served.RespondBy, served.ResolveBy = r.RespondBy, r.ResolveBy
		respondShift, resolveShift := served.slaShifts()
		r.setSLATargets(sla, respondShift, resolveShift)
	}
}

// SetSLAWarnAt is when its running clock, the first response until it is
// given and then the resolution, reaches the warning share of its target.
func (r *ProjectRequest) SetSLAWarnAt(sla DeskSLASettings) {
	r.SlaWarnAt = nil
	if r.Resolved() || r.PausedAt != nil || r.Meta.SLAPolicy == "" {
		return
	}
	deadline, mins := r.ResolveBy, r.Meta.ResolveMins
	if r.RespondedAt == nil && r.RespondBy != nil {
		deadline, mins = r.RespondBy, r.Meta.RespondMins
	}
	if deadline == nil {
		return
	}
	at := deadline.Add(-warnLead(mins, sla))
	r.SlaWarnAt = &at
}

// SLAStages are the stages its running clocks reached at now, by clock: the
// first response until it is given, and the resolution. A paused, resolved or
// untimed request has none.
func (r ProjectRequest) SLAStages(now time.Time, sla DeskSLASettings) map[string]string {
	if r.Resolved() || r.PausedAt != nil {
		return map[string]string{}
	}
	out := r.clockStages(now, sla)
	if r.RespondedAt != nil {
		delete(out, SLAClockRespond)
	}
	return out
}

// clockStages are the stages each of its deadlines puts its clock in at now,
// whether or not the clock runs.
func (r ProjectRequest) clockStages(now time.Time, sla DeskSLASettings) map[string]string {
	out := map[string]string{}
	if r.Meta.SLAPolicy == "" {
		return out
	}
	stage := func(deadline *time.Time, mins int) string {
		switch {
		case deadline == nil:
			return ""
		case !now.Before(*deadline):
			return SLABreached
		case !now.Before(deadline.Add(-warnLead(mins, sla))):
			return SLAWarned
		}
		return ""
	}
	for clock, s := range map[string]string{
		SLAClockRespond: stage(r.RespondBy, r.Meta.RespondMins),
		SLAClockResolve: stage(r.ResolveBy, r.Meta.ResolveMins),
	} {
		if s != "" {
			out[clock] = s
		}
	}
	return out
}

// SLAToTell are the stages its clocks reached at now that are past the one
// each was last told of.
func (r ProjectRequest) SLAToTell(now time.Time, sla DeskSLASettings) map[string]string {
	out := map[string]string{}
	for clock, s := range r.SLAStages(now, sla) {
		if slaRank(s) > slaRank(r.Meta.SLATold[clock]) {
			out[clock] = s
		}
	}
	return out
}

// settleSLATold forgets a told stage its deadline no longer puts the clock
// in, the deadline having moved later, so it is told again when it gets
// there; a pause or a resolution keeps it.
func (r *ProjectRequest) settleSLATold(now time.Time, sla DeskSLASettings) {
	if len(r.Meta.SLATold) == 0 {
		return
	}
	stages := r.clockStages(now, sla)
	for clock, told := range r.Meta.SLATold {
		if slaRank(stages[clock]) < slaRank(told) {
			delete(r.Meta.SLATold, clock)
		}
	}
	if len(r.Meta.SLATold) == 0 {
		r.Meta.SLATold = nil
	}
}

func slaRank(stage string) int {
	switch stage {
	case SLAWarned:
		return 1
	case SLABreached:
		return 2
	}
	return 0
}

// warnLead is how long before its deadline a clock of a target of mins warns.
func warnLead(mins int, sla DeskSLASettings) time.Duration {
	return time.Duration(float64(mins) * (1 - sla.Warn()) * float64(time.Minute))
}

// setSLATargets fixes its policy and deadlines from its start, moved later by
// the time each clock already stood paused.
func (r *ProjectRequest) setSLATargets(sla DeskSLASettings, respondShift, resolveShift time.Duration) {
	policy := ProjectRequestQueuePolicies[r.Queue]
	r.Meta.SLAPolicy, r.Meta.RespondMins, r.Meta.ResolveMins = policy, 0, 0
	r.RespondBy, r.ResolveBy = nil, nil

	start := r.slaStart()
	if policy == SLADueDate {
		if r.DueAt != nil {
			due := *r.DueAt
			r.ResolveBy = &due
			r.Meta.ResolveMins = max(1, int(due.Sub(start).Minutes()))
		}
		return
	}

	key := policy
	if policy == SLAStandard {
		key = r.Priority
	}
	t, ok := sla.Target(key)
	if !ok {
		return
	}
	if policy == SLAStatutory30 {
		months := 1
		if r.Extended() {
			months = 3
		}
		t[1] = int(monthsAfter(start, months).Sub(start).Minutes())
	}
	if r.Queue == "complaints" {
		t[0] = min(t[0], ComplaintAckMins)
	}
	r.Meta.RespondMins, r.Meta.ResolveMins = t[0], t[1]
	respond := start.Add(time.Duration(t[0])*time.Minute + respondShift)
	resolve := start.Add(time.Duration(t[1])*time.Minute + resolveShift)
	r.RespondBy, r.ResolveBy = &respond, &resolve
}

// monthsAfter is the same date and time n calendar months after t, or the
// last day of that month when it has no such date (Regulation 1182/71
// Art. 3(2)(c)).
func monthsAfter(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// The privacy request fields recording a two-month extension (GDPR Art.
// 12(3)): when the person was told, and the reasons they were given.
const (
	ExtensionToldField    = "extension_told_at"
	ExtensionReasonsField = "extension_reasons"
)

// ExtensionNamed reports whether it names any part of an extension.
func (r ProjectRequest) ExtensionNamed() bool {
	f := r.Meta.Fields
	return strings.TrimSpace(f[ExtensionToldField]) != "" || strings.TrimSpace(f[ExtensionReasonsField]) != ""
}

// ExtensionComplete reports whether it names both when the person was told
// of an extension and why.
func (r ProjectRequest) ExtensionComplete() bool {
	_, ok := parseFieldTime(r.Meta.Fields[ExtensionToldField])
	return ok && strings.TrimSpace(r.Meta.Fields[ExtensionReasonsField]) != ""
}

// ExtensionLate reports whether the extension it names was told after the
// first month from receipt, when the request can no longer be extended.
func (r ProjectRequest) ExtensionLate() bool {
	t, ok := parseFieldTime(r.Meta.Fields[ExtensionToldField])
	return ok && t.After(monthsAfter(r.AwareAt(), 1))
}

// Extended reports whether a one-month request runs to three months from
// receipt: the person was told of the extension, with its reasons, within
// the first month.
func (r ProjectRequest) Extended() bool {
	return ProjectRequestQueuePolicies[r.Queue] == SLAStatutory30 && r.ExtensionComplete() && !r.ExtensionLate()
}

// syncStatutoryDue writes a statutory request's due date, as its clock has
// it, to its statutory_due_at field.
func (r *ProjectRequest) syncStatutoryDue() {
	if r.Type != ProjectRequestPrivacy {
		return
	}
	switch r.Meta.SLAPolicy {
	case SLAStatutory30, SLAStatutory72:
	default:
		return
	}
	if r.ResolveBy == nil {
		return
	}
	if r.Meta.Fields == nil {
		r.Meta.Fields = map[string]string{}
	}
	r.Meta.Fields["statutory_due_at"] = r.ResolveBy.UTC().Format(time.RFC3339)
}

// slaShifts are how far each deadline was moved later by pauses.
func (r ProjectRequest) slaShifts() (respond, resolve time.Duration) {
	if r.Meta.SLAPolicy == "" || r.Meta.SLAPolicy == SLADueDate {
		return 0, 0
	}
	start := r.slaStart()
	if r.RespondBy != nil {
		respond = max(0, r.RespondBy.Sub(start.Add(time.Duration(r.Meta.RespondMins)*time.Minute)))
	}
	if r.ResolveBy != nil {
		resolve = max(0, r.ResolveBy.Sub(start.Add(time.Duration(r.Meta.ResolveMins)*time.Minute)))
	}
	return
}

// slaStart is when its clocks started: a statutory request's awareness,
// else when it was raised.
func (r ProjectRequest) slaStart() time.Time {
	switch ProjectRequestQueuePolicies[r.Queue] {
	case SLAStatutory30, SLAStatutory72:
		return r.AwareAt()
	}
	return r.CreatedAt
}

// parseFieldTime reads a datetime field: RFC 3339, or a browser's local
// date and time without a zone, taken as UTC.
func parseFieldTime(v string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func later(t *time.Time, d time.Duration) *time.Time {
	if t == nil {
		return nil
	}
	v := t.Add(d)
	return &v
}

func sameTime(a, b *time.Time) bool {
	return (a == nil) == (b == nil) && (a == nil || a.Equal(*b))
}

// Table is the desk's impact × urgency table, its default when unset.
func (s DeskSLASettings) Table() PriorityMatrix {
	if s.Matrix != nil && s.Matrix.Valid() {
		return *s.Matrix
	}
	return DefaultPriorityMatrix
}
