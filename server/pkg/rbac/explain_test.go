package rbac

import (
	"context"
	"fmt"
	"math/rand"
	"testing"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const (
	exOwn     = 1
	exOther   = 2
	exAuth    = 3
	exCtxYes  = 4
	exCtxNo   = 5
	exGroupA  = 6
	exGroupB  = 7
	exGone    = 8
	exBypass  = 9
	exGroupC  = 10
	exAnon    = 11
	exMember  = 50
	exLoner   = 60
	exRootGrp = 101
	exSubGrp  = 102
)

var (
	exRes   = NewResource("corteza::test:thing/1/2")
	exAny   = "corteza::test:thing/*/*"
	exNs    = "corteza::test:thing/1/*"
	exExact = "corteza::test:thing/1/2"
)

// exService is a service with every kind of role, a user group tree of a root
// and one group beneath it, the member in the root and so reaching both
func exService(t *testing.T, rr ...*Rule) *service {
	yes := func(map[string]interface{}) bool { return true }
	no := func(map[string]interface{}) bool { return false }

	svc := NewService(zap.NewNop(), nil)
	svc.UpdateRoles(
		CommonRole.Make(exOwn, "own"),
		CommonRole.Make(exOther, "other"),
		AuthenticatedRole.Make(exAuth, "authenticated"),
		MakeContextRole(exCtxYes, "owner", yes, "corteza::test:thing"),
		MakeContextRole(exCtxNo, "creator", no, "corteza::test:thing"),
		CommonRole.Make(exGroupA, "group-a"),
		CommonRole.Make(exGroupB, "group-b"),
		CommonRole.Make(exGroupC, "group-c"),
		BypassRole.Make(exBypass, "super"),
		AnonymousRole.Make(exAnon, "anonymous"),
	)
	require.NoError(t, svc.UpdateUserGroups())
	require.NoError(t, svc.AddNode(id.MustNumID(exRootGrp), "root"))
	require.NoError(t, svc.AddNode(id.MustNumID(exSubGrp), "sub", GroupNodePath{SelfID: id.MustNumID(exRootGrp)}))
	require.NoError(t, svc.AddGroupRole(id.MustNumID(exRootGrp), id.MustNumID(exGroupA), id.MustNumID(exGroupC), id.MustNumID(exGone)))
	require.NoError(t, svc.AddGroupRole(id.MustNumID(exSubGrp), id.MustNumID(exGroupB)))
	require.NoError(t, svc.AssignGroupMembers(id.MustNumID(exRootGrp), id.MustNumID(exMember)))
	require.NoError(t, svc.Grant(context.Background(), rr...))
	return svc
}

func exStep(tr *Trace, kind string) *TraceStep {
	for _, s := range tr.Steps {
		if s.Kind == kind {
			return s
		}
	}
	return nil
}

func exRole(s *TraceStep, role uint64) *TraceRole {
	for _, r := range s.Roles {
		if r.RoleID == role {
			return r
		}
	}
	return nil
}

// The trace's verdict is Check's, and each step says what it did
func TestExplainMatchesCheck(t *testing.T) {
	ctx := context.Background()

	for _, c := range []struct {
		name  string
		user  uint64
		roles []uint64
		rules []*Rule
		want  Access
		check func(*require.Assertions, *Trace)
	}{
		{
			name: "an anonymous visitor is allowed by the anonymous role's rule",
			user: 0, roles: []uint64{exAnon},
			rules: []*Rule{AllowRule(exAnon, exAny, "read")},
			want:  Allow,
			check: func(req *require.Assertions, tr *Trace) {
				req.Empty(tr.Resolution)
				req.Equal(roleDecided, exRole(exStep(tr, "anonymous"), exAnon).Status)
			},
		},
		{
			name: "the most specific rule of a role counts, its broader ones are outranked",
			user: exMember, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exOwn, exNs, "read"), DenyRule(exOwn, exExact, "read")},
			want:  Deny,
			check: func(req *require.Assertions, tr *Trace) {
				r := exRole(exStep(tr, "common"), exOwn)
				req.Equal(roleDecided, r.Status)
				req.Equal(exExact, r.Rule.Resource)
				req.Len(r.Outranked, 1)
				req.Equal(exNs, r.Outranked[0].Resource)
			},
		},
		{
			name: "a deny on one role outranks an allow on another of the same kind",
			user: exMember, roles: []uint64{exOwn, exOther},
			rules: []*Rule{AllowRule(exOwn, exAny, "read"), DenyRule(exOther, exAny, "read")},
			want:  Deny,
			check: func(req *require.Assertions, tr *Trace) {
				s := exStep(tr, "common")
				req.Equal(stepDeny, s.Outcome)
				req.Equal(roleOutranked, exRole(s, exOwn).Status)
				req.Equal(roleDecided, exRole(s, exOther).Status)
			},
		},
		{
			name: "a contextual allow decides before a common deny, which is not reached",
			user: exMember, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exCtxYes, exAny, "read"), DenyRule(exOwn, exAny, "read")},
			want:  Allow,
			check: func(req *require.Assertions, tr *Trace) {
				req.Equal(stepAllow, exStep(tr, "context").Outcome)
				req.Equal(stepNotReached, exStep(tr, "common").Outcome)
				req.Equal(roleNotReached, exRole(exStep(tr, "common"), exOwn).Status)
				req.Equal(stepNotReached, exStep(tr, groupStep).Outcome)
			},
		},
		{
			name: "a contextual role whose condition fails is not in the trace",
			user: exMember, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exCtxNo, exAny, "read")},
			want:  Inherit,
			check: func(req *require.Assertions, tr *Trace) {
				req.Nil(exRole(exStep(tr, "context"), exCtxNo))
			},
		},
		{
			name: "the user groups allow when the user's own roles leave access open",
			user: exMember, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exGroupB, exAny, "read")},
			want:  Allow,
			check: func(req *require.Assertions, tr *Trace) {
				s := exStep(tr, groupStep)
				req.Equal(stepAllow, s.Outcome)
				req.Equal([]string{"101", "102"}, s.Groups)
				r := exRole(s, exGroupB)
				req.Equal(roleDecided, r.Status)
				req.Equal(uint64(exSubGrp), r.GroupID)
				req.Equal(memberGroupAllow, tr.Resolution)
			},
		},
		{
			name: "a group deny denies nothing and voids its own group's allows",
			user: exMember, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exGroupA, exAny, "read"), DenyRule(exGone, exAny, "read")},
			want:  Allow,
			check: func(req *require.Assertions, tr *Trace) {
				s := exStep(tr, groupStep)
				req.Equal(roleNotCounted, exRole(s, exGone).Status, "an archived or deleted role is not counted")
				req.Equal(roleDecided, exRole(s, exGroupA).Status)
			},
		},
		{
			name: "a group deny voids the allows of the group holding it",
			user: exMember, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exGroupB, exAny, "read"), DenyRule(exGroupB, exExact, "read"), DenyRule(exGroupA, exAny, "read")},
			want:  Inherit,
			check: func(req *require.Assertions, tr *Trace) {
				s := exStep(tr, groupStep)
				req.Equal(stepNone, s.Outcome)
				req.Equal(roleIgnored, exRole(s, exGroupA).Status)
			},
		},
		{
			name: "a deny on one of a group's roles voids an allow on another of its roles",
			user: exMember, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exGroupA, exAny, "read"), DenyRule(exGroupC, exAny, "read")},
			want:  Inherit,
			check: func(req *require.Assertions, tr *Trace) {
				s := exStep(tr, groupStep)
				req.Equal(stepNone, s.Outcome)
				req.Equal(roleOutranked, exRole(s, exGroupA).Status)
				req.Equal(roleIgnored, exRole(s, exGroupC).Status)
			},
		},
		{
			name: "a user in no group is denied once groups have members",
			user: exLoner, roles: []uint64{exOwn},
			rules: []*Rule{AllowRule(exGroupA, exAny, "read")},
			want:  Deny,
			check: func(req *require.Assertions, tr *Trace) {
				req.Equal(stepDeny, exStep(tr, groupStep).Outcome)
				req.Equal(notInGroup, tr.Resolution)
			},
		},
		{
			name: "authenticated roles are weighed after common ones",
			user: exMember, roles: []uint64{exOwn, exAuth},
			rules: []*Rule{AllowRule(exAuth, exAny, "read")},
			want:  Allow,
			check: func(req *require.Assertions, tr *Trace) {
				req.Equal(stepNone, exStep(tr, "common").Outcome)
				req.Equal(stepAllow, exStep(tr, "authenticated").Outcome)
			},
		},
		{
			name: "a bypass role allows outright",
			user: exMember, roles: []uint64{exOwn, exBypass},
			rules: []*Rule{DenyRule(exOwn, exAny, "read")},
			want:  Allow,
			check: func(req *require.Assertions, tr *Trace) {
				req.Len(tr.Steps, 1)
				req.Equal(bypassRoleMembership, tr.Resolution)
			},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			req := require.New(t)
			svc := exService(t, c.rules...)
			ses := ParamsToSession(ctx, c.user, c.roles...)

			req.Equal(c.want, svc.Check(ses, "read", exRes), "Check")

			tr := svc.Trace(ses, "read", exRes)
			req.Equal(c.want, tr.Access, "Trace")
			req.False(tr.Scope)
			c.check(req, tr)
		})
	}
}

