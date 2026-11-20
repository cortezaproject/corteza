package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/label_definition_actions.yaml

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
	labelDefinitionActionProps struct {
		labelDefinition *types.LabelDefinition
		new             *types.LabelDefinition
		update          *types.LabelDefinition
		search          *types.LabelDefinitionFilter
		diff            []*revisions.Change
		old             json.RawMessage
		before          any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	labelDefinitionAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *labelDefinitionActionProps
	}

	labelDefinitionLogMetaKey      struct{}
	labelDefinitionPropsMetaKey    struct{}
	labelDefinitionSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setLabelDefinition updates labelDefinitionActionProps's labelDefinition
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) setLabelDefinition(labelDefinition *types.LabelDefinition) *labelDefinitionActionProps {
	p.labelDefinition = labelDefinition
	return p
}

// setNew updates labelDefinitionActionProps's new
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) setNew(new *types.LabelDefinition) *labelDefinitionActionProps {
	p.new = new
	return p
}

// setUpdate updates labelDefinitionActionProps's update
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) setUpdate(update *types.LabelDefinition) *labelDefinitionActionProps {
	p.update = update
	return p
}

// setSearch updates labelDefinitionActionProps's search
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) setSearch(search *types.LabelDefinitionFilter) *labelDefinitionActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) setDiff(diff []*revisions.Change) *labelDefinitionActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) setOld(v any) *labelDefinitionActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *labelDefinitionActionProps) setBefore(v any) *labelDefinitionActionProps {
	p.before = v
	return p
}

