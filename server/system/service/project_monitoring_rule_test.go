package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const (
	mrTrigger = "system:project-runtime-enforcement.trigger"
	mrUpdate  = "compose:record.update"
	mrRead    = "compose:record.lookup"
)

func mrSteps(events ...string) []types.ProjectMonitoringRuleStep {
	out := make([]types.ProjectMonitoringRuleStep, len(events))
	for i, e := range events {
		out[i] = types.ProjectMonitoringRuleStep{Event: e}
	}
	return out
}

func TestProjectMonitoringRule_ReferencesAreTheVersionsOwn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectMonitoringRule{store: s}

	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Disclosure", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
	enf := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: rev.ID, Status: "active", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, enf))
	elsewhere := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: nextID(), Status: "active", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, elsewhere))
	orders := seedCloneModule(t, s, rev.ID, nextID(), "orders", "Orders")

	enfRef := func(e *types.ProjectRuntimeEnforcement) string {
		return types.ProjectRuntimeEnforcementResourceType + "/" + strconv.FormatUint(e.ID, 10)
	}
	modRef := resourceref.KindComposeModule + "/" + strconv.FormatUint(orders.ID, 10)

	// A new rule is a draft of a single event; a draft may be incomplete.
	draft := &types.ProjectMonitoringRule{ProjectID: rev.ID, Meta: types.ProjectMonitoringRuleMeta{WindowN: 5, Count: 3}}
	require.NoError(t, svc.beforeCreate(ctx, draft))
	require.Equal(t, types.MonitoringRuleDraft, draft.Status)
	require.Equal(t, types.MonitoringRuleSingle, draft.Pattern)
	require.Zero(t, draft.Meta.WindowN, "a single event has no period")
	require.Zero(t, draft.Meta.Count, "only a count keeps its count")

	active := func(pattern string, n, count int, steps ...types.ProjectMonitoringRuleStep) *types.ProjectMonitoringRule {
		return &types.ProjectMonitoringRule{
			ProjectID: rev.ID, Status: "active", Pattern: pattern, RiskScenarioID: scn.ID, OwnerID: member,
			Meta: types.ProjectMonitoringRuleMeta{WindowN: n, WindowUnit: "minutes", Count: count, Steps: steps},
		}
	}

	for name, ok := range map[string]*types.ProjectMonitoringRule{
		"single":         active("single", 0, 0, types.ProjectMonitoringRuleStep{Event: mrTrigger, Target: enfRef(enf)}),
		"single window":  active("single-window", 1, 0, mrSteps(mrRead)...),
		"count":          active("count", 10, 3, types.ProjectMonitoringRuleStep{Event: mrUpdate, Target: modRef}),
		"any sequence":   active("any-seq", 1, 0, mrSteps(mrRead, mrUpdate)...),
		"strict seq":     active("strict-seq", 1, 0, mrSteps(mrTrigger, mrTrigger)...),
		"record on page": active("single", 0, 0, types.ProjectMonitoringRuleStep{Event: mrUpdate, Target: modRef}),
	} {
		require.NoError(t, svc.beforeCreate(ctx, ok), name)
	}

	for msg, bad := range map[string]*types.ProjectMonitoringRule{
		"a monitoring rule's state, pattern or period is not one of the allowed values": {ProjectID: rev.ID, Pattern: "burst"},
		"owner must be a member of this project":                                        {ProjectID: rev.ID, OwnerID: nextID()},
		"the risk scenario must be one of this project's own":                           {ProjectID: rev.ID, RiskScenarioID: nextID()},
		"a step names an event a monitoring rule cannot watch":                          {ProjectID: rev.ID, Meta: types.ProjectMonitoringRuleMeta{Steps: mrSteps("compose:record.explode")}},
		"an active monitoring rule needs a risk scenario":                               {ProjectID: rev.ID, Status: "active", Meta: types.ProjectMonitoringRuleMeta{Steps: mrSteps(mrRead)}},
		"this pattern needs a period of at least 1":                                     active("count", 0, 3, mrSteps(mrRead)...),
		"an event count needs at least 2 occurrences":                                   active("count", 1, 1, mrSteps(mrRead)...),
		"this pattern needs a different number of events":                               active("any-seq", 1, 0, mrSteps(mrRead)...),
	} {
		requireErrMessage(t, svc.beforeCreate(ctx, bad), msg)
	}
	requireErrMessage(t, svc.beforeCreate(ctx, active("single", 0, 0, mrSteps(mrRead, mrUpdate)...)), "this pattern needs a different number of events")
	requireErrMessage(t, svc.beforeCreate(ctx, active("single", 0, 0, mrSteps("system:project-monitoring-rule.fire")...)), "a step names an event a monitoring rule cannot watch")
	requireErrMessage(t, svc.beforeCreate(ctx, active("strict-seq", 1, 0, mrSteps(mrRead, "")...)), "this pattern needs a different number of events")

	for name, target := range map[string]types.ProjectMonitoringRuleStep{
		"another version's enforcement": {Event: mrTrigger, Target: enfRef(elsewhere)},
		"a module of no version":        {Event: mrUpdate, Target: resourceref.KindComposeModule + "/" + strconv.FormatUint(nextID(), 10)},
		"a kind the event is not about": {Event: mrTrigger, Target: modRef},
		"no ID":                         {Event: mrUpdate, Target: resourceref.KindComposeModule + "/x"},
	} {
		bad := &types.ProjectMonitoringRule{ProjectID: rev.ID, Meta: types.ProjectMonitoringRuleMeta{Steps: []types.ProjectMonitoringRuleStep{target}}}
		require.Error(t, svc.beforeCreate(ctx, bad), name)
		requireErrMessage(t, svc.beforeCreate(ctx, bad), "a step's target must be one of this project's own resources")
	}

	existing := &types.ProjectMonitoringRule{ProjectID: rev.ID}
	upd := &types.ProjectMonitoringRule{Status: "paused", Meta: types.ProjectMonitoringRuleMeta{Steps: mrSteps(mrRead), Notes: "n"}}
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	require.Equal(t, mrSteps(mrRead), existing.Meta.Steps, "the meta is taken as sent")
}

