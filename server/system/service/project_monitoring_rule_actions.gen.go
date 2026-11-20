package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_monitoring_rule_actions.yaml

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/system/types"
	"strings"
	"time"
)

type (
	projectMonitoringRuleActionProps struct {
		projectMonitoringRule *types.ProjectMonitoringRule
		new                   *types.ProjectMonitoringRule
		update                *types.ProjectMonitoringRule
		search                *types.ProjectMonitoringRuleFilter
		events                int
		firingID              uint64
		riskScenarioID        uint64
		diff                  []*revisions.Change
		old                   json.RawMessage
		before                any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectMonitoringRuleAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectMonitoringRuleActionProps
	}

	projectMonitoringRuleLogMetaKey      struct{}
	projectMonitoringRulePropsMetaKey    struct{}
	projectMonitoringRuleSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectMonitoringRule updates projectMonitoringRuleActionProps's projectMonitoringRule
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setProjectMonitoringRule(projectMonitoringRule *types.ProjectMonitoringRule) *projectMonitoringRuleActionProps {
	p.projectMonitoringRule = projectMonitoringRule
	return p
}

// setNew updates projectMonitoringRuleActionProps's new
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setNew(new *types.ProjectMonitoringRule) *projectMonitoringRuleActionProps {
	p.new = new
	return p
}

// setUpdate updates projectMonitoringRuleActionProps's update
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setUpdate(update *types.ProjectMonitoringRule) *projectMonitoringRuleActionProps {
	p.update = update
	return p
}

// setSearch updates projectMonitoringRuleActionProps's search
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setSearch(search *types.ProjectMonitoringRuleFilter) *projectMonitoringRuleActionProps {
	p.search = search
	return p
}

// setEvents updates projectMonitoringRuleActionProps's events
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setEvents(events int) *projectMonitoringRuleActionProps {
	p.events = events
	return p
}

// setFiringID updates projectMonitoringRuleActionProps's firingID
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setFiringID(firingID uint64) *projectMonitoringRuleActionProps {
	p.firingID = firingID
	return p
}

// setRiskScenarioID updates projectMonitoringRuleActionProps's riskScenarioID
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setRiskScenarioID(riskScenarioID uint64) *projectMonitoringRuleActionProps {
	p.riskScenarioID = riskScenarioID
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setDiff(diff []*revisions.Change) *projectMonitoringRuleActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setOld(v any) *projectMonitoringRuleActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectMonitoringRuleActionProps) setBefore(v any) *projectMonitoringRuleActionProps {
	p.before = v
	return p
}

// Serialize converts projectMonitoringRuleActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectMonitoringRuleActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectMonitoringRule != nil {
		m.Set("projectMonitoringRule.name", p.projectMonitoringRule.Name, true)
		m.Set("projectMonitoringRule.ID", p.projectMonitoringRule.ID, true)
	}
	if p.new != nil {
		m.Set("new.name", p.new.Name, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.name", p.update.Name, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.search != nil {
	}
	m.Set("events", p.events, true)
	m.Set("firingID", p.firingID, true)
	m.Set("riskScenarioID", p.riskScenarioID, true)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectMonitoringRuleActionProps) Format(in string, err error) string {
	var (
		pairs = []string{"{{err}}"}
		// first non-empty string
		fns = func(ii ...interface{}) string {
			for _, i := range ii {
				if s := fmt.Sprintf("%v", i); len(s) > 0 {
					return s
				}
			}

			return ""
		}
	)

	if err != nil {
		pairs = append(pairs, err.Error())
	} else {
		pairs = append(pairs, "nil")
	}

	if p.projectMonitoringRule == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectMonitoringRule}}", "project monitoring rule")
		pairs = append(pairs, "{{projectMonitoringRule.name}}", "project monitoring rule")
		pairs = append(pairs, "{{projectMonitoringRule.ID}}", "project monitoring rule")
	} else {
		// replacement for "{{projectMonitoringRule}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectMonitoringRule}}",
			actionlog.Subject(
				"project monitoring rule",
				p.projectMonitoringRule.ID,
				p.projectMonitoringRule.Name,
			),
		)
		pairs = append(pairs, "{{projectMonitoringRule.name}}", fns(p.projectMonitoringRule.Name))
		pairs = append(pairs, "{{projectMonitoringRule.ID}}", fns(p.projectMonitoringRule.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.name}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Name,
			),
		)
		pairs = append(pairs, "{{new.name}}", fns(p.new.Name))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.name}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Name,
			),
		)
		pairs = append(pairs, "{{update.name}}", fns(p.update.Name))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.search == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{search}}", "search")
	} else {
		// replacement for "{{search}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{search}}",
			actionlog.Subject(
				"search",
			),
		)
	}
	pairs = append(pairs, "{{events}}", fns(p.events))
	pairs = append(pairs, "{{firingID}}", fns(p.firingID))
	pairs = append(pairs, "{{riskScenarioID}}", fns(p.riskScenarioID))
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *projectMonitoringRuleAction) String() string {
	var props = &projectMonitoringRuleActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectMonitoringRuleAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectMonitoringRule != nil {
		if r, ok := any(e.props.projectMonitoringRule).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectMonitoringRule).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectMonitoringRule).(actionlog.RevisionResourcer); ok {
			resourceRevisionID = r.RevisionRef()
		} else {
			resourceRevisionID = resourceProjectID
		}
	}
	var (
		actionID uint64
		beganAt  time.Time
	)
	if e.props != nil {
		actionID, beganAt = e.props.actionID, e.props.beganAt
	}
	return &actionlog.Action{
		ID:                 actionID,
		Timestamp:          beganAt,
		Resource:           resource,
		Event:              e.resource + "." + e.action,
		ResourceProjectID:  resourceProjectID,
		ResourceRevisionID: resourceRevisionID,
		Action:             e.action,
		Severity:           e.severity,
		Description:        e.String(),
		Meta:               e.props.Serialize(),
		Delta:              actionlog.Delta(e.props.diff),
		OldState:           actionlog.OldState(e.props.old),
	}
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action constructors

