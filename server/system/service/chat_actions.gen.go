package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/chat_actions.yaml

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
	chatActionProps struct {
		room         *types.ChatRoom
		messageID    uint64
		userID       uint64
		people       int
		emoji        string
		attachmentID uint64
		role         string
		diff         []*revisions.Change
		old          json.RawMessage
		before       any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	chatAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *chatActionProps
	}

	chatLogMetaKey      struct{}
	chatPropsMetaKey    struct{}
	chatSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setRoom updates chatActionProps's room
//
// This function is auto-generated.
func (p *chatActionProps) setRoom(room *types.ChatRoom) *chatActionProps {
	p.room = room
	return p
}

// setMessageID updates chatActionProps's messageID
//
// This function is auto-generated.
func (p *chatActionProps) setMessageID(messageID uint64) *chatActionProps {
	p.messageID = messageID
	return p
}

// setUserID updates chatActionProps's userID
//
// This function is auto-generated.
func (p *chatActionProps) setUserID(userID uint64) *chatActionProps {
	p.userID = userID
	return p
}

// setPeople updates chatActionProps's people
//
// This function is auto-generated.
func (p *chatActionProps) setPeople(people int) *chatActionProps {
	p.people = people
	return p
}

// setEmoji updates chatActionProps's emoji
//
// This function is auto-generated.
func (p *chatActionProps) setEmoji(emoji string) *chatActionProps {
	p.emoji = emoji
	return p
}

// setAttachmentID updates chatActionProps's attachmentID
//
// This function is auto-generated.
func (p *chatActionProps) setAttachmentID(attachmentID uint64) *chatActionProps {
	p.attachmentID = attachmentID
	return p
}

// setRole updates chatActionProps's role
//
// This function is auto-generated.
func (p *chatActionProps) setRole(role string) *chatActionProps {
	p.role = role
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *chatActionProps) setDiff(diff []*revisions.Change) *chatActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *chatActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *chatActionProps) setOld(v any) *chatActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *chatActionProps) setBefore(v any) *chatActionProps {
	p.before = v
	return p
}