// A scenario or an enforcement going away is cleared from the rules naming
// it; the rules stay.
func TestProjectMonitoringRule_ReferencesGoingAwayAreCleared(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)

	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Disclosure", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
	enf := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	other := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	for _, e := range []*types.ProjectRuntimeEnforcement{enf, other} {
		require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, e))
	}
	ref := func(e *types.ProjectRuntimeEnforcement) string {
		return types.ProjectRuntimeEnforcementResourceType + "/" + strconv.FormatUint(e.ID, 10)
	}

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "any-seq", RiskScenarioID: scn.ID, CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{WindowN: 1, WindowUnit: "hours", Steps: []types.ProjectMonitoringRuleStep{
			{Event: mrTrigger, Target: ref(enf)},
			{Event: mrTrigger, Target: ref(other)},
		}},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))
	reload := func() *types.ProjectMonitoringRule {
		got, err := store.LookupProjectMonitoringRuleByID(ctx, s, rule.ID)
		require.NoError(t, err)
		return got
	}

	require.NoError(t, (&projectRuntimeEnforcement{store: s}).beforeDelete(ctx, enf))
	got := reload()
	require.Empty(t, got.Meta.Steps[0].Target, "the deleted enforcement is still watched")
	require.Equal(t, ref(other), got.Meta.Steps[1].Target)
	require.Nil(t, got.DeletedAt)

	require.NoError(t, (&projectFriaScenario{store: s}).beforeDelete(ctx, scn))
	require.Zero(t, reload().RiskScenarioID)
}

func TestProjectMonitoringRule_PublishedVersionIsLocked(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	rev.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, s, rev))

	svc := &projectMonitoringRule{store: s}
	require.Error(t, svc.guard(ctx, &types.ProjectMonitoringRule{ProjectID: rev.ID}))
	require.Error(t, svc.beforeCreate(ctx, &types.ProjectMonitoringRule{ProjectID: rev.ID}))
}