// Serialize converts labelDefinitionActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p labelDefinitionActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.labelDefinition != nil {
		m.Set("labelDefinition.key", p.labelDefinition.Key, true)
		m.Set("labelDefinition.ID", p.labelDefinition.ID, true)
	}
	if p.new != nil {
		m.Set("new.key", p.new.Key, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.key", p.update.Key, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.search != nil {
		m.Set("search.labelDefinitionID", p.search.LabelDefinitionID, true)
		m.Set("search.projectID", p.search.ProjectID, true)
		m.Set("search.deleted", p.search.Deleted, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p labelDefinitionActionProps) Format(in string, err error) string {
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

	if p.labelDefinition == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{labelDefinition}}", "label definition")
		pairs = append(pairs, "{{labelDefinition.key}}", "label definition")
		pairs = append(pairs, "{{labelDefinition.ID}}", "label definition")
	} else {
		// replacement for "{{labelDefinition}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{labelDefinition}}",
			actionlog.Subject(
				"label definition",
				p.labelDefinition.ID,
				p.labelDefinition.Key,
			),
		)
		pairs = append(pairs, "{{labelDefinition.key}}", fns(p.labelDefinition.Key))
		pairs = append(pairs, "{{labelDefinition.ID}}", fns(p.labelDefinition.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.key}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Key,
			),
		)
		pairs = append(pairs, "{{new.key}}", fns(p.new.Key))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.key}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Key,
			),
		)
		pairs = append(pairs, "{{update.key}}", fns(p.update.Key))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.search == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{search}}", "search")
		pairs = append(pairs, "{{search.labelDefinitionID}}", "search")
		pairs = append(pairs, "{{search.projectID}}", "search")
		pairs = append(pairs, "{{search.deleted}}", "search")
	} else {
		// replacement for "{{search}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{search}}",
			actionlog.Subject(
				"search",
				p.search.LabelDefinitionID,
				p.search.ProjectID,
				p.search.Deleted,
			),
		)
		pairs = append(pairs, "{{search.labelDefinitionID}}", fns(p.search.LabelDefinitionID))
		pairs = append(pairs, "{{search.projectID}}", fns(p.search.ProjectID))
		pairs = append(pairs, "{{search.deleted}}", fns(p.search.Deleted))
	}
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *labelDefinitionAction) String() string {
	var props = &labelDefinitionActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *labelDefinitionAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.labelDefinition != nil {
		if r, ok := any(e.props.labelDefinition).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.labelDefinition).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.labelDefinition).(actionlog.RevisionResourcer); ok {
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

// LabelDefinitionActionSearch returns "system:label-definition.search" action
//
// This function is auto-generated.
func LabelDefinitionActionSearch(props ...*labelDefinitionActionProps) *labelDefinitionAction {
	a := &labelDefinitionAction{
		timestamp: time.Now(),
		resource:  "system:label-definition",
		action:    "search",
		log:       "searched for labels",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// LabelDefinitionActionLookup returns "system:label-definition.lookup" action
//
// This function is auto-generated.
func LabelDefinitionActionLookup(props ...*labelDefinitionActionProps) *labelDefinitionAction {
	a := &labelDefinitionAction{
		timestamp: time.Now(),
		resource:  "system:label-definition",
		action:    "lookup",
		log:       "looked-up for a {{labelDefinition}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// LabelDefinitionActionCreate returns "system:label-definition.create" action
//
// This function is auto-generated.
func LabelDefinitionActionCreate(props ...*labelDefinitionActionProps) *labelDefinitionAction {
	a := &labelDefinitionAction{
		timestamp: time.Now(),
		resource:  "system:label-definition",
		action:    "create",
		log:       "created {{labelDefinition}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// LabelDefinitionActionUpdate returns "system:label-definition.update" action
//
// This function is auto-generated.
func LabelDefinitionActionUpdate(props ...*labelDefinitionActionProps) *labelDefinitionAction {
	a := &labelDefinitionAction{
		timestamp: time.Now(),
		resource:  "system:label-definition",
		action:    "update",
		log:       "updated {{labelDefinition}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// LabelDefinitionActionDelete returns "system:label-definition.delete" action
//
// This function is auto-generated.
func LabelDefinitionActionDelete(props ...*labelDefinitionActionProps) *labelDefinitionAction {
	a := &labelDefinitionAction{
		timestamp: time.Now(),
		resource:  "system:label-definition",
		action:    "delete",
		log:       "deleted {{labelDefinition}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Error constructors

// LabelDefinitionErrGeneric returns "system:label-definition.generic" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrGeneric(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:label-definition"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(labelDefinitionLogMetaKey{}, "{{err}}"),
		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrNotFound returns "system:label-definition.notFound" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrNotFound(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("label not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrInvalidID returns "system:label-definition.invalidID" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrInvalidID(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrStaleData returns "system:label-definition.staleData" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrStaleData(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("label was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrNotAllowedToCreate returns "system:label-definition.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrNotAllowedToCreate(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a label", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:label-definition"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(labelDefinitionLogMetaKey{}, "failed to create a label; insufficient permissions"),
		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrNotAllowedToSearch returns "system:label-definition.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrNotAllowedToSearch(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list labels", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:label-definition"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(labelDefinitionLogMetaKey{}, "failed to search or list labels; insufficient permissions"),
		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrNotAllowedToRead returns "system:label-definition.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrNotAllowedToRead(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this label", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:label-definition"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(labelDefinitionLogMetaKey{}, "failed to read {{labelDefinition.key}}; insufficient permissions"),
		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrNotAllowedToUpdate returns "system:label-definition.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrNotAllowedToUpdate(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this label", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:label-definition"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(labelDefinitionLogMetaKey{}, "failed to update {{labelDefinition.key}}; insufficient permissions"),
		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrNotAllowedToDelete returns "system:label-definition.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrNotAllowedToDelete(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this label", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:label-definition"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(labelDefinitionLogMetaKey{}, "failed to delete {{labelDefinition.key}}; insufficient permissions"),
		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrMissingName returns "system:label-definition.missingName" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrMissingName(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("label name is required", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrInvalidKey returns "system:label-definition.invalidKey" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrInvalidKey(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid label key", nil),

		errors.Meta("type", "invalidKey"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.invalidKey"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrKeyTaken returns "system:label-definition.keyTaken" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrKeyTaken(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a label with this key already exists", nil),

		errors.Meta("type", "keyTaken"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.keyTaken"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrInvalidColor returns "system:label-definition.invalidColor" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrInvalidColor(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid label colour", nil),

		errors.Meta("type", "invalidColor"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.invalidColor"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// LabelDefinitionErrInvalidIcon returns "system:label-definition.invalidIcon" as *errors.Error
//
// This function is auto-generated.
func LabelDefinitionErrInvalidIcon(mm ...*labelDefinitionActionProps) *errors.Error {
	var p = &labelDefinitionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid label icon", nil),

		errors.Meta("type", "invalidIcon"),
		errors.Meta("resource", "system:label-definition"),

		errors.Meta(labelDefinitionPropsMetaKey{}, p),
		errors.Meta(labelDefinitionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "label-definition.errors.invalidIcon"),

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
func (svc labelDefinition) recordAction(ctx context.Context, props *labelDefinitionActionProps, actionFn func(...*labelDefinitionActionProps) *labelDefinitionAction, err error, diff ...any) error {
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
		if s, ok := m[labelDefinitionSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(labelDefinitionLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[labelDefinitionPropsMetaKey{}]; has {
			a.Meta = p.(*labelDefinitionActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