// For any rules and roles a session with an identity can hold, the trace's
// verdict is Check's
func TestExplainMatchesCheckRandomly(t *testing.T) {
	var (
		ctx   = context.Background()
		rnd   = rand.New(rand.NewSource(1))
		roles = []uint64{exOwn, exOther, exAuth, exCtxYes, exCtxNo, exGroupA, exGroupB, exGroupC, exGone, exAnon}
		res   = []string{exAny, exNs, exExact}
		acc   = []Access{Allow, Deny, Inherit}
	)

	for i := 0; i < 500; i++ {
		var rules []*Rule
		for n := rnd.Intn(8); n > 0; n-- {
			rules = append(rules, &Rule{
				RoleID:    roles[rnd.Intn(len(roles))],
				Resource:  res[rnd.Intn(len(res))],
				Operation: "read",
				Access:    acc[rnd.Intn(len(acc))],
			})
		}

		var held []uint64
		for _, r := range []uint64{exOwn, exOther, exAuth} {
			if rnd.Intn(2) == 0 {
				held = append(held, r)
			}
		}

		user := uint64(exMember)
		switch rnd.Intn(4) {
		case 0:
			user = exLoner
		case 1:
			user, held = 0, []uint64{exAnon}
		}

		svc := exService(t, rules...)
		ses := ParamsToSession(ctx, user, held...)
		require.Equal(t, svc.Check(ses, "read", exRes), svc.Trace(ses, "read", exRes).Access,
			fmt.Sprintf("case %d: user %d, roles %v, rules %v", i, user, held, rules))
	}
}

// The same question gets the same trace, step for step
func TestExplainIsStable(t *testing.T) {
	var (
		ctx = context.Background()
		svc = exService(t,
			AllowRule(exOwn, exAny, "read"),
			DenyRule(exOther, exAny, "read"),
			AllowRule(exAuth, exAny, "read"),
			AllowRule(exGroupA, exAny, "read"),
		)
		ses   = ParamsToSession(ctx, exMember, exOwn, exOther, exAuth)
		first = svc.Trace(ses, "read", exRes)
	)

	for i := 0; i < 200; i++ {
		require.Equal(t, first, svc.Trace(ses, "read", exRes))
	}
}

// A resource with wildcards is traced as the rules for any such resource
func TestExplainScope(t *testing.T) {
	svc := exService(t, AllowRule(exOwn, exAny, "read"))
	tr := svc.Trace(ParamsToSession(context.Background(), exMember, exOwn), "read", NewResource(exAny))

	require.True(t, tr.Scope)
	require.Equal(t, Allow, tr.Access)

	r := exRole(exStep(tr, "common"), exOwn)
	require.Equal(t, exAny, r.Rule.Resource)
	require.Empty(t, r.Outranked, "the rule is not outranked by itself")
}
