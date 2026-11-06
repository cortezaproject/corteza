package service

import (
	"context"
	"strconv"
	"strings"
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

// A scenario going away is cleared from the rules naming it; an enforcement
// going away stays named by the steps that watched it. The rules stay.
func TestProjectMonitoringRule_ReferencesGoingAway(t *testing.T) {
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
	require.Equal(t, ref(enf), got.Meta.Steps[0].Target, "a deleted enforcement's step widened to every enforcement")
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
		name  string
		rule  *types.ProjectMonitoringRule
		held  []monitoringMatch
		now   int
		fired string
		kept  int
	}{
		{"single fires every time", rule("single", 0, 0, mrRead), []monitoringMatch{m(0, 1, 0)}, 0, "1:0", 0},

		{"single in a period fires on the first", rule("single-window", 10, 0, mrRead), []monitoringMatch{m(0, 1, 0)}, 0, "1:0", 1},
		{"single in a period holds while it fired", rule("single-window", 10, 0, mrRead), []monitoringMatch{m(-1, 0, 0), m(0, 2, 5)}, 5, "", 1},
		{"single in a period fires again after it", rule("single-window", 10, 0, mrRead), []monitoringMatch{m(-1, 0, 0), m(0, 2, 11)}, 11, "2:0", 1},

		{"count below", rule("count", 10, 3, mrTrigger), []monitoringMatch{m(0, 1, 0), m(0, 2, 1)}, 1, "", 2},
		{"count reached", rule("count", 10, 3, mrTrigger), []monitoringMatch{m(0, 1, 0), m(0, 2, 1), m(0, 3, 2)}, 2, "1:0 2:0 3:0", 0},
		{"count outside the period", rule("count", 10, 3, mrTrigger), []monitoringMatch{m(0, 1, 0), m(0, 2, 9), m(0, 3, 11)}, 11, "", 2},
		{"count of one action in two steps", rule("count", 10, 2, mrTrigger, mrTrigger), []monitoringMatch{m(0, 1, 0), m(1, 1, 0)}, 0, "", 2},

		{"any order complete", rule("any-seq", 10, 0, mrRead, mrUpdate), []monitoringMatch{m(1, 1, 0), m(0, 2, 3)}, 3, "1:1 2:0", 0},
		{"any order missing one", rule("any-seq", 10, 0, mrRead, mrUpdate), []monitoringMatch{m(1, 1, 0), m(1, 2, 3)}, 3, "", 2},
		{"any order outside the period", rule("any-seq", 10, 0, mrRead, mrUpdate), []monitoringMatch{m(1, 1, 0), m(0, 2, 11)}, 11, "", 1},
		{"any order, an action fills one step", rule("any-seq", 10, 0, mrRead, mrRead), []monitoringMatch{m(0, 1, 0), m(1, 1, 0)}, 0, "", 2},
		{"any order reassigns", rule("any-seq", 10, 0, mrTrigger, mrUpdate),
			[]monitoringMatch{m(0, 1, 0), m(1, 1, 0), m(0, 2, 1)}, 1, "1:1 2:0", 0},

		{"strict order complete", rule("strict-seq", 10, 0, mrRead, mrUpdate, mrTrigger),
			[]monitoringMatch{m(0, 1, 0), m(1, 2, 1), m(2, 3, 2)}, 2, "1:0 2:1 3:2", 0},
		{"strict order with noise between", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(0, 1, 0), m(0, 2, 1), m(1, 3, 2)}, 2, "1:0 3:1", 0},
		{"strict order reversed", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(1, 1, 0), m(0, 2, 1)}, 1, "", 2},
		{"strict order, the second step twice", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(1, 1, 0), m(1, 2, 1)}, 1, "", 2},
		{"strict order, a repeated event", rule("strict-seq", 10, 0, mrTrigger, mrTrigger),
			[]monitoringMatch{m(0, 1, 0), m(1, 1, 0), m(0, 2, 1), m(1, 2, 1)}, 1, "1:0 2:1", 0},
		{"strict order, one action is not two steps", rule("strict-seq", 10, 0, mrTrigger, mrTrigger),
			[]monitoringMatch{m(0, 1, 0), m(1, 1, 0)}, 0, "", 2},
		{"strict order outside the period", rule("strict-seq", 10, 0, mrRead, mrUpdate),
			[]monitoringMatch{m(0, 1, 0), m(1, 2, 11)}, 11, "", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			fired, keep := evalMonitoringPattern(c.rule, c.held, at(c.now))
			pairs := make([]string, len(fired))
			for i, f := range fired {
				pairs[i] = strconv.FormatUint(f.ActionID, 10) + ":" + strconv.Itoa(f.Step)
			}
			require.Equal(t, c.fired, strings.Join(pairs, " "), "fired")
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
		{"corteza::compose:module/2", "corteza::compose:record/1/2/*", true},
		{"corteza::compose:module/2", "compose:record", false},
		{"corteza::compose:record/3", "corteza::compose:record/1/2/3", true},
		{"corteza::compose:module/4", "corteza::compose:record/1/2/3", false},
		{"corteza::system:project-runtime-enforcement/9", "corteza::system:project-runtime-enforcement/9", true},
		{"corteza::system:project-runtime-enforcement/9", "corteza::system:project-runtime-enforcement/99", false},
		{"corteza::system:project-runtime-enforcement/9", "system:project-runtime-enforcement", false},
	} {
		require.Equal(t, c.want, monitoringTargetMatches(c.target, c.resource), "%s on %s", c.target, c.resource)
	}
}

