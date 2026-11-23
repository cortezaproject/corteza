package rbac

import (
	"sort"
	"strconv"

	"github.com/crusttech/human/server/pkg/id"
)

type (
	// TraceStep is one group of roles in the order Check weighs them: the
	// contextual, common, authenticated and anonymous roles of the session,
	// then the user groups when those leave access open
	TraceStep struct {
		Kind    string       `json:"kind"`
		Outcome stepOutcome  `json:"outcome"`
		Roles   []*TraceRole `json:"roles,omitempty"`

		// Groups the user group branch walked, the user's own group first
		Groups []string `json:"groups,omitempty"`
	}

	// TraceRole is one role of a step: the rule that counted for it and the
	// broader rules of the same role that rule outranked
	TraceRole struct {
		RoleID    uint64     `json:"roleID,string"`
		GroupID   uint64     `json:"groupID,string,omitempty"`
		Status    roleStatus `json:"status"`
		Rule      *Rule      `json:"rule,omitempty"`
		Outranked []*Rule    `json:"outranked,omitempty"`
	}

	stepOutcome string
	roleStatus  string
)

const (
	stepAllow      stepOutcome = "allow"
	stepDeny       stepOutcome = "deny"
	stepNone       stepOutcome = "none"
	stepNotReached stepOutcome = "not-reached"

	// the rule that decided
	roleDecided roleStatus = "decided"
	// an allow a deny on another role of the same step won over
	roleOutranked roleStatus = "outranked"
	// no rule of this role matches
	roleNoRule roleStatus = "no-rule"
	// a step before this one decided
	roleNotReached roleStatus = "not-reached"
	// a deny held through a user group: it denies nothing, and voids the
	// allows of the group that holds it
	roleIgnored roleStatus = "ignored"
	// held through a user group, but not a plain role that exists
	roleNotCounted roleStatus = "not-counted"

	memberGroupAllow resolution = "member-group"
	notInGroup       resolution = "not-in-group"
)

const groupStep = "group"

// explain weighs the session's roles the way Check does and records every
// step, including the ones after the decision; the user groups are walked
// only for a session with an identity
func (svc *service) explain(ses Session, op string, res Resource) *Trace {
	var (
		t     = new(Trace)
		rr    = res.RbacResource()
		roles = getSessionRoles(ses, res, svc.roles, svc.resolveUser())
	)

	t.Scope = hasWildcards(rr)
	baseTraceInfo(t, rr, op, roles)

	if member(roles, AnonymousRole) && len(roles) > 1 {
		resolve(t, Deny, failedIntegrityCheck)
		return t
	}

	if member(roles, BypassRole) {
		step := &TraceStep{Kind: BypassRole.String(), Outcome: stepAllow}
		for _, r := range sortedIDs(roles[BypassRole]) {
			step.Roles = append(step.Roles, &TraceRole{RoleID: r, Status: roleDecided})
		}

		t.Steps = append(t.Steps, step)
		resolve(t, Allow, bypassRoleMembership)
		return t
	}

	access := Inherit
	for _, kind := range []roleKind{ContextRole, CommonRole, AuthenticatedRole, AnonymousRole} {
		if len(roles[kind]) == 0 {
			continue
		}

		step := svc.explainKind(kind, sortedIDs(roles[kind]), op, rr, access != Inherit)
		t.Steps = append(t.Steps, step)

		switch step.Outcome {
		case stepDeny:
			access = Deny
		case stepAllow:
			access = Allow
		}
	}

	if access == Inherit && ses.Identity() != 0 {
		step, groupAccess := svc.explainGroups(ses, op, rr)
		if step != nil {
			t.Steps = append(t.Steps, step)
		}

		switch groupAccess {
		case Allow:
			access = Allow
			t.Resolution = memberGroupAllow
		case Deny:
			access = Deny
			t.Resolution = notInGroup
		}
	} else if access != Inherit {
		svc.notReachedGroups(t, ses, op, rr)
	}

	for _, s := range t.Steps {
		if s.Outcome == stepNotReached {
			continue
		}
		for _, r := range s.Roles {
			if r.Rule != nil && r.Status != roleNotCounted {
				t.Rules = append(t.Rules, r.Rule)
			}
		}
	}

	t.Access = access
	if access == Inherit && t.Resolution == "" {
		t.Resolution = noMatch
		if svc.indexed.empty() {
			t.Resolution = noRules
		}
	}

	return t
}

