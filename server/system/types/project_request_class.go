package types

import (
	"cmp"
	"slices"
)

// The levels a request's impact and urgency take, highest first.
var ProjectRequestLevels = []string{"high", "medium", "low"}

// DefaultPriorityMatrix is the impact × urgency table a desk starts with: the
// row is the impact, the column the urgency, each cell a priority from P1 to P4.
var DefaultPriorityMatrix = PriorityMatrix{{1, 2, 3}, {2, 3, 4}, {3, 4, 4}}

// incidentImpactLevels are an incident's four impact steps as levels.
var incidentImpactLevels = map[string]string{
	"widespread":     "high",
	"multiple_users": "medium",
	"single_user":    "low",
	"no_user_impact": "low",
}

// classForPriority is the impact and urgency a priority is given when nothing
// else says which: the pair that reaches it under the default table.
var classForPriority = map[string][2]string{
	"critical": {"high", "high"},
	"high":     {"high", "medium"},
	"medium":   {"medium", "medium"},
	"low":      {"low", "low"},
}

// PriorityName is a priority number's name ("critical" for 1); "" outside 1–4.
func PriorityName(n int) string {
	if n < 1 || n > len(ProjectRequestPriorities) {
		return ""
	}
	return ProjectRequestPriorities[n-1]
}

// IsLevel is whether v is an impact or urgency level.
func IsLevel(v string) bool {
	return slices.Contains(ProjectRequestLevels, v)
}

// Priority is the priority an impact and an urgency give through the table;
// "" when either is not a level.
func (m PriorityMatrix) Priority(impact, urgency string) string {
	i, u := slices.Index(ProjectRequestLevels, impact), slices.Index(ProjectRequestLevels, urgency)
	if i < 0 || u < 0 {
		return ""
	}
	return PriorityName(m[i][u])
}

// Valid is whether every cell is a priority from 1 to 4.
func (m PriorityMatrix) Valid() bool {
	for _, row := range m {
		for _, p := range row {
			if PriorityName(p) == "" {
				return false
			}
		}
	}
	return true
}

// ClassForPriority is the impact and urgency a priority stands for when a
// request or rule action names only the priority.
func ClassForPriority(priority string) (impact, urgency string) {
	c, ok := classForPriority[priority]
	if !ok {
		c = classForPriority["medium"]
	}
	return c[0], c[1]
}

// LegacyClass is the impact and urgency of a request, or a rule action, that
// has none: an incident's own impact and urgency fields where it filled them,
// and for whichever is missing the level that keeps its priority under the
// default table, or comes closest to it. Neither field filled, the pair its
// priority stands for.
func LegacyClass(fields map[string]string, priority string) (impact, urgency string) {
	impact, urgency = ClassForPriority(priority)
	want := slices.Index(ProjectRequestPriorities, priority) + 1
	if want == 0 {
		want = 3
	}
	l, hasImpact := incidentImpactLevels[fields["impact"]]
	hasUrgency := IsLevel(fields["urgency"])
	switch {
	case hasImpact && hasUrgency:
		return l, fields["urgency"]
	case hasImpact:
		i := slices.Index(ProjectRequestLevels, l)
		return l, ProjectRequestLevels[closestCell(want, func(k int) int { return DefaultPriorityMatrix[i][k] })]
	case hasUrgency:
		u := slices.Index(ProjectRequestLevels, fields["urgency"])
		return ProjectRequestLevels[closestCell(want, func(k int) int { return DefaultPriorityMatrix[k][u] })], fields["urgency"]
	}
	return
}

