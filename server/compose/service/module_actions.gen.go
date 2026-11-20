package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// compose/service/module_actions.yaml

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/revisions"
	"strings"
	"time"
)

type (
	moduleActionProps struct {
		module    *types.Module
		changed   *types.Module
		filter    *types.ModuleFilter
		namespace *types.Namespace
		diff      []*revisions.Change
		old       json.RawMessage
		before    any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	moduleAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *moduleActionProps
	}

	moduleLogMetaKey      struct{}
	modulePropsMetaKey    struct{}
	moduleSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setModule updates moduleActionProps's module
//
// This function is auto-generated.
func (p *moduleActionProps) setModule(module *types.Module) *moduleActionProps {
	p.module = module
	return p
}

// setChanged updates moduleActionProps's changed
//
// This function is auto-generated.
func (p *moduleActionProps) setChanged(changed *types.Module) *moduleActionProps {
	p.changed = changed
	return p
}

// setFilter updates moduleActionProps's filter
//
// This function is auto-generated.
func (p *moduleActionProps) setFilter(filter *types.ModuleFilter) *moduleActionProps {
	p.filter = filter
	return p
}

// setNamespace updates moduleActionProps's namespace
//
// This function is auto-generated.
func (p *moduleActionProps) setNamespace(namespace *types.Namespace) *moduleActionProps {
	p.namespace = namespace
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *moduleActionProps) setDiff(diff []*revisions.Change) *moduleActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *moduleActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *moduleActionProps) setOld(v any) *moduleActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *moduleActionProps) setBefore(v any) *moduleActionProps {
	p.before = v
	return p
}