// ProjectMonitoringRuleActionSearch returns "system:project-monitoring-rule.search" action
//
// This function is auto-generated.
func ProjectMonitoringRuleActionSearch(props ...*projectMonitoringRuleActionProps) *projectMonitoringRuleAction {
	a := &projectMonitoringRuleAction{
		timestamp: time.Now(),
		resource:  "system:project-monitoring-rule",
		action:    "search",
		log:       "searched for monitoring rules",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectMonitoringRuleActionLookup returns "system:project-monitoring-rule.lookup" action
//
// This function is auto-generated.
func ProjectMonitoringRuleActionLookup(props ...*projectMonitoringRuleActionProps) *projectMonitoringRuleAction {
	a := &projectMonitoringRuleAction{
		timestamp: time.Now(),
		resource:  "system:project-monitoring-rule",
		action:    "lookup",
		log:       "looked-up for a {{projectMonitoringRule}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectMonitoringRuleActionCreate returns "system:project-monitoring-rule.create" action
//
// This function is auto-generated.
func ProjectMonitoringRuleActionCreate(props ...*projectMonitoringRuleActionProps) *projectMonitoringRuleAction {
	a := &projectMonitoringRuleAction{
		timestamp: time.Now(),
		resource:  "system:project-monitoring-rule",
		action:    "create",
		log:       "created {{projectMonitoringRule}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectMonitoringRuleActionUpdate returns "system:project-monitoring-rule.update" action
//
// This function is auto-generated.
func ProjectMonitoringRuleActionUpdate(props ...*projectMonitoringRuleActionProps) *projectMonitoringRuleAction {
	a := &projectMonitoringRuleAction{
		timestamp: time.Now(),
		resource:  "system:project-monitoring-rule",
		action:    "update",
		log:       "updated {{projectMonitoringRule}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectMonitoringRuleActionDelete returns "system:project-monitoring-rule.delete" action
//
// This function is auto-generated.
func ProjectMonitoringRuleActionDelete(props ...*projectMonitoringRuleActionProps) *projectMonitoringRuleAction {
	a := &projectMonitoringRuleAction{
		timestamp: time.Now(),
		resource:  "system:project-monitoring-rule",
		action:    "delete",
		log:       "deleted {{projectMonitoringRule}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectMonitoringRuleActionFire returns "system:project-monitoring-rule.fire" action
//
// This function is auto-generated.
func ProjectMonitoringRuleActionFire(props ...*projectMonitoringRuleActionProps) *projectMonitoringRuleAction {
	a := &projectMonitoringRuleAction{
		timestamp: time.Now(),
		resource:  "system:project-monitoring-rule",
		action:    "fire",
		log:       "{{projectMonitoringRule}} fired on {{events}} matching events",
		severity:  actionlog.Warning,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Error constructors

// ProjectMonitoringRuleErrGeneric returns "system:project-monitoring-rule.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrGeneric(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectMonitoringRuleLogMetaKey{}, "{{err}}"),
		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrNotFound returns "system:project-monitoring-rule.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrNotFound(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("monitoring rule not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrFiringNotFound returns "system:project-monitoring-rule.firingNotFound" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrFiringNotFound(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("monitoring rule firing not found", nil),

		errors.Meta("type", "firingNotFound"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.firingNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrInvalidID returns "system:project-monitoring-rule.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrInvalidID(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrMissingProject returns "system:project-monitoring-rule.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrMissingProject(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrInvalidValue returns "system:project-monitoring-rule.invalidValue" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrInvalidValue(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a monitoring rule's state, pattern or period is not one of the allowed values", nil),

		errors.Meta("type", "invalidValue"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.invalidValue"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrMissingRiskScenario returns "system:project-monitoring-rule.missingRiskScenario" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrMissingRiskScenario(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an active monitoring rule needs a risk scenario", nil),

		errors.Meta("type", "missingRiskScenario"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.missingRiskScenario"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrMissingPeriod returns "system:project-monitoring-rule.missingPeriod" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrMissingPeriod(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this pattern needs a period of at least 1", nil),

		errors.Meta("type", "missingPeriod"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.missingPeriod"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrInvalidCount returns "system:project-monitoring-rule.invalidCount" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrInvalidCount(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an event count needs at least 2 occurrences", nil),

		errors.Meta("type", "invalidCount"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.invalidCount"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrWindowTooLong returns "system:project-monitoring-rule.windowTooLong" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrWindowTooLong(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a period can be at most one year", nil),

		errors.Meta("type", "windowTooLong"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.windowTooLong"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrCountTooHigh returns "system:project-monitoring-rule.countTooHigh" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrCountTooHigh(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an event count can wait for at most 1000 occurrences", nil),

		errors.Meta("type", "countTooHigh"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.countTooHigh"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrInvalidSteps returns "system:project-monitoring-rule.invalidSteps" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrInvalidSteps(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this pattern needs a different number of events", nil),

		errors.Meta("type", "invalidSteps"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.invalidSteps"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrUnknownEvent returns "system:project-monitoring-rule.unknownEvent" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrUnknownEvent(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a step names an event a monitoring rule cannot watch", nil),

		errors.Meta("type", "unknownEvent"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.unknownEvent"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrTargetNotInProject returns "system:project-monitoring-rule.targetNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrTargetNotInProject(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a step's target must be one of this project's own resources", nil),

		errors.Meta("type", "targetNotInProject"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.targetNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrInvalidStepCondition returns "system:project-monitoring-rule.invalidStepCondition" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrInvalidStepCondition(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a field or record ID narrows only a record event on a chosen module", nil),

		errors.Meta("type", "invalidStepCondition"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.invalidStepCondition"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrOwnerNotMember returns "system:project-monitoring-rule.ownerNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrOwnerNotMember(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("owner must be a member of this project", nil),

		errors.Meta("type", "ownerNotMember"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.ownerNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrRiskScenarioNotInProject returns "system:project-monitoring-rule.riskScenarioNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrRiskScenarioNotInProject(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the risk scenario must be one of this project's own", nil),

		errors.Meta("type", "riskScenarioNotInProject"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.riskScenarioNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrInvalidAction returns "system:project-monitoring-rule.invalidAction" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrInvalidAction(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an action must file a known request type, with a priority and fields that type allows", nil),

		errors.Meta("type", "invalidAction"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.invalidAction"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrTooManyActions returns "system:project-monitoring-rule.tooManyActions" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrTooManyActions(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a monitoring rule can file at most 20 requests", nil),

		errors.Meta("type", "tooManyActions"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.tooManyActions"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrActionMemberNotInProject returns "system:project-monitoring-rule.actionMemberNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrActionMemberNotInProject(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an action's assignee and the people it notifies must be members of this project", nil),

		errors.Meta("type", "actionMemberNotInProject"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.actionMemberNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrActionRoleNotInProject returns "system:project-monitoring-rule.actionRoleNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrActionRoleNotInProject(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an action can only notify the holders of a project role", nil),

		errors.Meta("type", "actionRoleNotInProject"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.actionRoleNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrStaleData returns "system:project-monitoring-rule.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrStaleData(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("monitoring rule was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrNotAllowedToCreate returns "system:project-monitoring-rule.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrNotAllowedToCreate(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a monitoring rule", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectMonitoringRuleLogMetaKey{}, "failed to create a monitoring rule; insufficient permissions"),
		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrNotAllowedToRead returns "system:project-monitoring-rule.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrNotAllowedToRead(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this monitoring rule", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectMonitoringRuleLogMetaKey{}, "failed to read {{projectMonitoringRule.name}}; insufficient permissions"),
		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrNotAllowedToSearch returns "system:project-monitoring-rule.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrNotAllowedToSearch(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list monitoring rules", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectMonitoringRuleLogMetaKey{}, "failed to search or list monitoring rules; insufficient permissions"),
		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrNotAllowedToUpdate returns "system:project-monitoring-rule.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrNotAllowedToUpdate(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this monitoring rule", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectMonitoringRuleLogMetaKey{}, "failed to update {{projectMonitoringRule.name}}; insufficient permissions"),
		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectMonitoringRuleErrNotAllowedToDelete returns "system:project-monitoring-rule.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectMonitoringRuleErrNotAllowedToDelete(mm ...*projectMonitoringRuleActionProps) *errors.Error {
	var p = &projectMonitoringRuleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this monitoring rule", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-monitoring-rule"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectMonitoringRuleLogMetaKey{}, "failed to delete {{projectMonitoringRule.name}}; insufficient permissions"),
		errors.Meta(projectMonitoringRulePropsMetaKey{}, p),
		errors.Meta(projectMonitoringRuleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-monitoring-rule.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// *********************************************************************************************************************
// *********************************************************************************************************************

// recordAction is a service helper function wraps function that can return error
//
// It will wrap unrecognized/internal errors with generic errors.
//
// This function is auto-generated.
func (svc projectMonitoringRule) recordAction(ctx context.Context, props *projectMonitoringRuleActionProps, actionFn func(...*projectMonitoringRuleActionProps) *projectMonitoringRuleAction, err error, diff ...any) error {
	if len(diff) == 2 && diff[0] != nil {
		if props.before != nil {
			diff[0] = props.before
		}
		props.setDiff(actionlog.DiffResourceState(diff[0], diff[1]))
		props.setOld(diff[0])
	}
	if svc.actionlog == nil || actionFn == nil {
		// action log disabled or no action fn passed, return error as-is
		return err
	} else if err == nil {
		// action completed w/o error, record it
		svc.actionlog.Record(ctx, actionFn(props).ToAction())
		return nil
	}

	a := actionFn(props).ToAction()

	// Extracting error information and recording it as action
	a.Error = err.Error()
	a.Severity = actionlog.Error
	// the action's own message describes it succeeding
	a.Description = "failed: " + a.Description

	switch c := err.(type) {
	case *errors.Error:
		m := c.Meta()

		a.Error = err.Error()
		if s, ok := m[projectMonitoringRuleSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectMonitoringRuleLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectMonitoringRulePropsMetaKey{}]; has {
			a.Meta = p.(*projectMonitoringRuleActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