// explainKind weighs one kind of role: a deny on any of them decides, else
// an allow on any of them does
func (svc *service) explainKind(kind roleKind, ids []uint64, op, res string, decided bool) *TraceStep {
	step := &TraceStep{Kind: kind.String(), Outcome: stepNone}

	for _, r := range ids {
		step.Roles = append(step.Roles, svc.traceRole(r, 0, op, res))
	}

	if decided {
		step.Outcome = stepNotReached
		for _, r := range step.Roles {
			r.Status = roleNotReached
		}

		return step
	}

	for _, r := range step.Roles {
		if r.Rule != nil && r.Rule.Access == Deny {
			step.Outcome = stepDeny
		} else if r.Rule != nil && r.Rule.Access == Allow && step.Outcome == stepNone {
			step.Outcome = stepAllow
		}
	}

	for _, r := range step.Roles {
		switch {
		case r.Rule == nil:
			r.Status = roleNoRule
		case step.Outcome == stepDeny && r.Rule.Access == Allow:
			r.Status = roleOutranked
		default:
			r.Status = roleDecided
		}
	}

	return step
}

// explainGroups weighs the user group branch as Check does: an allow on any
// plain role of the branch allows, a deny there is ignored, and a user in no
// group is denied once groups have members
func (svc *service) explainGroups(ses Session, op, res string) (*TraceStep, Access) {
	if svc.orgTree == nil {
		return nil, Inherit
	}

	branch, err := svc.orgTree.MemberBranch(id.MustNumID(ses.Identity()))
	if err != nil {
		return &TraceStep{Kind: groupStep, Outcome: stepDeny}, Deny
	}

	if len(branch) == 0 {
		return nil, Inherit
	}

	step := svc.groupStep(branch, op, res)
	if step.Outcome == stepAllow {
		return step, Allow
	}

	return step, Inherit
}

// notReachedGroups records the user group branch of a check the session's
// own roles decided
func (svc *service) notReachedGroups(t *Trace, ses Session, op, res string) {
	if svc.orgTree == nil || ses.Identity() == 0 {
		return
	}

	branch, err := svc.orgTree.MemberBranch(id.MustNumID(ses.Identity()))
	if err != nil || len(branch) == 0 {
		return
	}

	step := svc.groupStep(branch, op, res)
	step.Outcome = stepNotReached
	for _, r := range step.Roles {
		if r.Status != roleNotCounted {
			r.Status = roleNotReached
		}
	}

	t.Steps = append(t.Steps, step)
}

// groupStep weighs each group of the branch as Check's evalNode does: a deny
// on one of a group's roles voids that group's allows, and any group left
// allowing allows
func (svc *service) groupStep(branch []*groupNode, op, res string) *TraceStep {
	step := &TraceStep{Kind: groupStep, Outcome: stepNone}

	for _, n := range branch {
		step.Groups = append(step.Groups, strconv.FormatUint(n.id.Num(), 10))

		var (
			node   = make([]*TraceRole, 0, len(n.roles))
			denies bool
		)

		for _, rid := range n.roles {
			r := svc.traceRole(rid.Num(), n.id.Num(), op, res)
			node = append(node, r)

			if svc.plain[r.RoleID] && r.Rule != nil && r.Rule.Access == Deny {
				denies = true
			}
		}

		for _, r := range node {
			switch {
			case !svc.plain[r.RoleID]:
				r.Status = roleNotCounted
			case r.Rule == nil:
				r.Status = roleNoRule
			case r.Rule.Access == Deny:
				r.Status = roleIgnored
			case denies:
				r.Status = roleOutranked
			default:
				r.Status = roleDecided
				step.Outcome = stepAllow
			}
		}

		step.Roles = append(step.Roles, node...)
	}

	return step
}

// traceRole is a role's rule for an operation on a resource, the most
// specific one, and the broader ones it outranked
func (svc *service) traceRole(role, group uint64, op, res string) *TraceRole {
	out := &TraceRole{RoleID: role, GroupID: group}

	if svc.indexed.empty() {
		return out
	}

	set := RuleSet(svc.indexed.get(role, op, res))
	sort.Stable(set)

	// A resource with wildcards reaches a rule down both its own `*` and the
	// index's wildcard branch, so the same rule can come back twice
	seen := make(map[*Rule]bool, len(set))

	for _, r := range set {
		if r.Access == Inherit || seen[r] {
			continue
		}

		seen[r] = true

		if out.Rule == nil {
			out.Rule = r
			continue
		}

		out.Outranked = append(out.Outranked, r)
	}

	return out
}

func sortedIDs(m map[uint64]bool) []uint64 {
	out := make([]uint64, 0, len(m))
	for r, is := range m {
		if is {
			out = append(out, r)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// WithoutSteps drops the steps of traces asked for without them, leaving the
// verdicts
func WithoutSteps(tt []*Trace) []*Trace {
	for _, t := range tt {
		t.Steps = nil
	}

	return tt
}
