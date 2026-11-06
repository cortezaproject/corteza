package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_monitoring_rule.gen.go from system/project_monitoring_rule.cue; this
// file holds the constructor, the service contract and the hooks the generated
// CRUD calls. What evaluates the rules is project_monitoring_rule_eval.go.

type (
	ProjectMonitoringRuleService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectMonitoringRule, error)
		Search(ctx context.Context, f types.ProjectMonitoringRuleFilter) (types.ProjectMonitoringRuleSet, types.ProjectMonitoringRuleFilter, error)
		Create(ctx context.Context, s *types.ProjectMonitoringRule) (*types.ProjectMonitoringRule, error)
		Update(ctx context.Context, s *types.ProjectMonitoringRule) (*types.ProjectMonitoringRule, error)
		DeleteByID(ctx context.Context, id uint64) error

		// Fires counts the stored firings of each rule of a version.
		Fires(ctx context.Context, projectID uint64) (map[uint64]int, error)

		// Firings lists a rule's firings, newest first.
		Firings(ctx context.Context, ruleID uint64, limit uint) (types.ProjectMonitoringRuleFiringSet, error)

		// Evidence is one firing with the events behind it.
		Evidence(ctx context.Context, ruleID, firingID uint64, opt MonitoringEvidenceOptions) (*MonitoringEvidence, error)

		// MissingTargets reports, by rule, the steps (numbered from 1) whose
		// target the version no longer holds.
		MissingTargets(ctx context.Context, projectID uint64, rules types.ProjectMonitoringRuleSet) (map[uint64][]int, error)
	}
)

// The kinds a step may name as its target besides the event's own resource:
// what holds it.
// monitoringFieldEvents are the record events a step may narrow to a field
// they write, and monitoringRecordEvents those it may narrow to one record.
var (
	monitoringFieldEvents  = []string{"compose:record.create", "compose:record.update"}
	monitoringRecordEvents = []string{
		"compose:record.lookup", "compose:record.update", "compose:record.delete", "compose:record.undelete",
	}
)

var projectMonitoringRuleParentKinds = map[string][]string{
	"corteza::compose:module": {"corteza::compose:namespace"},
	"corteza::compose:record": {"corteza::compose:namespace", "corteza::compose:module"},
	"corteza::compose:page":   {"corteza::compose:namespace"},
	"corteza::compose:chart":  {"corteza::compose:namespace"},
}

const (
	// The longest period a rule may watch, the most occurrences an event
	// count may wait for, and the most requests a firing files.
	monitoringRuleWindowMax  = 365 * 24 * time.Hour
	monitoringRuleCountMax   = 1000
	monitoringRuleActionsMax = 20
	monitoringActionDueMax   = 999

	// How the people a rule action names are told.
	monitoringNotifyApp   = "app"
	monitoringNotifyEmail = "email"
)

// The units a rule action's due date is counted in.
var monitoringActionDueUnits = map[string]time.Duration{
	"hours": time.Hour,
	"days":  24 * time.Hour,
	"weeks": 7 * 24 * time.Hour,
}

// monitoringActionNotifies reports whether act tells its people by channel;
// an action naming no channel tells them in-app.
func monitoringActionNotifies(act types.ProjectMonitoringRuleAction, channel string) bool {
	if len(act.NotifyBy) == 0 {
		return channel == monitoringNotifyApp
	}
	return slices.Contains(act.NotifyBy, channel)
}

// monitoringActionDue is how long after filing act's request falls due; 0
// for none.
func monitoringActionDue(act types.ProjectMonitoringRuleAction) time.Duration {
	return time.Duration(act.DueN) * monitoringActionDueUnits[act.DueUnit]
}

// Resources whose events are the tenant's, never a project's: a step on one
// could not fire.
var monitoringTenantResources = map[string]bool{
	"system:auth":                  true,
	"system:connection":            true,
	"system:credentials":           true,
	"system:dal-connection":        true,
	"system:dal-schema-alteration": true,
	"system:setting":               true,
	"system:sink":                  true,
	"system:statistics":            true,
	"system:tenant":                true,
}

// MonitoringEvents is the part of the action catalogue a step may name.
func MonitoringEvents() []actionlog.CatalogueEntry {
	out := make([]actionlog.CatalogueEntry, 0, len(actionlog.Catalogue))
	for _, e := range actionlog.Catalogue {
		if monitoringEventWatchable(e) {
			out = append(out, e)
		}
	}
	return out
}

