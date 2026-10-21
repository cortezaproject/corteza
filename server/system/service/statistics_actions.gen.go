package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/statistics_actions.yaml

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/revisions"
	"strings"
	"time"
)

type (
	statisticsActionProps struct {
		diff   []*revisions.Change
		old    json.RawMessage
		before any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	statisticsAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *statisticsActionProps
	}

	statisticsLogMetaKey      struct{}
	statisticsPropsMetaKey    struct{}
	statisticsSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *statisticsActionProps) setDiff(diff []*revisions.Change) *statisticsActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *statisticsActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *statisticsActionProps) setOld(v any) *statisticsActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *statisticsActionProps) setBefore(v any) *statisticsActionProps {
	p.before = v
	return p
}

// Serialize converts statisticsActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p statisticsActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p statisticsActionProps) Format(in string, err error) string {
	var (
		pairs = []string{"{{err}}"}
	)

	if err != nil {
		pairs = append(pairs, err.Error())
	} else {
		pairs = append(pairs, "nil")
	}
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *statisticsAction) String() string {
	var props = &statisticsActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *statisticsAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64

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

// StatisticsActionServe returns "system:statistics.serve" action
//
// This function is auto-generated.
func StatisticsActionServe(props ...*statisticsActionProps) *statisticsAction {
	a := &statisticsAction{
		timestamp: time.Now(),
		resource:  "system:statistics",
		action:    "serve",
		log:       "metrics served",
		severity:  actionlog.Debug,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Error constructors

// StatisticsErrGeneric returns "system:statistics.generic" as *errors.Error
//
// This function is auto-generated.
func StatisticsErrGeneric(mm ...*statisticsActionProps) *errors.Error {
	var p = &statisticsActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:statistics"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(statisticsLogMetaKey{}, "{{err}}"),
		errors.Meta(statisticsPropsMetaKey{}, p),
		errors.Meta(statisticsSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "statistics.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// StatisticsErrNotAllowedToReadStatistics returns "system:statistics.notAllowedToReadStatistics" as *errors.Error
//
// This function is auto-generated.
func StatisticsErrNotAllowedToReadStatistics(mm ...*statisticsActionProps) *errors.Error {
	var p = &statisticsActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read statistics", nil),

		errors.Meta("type", "notAllowedToReadStatistics"),
		errors.Meta("resource", "system:statistics"),

		errors.Meta(statisticsPropsMetaKey{}, p),
		errors.Meta(statisticsSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "statistics.errors.notAllowedToReadStatistics"),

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
func (svc statistics) recordAction(ctx context.Context, props *statisticsActionProps, actionFn func(...*statisticsActionProps) *statisticsAction, err error, diff ...any) error {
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
		if s, ok := m[statisticsSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(statisticsLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[statisticsPropsMetaKey{}]; has {
			a.Meta = p.(*statisticsActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