// A step narrowed to a field matches a record create or update that wrote
// it, and one narrowed to a record matches that record only.
func TestMonitoringConditionMatches(t *testing.T) {
	const mod = "corteza::compose:module/2"
	update := func(record, changed string) *actionlog.Action {
		return &actionlog.Action{
			Resource: "corteza::compose:record/1/2/" + record,
			Meta:     actionlog.Meta{"changedFields": changed},
		}
	}
	for _, c := range []struct {
		name string
		step types.ProjectMonitoringRuleStep
		a    *actionlog.Action
		want bool
	}{
		{"no condition", types.ProjectMonitoringRuleStep{Target: mod}, update("3", ""), true},
		{"the field written", types.ProjectMonitoringRuleStep{Target: mod, Field: "status"}, update("3", "owner,status"), true},
		{"another field written", types.ProjectMonitoringRuleStep{Target: mod, Field: "status"}, update("3", "owner"), false},
		{"a field's name inside another", types.ProjectMonitoringRuleStep{Target: mod, Field: "stat"}, update("3", "status"), false},
		{"nothing logged", types.ProjectMonitoringRuleStep{Target: mod, Field: "status"}, &actionlog.Action{Resource: "corteza::compose:record/1/2/3"}, false},
		{"the record", types.ProjectMonitoringRuleStep{Target: mod, RecordID: "3"}, update("3", ""), true},
		{"another record", types.ProjectMonitoringRuleStep{Target: mod, RecordID: "3"}, update("33", ""), false},
		{"the record and field", types.ProjectMonitoringRuleStep{Target: mod, Field: "status", RecordID: "3"}, update("3", "status"), true},
		{"the record, another field", types.ProjectMonitoringRuleStep{Target: mod, Field: "status", RecordID: "3"}, update("3", "owner"), false},
	} {
		require.Equal(t, c.want, monitoringConditionMatches(c.step, c.a), c.name)
	}
}