// Serialize converts moduleActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p moduleActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.module != nil {
		m.Set("module.name", p.module.Name, true)
		m.Set("module.handle", p.module.Handle, true)
		m.Set("module.ID", p.module.ID, true)
		m.Set("module.namespaceID", p.module.NamespaceID, true)
	}
	if p.changed != nil {
		m.Set("changed.name", p.changed.Name, true)
		m.Set("changed.handle", p.changed.Handle, true)
		m.Set("changed.ID", p.changed.ID, true)
		m.Set("changed.namespaceID", p.changed.NamespaceID, true)
		m.Set("changed.meta", p.changed.Meta, true)
		m.Set("changed.fields", p.changed.Fields, true)
	}
	if p.filter != nil {
		m.Set("filter.query", p.filter.Query, true)
		m.Set("filter.name", p.filter.Name, true)
		m.Set("filter.handle", p.filter.Handle, true)
		m.Set("filter.name", p.filter.Name, true)
		m.Set("filter.namespaceID", p.filter.NamespaceID, true)
		m.Set("filter.sort", p.filter.Sort, true)
		m.Set("filter.limit", p.filter.Limit, true)
	}
	if p.namespace != nil {
		m.Set("namespace.name", p.namespace.Name, true)
		m.Set("namespace.slug", p.namespace.Slug, true)
		m.Set("namespace.ID", p.namespace.ID, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p moduleActionProps) Format(in string, err error) string {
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

	if p.module == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{module}}", "module")
		pairs = append(pairs, "{{module.name}}", "module")
		pairs = append(pairs, "{{module.handle}}", "module")
		pairs = append(pairs, "{{module.ID}}", "module")
		pairs = append(pairs, "{{module.namespaceID}}", "module")
	} else {
		// replacement for "{{module}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{module}}",
			actionlog.Subject(
				"module",
				p.module.ID,
				p.module.Name,
				p.module.Handle,
				p.module.NamespaceID,
			),
		)
		pairs = append(pairs, "{{module.name}}", fns(p.module.Name))
		pairs = append(pairs, "{{module.handle}}", fns(p.module.Handle))
		pairs = append(pairs, "{{module.ID}}", fns(p.module.ID))
		pairs = append(pairs, "{{module.namespaceID}}", fns(p.module.NamespaceID))
	}

	if p.changed == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{changed}}", "changed")
		pairs = append(pairs, "{{changed.name}}", "changed")
		pairs = append(pairs, "{{changed.handle}}", "changed")
		pairs = append(pairs, "{{changed.ID}}", "changed")
		pairs = append(pairs, "{{changed.namespaceID}}", "changed")
		pairs = append(pairs, "{{changed.meta}}", "changed")
		pairs = append(pairs, "{{changed.fields}}", "changed")
	} else {
		// replacement for "{{changed}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{changed}}",
			actionlog.Subject(
				"changed",
				p.changed.ID,
				p.changed.Name,
				p.changed.Handle,
				p.changed.NamespaceID,
				p.changed.Meta,
				p.changed.Fields,
			),
		)
		pairs = append(pairs, "{{changed.name}}", fns(p.changed.Name))
		pairs = append(pairs, "{{changed.handle}}", fns(p.changed.Handle))
		pairs = append(pairs, "{{changed.ID}}", fns(p.changed.ID))
		pairs = append(pairs, "{{changed.namespaceID}}", fns(p.changed.NamespaceID))
		pairs = append(pairs, "{{changed.meta}}", fns(p.changed.Meta))
		pairs = append(pairs, "{{changed.fields}}", fns(p.changed.Fields))
	}

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
		pairs = append(pairs, "{{filter.query}}", "filter")
		pairs = append(pairs, "{{filter.name}}", "filter")
		pairs = append(pairs, "{{filter.handle}}", "filter")
		pairs = append(pairs, "{{filter.name}}", "filter")
		pairs = append(pairs, "{{filter.namespaceID}}", "filter")
		pairs = append(pairs, "{{filter.sort}}", "filter")
		pairs = append(pairs, "{{filter.limit}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
				p.filter.Query,
				p.filter.Name,
				p.filter.Handle,
				p.filter.Name,
				p.filter.NamespaceID,
				p.filter.Sort,
				p.filter.Limit,
			),
		)
		pairs = append(pairs, "{{filter.query}}", fns(p.filter.Query))
		pairs = append(pairs, "{{filter.name}}", fns(p.filter.Name))
		pairs = append(pairs, "{{filter.handle}}", fns(p.filter.Handle))
		pairs = append(pairs, "{{filter.name}}", fns(p.filter.Name))
		pairs = append(pairs, "{{filter.namespaceID}}", fns(p.filter.NamespaceID))
		pairs = append(pairs, "{{filter.sort}}", fns(p.filter.Sort))
		pairs = append(pairs, "{{filter.limit}}", fns(p.filter.Limit))
	}

	if p.namespace == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{namespace}}", "namespace")
		pairs = append(pairs, "{{namespace.name}}", "namespace")
		pairs = append(pairs, "{{namespace.slug}}", "namespace")
		pairs = append(pairs, "{{namespace.ID}}", "namespace")
	} else {
		// replacement for "{{namespace}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{namespace}}",
			actionlog.Subject(
				"namespace",
				p.namespace.ID,
				p.namespace.Name,
				p.namespace.Slug,
			),
		)
		pairs = append(pairs, "{{namespace.name}}", fns(p.namespace.Name))
		pairs = append(pairs, "{{namespace.slug}}", fns(p.namespace.Slug))
		pairs = append(pairs, "{{namespace.ID}}", fns(p.namespace.ID))
	}
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *moduleAction) String() string {
	var props = &moduleActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *moduleAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.module != nil {
		if r, ok := any(e.props.module).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.module).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.module).(actionlog.RevisionResourcer); ok {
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

// ModuleActionSearch returns "compose:module.search" action
//
// This function is auto-generated.
func ModuleActionSearch(props ...*moduleActionProps) *moduleAction {
	a := &moduleAction{
		timestamp: time.Now(),
		resource:  "compose:module",
		action:    "search",
		log:       "searched for modules",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ModuleActionLookup returns "compose:module.lookup" action
//
// This function is auto-generated.
func ModuleActionLookup(props ...*moduleActionProps) *moduleAction {
	a := &moduleAction{
		timestamp: time.Now(),
		resource:  "compose:module",
		action:    "lookup",
		log:       "looked-up for a {{module}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ModuleActionCreate returns "compose:module.create" action
//
// This function is auto-generated.
func ModuleActionCreate(props ...*moduleActionProps) *moduleAction {
	a := &moduleAction{
		timestamp: time.Now(),
		resource:  "compose:module",
		action:    "create",
		log:       "created {{module}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ModuleActionUpdate returns "compose:module.update" action
//
// This function is auto-generated.
func ModuleActionUpdate(props ...*moduleActionProps) *moduleAction {
	a := &moduleAction{
		timestamp: time.Now(),
		resource:  "compose:module",
		action:    "update",
		log:       "updated {{module}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ModuleActionDelete returns "compose:module.delete" action
//
// This function is auto-generated.
func ModuleActionDelete(props ...*moduleActionProps) *moduleAction {
	a := &moduleAction{
		timestamp: time.Now(),
		resource:  "compose:module",
		action:    "delete",
		log:       "deleted {{module}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ModuleActionUndelete returns "compose:module.undelete" action
//
// This function is auto-generated.
func ModuleActionUndelete(props ...*moduleActionProps) *moduleAction {
	a := &moduleAction{
		timestamp: time.Now(),
		resource:  "compose:module",
		action:    "undelete",
		log:       "undeleted {{module}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ModuleActionReloadDALModels returns "compose:module.reloadDALModels" action
//
// This function is auto-generated.
func ModuleActionReloadDALModels(props ...*moduleActionProps) *moduleAction {
	a := &moduleAction{
		timestamp: time.Now(),
		resource:  "compose:module",
		action:    "reloadDALModels",
		log:       "reloaded DAL models",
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

// ModuleErrGeneric returns "compose:module.generic" as *errors.Error
//
// This function is auto-generated.
func ModuleErrGeneric(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "{{err}}"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotFound returns "compose:module.notFound" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotFound(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("module does not exist", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNamespaceNotFound returns "compose:module.namespaceNotFound" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNamespaceNotFound(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("namespace does not exist", nil),

		errors.Meta("type", "namespaceNotFound"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.namespaceNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrInvalidID returns "compose:module.invalidID" as *errors.Error
//
// This function is auto-generated.
func ModuleErrInvalidID(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrInvalidHandle returns "compose:module.invalidHandle" as *errors.Error
//
// This function is auto-generated.
func ModuleErrInvalidHandle(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid handle", nil),

		errors.Meta("type", "invalidHandle"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.invalidHandle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrHandleNotUnique returns "compose:module.handleNotUnique" as *errors.Error
//
// This function is auto-generated.
func ModuleErrHandleNotUnique(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("handle not unique", nil),

		errors.Meta("type", "handleNotUnique"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "used duplicate handle ({{module.handle}}) for module"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.handleNotUnique"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNameNotUnique returns "compose:module.nameNotUnique" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNameNotUnique(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("name not unique", nil),

		errors.Meta("type", "nameNotUnique"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "used duplicate name ({{module.name}}) for module"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.nameNotUnique"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrFieldNameReserved returns "compose:module.fieldNameReserved" as *errors.Error
//
// This function is auto-generated.
func ModuleErrFieldNameReserved(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("field name is reserved for system fields", nil),

		errors.Meta("type", "fieldNameReserved"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.fieldNameReserved"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrFieldNameInvalid returns "compose:module.fieldNameInvalid" as *errors.Error
//
// This function is auto-generated.
func ModuleErrFieldNameInvalid(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("field name can not hold a dash or a dot", nil),

		errors.Meta("type", "fieldNameInvalid"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.fieldNameInvalid"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrFieldKindUnknown returns "compose:module.fieldKindUnknown" as *errors.Error
//
// This function is auto-generated.
func ModuleErrFieldKindUnknown(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("field kind is not one the platform has", nil),

		errors.Meta("type", "fieldKindUnknown"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.fieldKindUnknown"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrDefaultSchemaAlteration returns "compose:module.defaultSchemaAlteration" as *errors.Error
//
// This function is auto-generated.
func ModuleErrDefaultSchemaAlteration(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("field storage would need the shared record table altered", nil),

		errors.Meta("type", "defaultSchemaAlteration"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.defaultSchemaAlteration"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrFieldLocked returns "compose:module.fieldLocked" as *errors.Error
//
// This function is auto-generated.
func ModuleErrFieldLocked(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("field name, kind and linked module can not be changed once the module has records", nil),

		errors.Meta("type", "fieldLocked"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.fieldLocked"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrHandleLocked returns "compose:module.handleLocked" as *errors.Error
//
// This function is auto-generated.
func ModuleErrHandleLocked(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("module handle can not be changed on a draft once the live module has records", nil),

		errors.Meta("type", "handleLocked"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.handleLocked"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrOptionValuesUnmoved returns "compose:module.optionValuesUnmoved" as *errors.Error
//
// This function is auto-generated.
func ModuleErrOptionValuesUnmoved(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("records hold a removed option; say where their values go: another option, or cleared", nil),

		errors.Meta("type", "optionValuesUnmoved"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.optionValuesUnmoved"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrOptionMoveInvalid returns "compose:module.optionMoveInvalid" as *errors.Error
//
// This function is auto-generated.
func ModuleErrOptionMoveInvalid(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a removed option's values can only move to an option the field keeps", nil),

		errors.Meta("type", "optionMoveInvalid"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.optionMoveInvalid"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrConsequencesUnconfirmed returns "compose:module.consequencesUnconfirmed" as *errors.Error
//
// This function is auto-generated.
func ModuleErrConsequencesUnconfirmed(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("saving or deleting the module would lose data or break what uses it; confirm the consequences to go ahead", nil),

		errors.Meta("type", "consequencesUnconfirmed"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.consequencesUnconfirmed"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrStaleData returns "compose:module.staleData" as *errors.Error
//
// This function is auto-generated.
func ModuleErrStaleData(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("module was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrInvalidNamespaceID returns "compose:module.invalidNamespaceID" as *errors.Error
//
// This function is auto-generated.
func ModuleErrInvalidNamespaceID(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid or missing namespace ID", nil),

		errors.Meta("type", "invalidNamespaceID"),
		errors.Meta("resource", "compose:module"),

		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.invalidNamespaceID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToRead returns "compose:module.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToRead(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this module", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not read {{module}}; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToSearch returns "compose:module.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToSearch(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list modules", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not search or list modules; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToReadNamespace returns "compose:module.notAllowedToReadNamespace" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToReadNamespace(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this namespace", nil),

		errors.Meta("type", "notAllowedToReadNamespace"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not read namespace {{namespace}}; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToReadNamespace"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToListModules returns "compose:module.notAllowedToListModules" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToListModules(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to list modules", nil),

		errors.Meta("type", "notAllowedToListModules"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not list modules; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToListModules"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToCreate returns "compose:module.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToCreate(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create modules", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not create modules; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToUpdate returns "compose:module.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToUpdate(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this module", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not update {{module}}; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToDelete returns "compose:module.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToDelete(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this module", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not delete {{module}}; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrNotAllowedToUndelete returns "compose:module.notAllowedToUndelete" as *errors.Error
//
// This function is auto-generated.
func ModuleErrNotAllowedToUndelete(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to undelete this module", nil),

		errors.Meta("type", "notAllowedToUndelete"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "could not undelete {{module}}; insufficient permissions"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.notAllowedToUndelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ModuleErrDedupConfigurationInvalidMissingConstraint returns "compose:module.dedupConfigurationInvalidMissingConstraint" as *errors.Error
//
// This function is auto-generated.
func ModuleErrDedupConfigurationInvalidMissingConstraint(mm ...*moduleActionProps) *errors.Error {
	var p = &moduleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid deduplication configuration - constraint not defined", nil),

		errors.Meta("type", "dedupConfigurationInvalidMissingConstraint"),
		errors.Meta("resource", "compose:module"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(moduleLogMetaKey{}, "missing constraint on deduplication configuration for module"),
		errors.Meta(modulePropsMetaKey{}, p),
		errors.Meta(moduleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "compose"),
		errors.Meta(locale.ErrorMetaKey{}, "module.errors.dedupConfigurationInvalidMissingConstraint"),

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
func (svc module) recordAction(ctx context.Context, props *moduleActionProps, actionFn func(...*moduleActionProps) *moduleAction, err error, diff ...any) error {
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
		if s, ok := m[moduleSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(moduleLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[modulePropsMetaKey{}]; has {
			a.Meta = p.(*moduleActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