// closestCell is which of three cells holds want, or the one nearest it, the
// first of equals.
func closestCell(want int, cell func(int) int) int {
	best := 0
	for k := 1; k < 3; k++ {
		if abs(cell(k)-want) < abs(cell(best)-want) {
			best = k
		}
	}
	return best
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// ClassFor is the impact and urgency that give priority through the table:
// the pair it stands for when the table gives it there, otherwise the first
// cell that does, highest impact first. ok is false when no cell gives it,
// and the pair it stands for is returned.
func (m PriorityMatrix) ClassFor(priority string) (impact, urgency string, ok bool) {
	impact, urgency = ClassForPriority(priority)
	if m.Priority(impact, urgency) == priority {
		return impact, urgency, true
	}
	for i, row := range m {
		for u, p := range row {
			if PriorityName(p) == priority {
				return ProjectRequestLevels[i], ProjectRequestLevels[u], true
			}
		}
	}
	return impact, urgency, false
}

// Classify settles a request's impact, urgency and priority as it is saved
// through the table m; old is the request as stored, nil for a new one.
// An incident's impact and urgency fields are read as its classification
// and leave its fields. On a new request the priority is what the impact and
// urgency give; one that names only a priority gets the pair that gives it.
// On a saved one a changed impact or urgency gives a new priority, a changed
// priority alone the pair that gives it, and otherwise the priority it has
// stays, whatever the table now says.
func (r *ProjectRequest) Classify(old *ProjectRequest, m PriorityMatrix) {
	if f := r.Meta.Fields; f != nil {
		if l, ok := incidentImpactLevels[f["impact"]]; ok {
			if r.Meta.Impact == "" {
				r.Meta.Impact = l
			}
			delete(f, "impact")
		}
		if IsLevel(f["urgency"]) {
			if r.Meta.Urgency == "" {
				r.Meta.Urgency = f["urgency"]
			}
			delete(f, "urgency")
		}
	}

	if old != nil {
		oi, ou := old.Meta.Impact, old.Meta.Urgency
		if oi == "" || ou == "" {
			li, lu := LegacyClass(old.Meta.Fields, old.Priority)
			oi, ou = cmp.Or(oi, li), cmp.Or(ou, lu)
		}
		r.Meta.Impact, r.Meta.Urgency = cmp.Or(r.Meta.Impact, oi), cmp.Or(r.Meta.Urgency, ou)
		switch {
		case r.Meta.Impact != oi || r.Meta.Urgency != ou:
			if p := m.Priority(r.Meta.Impact, r.Meta.Urgency); p != "" {
				r.Priority = p
			}
		case r.Priority != old.Priority && slices.Contains(ProjectRequestPriorities, r.Priority):
			r.Meta.Impact, r.Meta.Urgency, _ = m.ClassFor(r.Priority)
		default:
			r.Priority = old.Priority
		}
		return
	}

	switch {
	case r.Meta.Impact != "" || r.Meta.Urgency != "":
		if r.Meta.Impact == "" {
			r.Meta.Impact = "medium"
		}
		if r.Meta.Urgency == "" {
			r.Meta.Urgency = "medium"
		}
		if p := m.Priority(r.Meta.Impact, r.Meta.Urgency); p != "" {
			r.Priority = p
		}
	case slices.Contains(ProjectRequestPriorities, r.Priority):
		var ok bool
		if r.Meta.Impact, r.Meta.Urgency, ok = m.ClassFor(r.Priority); !ok {
			r.Priority = m.Priority(r.Meta.Impact, r.Meta.Urgency)
		}
	case r.Priority == "":
		r.Meta.Impact, r.Meta.Urgency = "medium", "medium"
		r.Priority = m.Priority("medium", "medium")
	}
}

// Classify settles a rule action's impact, urgency and priority as a new
// request's are: the priority is what its impact and urgency give through m,
// and an action that names only a priority gets the pair that gives it.
func (a *ProjectMonitoringRuleAction) Classify(m PriorityMatrix) {
	r := ProjectRequest{Priority: a.Priority, Meta: ProjectRequestMeta{Impact: a.Impact, Urgency: a.Urgency, Fields: a.Fields}}
	r.Classify(nil, m)
	a.Impact, a.Urgency, a.Priority, a.Fields = r.Meta.Impact, r.Meta.Urgency, r.Priority, r.Meta.Fields
}