// A field narrows only a record create or update, a record only a record
// view, update, delete or undelete, and both only a step on a module.
func TestCheckMonitoringCondition(t *testing.T) {
	const mod = "corteza::compose:module/2"
	for _, c := range []struct {
		name string
		step types.ProjectMonitoringRuleStep
		ok   bool
	}{
		{"none", types.ProjectMonitoringRuleStep{Event: "compose:record.search"}, true},
		{"field on update", types.ProjectMonitoringRuleStep{Event: mrUpdate, Target: mod, Field: "status"}, true},
		{"field on create", types.ProjectMonitoringRuleStep{Event: "compose:record.create", Target: mod, Field: "status"}, true},
		{"field on a view", types.ProjectMonitoringRuleStep{Event: "compose:record.lookup", Target: mod, Field: "status"}, false},
		{"field on any module", types.ProjectMonitoringRuleStep{Event: mrUpdate, Field: "status"}, false},
		{"record on a view", types.ProjectMonitoringRuleStep{Event: "compose:record.lookup", Target: mod, RecordID: "3"}, true},
		{"record on a create", types.ProjectMonitoringRuleStep{Event: "compose:record.create", Target: mod, RecordID: "3"}, false},
		{"record not an ID", types.ProjectMonitoringRuleStep{Event: mrUpdate, Target: mod, RecordID: "three"}, false},
	} {
		err := checkMonitoringCondition(c.step)
		if c.ok {
			require.NoError(t, err, c.name)
		} else {
			requireErrMessage(t, err, "a field or record ID narrows only a record event on a chosen module")
		}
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

	var (
		fired   []uint64
		matched []types.ProjectMonitoringRuleFiringMatch
	)
	e := &monitoringEvaluator{
		store: s, log: zap.NewNop(), now: time.Now,
		queue: make(chan *actionlog.Action, 8),
		fire: func(_ context.Context, r *types.ProjectMonitoringRule, mm []types.ProjectMonitoringRuleFiringMatch) {
			fired = append(fired, r.ID)
			matched = mm
		},
	}
	require.NoError(t, e.reload(ctx))

	trigger := func(project uint64) *actionlog.Action {
		return &actionlog.Action{
			ID: nextID(), Timestamp: time.Now(), Event: mrTrigger, Resource: enfRes, Action: "trigger",
			ResourceProjectID: project, ResourceRevisionID: project, Description: "blocked a reply", ActorID: 7,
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

	first := trigger(rev.ID)
	feed(first)
	feed(trigger(nextID()))
	require.Empty(t, fired, "another version's event counted")
	require.Equal(t, 1, held())

	ruleRes := types.ProjectMonitoringRuleResourceType + "/" + strconv.FormatUint(rule.ID, 10)
	feed(&actionlog.Action{ID: nextID(), Event: "system:project-monitoring-rule.fire", Resource: ruleRes, Action: "fire", ResourceProjectID: rev.ID})
	require.Empty(t, fired, "a rule fired on a firing")

	second := trigger(rev.ID)
	feed(second)
	require.Equal(t, []uint64{rule.ID}, fired)
	require.Zero(t, held(), "a fired count starts over")

	// The match held from before the firing keeps the action as it was logged.
	require.Len(t, matched, 2)
	for i, a := range []*actionlog.Action{first, second} {
		require.Equal(t, a.ID, matched[i].ActionID)
		require.Equal(t, 0, matched[i].Step)
		require.Equal(t, mrTrigger, matched[i].Event)
		require.Equal(t, enfRes, matched[i].Resource)
		require.Equal(t, "blocked a reply", matched[i].Description)
		require.Equal(t, uint64(7), matched[i].ActorID)
	}

	// A write to a rule reloads the index before the next action.
	rule.Status = types.MonitoringRulePaused
	require.NoError(t, store.UpdateProjectMonitoringRule(ctx, s, rule))
	feed(&actionlog.Action{Event: "system:project-monitoring-rule.update", Action: "update"})
	feed(trigger(rev.ID))
	feed(trigger(rev.ID))
	require.Len(t, fired, 1, "a paused rule fired")
	require.Zero(t, held(), "a paused rule held an event")
}

// A rule's period and count are bounded, and a step only names an event some
// version logs.
func TestProjectMonitoringRule_Bounds(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectMonitoringRule{store: s}

	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Disclosure", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
	rule := func(pattern string, n int, unit string, count int, steps ...string) *types.ProjectMonitoringRule {
		return &types.ProjectMonitoringRule{
			ProjectID: rev.ID, Status: "active", Pattern: pattern, RiskScenarioID: scn.ID,
			Meta: types.ProjectMonitoringRuleMeta{WindowN: n, WindowUnit: unit, Count: count, Steps: mrSteps(steps...)},
		}
	}

	require.NoError(t, svc.beforeCreate(ctx, rule("single-window", 52, "weeks", 0, mrRead)))
	require.NoError(t, svc.beforeCreate(ctx, rule("single-window", 525600, "minutes", 0, mrRead)))
	require.NoError(t, svc.beforeCreate(ctx, rule("count", 1, "hours", 1000, mrRead)))

	for msg, bad := range map[string]*types.ProjectMonitoringRule{
		"a period can be at most one year":                      rule("single-window", 53, "weeks", 0, mrRead),
		"a period can be at most one year ":                     rule("single-window", 20000, "weeks", 0, mrRead),
		"a period can be at most one year  ":                    rule("single-window", 366, "days", 0, mrRead),
		"an event count can wait for at most 1000 occurrences":  rule("count", 1, "hours", 1001, mrRead),
		"a step names an event a monitoring rule cannot watch":  rule("single", 0, "", 0, "federation:node.create"),
		"a step names an event a monitoring rule cannot watch ": rule("single", 0, "", 0, "system:auth.authenticate"),
	} {
		requireErrMessage(t, svc.beforeCreate(ctx, bad), strings.TrimSpace(msg))
	}

	for _, e := range MonitoringEvents() {
		require.NotEqual(t, "federation", e.Component)
		require.NotEqual(t, "system:auth", e.Resource)
		require.NotContains(t, e.Event, "system:project-monitoring-rule.")
	}
}

// Only the pattern, the period, the count and a step's event, target, field
// or record change what a rule matches; a scope note does not.
func TestMonitoringShapeChanged(t *testing.T) {
	base := func() *types.ProjectMonitoringRule {
		return &types.ProjectMonitoringRule{Pattern: "strict-seq", Meta: types.ProjectMonitoringRuleMeta{
			WindowN: 1, WindowUnit: "hours", Steps: mrSteps(mrRead, mrUpdate),
		}}
	}
	a := base()

	noted := base()
	noted.Meta.Steps[0].Scope = "claims"
	noted.Meta.Notes = "why"
	require.False(t, monitoringShapeChanged(a, noted))

	for name, change := range map[string]func(*types.ProjectMonitoringRule){
		"pattern": func(r *types.ProjectMonitoringRule) { r.Pattern = "any-seq" },
		"period":  func(r *types.ProjectMonitoringRule) { r.Meta.WindowN = 2 },
		"unit":    func(r *types.ProjectMonitoringRule) { r.Meta.WindowUnit = "days" },
		"order": func(r *types.ProjectMonitoringRule) {
			r.Meta.Steps[0], r.Meta.Steps[1] = r.Meta.Steps[1], r.Meta.Steps[0]
		},
		"target":   func(r *types.ProjectMonitoringRule) { r.Meta.Steps[1].Target = "corteza::compose:module/7" },
		"field":    func(r *types.ProjectMonitoringRule) { r.Meta.Steps[1].Field = "status" },
		"record":   func(r *types.ProjectMonitoringRule) { r.Meta.Steps[1].RecordID = "3" },
		"one more": func(r *types.ProjectMonitoringRule) { r.Meta.Steps = append(r.Meta.Steps, mrSteps(mrRead)...) },
	} {
		b := base()
		change(b)
		require.True(t, monitoringShapeChanged(a, b), name)
	}
}

// A scenario going away leaves an active rule waiting as a draft.
func TestProjectMonitoringRule_LosingTheScenarioDrafts(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)

	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Disclosure", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "single", RiskScenarioID: scn.ID, CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{Steps: mrSteps(mrRead)},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))

	require.NoError(t, (&projectFriaScenario{store: s}).beforeDelete(ctx, scn))
	got, err := store.LookupProjectMonitoringRuleByID(ctx, s, rule.ID)
	require.NoError(t, err)
	require.Zero(t, got.RiskScenarioID)
	require.Equal(t, types.MonitoringRuleDraft, got.Status)

	// The draft saves again as it is.
	upd := *got
	upd.Name = "renamed"
	require.NoError(t, (&projectMonitoringRule{store: s}).beforeUpdate(ctx, &upd, got))
}

// The evaluator sees rules written past the service once told to reload,
// drops what a rule held when its shape changed, and never counts a copy.
func TestMonitoringEvaluator_ReloadsAndSkipsCopies(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)

	var fired []uint64
	e := &monitoringEvaluator{
		store: s, log: zap.NewNop(), now: time.Now,
		queue: make(chan *actionlog.Action, 8),
		fire: func(_ context.Context, r *types.ProjectMonitoringRule, matched []types.ProjectMonitoringRuleFiringMatch) {
			fired = append(fired, r.ID)
		},
	}
	prev := DefaultMonitoringEvaluator
	DefaultMonitoringEvaluator = e
	t.Cleanup(func() { DefaultMonitoringEvaluator = prev })
	require.NoError(t, e.reload(ctx))

	feed := func(a *actionlog.Action) {
		e.Listen(a)
		select {
		case q := <-e.queue:
			e.step(ctx, q)
		default:
		}
	}
	update := func(origin string) *actionlog.Action {
		return &actionlog.Action{
			ID: nextID(), Timestamp: time.Now(), Event: mrUpdate, Resource: "corteza::compose:record/1/2/3",
			Action: "update", ResourceProjectID: rev.ID, ResourceRevisionID: rev.ID, RequestOrigin: origin,
		}
	}

	// Written the way a branch copies it: straight to the store, no rule action.
	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "strict-seq", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{WindowN: 1, WindowUnit: "hours", Steps: mrSteps(mrUpdate, mrRead)},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))
	invalidateMonitoringRules()

	feed(update(actionlog.RequestOrigin_ProjectCopy))
	held := func() []*types.ProjectMonitoringRuleMatch {
		set, _, err := store.SearchProjectMonitoringRuleMatches(ctx, s, types.ProjectMonitoringRuleMatchFilter{RuleID: rule.ID})
		require.NoError(t, err)
		return set
	}
	require.Empty(t, held(), "a copied record counted")

	feed(update(actionlog.RequestOrigin_API_REST))
	require.Len(t, held(), 1, "a rule written past the service was not loaded")

	// The order flips while the evaluator still holds the old steps.
	rule.Meta.Steps = mrSteps(mrRead, mrUpdate)
	require.NoError(t, store.UpdateProjectMonitoringRule(ctx, s, rule))
	invalidateMonitoringRules()
	feed(&actionlog.Action{
		ID: nextID(), Timestamp: time.Now(), Event: mrRead, Resource: "corteza::compose:record/1/2/4",
		Action: "lookup", ResourceProjectID: rev.ID, ResourceRevisionID: rev.ID,
	})
	require.Empty(t, fired, "a match held under the old order completed the new one")
	require.Len(t, held(), 1)
	require.Equal(t, 0, held()[0].Step)
}