// monitoringEventWatchable leaves out a monitoring rule's own events,
// federation's and the tenant's, which no version logs.
func monitoringEventWatchable(e actionlog.CatalogueEntry) bool {
	return e.Component != "federation" && !monitoringTenantResources[e.Resource] &&
		!strings.HasPrefix(e.Event, monitoringRuleEventPrefix)
}

func monitoringEventKnown(event string) bool {
	for _, e := range actionlog.Catalogue {
		if e.Event == event {
			return monitoringEventWatchable(e)
		}
	}
	return false
}

func ProjectMonitoringRule() *projectMonitoringRule {
	return &projectMonitoringRule{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's rules as they were published.
func (svc *projectMonitoringRule) guard(ctx context.Context, res *types.ProjectMonitoringRule) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate resolves the owning tenant from the project and checks the
// pattern and the references; the scenario is the one thing a rule needs.
func (svc *projectMonitoringRule) beforeCreate(ctx context.Context, new *types.ProjectMonitoringRule) error {
	if new.ProjectID == 0 {
		return ProjectMonitoringRuleErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	normalizeMonitoringRule(new, nil)
	if err = svc.check(ctx, p, new, nil); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale, so emptied steps clear. The
// generated Update copies the plain columns afterwards.
func (svc *projectMonitoringRule) beforeUpdate(ctx context.Context, upd, existing *types.ProjectMonitoringRule) error {
	p, err := loadProject(ctx, svc.store, existing.ProjectID)
	if err != nil {
		return err
	}

	normalizeMonitoringRule(upd, existing)
	if err = svc.check(ctx, p, upd, existing); err != nil {
		return err
	}

	// What the rule held towards its pattern no longer counts once the
	// pattern changes.
	if monitoringShapeChanged(existing, upd) {
		if err = clearMonitoringMatches(ctx, svc.store, existing.ID); err != nil {
			return err
		}
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectMonitoringRule) beforeDelete(ctx context.Context, res *types.ProjectMonitoringRule) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return clearMonitoringMatches(ctx, svc.store, res.ID)
}

// monitoringShapeChanged reports whether what a rule matches differs between
// two of its states: the pattern, the period, or a step's event, target,
// field or record. A step's scope note is a description and changes nothing.
func monitoringShapeChanged(a, b *types.ProjectMonitoringRule) bool {
	if a.Pattern != b.Pattern || a.Meta.WindowN != b.Meta.WindowN || a.Meta.WindowUnit != b.Meta.WindowUnit ||
		a.Meta.Count != b.Meta.Count || len(a.Meta.Steps) != len(b.Meta.Steps) {
		return true
	}
	for i, s := range a.Meta.Steps {
		o := b.Meta.Steps[i]
		if s.Event != o.Event || s.Target != o.Target || s.Field != o.Field || s.RecordID != o.RecordID {
			return true
		}
	}
	return false
}

// normalizeMonitoringRule fills the defaults of an empty choice, trims the
// steps and drops what the pattern does not use; existing is the rule as
// stored, nil for a new one.
func normalizeMonitoringRule(r, existing *types.ProjectMonitoringRule) {
	if r.Status == "" {
		r.Status = types.MonitoringRuleDraft
	}
	if r.Pattern == "" {
		r.Pattern = types.MonitoringRuleSingle
	}

	for i := range r.Meta.Steps {
		s := &r.Meta.Steps[i]
		s.Event = strings.TrimSpace(s.Event)
		s.Target = strings.TrimSpace(s.Target)
		s.Field = strings.TrimSpace(s.Field)
		s.RecordID = strings.TrimSpace(s.RecordID)
		s.Scope = strings.TrimSpace(s.Scope)
	}

	if r.Pattern == types.MonitoringRuleSingle {
		r.Meta.WindowN, r.Meta.WindowUnit = 0, ""
	} else if r.Meta.WindowUnit == "" {
		r.Meta.WindowUnit = types.MonitoringRuleHours
	}
	if r.Pattern != types.MonitoringRuleCount {
		r.Meta.Count = 0
	}

	normalizeMonitoringActions(r, existing)
}

// normalizeMonitoringActions trims what was typed, gives an action that is
// not one of the stored rule's an ID of its own, and drops empty fields, empty
// or repeated tags, unset or repeated people and channels, and the unit of no
// due date. An action's ID is what its open request is found by, so it is
// always one the server gave. A backlog action's parent follows its action to
// the ID it is given, and is dropped unless it names another action of the
// rule that is no backlog one; no other action has a parent.
func normalizeMonitoringActions(r, existing *types.ProjectMonitoringRule) {
	stored := map[string]bool{}
	if existing != nil {
		for _, act := range existing.Meta.Actions {
			stored[act.ID] = true
		}
	}

	seen := map[string]bool{}
	given := map[string]string{}
	for i := range r.Meta.Actions {
		act := &r.Meta.Actions[i]
		act.ID = strings.TrimSpace(act.ID)
		sent := act.ID
		if !stored[act.ID] || seen[act.ID] {
			act.ID = strconv.FormatUint(nextID(), 10)
		}
		seen[act.ID] = true
		if _, ok := given[sent]; !ok && sent != "" {
			given[sent] = act.ID
		}

		act.Type = strings.TrimSpace(act.Type)
		act.Title = strings.TrimSpace(act.Title)
		act.Description = strings.TrimSpace(act.Description)
		act.Message = strings.TrimSpace(act.Message)
		act.Priority = strings.TrimSpace(act.Priority)
		act.Impact = strings.TrimSpace(act.Impact)
		act.Urgency = strings.TrimSpace(act.Urgency)

		fields := map[string]string{}
		for k, v := range act.Fields {
			if v = strings.TrimSpace(v); v != "" {
				fields[strings.TrimSpace(k)] = v
			}
		}
		act.Fields = fields
		act.Classify(slaSettings().Table())

		var tags []string
		for _, t := range act.Tags {
			if t = strings.TrimSpace(t); t != "" && !slices.Contains(tags, t) && len(tags) < projectRequestTagsMax {
				tags = append(tags, t)
			}
		}
		act.Tags = tags

		act.DueUnit = strings.TrimSpace(act.DueUnit)
		if act.DueN == 0 {
			act.DueUnit = ""
		}

		act.AssigneeID = monitoringActionIDs([]string{act.AssigneeID}).first()
		act.NotifyUserIDs = monitoringActionIDs(act.NotifyUserIDs)
		act.NotifyRoles = monitoringActionIDs(act.NotifyRoles)
		act.NotifyBy = monitoringActionIDs(act.NotifyBy)
	}

	parents := map[string]bool{}
	for _, act := range r.Meta.Actions {
		if act.Type != types.ProjectRequestBacklog {
			parents[act.ID] = true
		}
	}
	for i := range r.Meta.Actions {
		act := &r.Meta.Actions[i]
		if act.Type != types.ProjectRequestBacklog {
			act.ParentActionID, act.Optional = "", false
			continue
		}
		if act.ParentActionID = given[strings.TrimSpace(act.ParentActionID)]; !parents[act.ParentActionID] {
			act.ParentActionID = ""
		}
	}
}

type monitoringActionIDList []string

// monitoringActionIDs are the IDs or keys set, trimmed, once each.
func monitoringActionIDs(ids []string) monitoringActionIDList {
	var out monitoringActionIDList
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" && id != "0" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func (l monitoringActionIDList) first() string {
	if len(l) == 0 {
		return ""
	}
	return l[0]
}

// check requires the pattern to be complete for an active rule, every step to
// name a logged event other than a monitoring rule's own, and each reference
// to be one of the version's own.
// check refuses what a rule may not hold. A step target is checked when it is
// new: on an update, a step that keeps an event and target it already had is
// not, so a rule whose target was deleted can still be paused or edited.
func (svc *projectMonitoringRule) check(ctx context.Context, p *types.Project, r, existing *types.ProjectMonitoringRule) error {
	switch r.Status {
	case types.MonitoringRuleActive, types.MonitoringRuleDraft, types.MonitoringRulePaused:
	default:
		return ProjectMonitoringRuleErrInvalidValue()
	}
	switch r.Pattern {
	case types.MonitoringRuleSingle, types.MonitoringRuleSingleWindow, types.MonitoringRuleCount,
		types.MonitoringRuleAnySeq, types.MonitoringRuleStrictSeq:
	default:
		return ProjectMonitoringRuleErrInvalidValue()
	}
	switch r.Meta.WindowUnit {
	case "", types.MonitoringRuleMinutes, types.MonitoringRuleHours, types.MonitoringRuleDays, types.MonitoringRuleWeeks:
	default:
		return ProjectMonitoringRuleErrInvalidValue()
	}
	if r.Meta.WindowN < 0 || r.Meta.Count < 0 {
		return ProjectMonitoringRuleErrInvalidValue()
	}
	if r.Meta.WindowN > int(monitoringRuleWindowMax/monitoringUnit(r.Meta.WindowUnit)) {
		return ProjectMonitoringRuleErrWindowTooLong()
	}
	if r.Meta.Count > monitoringRuleCountMax {
		return ProjectMonitoringRuleErrCountTooHigh()
	}

	if r.Status == types.MonitoringRuleActive {
		if err := checkMonitoringPattern(r); err != nil {
			return err
		}
	}

	for _, s := range r.Meta.Steps {
		if s.Event != "" && !monitoringEventKnown(s.Event) {
			return ProjectMonitoringRuleErrUnknownEvent()
		}
		if s.Target != "" && !monitoringStepKept(existing, s) {
			if err := svc.checkTarget(ctx, p, s); err != nil {
				return err
			}
		}
		if err := checkMonitoringCondition(s); err != nil {
			return err
		}
	}

	if err := svc.checkActions(ctx, p, r, existing); err != nil {
		return err
	}

	if r.OwnerID != 0 {
		ok, err := isProjectMember(ctx, svc.store, p, r.OwnerID)
		if err != nil {
			return err
		}
		if !ok {
			return ProjectMonitoringRuleErrOwnerNotMember()
		}
	}

	if r.RiskScenarioID != 0 {
		scn, err := store.LookupProjectFriaScenarioByID(ctx, svc.store, r.RiskScenarioID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if scn == nil || scn.DeletedAt != nil || scn.ProjectID != p.ID {
			return ProjectMonitoringRuleErrRiskScenarioNotInProject()
		}
	}

	return nil
}

// checkActions refuses an action that files no known request type, or one
// without a title, with another priority, with a field its type does not
// have, a due date in another unit or past the bound, or a channel other than
// in-app and email, and one notifying a role a member cannot hold. A person it names must
// be a member unless the rule already named them, so a rule whose member left
// can still be edited.
func (svc *projectMonitoringRule) checkActions(ctx context.Context, p *types.Project, r, existing *types.ProjectMonitoringRule) error {
	if len(r.Meta.Actions) > monitoringRuleActionsMax {
		return ProjectMonitoringRuleErrTooManyActions()
	}

	keptUsers := map[string]bool{}
	if existing != nil {
		for _, act := range existing.Meta.Actions {
			keptUsers[act.AssigneeID] = true
			for _, id := range act.NotifyUserIDs {
				keptUsers[id] = true
			}
		}
	}

	for _, act := range r.Meta.Actions {
		if _, ok := types.ProjectRequestTypes[act.Type]; !ok || act.Title == "" ||
			!slices.Contains(types.ProjectRequestPriorities, act.Priority) ||
			!types.IsLevel(act.Impact) || !types.IsLevel(act.Urgency) {
			return ProjectMonitoringRuleErrInvalidAction()
		}
		allowed := types.ProjectRequestFields[act.Type]
		for k, v := range act.Fields {
			if opts, ok := allowed[k]; !ok || (opts != nil && !slices.Contains(opts, v)) {
				return ProjectMonitoringRuleErrInvalidAction()
			}
		}

		if _, ok := monitoringActionDueUnits[act.DueUnit]; act.DueN < 0 || act.DueN > monitoringActionDueMax || (act.DueN > 0 && !ok) {
			return ProjectMonitoringRuleErrInvalidAction()
		}
		for _, by := range act.NotifyBy {
			if by != monitoringNotifyApp && by != monitoringNotifyEmail {
				return ProjectMonitoringRuleErrInvalidAction()
			}
		}

		for _, id := range append([]string{act.AssigneeID}, act.NotifyUserIDs...) {
			if id == "" || keptUsers[id] {
				continue
			}
			userID := parseRuleActionID(id)
			if userID == 0 {
				return ProjectMonitoringRuleErrInvalidAction()
			}
			ok, err := isProjectMember(ctx, svc.store, p, userID)
			if err != nil {
				return err
			}
			if !ok {
				return ProjectMonitoringRuleErrActionMemberNotInProject()
			}
		}

		for _, role := range act.NotifyRoles {
			if !monitoringActionRole(role) {
				return ProjectMonitoringRuleErrActionRoleNotInProject()
			}
		}
	}
	return nil
}

// monitoringActionRole reports whether an action may notify the holders of
// a project role: one a member holds, so not the implicit organisation owner.
func monitoringActionRole(role string) bool {
	r := types.ProjectMemberRole(role)
	return r != types.ProjectMemberRoleOrganisationOwner && slices.Contains(types.ProjectMemberRoles, r)
}

// checkMonitoringPattern holds an active rule to what its pattern needs: a
// period for every pattern but a single event, a count of at least two, and
// one step for a single event, two or more for a sequence.
func checkMonitoringPattern(r *types.ProjectMonitoringRule) error {
	if r.RiskScenarioID == 0 {
		return ProjectMonitoringRuleErrMissingRiskScenario()
	}
	if r.Pattern != types.MonitoringRuleSingle && r.Meta.WindowN < 1 {
		return ProjectMonitoringRuleErrMissingPeriod()
	}
	if r.Pattern == types.MonitoringRuleCount && r.Meta.Count < 2 {
		return ProjectMonitoringRuleErrInvalidCount()
	}

	n := len(r.Meta.Steps)
	for _, s := range r.Meta.Steps {
		if s.Event == "" {
			return ProjectMonitoringRuleErrInvalidSteps()
		}
	}
	switch r.Pattern {
	case types.MonitoringRuleSingle, types.MonitoringRuleSingleWindow:
		if n != 1 {
			return ProjectMonitoringRuleErrInvalidSteps()
		}
	case types.MonitoringRuleCount:
		if n < 1 {
			return ProjectMonitoringRuleErrInvalidSteps()
		}
	default:
		if n < 2 {
			return ProjectMonitoringRuleErrInvalidSteps()
		}
	}
	return nil
}

// checkMonitoringCondition accepts a field only on a record create or update,
// and a record ID only on a record view, update, delete or undelete; both
// narrow a step whose target is a module.
func checkMonitoringCondition(s types.ProjectMonitoringRuleStep) error {
	if s.Field == "" && s.RecordID == "" {
		return nil
	}
	if !strings.HasPrefix(s.Target, "corteza::compose:module/") {
		return ProjectMonitoringRuleErrInvalidStepCondition()
	}
	if s.Field != "" && !slices.Contains(monitoringFieldEvents, s.Event) {
		return ProjectMonitoringRuleErrInvalidStepCondition()
	}
	if s.RecordID != "" {
		if id, err := strconv.ParseUint(s.RecordID, 10, 64); err != nil || id == 0 ||
			!slices.Contains(monitoringRecordEvents, s.Event) {
			return ProjectMonitoringRuleErrInvalidStepCondition()
		}
	}
	return nil
}

// checkTarget accepts "<kind>/<id>" naming a resource the version holds, of
// the step event's own kind or of a kind that holds it, or a runtime
// enforcement of the version.
func (svc *projectMonitoringRule) checkTarget(ctx context.Context, p *types.Project, s types.ProjectMonitoringRuleStep) error {
	kind, idStr, ok := strings.Cut(s.Target, "/")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if !ok || err != nil || id == 0 {
		return ProjectMonitoringRuleErrTargetNotInProject()
	}

	evKind := "corteza::" + monitoringEventResource(s.Event)
	allowed := kind == evKind
	for _, k := range projectMonitoringRuleParentKinds[evKind] {
		allowed = allowed || kind == k
	}
	if !allowed {
		return ProjectMonitoringRuleErrTargetNotInProject()
	}

	if kind == types.ProjectRuntimeEnforcementResourceType {
		e, err := store.LookupProjectRuntimeEnforcementByID(ctx, svc.store, id)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if e == nil || e.DeletedAt != nil || e.ProjectID != p.ID {
			return ProjectMonitoringRuleErrTargetNotInProject()
		}
		return nil
	}

	ctx = scope.SetScopeToContext(ctx, scope.Scope{TenantID: p.TenantID, ProjectID: p.ID})
	sources, err := ProjectGraph(svc.store).loadSources(ctx, p.ID)
	if err != nil {
		return err
	}
	for _, src := range sources {
		if src.ResourceType == kind && src.ID == id {
			return nil
		}
	}
	return ProjectMonitoringRuleErrTargetNotInProject()
}

// monitoringStepKept reports whether a rule already had a step on this event
// and target.
func monitoringStepKept(existing *types.ProjectMonitoringRule, s types.ProjectMonitoringRuleStep) bool {
	if existing == nil {
		return false
	}
	for _, e := range existing.Meta.Steps {
		if e.Event == s.Event && e.Target == s.Target {
			return true
		}
	}
	return false
}

// MissingTargets reports, by rule, the steps (numbered from 1) whose target
// names something the version no longer holds: a resource deleted from it or
// a runtime enforcement deleted. Such a step matches nothing.
func (svc *projectMonitoringRule) MissingTargets(ctx context.Context, projectID uint64, rules types.ProjectMonitoringRuleSet) (map[uint64][]int, error) {
	out := map[uint64][]int{}
	var held map[string]bool
	for _, r := range rules {
		for i, st := range r.Meta.Steps {
			if st.Target == "" {
				continue
			}
			if held == nil {
				var err error
				if held, err = svc.heldTargets(ctx, projectID); err != nil {
					return nil, err
				}
			}
			if !held[st.Target] {
				out[r.ID] = append(out[r.ID], i+1)
			}
		}
	}
	return out, nil
}

// heldTargets is every resource of a version a step may name, by its ref.
func (svc *projectMonitoringRule) heldTargets(ctx context.Context, projectID uint64) (map[string]bool, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}
	ctx = scope.SetScopeToContext(ctx, scope.Scope{TenantID: p.TenantID, ProjectID: p.ID})
	sources, err := ProjectGraph(svc.store).loadSources(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	held := map[string]bool{}
	for _, src := range sources {
		held[src.ResourceType+"/"+strconv.FormatUint(src.ID, 10)] = true
	}

	enfs, _, err := store.SearchProjectRuntimeEnforcements(ctx, svc.store, types.ProjectRuntimeEnforcementFilter{ProjectID: p.ID})
	if err != nil {
		return nil, err
	}
	for _, e := range enfs {
		held[types.ProjectRuntimeEnforcementResourceType+"/"+strconv.FormatUint(e.ID, 10)] = true
	}
	return held, nil
}

// monitoringEventResource is the resource type of an event,
// "compose:record" for "compose:record.update".
func monitoringEventResource(event string) string {
	if i := strings.LastIndex(event, "."); i > 0 {
		return event[:i]
	}
	return event
}

// detachMonitoringRules clears a reference that is going away from every rule
// of the version that holds it; the rules stay. clear reports whether it
// changed the row.
func detachMonitoringRules(ctx context.Context, s store.Storer, projectID uint64, clear func(*types.ProjectMonitoringRule) bool) error {
	set, _, err := store.SearchProjectMonitoringRules(ctx, s, types.ProjectMonitoringRuleFilter{ProjectID: projectID})
	if err != nil {
		return err
	}
	for _, r := range set {
		if !clear(r) {
			continue
		}
		r.UpdatedAt = now()
		r.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		if err = store.UpdateProjectMonitoringRule(ctx, s, r); err != nil {
			return err
		}
	}
	invalidateMonitoringRules()
	return nil
}

// Fires counts the stored firings of each rule of a version.
func (svc *projectMonitoringRule) Fires(ctx context.Context, projectID uint64) (map[uint64]int, error) {
	out := map[uint64]int{}
	rules, _, err := store.SearchProjectMonitoringRules(ctx, svc.store, types.ProjectMonitoringRuleFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		f := types.ProjectMonitoringRuleFiringFilter{RuleID: r.ID}
		f.Limit, f.IncTotal = 1, true
		if _, f, err = store.SearchProjectMonitoringRuleFirings(ctx, svc.store, f); err != nil {
			return nil, err
		}
		if f.Total > 0 {
			out[r.ID] = int(f.Total)
		}
	}
	return out, nil
}

// countFires counts the logged action of each resource of one type in a
// version, keyed by the resource's ID.
func countFires(ctx context.Context, al actionlog.Recorder, projectID uint64, action, resourceType string) (map[uint64]int, error) {
	out := map[uint64]int{}
	if al == nil {
		return out, nil
	}

	rows, err := al.Report(ctx, actionlog.ReportRequest{
		Dimensions: []string{"resource"},
		Metrics:    []string{"count"},
		Filter: actionlog.Filter{
			ResourceProjectID: projectID,
			Action:            action,
		},
	})
	if err != nil {
		return nil, err
	}

	prefix := resourceType + "/"
	for _, row := range rows {
		res, _ := row.Dimensions["resource"].(string)
		if !strings.HasPrefix(res, prefix) {
			continue
		}
		if id, err := strconv.ParseUint(strings.TrimPrefix(res, prefix), 10, 64); err == nil {
			out[id] += int(row.Metrics["count"])
		}
	}
	return out, nil
}
