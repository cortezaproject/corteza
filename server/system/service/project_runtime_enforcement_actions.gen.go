package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_runtime_enforcement_actions.yaml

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
	projectRuntimeEnforcementActionProps struct {
		projectRuntimeEnforcement *types.ProjectRuntimeEnforcement
		new                       *types.ProjectRuntimeEnforcement
		update                    *types.ProjectRuntimeEnforcement
		search                    *types.ProjectRuntimeEnforcementFilter
		agent                     *types.Agent
		aiSystemID                uint64
		conversationID            uint64
		terms                     string
		outcome                   string
		stage                     string
		diff                      []*revisions.Change
		old                       json.RawMessage
		before                    any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectRuntimeEnforcementAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectRuntimeEnforcementActionProps
	}

	projectRuntimeEnforcementLogMetaKey      struct{}
	projectRuntimeEnforcementPropsMetaKey    struct{}
	projectRuntimeEnforcementSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectRuntimeEnforcement updates projectRuntimeEnforcementActionProps's projectRuntimeEnforcement
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setProjectRuntimeEnforcement(projectRuntimeEnforcement *types.ProjectRuntimeEnforcement) *projectRuntimeEnforcementActionProps {
	p.projectRuntimeEnforcement = projectRuntimeEnforcement
	return p
}

// setNew updates projectRuntimeEnforcementActionProps's new
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setNew(new *types.ProjectRuntimeEnforcement) *projectRuntimeEnforcementActionProps {
	p.new = new
	return p
}

// setUpdate updates projectRuntimeEnforcementActionProps's update
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setUpdate(update *types.ProjectRuntimeEnforcement) *projectRuntimeEnforcementActionProps {
	p.update = update
	return p
}

// setSearch updates projectRuntimeEnforcementActionProps's search
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setSearch(search *types.ProjectRuntimeEnforcementFilter) *projectRuntimeEnforcementActionProps {
	p.search = search
	return p
}

// setAgent updates projectRuntimeEnforcementActionProps's agent
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setAgent(agent *types.Agent) *projectRuntimeEnforcementActionProps {
	p.agent = agent
	return p
}

// setAiSystemID updates projectRuntimeEnforcementActionProps's aiSystemID
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setAiSystemID(aiSystemID uint64) *projectRuntimeEnforcementActionProps {
	p.aiSystemID = aiSystemID
	return p
}

// setConversationID updates projectRuntimeEnforcementActionProps's conversationID
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setConversationID(conversationID uint64) *projectRuntimeEnforcementActionProps {
	p.conversationID = conversationID
	return p
}

// setTerms updates projectRuntimeEnforcementActionProps's terms
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setTerms(terms string) *projectRuntimeEnforcementActionProps {
	p.terms = terms
	return p
}

// setOutcome updates projectRuntimeEnforcementActionProps's outcome
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setOutcome(outcome string) *projectRuntimeEnforcementActionProps {
	p.outcome = outcome
	return p
}

// setStage updates projectRuntimeEnforcementActionProps's stage
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setStage(stage string) *projectRuntimeEnforcementActionProps {
	p.stage = stage
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setDiff(diff []*revisions.Change) *projectRuntimeEnforcementActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setOld(v any) *projectRuntimeEnforcementActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectRuntimeEnforcementActionProps) setBefore(v any) *projectRuntimeEnforcementActionProps {
	p.before = v
	return p
}

// Serialize converts projectRuntimeEnforcementActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectRuntimeEnforcementActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectRuntimeEnforcement != nil {
		m.Set("projectRuntimeEnforcement.title", p.projectRuntimeEnforcement.Title, true)
		m.Set("projectRuntimeEnforcement.ID", p.projectRuntimeEnforcement.ID, true)
	}
	if p.new != nil {
		m.Set("new.title", p.new.Title, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.title", p.update.Title, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.search != nil {
	}
	if p.agent != nil {
		m.Set("agent.handle", p.agent.Handle, true)
		m.Set("agent.ID", p.agent.ID, true)
	}
	m.Set("aiSystemID", p.aiSystemID, true)
	m.Set("conversationID", p.conversationID, true)
	m.Set("terms", p.terms, true)
	m.Set("outcome", p.outcome, true)
	m.Set("stage", p.stage, true)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectRuntimeEnforcementActionProps) Format(in string, err error) string {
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

	if p.projectRuntimeEnforcement == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectRuntimeEnforcement}}", "project runtime enforcement")
		pairs = append(pairs, "{{projectRuntimeEnforcement.title}}", "project runtime enforcement")
		pairs = append(pairs, "{{projectRuntimeEnforcement.ID}}", "project runtime enforcement")
	} else {
		// replacement for "{{projectRuntimeEnforcement}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectRuntimeEnforcement}}",
			actionlog.Subject(
				"project runtime enforcement",
				p.projectRuntimeEnforcement.ID,
				p.projectRuntimeEnforcement.Title,
			),
		)
		pairs = append(pairs, "{{projectRuntimeEnforcement.title}}", fns(p.projectRuntimeEnforcement.Title))
		pairs = append(pairs, "{{projectRuntimeEnforcement.ID}}", fns(p.projectRuntimeEnforcement.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.title}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Title,
			),
		)
		pairs = append(pairs, "{{new.title}}", fns(p.new.Title))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.title}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Title,
			),
		)
		pairs = append(pairs, "{{update.title}}", fns(p.update.Title))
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
	pairs = append(pairs, "{{aiSystemID}}", fns(p.aiSystemID))
	pairs = append(pairs, "{{conversationID}}", fns(p.conversationID))
	pairs = append(pairs, "{{terms}}", fns(p.terms))
	pairs = append(pairs, "{{outcome}}", fns(p.outcome))
	pairs = append(pairs, "{{stage}}", fns(p.stage))
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *projectRuntimeEnforcementAction) String() string {
	var props = &projectRuntimeEnforcementActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectRuntimeEnforcementAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectRuntimeEnforcement != nil {
		if r, ok := any(e.props.projectRuntimeEnforcement).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectRuntimeEnforcement).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectRuntimeEnforcement).(actionlog.RevisionResourcer); ok {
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

// ProjectRuntimeEnforcementActionSearch returns "system:project-runtime-enforcement.search" action
//
// This function is auto-generated.
func ProjectRuntimeEnforcementActionSearch(props ...*projectRuntimeEnforcementActionProps) *projectRuntimeEnforcementAction {
	a := &projectRuntimeEnforcementAction{
		timestamp: time.Now(),
		resource:  "system:project-runtime-enforcement",
		action:    "search",
		log:       "searched for runtime enforcements",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRuntimeEnforcementActionLookup returns "system:project-runtime-enforcement.lookup" action
//
// This function is auto-generated.
func ProjectRuntimeEnforcementActionLookup(props ...*projectRuntimeEnforcementActionProps) *projectRuntimeEnforcementAction {
	a := &projectRuntimeEnforcementAction{
		timestamp: time.Now(),
		resource:  "system:project-runtime-enforcement",
		action:    "lookup",
		log:       "looked-up for a {{projectRuntimeEnforcement}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRuntimeEnforcementActionCreate returns "system:project-runtime-enforcement.create" action
//
// This function is auto-generated.
func ProjectRuntimeEnforcementActionCreate(props ...*projectRuntimeEnforcementActionProps) *projectRuntimeEnforcementAction {
	a := &projectRuntimeEnforcementAction{
		timestamp: time.Now(),
		resource:  "system:project-runtime-enforcement",
		action:    "create",
		log:       "created {{projectRuntimeEnforcement}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRuntimeEnforcementActionUpdate returns "system:project-runtime-enforcement.update" action
//
// This function is auto-generated.
func ProjectRuntimeEnforcementActionUpdate(props ...*projectRuntimeEnforcementActionProps) *projectRuntimeEnforcementAction {
	a := &projectRuntimeEnforcementAction{
		timestamp: time.Now(),
		resource:  "system:project-runtime-enforcement",
		action:    "update",
		log:       "updated {{projectRuntimeEnforcement}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRuntimeEnforcementActionDelete returns "system:project-runtime-enforcement.delete" action
//
// This function is auto-generated.
func ProjectRuntimeEnforcementActionDelete(props ...*projectRuntimeEnforcementActionProps) *projectRuntimeEnforcementAction {
	a := &projectRuntimeEnforcementAction{
		timestamp: time.Now(),
		resource:  "system:project-runtime-enforcement",
		action:    "delete",
		log:       "deleted {{projectRuntimeEnforcement}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRuntimeEnforcementActionTrigger returns "system:project-runtime-enforcement.trigger" action
//
// This function is auto-generated.
func ProjectRuntimeEnforcementActionTrigger(props ...*projectRuntimeEnforcementActionProps) *projectRuntimeEnforcementAction {
	a := &projectRuntimeEnforcementAction{
		timestamp: time.Now(),
		resource:  "system:project-runtime-enforcement",
		action:    "trigger",
		log:       "{{outcome}} the {{stage}} of {{agent}}: matched {{terms}}",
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

// ProjectRuntimeEnforcementErrGeneric returns "system:project-runtime-enforcement.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrGeneric(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRuntimeEnforcementLogMetaKey{}, "{{err}}"),
		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrNotFound returns "system:project-runtime-enforcement.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrNotFound(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("runtime enforcement not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrInvalidID returns "system:project-runtime-enforcement.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrInvalidID(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrMissingProject returns "system:project-runtime-enforcement.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrMissingProject(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrInvalidValue returns "system:project-runtime-enforcement.invalidValue" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrInvalidValue(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a runtime enforcement's state, stage, kind, action, matching or detector is not one of the allowed values", nil),

		errors.Meta("type", "invalidValue"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.invalidValue"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrActionNotForStage returns "system:project-runtime-enforcement.actionNotForStage" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrActionNotForStage(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("rephrase applies to replies only; redact is not possible on a tool call or with a classifier", nil),

		errors.Meta("type", "actionNotForStage"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.actionNotForStage"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrInvalidPattern returns "system:project-runtime-enforcement.invalidPattern" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrInvalidPattern(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a pattern is not a valid regular expression", nil),

		errors.Meta("type", "invalidPattern"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.invalidPattern"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrInvalidClassifier returns "system:project-runtime-enforcement.invalidClassifier" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrInvalidClassifier(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the classifier must be an LLM provider set up as a Llama Guard", nil),

		errors.Meta("type", "invalidClassifier"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.invalidClassifier"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrOwnerNotMember returns "system:project-runtime-enforcement.ownerNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrOwnerNotMember(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("owner must be a member of this project", nil),

		errors.Meta("type", "ownerNotMember"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.ownerNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrAiSystemNotInProject returns "system:project-runtime-enforcement.aiSystemNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrAiSystemNotInProject(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the AI system must be one of this project's own", nil),

		errors.Meta("type", "aiSystemNotInProject"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.aiSystemNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrRiskScenarioNotInProject returns "system:project-runtime-enforcement.riskScenarioNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrRiskScenarioNotInProject(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the risk scenario must be one of this project's own", nil),

		errors.Meta("type", "riskScenarioNotInProject"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.riskScenarioNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrResourceNotInAiSystem returns "system:project-runtime-enforcement.resourceNotInAiSystem" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrResourceNotInAiSystem(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the checked agent or chatbot must be part of the chosen AI system", nil),

		errors.Meta("type", "resourceNotInAiSystem"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.resourceNotInAiSystem"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrMissingResource returns "system:project-runtime-enforcement.missingResource" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrMissingResource(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an active runtime enforcement needs the agent or chatbot it checks", nil),

		errors.Meta("type", "missingResource"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.missingResource"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrMissingTerms returns "system:project-runtime-enforcement.missingTerms" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrMissingTerms(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an active runtime enforcement needs something to check: a term, a pattern, a detector or a classifier", nil),

		errors.Meta("type", "missingTerms"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.missingTerms"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrStaleData returns "system:project-runtime-enforcement.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrStaleData(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("runtime enforcement was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrNotAllowedToCreate returns "system:project-runtime-enforcement.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrNotAllowedToCreate(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a runtime enforcement", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRuntimeEnforcementLogMetaKey{}, "failed to create a runtime enforcement; insufficient permissions"),
		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrNotAllowedToRead returns "system:project-runtime-enforcement.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrNotAllowedToRead(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this runtime enforcement", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRuntimeEnforcementLogMetaKey{}, "failed to read {{projectRuntimeEnforcement.title}}; insufficient permissions"),
		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrNotAllowedToSearch returns "system:project-runtime-enforcement.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrNotAllowedToSearch(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list runtime enforcements", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRuntimeEnforcementLogMetaKey{}, "failed to search or list runtime enforcements; insufficient permissions"),
		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrNotAllowedToUpdate returns "system:project-runtime-enforcement.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrNotAllowedToUpdate(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this runtime enforcement", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRuntimeEnforcementLogMetaKey{}, "failed to update {{projectRuntimeEnforcement.title}}; insufficient permissions"),
		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRuntimeEnforcementErrNotAllowedToDelete returns "system:project-runtime-enforcement.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectRuntimeEnforcementErrNotAllowedToDelete(mm ...*projectRuntimeEnforcementActionProps) *errors.Error {
	var p = &projectRuntimeEnforcementActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this runtime enforcement", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-runtime-enforcement"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRuntimeEnforcementLogMetaKey{}, "failed to delete {{projectRuntimeEnforcement.title}}; insufficient permissions"),
		errors.Meta(projectRuntimeEnforcementPropsMetaKey{}, p),
		errors.Meta(projectRuntimeEnforcementSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-runtime-enforcement.errors.notAllowedToDelete"),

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
func (svc projectRuntimeEnforcement) recordAction(ctx context.Context, props *projectRuntimeEnforcementActionProps, actionFn func(...*projectRuntimeEnforcementActionProps) *projectRuntimeEnforcementAction, err error, diff ...any) error {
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
		if s, ok := m[projectRuntimeEnforcementSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectRuntimeEnforcementLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectRuntimeEnforcementPropsMetaKey{}]; has {
			a.Meta = p.(*projectRuntimeEnforcementActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