func TestEvalMonitoringPattern(t *testing.T) {
	t0 := time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC)
	at := func(min int) time.Time { return t0.Add(time.Duration(min) * time.Minute) }
	m := func(step int, action uint64, min int) monitoringMatch {
		return monitoringMatch{Step: step, ActionID: action, At: at(min)}
	}
	rule := func(pattern string, window, count int, steps ...string) *types.ProjectMonitoringRule {
		return &types.ProjectMonitoringRule{Pattern: pattern, Meta: types.ProjectMonitoringRuleMeta{
			WindowN: window, WindowUnit: "minutes", Count: count, Steps: mrSteps(steps...),
		}}
	}

	for _, c := range []struct {
		name   string
		rule   *types.ProjectMonitoringRule
		held   []monitoringMatch
		now    int
		events int
		kept   int
	}{
		{"single fires every time", rule("single", 0, 0, mrRead), []monitoringMatch{m(0, 1, 0)}, 0, 1, 0},

		{"single in a period fires on the first", rule("single-window", 10, 0, mrRead), []monitoringMatch{m(0, 1, 0)}, 0, 1, 1},
		{"single in a period holds while it fired", rule("single-window", 10, 0, mrRead), []monitoringMatch{m(-1, 0, 0), m(0, 2, 5)}, 5, 0, 1},
		{"single in a period fires again after it", rule("single-window", 10, 0, mrRead), []monitoringMatch{m(-1, 0, 0), m(0, 2, 11)}, 11, 1, 1},

		{"count below", rule("count", 10, 3, mrTrigger), []monitoringMatch{m(0, 1, 0), m(0, 2, 1)}, 1, 0, 2},
		{"count reached", rule("count", 10, 3, mrTrigger), []monitoringMatch{m(0, 1, 0), m(0, 2, 1), m(0, 3, 2)}, 2, 3, 0},
		{"count outside the period", rule("count", 10, 3, mrTrigger), []monitoringMatch{m(0, 1, 0), m(0, 2, 9), m(0, 3, 11)}, 11, 0, 2},
		{"count of one action in two steps", rule("count", 10, 2, mrTrigger, mrTrigger), []monitoringMatch{m(0, 1, 0), m(1, 1, 0)}, 0, 0, 2},

		{"any order complete", rule("any-seq", 10, 0, mrRead, mrUpdate), []monitoringMatch{m(1, 1, 0), m(0, 2, 3)}, 3, 2, 0},
		{"any order missing one", rule("any-seq", 10, 0, mrRead, mrUpdate), []monitoringMatch{m(1, 1, 0), m(1, 2, 3)}, 3, 0, 2},
		{"any order outside the period", rule("any-seq", 10, 0, mrRead, mrUpdate), []monitoringMatch{m(1, 1, 0), m(0, 2, 11)}, 11, 0, 1},
		{"any order, an action fills one step", rule("any-seq", 10, 0, mrRead, mrRead), []monitoringMatch{m(0, 1, 0), m(1, 1, 0)}, 0, 0, 2},
		{"any order reassigns", rule("any-seq", 10, 0, mrTrigger, mrUpdate),
			[]monitoringMatch{m(0, 1, 0), m(1, 1, 0), m(0, 2, 1)}, 1, 2, 0},

		{"strict order complete", rule("strict-seq", 10, 0, mrRead, mrUpdate, mrTrigger),
			[]monitoringMatch{m(0, 1, 0), m(1, 2, 1), m(2, 3, 2)}, 2, 3, 0},
		{"strict order with noise between", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(0, 1, 0), m(0, 2, 1), m(1, 3, 2)}, 2, 2, 0},
		{"strict order reversed", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(1, 1, 0), m(0, 2, 1)}, 1, 0, 2},
		{"strict order, the second step twice", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(1, 1, 0), m(1, 2, 1)}, 1, 0, 2},
		{"strict order, a repeated event", rule("strict-seq", 10, 0, mrTrigger, mrTrigger),
			[]monitoringMatch{m(0, 1, 0), m(1, 1, 0), m(0, 2, 1), m(1, 2, 1)}, 1, 2, 0},
		{"strict order, one action is not two steps", rule("strict-seq", 10, 0, mrTrigger, mrTrigger),
			[]monitoringMatch{m(0, 1, 0), m(1, 1, 0)}, 0, 0, 2},
		{"strict order outside the period", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(0, 1, 0), m(1, 2, 11)}, 11, 0, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			events, keep := evalMonitoringPattern(c.rule, c.held, at(c.now))
			require.Equal(t, c.events, events, "events")
			require.Len(t, keep, c.kept, "kept")
		})
	}
}

