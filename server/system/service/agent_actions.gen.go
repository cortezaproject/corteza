package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/agent_actions.yaml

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
	agentActionProps struct {
		agent          *types.Agent
		new            *types.Agent
		update         *types.Agent
		filter         *types.AgentFilter
		revision       int
		providerID     uint64
		model          string
		conversationID uint64
		runTraceID     string
		toolCalls      int
		status         string
		tool           string
		risk           string
		reason         string
		source         string
		diff           []*revisions.Change
		old            json.RawMessage
		before         any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	agentAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *agentActionProps
	}

	agentLogMetaKey      struct{}
	agentPropsMetaKey    struct{}
	agentSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setAgent updates agentActionProps's agent
//
// This function is auto-generated.
func (p *agentActionProps) setAgent(agent *types.Agent) *agentActionProps {
	p.agent = agent
	return p
}

// setNew updates agentActionProps's new
//
// This function is auto-generated.
func (p *agentActionProps) setNew(new *types.Agent) *agentActionProps {
	p.new = new
	return p
}

// setUpdate updates agentActionProps's update
//
// This function is auto-generated.
func (p *agentActionProps) setUpdate(update *types.Agent) *agentActionProps {
	p.update = update
	return p
}

// setFilter updates agentActionProps's filter
//
// This function is auto-generated.
func (p *agentActionProps) setFilter(filter *types.AgentFilter) *agentActionProps {
	p.filter = filter
	return p
}

// setRevision updates agentActionProps's revision
//
// This function is auto-generated.
func (p *agentActionProps) setRevision(revision int) *agentActionProps {
	p.revision = revision
	return p
}

// setProviderID updates agentActionProps's providerID
//
// This function is auto-generated.
func (p *agentActionProps) setProviderID(providerID uint64) *agentActionProps {
	p.providerID = providerID
	return p
}

// setModel updates agentActionProps's model
//
// This function is auto-generated.
func (p *agentActionProps) setModel(model string) *agentActionProps {
	p.model = model
	return p
}

// setConversationID updates agentActionProps's conversationID
//
// This function is auto-generated.
func (p *agentActionProps) setConversationID(conversationID uint64) *agentActionProps {
	p.conversationID = conversationID
	return p
}

// setRunTraceID updates agentActionProps's runTraceID
//
// This function is auto-generated.
func (p *agentActionProps) setRunTraceID(runTraceID string) *agentActionProps {
	p.runTraceID = runTraceID
	return p
}

// setToolCalls updates agentActionProps's toolCalls
//
// This function is auto-generated.
func (p *agentActionProps) setToolCalls(toolCalls int) *agentActionProps {
	p.toolCalls = toolCalls
	return p
}

// setStatus updates agentActionProps's status
//
// This function is auto-generated.
func (p *agentActionProps) setStatus(status string) *agentActionProps {
	p.status = status
	return p
}

// setTool updates agentActionProps's tool
//
// This function is auto-generated.
func (p *agentActionProps) setTool(tool string) *agentActionProps {
	p.tool = tool
	return p
}

// setRisk updates agentActionProps's risk
//
// This function is auto-generated.
func (p *agentActionProps) setRisk(risk string) *agentActionProps {
	p.risk = risk
	return p
}

// setReason updates agentActionProps's reason
//
// This function is auto-generated.
func (p *agentActionProps) setReason(reason string) *agentActionProps {
	p.reason = reason
	return p
}

// setSource updates agentActionProps's source
//
// This function is auto-generated.
func (p *agentActionProps) setSource(source string) *agentActionProps {
	p.source = source
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *agentActionProps) setDiff(diff []*revisions.Change) *agentActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *agentActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *agentActionProps) setOld(v any) *agentActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *agentActionProps) setBefore(v any) *agentActionProps {
	p.before = v
	return p
}

