package service

import (
	"context"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	// monitoringEvaluator watches the action logs for the events active
	// monitoring rules name and fires a rule when its pattern completes.
	// Listeners run inside Record, so the listener only filters and queues;
	// one worker evaluates, in the order the actions were logged.
	monitoringEvaluator struct {
		store store.Storer
		log   *zap.Logger
		fire  func(ctx context.Context, r *types.ProjectMonitoringRule, events int)
		now   func() time.Time

		queue chan *actionlog.Action

		mux   sync.RWMutex
		index map[string][]*types.ProjectMonitoringRule

		// stale is set by a write to a rule, and once a minute; the worker
		// reloads the index before it evaluates the next action.
		stale atomic.Bool
	}

	// monitoringMatch is one logged action that matched one step of a rule;
	// step -1 marks a firing of a single event in a period.
	monitoringMatch struct {
		ID       uint64
		Step     int
		ActionID uint64
		At       time.Time
	}
)

const (
	monitoringRuleEventPrefix = "system:project-monitoring-rule."
	monitoringFireMarker      = -1
	monitoringQueueSize       = 1024

	// How often the index reloads whatever was written to the rules.
	monitoringReloadEvery = time.Minute

	// The most matches a sequence keeps per step, the latest.
	monitoringStepMatchesMax = 200
)

var DefaultMonitoringEvaluator *monitoringEvaluator

// invalidateMonitoringRules has the evaluator reload the rules before the next
// action, after a write that logs no rule action of its own.
func invalidateMonitoringRules() {
	if DefaultMonitoringEvaluator != nil {
		DefaultMonitoringEvaluator.stale.Store(true)
	}
}

func MonitoringEvaluator(s store.Storer, log *zap.Logger, rules *projectMonitoringRule) *monitoringEvaluator {
	return &monitoringEvaluator{
		store: s,
		log:   log.Named("monitoring-rules"),
		fire:  rules.fired,
		now:   time.Now,
		queue: make(chan *actionlog.Action, monitoringQueueSize),
		index: map[string][]*types.ProjectMonitoringRule{},
	}
}

// Start loads the active rules and evaluates the queued actions until ctx ends.
func (e *monitoringEvaluator) Start(ctx context.Context) {
	if err := e.reload(ctx); err != nil {
		e.log.Error("could not load monitoring rules", zap.Error(err))
	}

	go func() {
		tick := time.NewTicker(monitoringReloadEvery)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				e.stale.Store(true)
			case a := <-e.queue:
				e.step(ctx, a)
			}
		}
	}()
}

// Listen is the action log listener.
func (e *monitoringEvaluator) Listen(a *actionlog.Action) {
	if a == nil || a.Error != "" || a.RequestOrigin == actionlog.RequestOrigin_ProjectCopy {
		return
	}

	ev := monitoringEventOf(a)
	if strings.HasPrefix(ev, monitoringRuleEventPrefix) {
		switch a.Action {
		case "create", "update", "delete":
			e.stale.Store(true)
		}
		return
	}

	if !e.stale.Load() {
		e.mux.RLock()
		n := len(e.index[ev])
		e.mux.RUnlock()
		if n == 0 {
			return
		}
	}

	select {
	case e.queue <- a:
	default:
		e.log.Warn("monitoring rule queue full, action skipped", zap.String("event", ev), zap.Uint64("actionID", a.ID))
	}
}

// step evaluates one queued action, reloading the rules first when one was
// written.
func (e *monitoringEvaluator) step(ctx context.Context, a *actionlog.Action) {
	if e.stale.Swap(false) {
		if err := e.reload(ctx); err != nil {
			e.log.Error("could not reload monitoring rules", zap.Error(err))
		}
	}
	e.handle(ctx, a)
}

func (e *monitoringEvaluator) reload(ctx context.Context) error {
	set, _, err := store.SearchProjectMonitoringRules(ctx, e.store, types.ProjectMonitoringRuleFilter{Status: types.MonitoringRuleActive})
	if err != nil {
		return err
	}

	e.mux.RLock()
	before := map[uint64]*types.ProjectMonitoringRule{}
	for _, rr := range e.index {
		for _, r := range rr {
			before[r.ID] = r
		}
	}
	e.mux.RUnlock()

	index := map[string][]*types.ProjectMonitoringRule{}
	for _, r := range set {
		// A rule that changed shape since the last load drops what it held,
		// including matches evaluated against the old steps while it saved.
		if old, ok := before[r.ID]; ok && monitoringShapeChanged(old, r) {
			if err = clearMonitoringMatches(ctx, e.store, r.ID); err != nil {
				return err
			}
		}

		seen := map[string]bool{}
		for _, s := range r.Meta.Steps {
			if s.Event != "" && !seen[s.Event] {
				seen[s.Event] = true
				index[s.Event] = append(index[s.Event], r)
			}
		}
	}

	e.mux.Lock()
	e.index = index
	e.mux.Unlock()
	return nil
}