// A sequence keeps only the latest matches of each step.
func TestMonitoringLatestPerStep(t *testing.T) {
	var mm []monitoringMatch
	t0 := time.Now()
	for i := 0; i < monitoringStepMatchesMax+5; i++ {
		mm = append(mm, monitoringMatch{Step: 0, ActionID: uint64(i + 1), At: t0.Add(time.Duration(i) * time.Second)})
	}
	mm = append(mm, monitoringMatch{Step: 1, ActionID: 999, At: t0})

	kept := monitoringLatestPerStep(mm)
	require.Len(t, kept, monitoringStepMatchesMax+1)
	require.Equal(t, uint64(6), kept[0].ActionID, "the oldest were not the ones dropped")
	require.Equal(t, uint64(999), kept[len(kept)-1].ActionID)

	r := &types.ProjectMonitoringRule{Pattern: "strict-seq", Meta: types.ProjectMonitoringRuleMeta{
		WindowN: 1, WindowUnit: "hours", Steps: mrSteps(mrRead, mrUpdate),
	}}
	_, keep := evalMonitoringPattern(r, mm[:monitoringStepMatchesMax+5], t0.Add(time.Hour-time.Minute))
	require.Len(t, keep, monitoringStepMatchesMax)
}

// A step whose target is deleted keeps naming it and is reported missing; the
// rule can still be paused, and restoring the target brings the step back. A
// new target must still be one of the version's own.
func TestProjectMonitoringRule_DeletedTargetsAreKeptAndReported(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectMonitoringRule{store: s}

	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Disclosure", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
	enf := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: rev.ID, Status: "active", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, enf))
	orders := seedCloneModule(t, s, rev.ID, nextID(), "orders", "Orders")
	modRef := resourceref.KindComposeModule + "/" + strconv.FormatUint(orders.ID, 10)
	enfRef := types.ProjectRuntimeEnforcementResourceType + "/" + strconv.FormatUint(enf.ID, 10)

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Status: "active", Pattern: "any-seq", RiskScenarioID: scn.ID, CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{WindowN: 1, WindowUnit: "hours", Steps: []types.ProjectMonitoringRuleStep{
			{Event: mrUpdate, Target: modRef},
			{Event: mrTrigger, Target: enfRef},
		}},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))
	missing := func() []int {
		got, err := svc.MissingTargets(ctx, rev.ID, types.ProjectMonitoringRuleSet{rule})
		require.NoError(t, err)
		return got[rule.ID]
	}
	require.Empty(t, missing())

	gone := time.Now()
	orders.DeletedAt = &gone
	require.NoError(t, store.UpdateComposeModule(ctx, s, orders))
	enf.DeletedAt = &gone
	require.NoError(t, store.UpdateProjectRuntimeEnforcement(ctx, s, enf))
	require.Equal(t, []int{1, 2}, missing())

	paused := rule.Clone()
	paused.Status = "paused"
	require.NoError(t, svc.beforeUpdate(ctx, paused, rule.Clone()), "a rule whose targets were deleted could not be paused")

	moved := rule.Clone()
	moved.Meta.Steps[0].Target = resourceref.KindComposeModule + "/" + strconv.FormatUint(nextID(), 10)
	requireErrMessage(t, svc.beforeUpdate(ctx, moved, rule.Clone()), "a step's target must be one of this project's own resources")

	orders.DeletedAt = nil
	require.NoError(t, store.UpdateComposeModule(ctx, s, orders))
	require.Equal(t, []int{2}, missing(), "a restored module is watched again")
}