// Serialize converts agentActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p agentActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.agent != nil {
		m.Set("agent.handle", p.agent.Handle, true)
		m.Set("agent.ID", p.agent.ID, true)
	}
	if p.new != nil {
		m.Set("new.handle", p.new.Handle, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.handle", p.update.Handle, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.filter != nil {
	}
	m.Set("revision", p.revision, true)
	m.Set("providerID", p.providerID, true)
	m.Set("model", p.model, true)
	m.Set("conversationID", p.conversationID, true)
	m.Set("runTraceID", p.runTraceID, true)
	m.Set("toolCalls", p.toolCalls, true)
	m.Set("status", p.status, true)
	m.Set("tool", p.tool, true)
	m.Set("risk", p.risk, true)
	m.Set("reason", p.reason, true)
	m.Set("source", p.source, true)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p agentActionProps) Format(in string, err error) string {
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

	if p.agent == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{agent}}", "agent")
		pairs = append(pairs, "{{agent.handle}}", "agent")
		pairs = append(pairs, "{{agent.ID}}", "agent")
	} else {
		// replacement for "{{agent}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{agent}}",
			actionlog.Subject(
				"agent",
				p.agent.ID,
				p.agent.Handle,
			),
		)
		pairs = append(pairs, "{{agent.handle}}", fns(p.agent.Handle))
		pairs = append(pairs, "{{agent.ID}}", fns(p.agent.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.handle}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Handle,
			),
		)
		pairs = append(pairs, "{{new.handle}}", fns(p.new.Handle))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.handle}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Handle,
			),
		)
		pairs = append(pairs, "{{update.handle}}", fns(p.update.Handle))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
			),
		)
	}
	pairs = append(pairs, "{{revision}}", fns(p.revision))
	pairs = append(pairs, "{{providerID}}", fns(p.providerID))
	pairs = append(pairs, "{{model}}", fns(p.model))
	pairs = append(pairs, "{{conversationID}}", fns(p.conversationID))
	pairs = append(pairs, "{{runTraceID}}", fns(p.runTraceID))
	pairs = append(pairs, "{{toolCalls}}", fns(p.toolCalls))
	pairs = append(pairs, "{{status}}", fns(p.status))
	pairs = append(pairs, "{{tool}}", fns(p.tool))
	pairs = append(pairs, "{{risk}}", fns(p.risk))
	pairs = append(pairs, "{{reason}}", fns(p.reason))
	pairs = append(pairs, "{{source}}", fns(p.source))
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *agentAction) String() string {
	var props = &agentActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *agentAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.agent != nil {
		if r, ok := any(e.props.agent).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.agent).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.agent).(actionlog.RevisionResourcer); ok {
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

// AgentActionSearch returns "system:agent.search" action
//
// This function is auto-generated.
func AgentActionSearch(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "search",
		log:       "searched for agents",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionLookup returns "system:agent.lookup" action
//
// This function is auto-generated.
func AgentActionLookup(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "lookup",
		log:       "looked-up for a {{agent}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionCreate returns "system:agent.create" action
//
// This function is auto-generated.
func AgentActionCreate(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "create",
		log:       "created {{agent}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionUpdate returns "system:agent.update" action
//
// This function is auto-generated.
func AgentActionUpdate(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "update",
		log:       "updated {{agent}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionDelete returns "system:agent.delete" action
//
// This function is auto-generated.
func AgentActionDelete(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "delete",
		log:       "deleted {{agent}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionUndelete returns "system:agent.undelete" action
//
// This function is auto-generated.
func AgentActionUndelete(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "undelete",
		log:       "undeleted {{agent}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionRun returns "system:agent.run" action
//
// This function is auto-generated.
func AgentActionRun(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "run",
		log:       "ran {{agent}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionToolCall returns "system:agent.toolCall" action
//
// This function is auto-generated.
func AgentActionToolCall(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "toolCall",
		log:       "{{agent}} called {{tool}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionToolRefused returns "system:agent.toolRefused" action
//
// This function is auto-generated.
func AgentActionToolRefused(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "toolRefused",
		log:       "refused {{tool}} to {{agent}}",
		severity:  actionlog.Warning,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionToolHeld returns "system:agent.toolHeld" action
//
// This function is auto-generated.
func AgentActionToolHeld(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "toolHeld",
		log:       "held {{tool}} of {{agent}} for approval",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AgentActionGuardBlocked returns "system:agent.guardBlocked" action
//
// This function is auto-generated.
func AgentActionGuardBlocked(props ...*agentActionProps) *agentAction {
	a := &agentAction{
		timestamp: time.Now(),
		resource:  "system:agent",
		action:    "guardBlocked",
		log:       "blocked the {{source}} of {{agent}}",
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

// AgentErrGeneric returns "system:agent.generic" as *errors.Error
//
// This function is auto-generated.
func AgentErrGeneric(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "{{err}}"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotFound returns "system:agent.notFound" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotFound(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("agent not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:agent"),

		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrInvalidID returns "system:agent.invalidID" as *errors.Error
//
// This function is auto-generated.
func AgentErrInvalidID(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:agent"),

		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrStaleData returns "system:agent.staleData" as *errors.Error
//
// This function is auto-generated.
func AgentErrStaleData(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("agent was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:agent"),

		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotAllowedToCreate returns "system:agent.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotAllowedToCreate(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create an agent", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "failed to create an agent; insufficient permissions"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotAllowedToRead returns "system:agent.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotAllowedToRead(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this agent", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "failed to read {{agent.handle}}; insufficient permissions"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotAllowedToSearch returns "system:agent.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotAllowedToSearch(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list agents", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "failed to search or list agents; insufficient permissions"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotAllowedToUpdate returns "system:agent.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotAllowedToUpdate(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this agent", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "failed to update {{agent.handle}}; insufficient permissions"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotAllowedToDelete returns "system:agent.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotAllowedToDelete(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this agent", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "failed to delete {{agent.handle}}; insufficient permissions"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotAllowedToChangeRunAsAgent returns "system:agent.notAllowedToChangeRunAsAgent" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotAllowedToChangeRunAsAgent(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change an agent a chatbot, workflow or TAQ runs as another user", nil),

		errors.Meta("type", "notAllowedToChangeRunAsAgent"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "failed to update {{agent.handle}}; a chatbot, workflow or TAQ runs it as a user the caller may not impersonate"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notAllowedToChangeRunAsAgent"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrNotAllowedToTakeRunAsHandle returns "system:agent.notAllowedToTakeRunAsHandle" as *errors.Error
//
// This function is auto-generated.
func AgentErrNotAllowedToTakeRunAsHandle(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to give an agent a handle a workflow or TAQ runs as another user", nil),

		errors.Meta("type", "notAllowedToTakeRunAsHandle"),
		errors.Meta("resource", "system:agent"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(agentLogMetaKey{}, "failed to save {{agent.handle}}; a workflow or TAQ runs the agent with this handle as a user the caller may not impersonate"),
		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.notAllowedToTakeRunAsHandle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrInvalidHandle returns "system:agent.invalidHandle" as *errors.Error
//
// This function is auto-generated.
func AgentErrInvalidHandle(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid handle", nil),

		errors.Meta("type", "invalidHandle"),
		errors.Meta("resource", "system:agent"),

		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.invalidHandle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrMissingName returns "system:agent.missingName" as *errors.Error
//
// This function is auto-generated.
func AgentErrMissingName(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("missing name", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:agent"),

		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AgentErrProviderNotPermittedInProject returns "system:agent.providerNotPermittedInProject" as *errors.Error
//
// This function is auto-generated.
func AgentErrProviderNotPermittedInProject(mm ...*agentActionProps) *errors.Error {
	var p = &agentActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the project does not permit that LLM provider; tick it in Setup › AI Providers first", nil),

		errors.Meta("type", "providerNotPermittedInProject"),
		errors.Meta("resource", "system:agent"),

		errors.Meta(agentPropsMetaKey{}, p),
		errors.Meta(agentSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "agent.errors.providerNotPermittedInProject"),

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
func (svc agent) recordAction(ctx context.Context, props *agentActionProps, actionFn func(...*agentActionProps) *agentAction, err error, diff ...any) error {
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
		if s, ok := m[agentSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(agentLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[agentPropsMetaKey{}]; has {
			a.Meta = p.(*agentActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