// Serialize converts chatActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p chatActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.room != nil {
		m.Set("room.kind", p.room.Kind, true)
		m.Set("room.ID", p.room.ID, true)
	}
	m.Set("messageID", p.messageID, true)
	m.Set("userID", p.userID, true)
	m.Set("people", p.people, true)
	m.Set("emoji", p.emoji, true)
	m.Set("attachmentID", p.attachmentID, true)
	m.Set("role", p.role, true)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p chatActionProps) Format(in string, err error) string {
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

	if p.room == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{room}}", "room")
		pairs = append(pairs, "{{room.kind}}", "room")
		pairs = append(pairs, "{{room.ID}}", "room")
	} else {
		// replacement for "{{room}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{room}}",
			actionlog.Subject(
				"room",
				p.room.ID,
				p.room.Kind,
			),
		)
		pairs = append(pairs, "{{room.kind}}", fns(p.room.Kind))
		pairs = append(pairs, "{{room.ID}}", fns(p.room.ID))
	}
	pairs = append(pairs, "{{messageID}}", fns(p.messageID))
	pairs = append(pairs, "{{userID}}", fns(p.userID))
	pairs = append(pairs, "{{people}}", fns(p.people))
	pairs = append(pairs, "{{emoji}}", fns(p.emoji))
	pairs = append(pairs, "{{attachmentID}}", fns(p.attachmentID))
	pairs = append(pairs, "{{role}}", fns(p.role))
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *chatAction) String() string {
	var props = &chatActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *chatAction) ToAction() *actionlog.Action {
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

// ChatActionCreateRoom returns "system:chat-room.createRoom" action
//
// This function is auto-generated.
func ChatActionCreateRoom(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "createRoom",
		log:       "started {{room}} with {{people}} people",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionUpdateRoom returns "system:chat-room.updateRoom" action
//
// This function is auto-generated.
func ChatActionUpdateRoom(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "updateRoom",
		log:       "renamed {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionAddMember returns "system:chat-room.addMember" action
//
// This function is auto-generated.
func ChatActionAddMember(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "addMember",
		log:       "added user {{userID}} to {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionRemoveMember returns "system:chat-room.removeMember" action
//
// This function is auto-generated.
func ChatActionRemoveMember(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "removeMember",
		log:       "removed user {{userID}} from {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionLeave returns "system:chat-room.leave" action
//
// This function is auto-generated.
func ChatActionLeave(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "leave",
		log:       "left {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionSetMemberRole returns "system:chat-room.setMemberRole" action
//
// This function is auto-generated.
func ChatActionSetMemberRole(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "setMemberRole",
		log:       "made user {{userID}} {{role}} of {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionPostMessage returns "system:chat-room.postMessage" action
//
// This function is auto-generated.
func ChatActionPostMessage(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "postMessage",
		log:       "posted message {{messageID}} in {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionEditMessage returns "system:chat-room.editMessage" action
//
// This function is auto-generated.
func ChatActionEditMessage(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "editMessage",
		log:       "edited message {{messageID}} in {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionDeleteMessage returns "system:chat-room.deleteMessage" action
//
// This function is auto-generated.
func ChatActionDeleteMessage(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "deleteMessage",
		log:       "deleted message {{messageID}} in {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionReact returns "system:chat-room.react" action
//
// This function is auto-generated.
func ChatActionReact(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "react",
		log:       "reacted {{emoji}} to message {{messageID}} in {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionUnreact returns "system:chat-room.unreact" action
//
// This function is auto-generated.
func ChatActionUnreact(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "unreact",
		log:       "took back {{emoji}} from message {{messageID}} in {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionUploadFile returns "system:chat-room.uploadFile" action
//
// This function is auto-generated.
func ChatActionUploadFile(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "uploadFile",
		log:       "uploaded file {{attachmentID}} to {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionDiscardFile returns "system:chat-room.discardFile" action
//
// This function is auto-generated.
func ChatActionDiscardFile(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "discardFile",
		log:       "took back file {{attachmentID}} from {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionAskAssistant returns "system:chat-room.askAssistant" action
//
// This function is auto-generated.
func ChatActionAskAssistant(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "askAssistant",
		log:       "called on @Human in {{room}}, answered as message {{messageID}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionSetRoomAssistant returns "system:chat-room.setRoomAssistant" action
//
// This function is auto-generated.
func ChatActionSetRoomAssistant(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "setRoomAssistant",
		log:       "chose the assistant of {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionManageUpdateRoom returns "system:chat-room.manageUpdateRoom" action
//
// This function is auto-generated.
func ChatActionManageUpdateRoom(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "manageUpdateRoom",
		log:       "renamed {{room}} as an administrator",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionManageSetRoomAssistant returns "system:chat-room.manageSetRoomAssistant" action
//
// This function is auto-generated.
func ChatActionManageSetRoomAssistant(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "manageSetRoomAssistant",
		log:       "chose the assistant of {{room}} as an administrator",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionManageAddMember returns "system:chat-room.manageAddMember" action
//
// This function is auto-generated.
func ChatActionManageAddMember(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "manageAddMember",
		log:       "added user {{userID}} to {{room}} as an administrator",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionManageRemoveMember returns "system:chat-room.manageRemoveMember" action
//
// This function is auto-generated.
func ChatActionManageRemoveMember(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "manageRemoveMember",
		log:       "removed user {{userID}} from {{room}} as an administrator",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionManageSetMemberRole returns "system:chat-room.manageSetMemberRole" action
//
// This function is auto-generated.
func ChatActionManageSetMemberRole(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "manageSetMemberRole",
		log:       "made user {{userID}} {{role}} of {{room}} as an administrator",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionDeleteRoom returns "system:chat-room.deleteRoom" action
//
// This function is auto-generated.
func ChatActionDeleteRoom(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "deleteRoom",
		log:       "deleted {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionUndeleteRoom returns "system:chat-room.undeleteRoom" action
//
// This function is auto-generated.
func ChatActionUndeleteRoom(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "undeleteRoom",
		log:       "restored {{room}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionPurgeRoom returns "system:chat-room.purgeRoom" action
//
// This function is auto-generated.
func ChatActionPurgeRoom(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "purgeRoom",
		log:       "erased {{room}} with its messages and files",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ChatActionRemoveFile returns "system:chat-room.removeFile" action
//
// This function is auto-generated.
func ChatActionRemoveFile(props ...*chatActionProps) *chatAction {
	a := &chatAction{
		timestamp: time.Now(),
		resource:  "system:chat-room",
		action:    "removeFile",
		log:       "deleted file {{attachmentID}} from {{room}} as an administrator",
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

// ChatErrGeneric returns "system:chat-room.generic" as *errors.Error
//
// This function is auto-generated.
func ChatErrGeneric(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:chat-room"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(chatLogMetaKey{}, "{{err}}"),
		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToManage returns "system:chat-room.notAllowedToManage" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToManage(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include managing every room", nil),

		errors.Meta("type", "notAllowedToManage"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToManage"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrTopicTooLong returns "system:chat-room.topicTooLong" as *errors.Error
//
// This function is auto-generated.
func ChatErrTopicTooLong(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a room's topic can be at most 500 characters", nil),

		errors.Meta("type", "topicTooLong"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.topicTooLong"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotDeleted returns "system:chat-room.notDeleted" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotDeleted(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only a deleted conversation can be erased; delete it first", nil),

		errors.Meta("type", "notDeleted"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notDeleted"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToSetAssistant returns "system:chat-room.notAllowedToSetAssistant" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToSetAssistant(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("rooms on this instance answer with the instance's assistant", nil),

		errors.Meta("type", "notAllowedToSetAssistant"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToSetAssistant"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrUnknownAssistant returns "system:chat-room.unknownAssistant" as *errors.Error
//
// This function is auto-generated.
func ChatErrUnknownAssistant(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this assistant does not exist, or you may not run it", nil),

		errors.Meta("type", "unknownAssistant"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.unknownAssistant"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidAssistantContext returns "system:chat-room.invalidAssistantContext" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidAssistantContext(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an assistant is given between 0 and 100 earlier messages", nil),

		errors.Meta("type", "invalidAssistantContext"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidAssistantContext"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidAssistantSettings returns "system:chat-room.invalidAssistantSettings" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidAssistantSettings(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("these are not settings for @Human in conversations", nil),

		errors.Meta("type", "invalidAssistantSettings"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidAssistantSettings"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToRunAs returns "system:chat-room.notAllowedToRunAs" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToRunAs(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("answers can be read with another person's access only by someone who may impersonate that person", nil),

		errors.Meta("type", "notAllowedToRunAs"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToRunAs"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotFound returns "system:chat-room.notFound" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotFound(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("conversation not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrDisabled returns "system:chat-room.disabled" as *errors.Error
//
// This function is auto-generated.
func ChatErrDisabled(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("messaging is turned off on this instance", nil),

		errors.Meta("type", "disabled"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.disabled"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAMember returns "system:chat-room.notAMember" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAMember(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only the people in this conversation can read it or post to it", nil),

		errors.Meta("type", "notAMember"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAnOwner returns "system:chat-room.notAnOwner" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAnOwner(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only an owner of this room can do this", nil),

		errors.Meta("type", "notAnOwner"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAnOwner"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAModerator returns "system:chat-room.notAModerator" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAModerator(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only an owner or a moderator of this room can do this", nil),

		errors.Meta("type", "notAModerator"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAModerator"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrLastOwner returns "system:chat-room.lastOwner" as *errors.Error
//
// This function is auto-generated.
func ChatErrLastOwner(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a room keeps at least one owner; make someone else an owner first", nil),

		errors.Meta("type", "lastOwner"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.lastOwner"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotInRoom returns "system:chat-room.notInRoom" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotInRoom(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("that person is not in this room", nil),

		errors.Meta("type", "notInRoom"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notInRoom"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidRole returns "system:chat-room.invalidRole" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidRole(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a person in a room is an owner, a moderator or a member", nil),

		errors.Meta("type", "invalidRole"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidRole"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidNotify returns "system:chat-room.invalidNotify" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidNotify(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a room reaches a person with all its messages, with mentions only, or not at all", nil),

		errors.Meta("type", "invalidNotify"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidNotify"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrRoomNameFixed returns "system:chat-room.roomNameFixed" as *errors.Error
//
// This function is auto-generated.
func ChatErrRoomNameFixed(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("rooms on this instance keep the name and icon they were started with", nil),

		errors.Meta("type", "roomNameFixed"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.roomNameFixed"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrRoomPeopleFixed returns "system:chat-room.roomPeopleFixed" as *errors.Error
//
// This function is auto-generated.
func ChatErrRoomPeopleFixed(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("rooms on this instance keep the people they were started with", nil),

		errors.Meta("type", "roomPeopleFixed"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.roomPeopleFixed"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrMissingName returns "system:chat-room.missingName" as *errors.Error
//
// This function is auto-generated.
func ChatErrMissingName(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a room needs a name", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNameTooLong returns "system:chat-room.nameTooLong" as *errors.Error
//
// This function is auto-generated.
func ChatErrNameTooLong(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a room's name can be at most 200 characters", nil),

		errors.Meta("type", "nameTooLong"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.nameTooLong"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToRead returns "system:chat-room.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToRead(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include reading messages", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToSend returns "system:chat-room.notAllowedToSend" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToSend(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include sending messages or reactions", nil),

		errors.Meta("type", "notAllowedToSend"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToSend"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToEdit returns "system:chat-room.notAllowedToEdit" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToEdit(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include editing your messages", nil),

		errors.Meta("type", "notAllowedToEdit"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToEdit"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToDelete returns "system:chat-room.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToDelete(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include deleting your messages", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToChangeRoom returns "system:chat-room.notAllowedToChangeRoom" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToChangeRoom(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include changing rooms", nil),

		errors.Meta("type", "notAllowedToChangeRoom"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToChangeRoom"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToCreateRoom returns "system:chat-room.notAllowedToCreateRoom" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToCreateRoom(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include creating rooms", nil),

		errors.Meta("type", "notAllowedToCreateRoom"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToCreateRoom"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotAllowedToStartDirect returns "system:chat-room.notAllowedToStartDirect" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotAllowedToStartDirect(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("your access does not include starting private conversations", nil),

		errors.Meta("type", "notAllowedToStartDirect"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notAllowedToStartDirect"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidKind returns "system:chat-room.invalidKind" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidKind(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a conversation is either a room or a private conversation", nil),

		errors.Meta("type", "invalidKind"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidKind"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidPeople returns "system:chat-room.invalidPeople" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidPeople(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a private conversation holds between 1 and 8 people, yourself included", nil),

		errors.Meta("type", "invalidPeople"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidPeople"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrUnknownPerson returns "system:chat-room.unknownPerson" as *errors.Error
//
// This function is auto-generated.
func ChatErrUnknownPerson(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("one of these people does not exist or cannot sign in", nil),

		errors.Meta("type", "unknownPerson"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.unknownPerson"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrPrivateIsFixed returns "system:chat-room.privateIsFixed" as *errors.Error
//
// This function is auto-generated.
func ChatErrPrivateIsFixed(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the people in a private conversation cannot be changed; start a new one instead", nil),

		errors.Meta("type", "privateIsFixed"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.privateIsFixed"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrRoomNotClosable returns "system:chat-room.roomNotClosable" as *errors.Error
//
// This function is auto-generated.
func ChatErrRoomNotClosable(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only a private conversation can be closed; a room is left instead", nil),

		errors.Meta("type", "roomNotClosable"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.roomNotClosable"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrReplyNotFound returns "system:chat-room.replyNotFound" as *errors.Error
//
// This function is auto-generated.
func ChatErrReplyNotFound(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the message replied to is not in this room", nil),

		errors.Meta("type", "replyNotFound"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.replyNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrMessageEmpty returns "system:chat-room.messageEmpty" as *errors.Error
//
// This function is auto-generated.
func ChatErrMessageEmpty(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a message needs some text or a file", nil),

		errors.Meta("type", "messageEmpty"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.messageEmpty"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrMessageTooLong returns "system:chat-room.messageTooLong" as *errors.Error
//
// This function is auto-generated.
func ChatErrMessageTooLong(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a message can be at most 8,000 characters", nil),

		errors.Meta("type", "messageTooLong"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.messageTooLong"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidTile returns "system:chat-room.invalidTile" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidTile(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a room's icon and colour are one of the console's preset icons and palette hues", nil),

		errors.Meta("type", "invalidTile"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidTile"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrDirectHasNoTile returns "system:chat-room.directHasNoTile" as *errors.Error
//
// This function is auto-generated.
func ChatErrDirectHasNoTile(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a private conversation shows its people and takes no icon", nil),

		errors.Meta("type", "directHasNoTile"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.directHasNoTile"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrMessageNotFound returns "system:chat-room.messageNotFound" as *errors.Error
//
// This function is auto-generated.
func ChatErrMessageNotFound(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("message not found", nil),

		errors.Meta("type", "messageNotFound"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.messageNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrNotYourMessage returns "system:chat-room.notYourMessage" as *errors.Error
//
// This function is auto-generated.
func ChatErrNotYourMessage(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only the person who wrote a message can edit or delete it", nil),

		errors.Meta("type", "notYourMessage"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.notYourMessage"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrInvalidReaction returns "system:chat-room.invalidReaction" as *errors.Error
//
// This function is auto-generated.
func ChatErrInvalidReaction(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a reaction is one emoji", nil),

		errors.Meta("type", "invalidReaction"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.invalidReaction"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrTooManyReactions returns "system:chat-room.tooManyReactions" as *errors.Error
//
// This function is auto-generated.
func ChatErrTooManyReactions(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a message holds at most 20 different emoji", nil),

		errors.Meta("type", "tooManyReactions"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.tooManyReactions"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrFileNotFound returns "system:chat-room.fileNotFound" as *errors.Error
//
// This function is auto-generated.
func ChatErrFileNotFound(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("file not found", nil),

		errors.Meta("type", "fileNotFound"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.fileNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrFileTooLarge returns "system:chat-room.fileTooLarge" as *errors.Error
//
// This function is auto-generated.
func ChatErrFileTooLarge(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a file is at most 25 MB", nil),

		errors.Meta("type", "fileTooLarge"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.fileTooLarge"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrFileEmpty returns "system:chat-room.fileEmpty" as *errors.Error
//
// This function is auto-generated.
func ChatErrFileEmpty(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the file is empty", nil),

		errors.Meta("type", "fileEmpty"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.fileEmpty"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrTooManyFiles returns "system:chat-room.tooManyFiles" as *errors.Error
//
// This function is auto-generated.
func ChatErrTooManyFiles(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a message carries at most 10 files", nil),

		errors.Meta("type", "tooManyFiles"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.tooManyFiles"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ChatErrTooManyLinks returns "system:chat-room.tooManyLinks" as *errors.Error
//
// This function is auto-generated.
func ChatErrTooManyLinks(mm ...*chatActionProps) *errors.Error {
	var p = &chatActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("at most 50 links are named at once", nil),

		errors.Meta("type", "tooManyLinks"),
		errors.Meta("resource", "system:chat-room"),

		errors.Meta(chatPropsMetaKey{}, p),
		errors.Meta(chatSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "chat.errors.tooManyLinks"),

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
func (svc chat) recordAction(ctx context.Context, props *chatActionProps, actionFn func(...*chatActionProps) *chatAction, err error, diff ...any) error {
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
		if s, ok := m[chatSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(chatLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[chatPropsMetaKey{}]; has {
			a.Meta = p.(*chatActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