// A rule's actions are trimmed, each has an ID the server gave it, and each must
// file a known type with a title, a priority and its type's fields, falling
// due in hours, days or weeks, told in-app or by email, naming members and
// roles a member can hold. Someone the rule already named may
// have left without the rule failing to save.
func TestProjectMonitoringRule_Actions(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectMonitoringRule{store: s}

	id := func(v uint64) string { return strconv.FormatUint(v, 10) }
	withActions := func(aa ...types.ProjectMonitoringRuleAction) *types.ProjectMonitoringRule {
		return &types.ProjectMonitoringRule{ProjectID: rev.ID, Meta: types.ProjectMonitoringRuleMeta{Actions: aa}}
	}
	inc := func(f func(*types.ProjectMonitoringRuleAction)) types.ProjectMonitoringRuleAction {
		a := types.ProjectMonitoringRuleAction{Type: types.ProjectRequestIncident, Title: "Tickets deleted"}
		if f != nil {
			f(&a)
		}
		return a
	}

	r := withActions(
		inc(func(a *types.ProjectMonitoringRuleAction) {
			a.ID, a.Title, a.Message = "a1", "  Tickets deleted ", " Look "
			a.Fields = map[string]string{"impact": " widespread ", "urgency": " "}
			a.AssigneeID = " " + id(member)
			a.NotifyUserIDs = []string{id(member), "0", id(member), ""}
			a.NotifyRoles = []string{" builder", "builder"}
			a.Tags = []string{" ai-behaviour ", "", "ai-behaviour", "leads"}
			a.DueN, a.DueUnit = 3, " days "
			a.NotifyBy = []string{"email", " email", "app"}
		}),
		inc(func(a *types.ProjectMonitoringRuleAction) { a.ID, a.DueUnit = "a1", "days" }),
		inc(nil),
	)
	require.NoError(t, svc.beforeCreate(ctx, r))
	got := r.Meta.Actions
	for _, act := range got {
		require.NotZero(t, parseRuleActionID(act.ID), "a new action's ID is the server's, not the one sent")
	}
	require.NotEqual(t, got[0].ID, got[1].ID)
	require.NotEqual(t, got[1].ID, got[2].ID)
	require.Equal(t, []string{"Tickets deleted", "Look"}, []string{got[0].Title, got[0].Message})
	require.Equal(t, []string{"high", "medium", "high"}, []string{got[0].Impact, got[0].Urgency, got[0].Priority},
		"an incident's impact field is the action's impact, urgency medium when unsaid, and the priority what they give")
	require.Empty(t, got[0].Fields)
	require.Equal(t, []string{"medium", "medium", "medium"}, []string{got[2].Impact, got[2].Urgency, got[2].Priority}, "medium when nothing is said")
	require.Equal(t, id(member), got[0].AssigneeID)
	require.Equal(t, []string{id(member)}, []string(got[0].NotifyUserIDs))
	require.Equal(t, []string{"builder"}, []string(got[0].NotifyRoles))
	require.Equal(t, []string{"ai-behaviour", "leads"}, got[0].Tags)
	require.Equal(t, []any{3, "days"}, []any{got[0].DueN, got[0].DueUnit})
	require.Equal(t, []string{"email", "app"}, got[0].NotifyBy)
	require.Empty(t, got[1].DueUnit, "no due date keeps no unit")

	for msg, bad := range map[string]types.ProjectMonitoringRuleAction{
		"an action must file a known request type, with a priority and fields that type allows": inc(func(a *types.ProjectMonitoringRuleAction) { a.Type = "bug" }),
		"an action's assignee and the people it notifies must be members of this project":       inc(func(a *types.ProjectMonitoringRuleAction) { a.NotifyUserIDs = []string{id(nextID())} }),
		"an action can only notify the holders of a project role":                               inc(func(a *types.ProjectMonitoringRuleAction) { a.NotifyRoles = []string{"organisation-owner"} }),
	} {
		requireErrMessage(t, svc.beforeCreate(ctx, withActions(bad)), msg)
	}
	for name, bad := range map[string]types.ProjectMonitoringRuleAction{
		"no title":                inc(func(a *types.ProjectMonitoringRuleAction) { a.Title = " " }),
		"another priority":        inc(func(a *types.ProjectMonitoringRuleAction) { a.Priority = "urgent" }),
		"a field of no type":      inc(func(a *types.ProjectMonitoringRuleAction) { a.Fields = map[string]string{"product_area": "x"} }),
		"a value it cannot take":  inc(func(a *types.ProjectMonitoringRuleAction) { a.Fields = map[string]string{"impact": "huge"} }),
		"an assignee not an ID":   inc(func(a *types.ProjectMonitoringRuleAction) { a.AssigneeID = "ana" }),
		"a due date in months":    inc(func(a *types.ProjectMonitoringRuleAction) { a.DueN, a.DueUnit = 1, "months" }),
		"a due date with no unit": inc(func(a *types.ProjectMonitoringRuleAction) { a.DueN = 1 }),
		"a due date past bound":   inc(func(a *types.ProjectMonitoringRuleAction) { a.DueN, a.DueUnit = 1000, "days" }),
		"a negative due date":     inc(func(a *types.ProjectMonitoringRuleAction) { a.DueN, a.DueUnit = -1, "days" }),
		"another channel":         inc(func(a *types.ProjectMonitoringRuleAction) { a.NotifyBy = []string{"slack"} }),
	} {
		require.Error(t, svc.beforeCreate(ctx, withActions(bad)), name)
	}
	// A backlog action's parent follows its action to the ID the server
	// gives it; one naming no action, or a backlog one, is dropped, and no
	// other action keeps one.
	blg := func(id, parent string) types.ProjectMonitoringRuleAction {
		return types.ProjectMonitoringRuleAction{ID: id, Type: types.ProjectRequestBacklog, Title: "Guard", ParentActionID: parent, Optional: true}
	}
	r = withActions(
		blg("b1", " c1 "),
		inc(func(a *types.ProjectMonitoringRuleAction) { a.ID = "c1" }),
		blg("b2", "gone"),
		inc(func(a *types.ProjectMonitoringRuleAction) { a.ParentActionID, a.Optional = "c1", true }),
		blg("b3", "b1"),
		blg("b4", ""),
	)
	require.NoError(t, svc.beforeCreate(ctx, r))
	got = r.Meta.Actions
	require.Equal(t, []string{got[1].ID, "", "", "", ""},
		[]string{got[0].ParentActionID, got[2].ParentActionID, got[3].ParentActionID, got[4].ParentActionID, got[5].ParentActionID})
	require.Equal(t, []bool{true, false}, []bool{got[0].Optional, got[3].Optional})

	many := make([]types.ProjectMonitoringRuleAction, monitoringRuleActionsMax+1)
	for i := range many {
		many[i] = inc(nil)
	}
	requireErrMessage(t, svc.beforeCreate(ctx, withActions(many...)), "a monitoring rule can file at most 20 requests")

	// The member it named has left: the rule still saves, but nobody new
	// who is not a member may be added.
	gone := nextID()
	existing := withActions(inc(func(a *types.ProjectMonitoringRuleAction) { a.ID, a.AssigneeID = "a1", id(gone) }))
	upd := withActions(inc(func(a *types.ProjectMonitoringRuleAction) { a.ID, a.AssigneeID, a.Title = "a1", id(gone), "Renamed" }))
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	require.Equal(t, "Renamed", existing.Meta.Actions[0].Title, "the actions are taken as sent")
	require.Equal(t, "a1", existing.Meta.Actions[0].ID, "a stored action keeps its ID")
	upd = withActions(
		inc(func(a *types.ProjectMonitoringRuleAction) { a.ID = "a1" }),
		inc(func(a *types.ProjectMonitoringRuleAction) { a.ID = "a1" }),
		inc(func(a *types.ProjectMonitoringRuleAction) { a.ID = "a9" }),
	)
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	got = existing.Meta.Actions
	require.Equal(t, "a1", got[0].ID)
	require.NotContains(t, []string{"a1", "a9"}, got[1].ID, "a repeated ID is replaced")
	require.NotZero(t, parseRuleActionID(got[2].ID), "an ID the rule never had is replaced")
	existing.Meta.Actions = existing.Meta.Actions[:1]
	upd = withActions(inc(func(a *types.ProjectMonitoringRuleAction) { a.ID, a.AssigneeID = "a1", id(nextID()) }))
	requireErrMessage(t, svc.beforeUpdate(ctx, upd, existing), "an action's assignee and the people it notifies must be members of this project")
}