func TestMonitoringTargetMatches(t *testing.T) {
	for _, c := range []struct {
		target, resource string
		want             bool
	}{
		{"", "corteza::compose:record/1/2/3", true},
		{"corteza::compose:module/2", "corteza::compose:record/1/2/3", true},
		{"corteza::compose:record/3", "corteza::compose:record/1/2/3", true},
		{"corteza::compose:module/4", "corteza::compose:record/1/2/3", false},
		{"corteza::system:project-runtime-enforcement/9", "corteza::system:project-runtime-enforcement/9", true},
		{"corteza::system:project-runtime-enforcement/9", "corteza::system:project-runtime-enforcement/99", false},
		{"corteza::system:project-runtime-enforcement/9", "system:project-runtime-enforcement", false},
	} {
		require.Equal(t, c.want, monitoringTargetMatches(c.target, c.resource), "%s on %s", c.target, c.resource)
	}
}

// The evaluator fires a rule on its version's events only, never on its own
// firing, and holds what it needs in the store between actions.
func TestMonitoringEvaluator_FiresOnTheVersionsEvents(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)

	enf := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, enf))
	enfRes := types.ProjectRuntimeEnforcementResourceType + "/" + strconv.FormatUint(enf.ID, 10)

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "count", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{WindowN: 1, WindowUnit: "hours", Count: 2, Steps: []types.ProjectMonitoringRuleStep{
			{Event: mrTrigger, Target: enfRes},
		}},
	}
	paused := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "paused", Pattern: "single", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{Steps: mrSteps(mrTrigger)},
	}
	// Written past the service, which refuses it: a rule on rules' firings.
	onFires := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "single", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{Steps: mrSteps("system:project-monitoring-rule.fire")},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule, paused, onFires))

	var fired []uint64
	e := &monitoringEvaluator{
		store: s, log: zap.NewNop(), now: time.Now,
		queue: make(chan *actionlog.Action, 8),
		fire: func(_ context.Context, r *types.ProjectMonitoringRule, events int) {
			fired = append(fired, r.ID)
		},
	}
	require.NoError(t, e.reload(ctx))

	trigger := func(project uint64) *actionlog.Action {
		return &actionlog.Action{
			ID: nextID(), Timestamp: time.Now(), Event: mrTrigger, Resource: enfRes, Action: "trigger",
			ResourceProjectID: project, ResourceRevisionID: project,
		}
	}
	feed := func(a *actionlog.Action) {
		e.Listen(a)
		select {
		case q := <-e.queue:
			e.step(ctx, q)
		default:
		}
	}
	held := func() int {
		set, _, err := store.SearchProjectMonitoringRuleMatches(ctx, s, types.ProjectMonitoringRuleMatchFilter{RuleID: rule.ID})
		require.NoError(t, err)
		return len(set)
	}

	feed(trigger(rev.ID))
	feed(trigger(nextID()))
	require.Empty(t, fired, "another version's event counted")
	require.Equal(t, 1, held())

	ruleRes := types.ProjectMonitoringRuleResourceType + "/" + strconv.FormatUint(rule.ID, 10)
	feed(&actionlog.Action{ID: nextID(), Event: "system:project-monitoring-rule.fire", Resource: ruleRes, Action: "fire", ResourceProjectID: rev.ID})
	require.Empty(t, fired, "a rule fired on a firing")

	feed(trigger(rev.ID))
	require.Equal(t, []uint64{rule.ID}, fired)
	require.Zero(t, held(), "a fired count starts over")

	// A write to a rule reloads the index before the next action.
	rule.Status = types.MonitoringRulePaused
	require.NoError(t, store.UpdateProjectMonitoringRule(ctx, s, rule))
	feed(&actionlog.Action{Event: "system:project-monitoring-rule.update", Action: "update"})
	feed(trigger(rev.ID))
	feed(trigger(rev.ID))
	require.Len(t, fired, 1, "a paused rule fired")
	require.Zero(t, held(), "a paused rule held an event")
}
