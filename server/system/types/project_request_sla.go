package types

import (
	"slices"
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
// date does not move.
func (r ProjectRequest) SLAPaused(sla DeskSLASettings) bool {
	p := ProjectRequestQueuePolicies[r.Queue]
	return p != "" && p != SLADueDate && sla.Pauses(r.Status)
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

// ApplySLA brings its clocks up to date with the change from old at now: a
// resume moves its deadlines later by the pause, the first status after New
// is its first response, and a new queue, priority, due date or receipt time
// sets its targets again, keeping the time it already stood paused.
func (r *ProjectRequest) ApplySLA(old *ProjectRequest, now time.Time, sla DeskSLASettings) {
	defer r.SetSLAWarnAt(sla)
	if old == nil {
		r.Meta.SLAPolicy, r.RespondBy, r.ResolveBy, r.RespondedAt, r.PausedAt = "", nil, nil, nil, nil
		r.FillSLA(sla)
		return
	}
	old = old.Clone()
	old.FillSLA(sla)
	r.Meta.SLAPolicy, r.Meta.RespondMins, r.Meta.ResolveMins = old.Meta.SLAPolicy, old.Meta.RespondMins, old.Meta.ResolveMins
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
		r.Meta.Fields["received_at"] != old.Meta.Fields["received_at"] {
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
	at := deadline.Add(-time.Duration(float64(mins) * (1 - sla.Warn()) * float64(time.Minute)))
	r.SlaWarnAt = &at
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
	r.Meta.RespondMins, r.Meta.ResolveMins = t[0], t[1]
	respond := start.Add(time.Duration(t[0])*time.Minute + respondShift)
	resolve := start.Add(time.Duration(t[1])*time.Minute + resolveShift)
	r.RespondBy, r.ResolveBy = &respond, &resolve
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

// slaStart is when its clocks started: a statutory request's receipt when it
// names an earlier one, else when it was raised.
func (r ProjectRequest) slaStart() time.Time {
	switch ProjectRequestQueuePolicies[r.Queue] {
	case SLAStatutory30, SLAStatutory72:
		if t, ok := parseFieldTime(r.Meta.Fields["received_at"]); ok && t.Before(r.CreatedAt) {
			return t
		}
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