func (e *monitoringEvaluator) handle(ctx context.Context, a *actionlog.Action) {
	ev := monitoringEventOf(a)

	e.mux.RLock()
	rules := e.index[ev]
	e.mux.RUnlock()

	for _, r := range rules {
		if monitoringVersionOf(a) != r.ProjectID {
			continue
		}

		var steps []int
		for i, s := range r.Meta.Steps {
			if s.Event == ev && monitoringTargetMatches(s.Target, a.Resource) {
				steps = append(steps, i)
			}
		}
		if len(steps) == 0 {
			continue
		}

		if err := e.evaluate(ctx, r, a, steps); err != nil {
			e.log.Error("could not evaluate monitoring rule", zap.Uint64("ruleID", r.ID), zap.Error(err))
		}
	}
}

// evaluate adds the action to what the rule holds, fires it when the pattern
// completes and keeps only what the next evaluation needs.
func (e *monitoringEvaluator) evaluate(ctx context.Context, r *types.ProjectMonitoringRule, a *actionlog.Action, steps []int) error {
	ctx = scope.SetScopeToContext(ctx, scope.Scope{TenantID: r.TenantID, ProjectID: r.ProjectID})

	at := a.Timestamp
	if at.IsZero() {
		at = e.now()
	}

	if r.Pattern == types.MonitoringRuleSingle {
		e.fire(ctx, r, 1)
		return nil
	}

	rows, _, err := store.SearchProjectMonitoringRuleMatches(ctx, e.store, types.ProjectMonitoringRuleMatchFilter{RuleID: r.ID})
	if err != nil {
		return err
	}

	held := make([]monitoringMatch, 0, len(rows)+len(steps))
	for _, m := range rows {
		held = append(held, monitoringMatch{ID: m.ID, Step: m.Step, ActionID: m.ActionID, At: m.OccurredAt})
	}
	for _, s := range steps {
		held = append(held, monitoringMatch{Step: s, ActionID: a.ID, At: at})
	}

	events, keep := evalMonitoringPattern(r, held, at)
	if events > 0 {
		e.fire(ctx, r, events)
	}

	kept := map[uint64]bool{}
	for _, m := range keep {
		if m.ID != 0 {
			kept[m.ID] = true
			continue
		}
		if err = store.CreateProjectMonitoringRuleMatch(ctx, e.store, &types.ProjectMonitoringRuleMatch{
			ID: id.Next(), RuleID: r.ID, Step: m.Step, ActionID: m.ActionID, OccurredAt: m.At,
		}); err != nil {
			return err
		}
	}
	for _, m := range rows {
		if !kept[m.ID] {
			if err = store.DeleteProjectMonitoringRuleMatchByID(ctx, e.store, m.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// evalMonitoringPattern decides whether a rule fires on the action logged at
// at, given every match it holds including that action's. It returns how
// many events completed the pattern (0 when it does not fire) and the matches
// to keep for the next evaluation.
func evalMonitoringPattern(r *types.ProjectMonitoringRule, held []monitoringMatch, at time.Time) (int, []monitoringMatch) {
	window := monitoringWindow(r.Meta.WindowN, r.Meta.WindowUnit)

	var live, markers []monitoringMatch
	for _, m := range held {
		if at.Sub(m.At) > window {
			continue
		}
		if m.Step == monitoringFireMarker {
			markers = append(markers, m)
		} else {
			live = append(live, m)
		}
	}
	sort.SliceStable(live, func(i, j int) bool {
		if !live[i].At.Equal(live[j].At) {
			return live[i].At.Before(live[j].At)
		}
		return live[i].ActionID < live[j].ActionID
	})

	// Each action fills at most one step; group its matches.
	var actions []uint64
	stepsOf := map[uint64][]int{}
	for _, m := range live {
		if _, ok := stepsOf[m.ActionID]; !ok {
			actions = append(actions, m.ActionID)
		}
		stepsOf[m.ActionID] = append(stepsOf[m.ActionID], m.Step)
	}

	switch r.Pattern {
	case types.MonitoringRuleSingle:
		return 1, nil

	case types.MonitoringRuleSingleWindow:
		if len(markers) > 0 {
			return 0, markers
		}
		return 1, []monitoringMatch{{Step: monitoringFireMarker, At: at}}

	case types.MonitoringRuleCount:
		if len(actions) >= r.Meta.Count {
			return len(actions), nil
		}

	case types.MonitoringRuleAnySeq:
		if n := monitoringAssign(len(r.Meta.Steps), actions, stepsOf); n == len(r.Meta.Steps) {
			return n, nil
		}

	case types.MonitoringRuleStrictSeq:
		next := 0
		for _, act := range actions {
			for _, s := range stepsOf[act] {
				if s == next {
					next++
					break
				}
			}
			if next == len(r.Meta.Steps) {
				return next, nil
			}
		}
	}

	return 0, monitoringLatestPerStep(live)
}

// monitoringLatestPerStep keeps the latest matches of each step, oldest first.
func monitoringLatestPerStep(mm []monitoringMatch) []monitoringMatch {
	count := map[int]int{}
	var out []monitoringMatch
	for i := len(mm) - 1; i >= 0; i-- {
		if count[mm[i].Step] < monitoringStepMatchesMax {
			count[mm[i].Step]++
			out = append(out, mm[i])
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// monitoringAssign is how many steps the actions fill, each action filling at
// most one step it matches.
func monitoringAssign(steps int, actions []uint64, stepsOf map[uint64][]int) int {
	owner := make([]int, steps)
	for i := range owner {
		owner[i] = -1
	}

	var try func(a int, seen []bool) bool
	try = func(a int, seen []bool) bool {
		for _, s := range stepsOf[actions[a]] {
			if s < 0 || s >= steps || seen[s] {
				continue
			}
			seen[s] = true
			if owner[s] < 0 || try(owner[s], seen) {
				owner[s] = a
				return true
			}
		}
		return false
	}

	n := 0
	for a := range actions {
		if try(a, make([]bool, steps)) {
			n++
		}
	}
	return n
}

func monitoringWindow(n int, unit string) time.Duration {
	return time.Duration(n) * monitoringUnit(unit)
}

func monitoringUnit(unit string) time.Duration {
	switch unit {
	case types.MonitoringRuleMinutes:
		return time.Minute
	case types.MonitoringRuleDays:
		return 24 * time.Hour
	case types.MonitoringRuleWeeks:
		return 7 * 24 * time.Hour
	}
	return time.Hour
}

// monitoringEventOf is "<resource type>.<action>" of a logged action.
func monitoringEventOf(a *actionlog.Action) string {
	if a.Event != "" {
		return a.Event
	}
	return actionlog.ResourceType(a.Resource) + "." + a.Action
}

// monitoringVersionOf is the version a logged action belongs to: the
// revision of its resource, else the project its resource or request is in.
func monitoringVersionOf(a *actionlog.Action) uint64 {
	switch {
	case a.ResourceRevisionID != 0:
		return a.ResourceRevisionID
	case a.ResourceProjectID != 0:
		return a.ResourceProjectID
	}
	return a.ProjectID
}

// monitoringTargetMatches reports whether a step's target, "<kind>/<id>",
// names the action's resource or one that holds it; an empty target matches
// any. IDs are unique across kinds, so the ID appearing in the resource's
// path is enough.
func monitoringTargetMatches(target, resource string) bool {
	if target == "" {
		return true
	}
	_, want, ok := strings.Cut(target, "/")
	if !ok || want == "" {
		return false
	}
	_, path, ok := strings.Cut(resource, "/")
	if !ok {
		return false
	}
	for _, seg := range strings.Split(path, "/") {
		if seg == want {
			return true
		}
	}
	return false
}

// fired records one firing of a rule.
func (svc *projectMonitoringRule) fired(ctx context.Context, r *types.ProjectMonitoringRule, events int) {
	_ = svc.recordAction(ctx, &projectMonitoringRuleActionProps{
		projectMonitoringRule: r,
		events:                events,
	}, ProjectMonitoringRuleActionFire, nil)
}

// clearMonitoringMatches drops what a rule held towards its pattern.
func clearMonitoringMatches(ctx context.Context, s store.Storer, ruleID uint64) error {
	rows, _, err := store.SearchProjectMonitoringRuleMatches(ctx, s, types.ProjectMonitoringRuleMatchFilter{RuleID: ruleID})
	if err != nil {
		return err
	}
	for _, m := range rows {
		if err = store.DeleteProjectMonitoringRuleMatchByID(ctx, s, m.ID); err != nil {
			return err
		}
	}
	return nil
}
