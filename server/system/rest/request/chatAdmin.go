package request

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
//

import (
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/go-chi/chi/v5"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

// dummy vars to prevent
// unused imports complain
var (
	_ = chi.URLParam
	_ = multipart.ErrMessageTooLarge
	_ = payload.ParseUint64s
	_ = strings.ToLower
	_ = io.EOF
	_ = fmt.Errorf
	_ = json.NewEncoder
)

type (
	// Internal API interface
	ChatAdminOverview struct {
	}

	ChatAdminRoomList struct {
		// Kind GET parameter
		//
		// room or direct; empty for both
		Kind string

		// Status GET parameter
		//
		// noOwner, quiet or deleted; empty for every one not deleted
		Status string

		// Query GET parameter
		//
		// Part of a room's name or of the name or email of someone in it
		Query string
	}

	ChatAdminRoomRead struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatAdminRoomHistory struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatAdminRoomUpdate struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// Name POST parameter
		//
		// Room name
		Name string

		// Topic POST parameter
		//
		// What the room is for
		Topic string

		// Icon POST parameter
		//
		// Icon of the room's tile, one of the preset icons; empty for none
		Icon string

		// Color POST parameter
		//
		// Palette hue of the room's tile; empty for none
		Color string
	}

	ChatAdminRoomAssistant struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// AgentID POST parameter
		//
		// Agent that answers in this room; 0 for the instance's
		AgentID uint64 `json:",string"`

		// OwnContext POST parameter
		//
		// Whether the room counts its own earlier messages
		OwnContext bool

		// ContextMessages POST parameter
		//
		// Earlier messages the assistant is given, 0 to 100; read only with ownContext
		ContextMessages int
	}

	ChatAdminMemberAdd struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// UserID POST parameter
		//
		// User ID
		UserID uint64 `json:",string"`
	}

	ChatAdminMemberRemove struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// User ID
		UserID uint64 `json:",string"`
	}

	ChatAdminMemberRole struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// User ID
		UserID uint64 `json:",string"`

		// Role POST parameter
		//
		// owner, moderator or member
		Role string
	}

	ChatAdminRoomDelete struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatAdminRoomUndelete struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatAdminRoomPurge struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatAdminFileList struct {
		// RoomID GET parameter
		//
		// Only the files of this room
		RoomID uint64 `json:",string"`

		// Query GET parameter
		//
		// Part of the name of the room, or of the name, handle or email of who sent it or of the people of the private conversation
		Query string

		// MinSize GET parameter
		//
		// Only files at least this many bytes
		MinSize uint64 `json:",string"`

		// Unsent GET parameter
		//
		// Only files uploaded and never sent
		Unsent bool
	}

	ChatAdminFileDelete struct {
		// AttachmentID PATH parameter
		//
		// Attachment ID
		AttachmentID uint64 `json:",string"`
	}
)

// NewChatAdminOverview request
func NewChatAdminOverview() *ChatAdminOverview {
	return &ChatAdminOverview{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminOverview) Auditable() map[string]interface{} {
	return map[string]interface{}{}
}

// Fill processes request and fills internal variables
func (r *ChatAdminOverview) Fill(req *http.Request) (err error) {

	return err
}

// NewChatAdminRoomList request
func NewChatAdminRoomList() *ChatAdminRoomList {
	return &ChatAdminRoomList{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"kind":   r.Kind,
		"status": r.Status,
		"query":  r.Query,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomList) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomList) GetQuery() string {
	return r.Query
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewChatAdminRoomRead request
func NewChatAdminRoomRead() *ChatAdminRoomRead {
	return &ChatAdminRoomRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomRead) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminRoomHistory request
func NewChatAdminRoomHistory() *ChatAdminRoomHistory {
	return &ChatAdminRoomHistory{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomHistory) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomHistory) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomHistory) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminRoomUpdate request
func NewChatAdminRoomUpdate() *ChatAdminRoomUpdate {
	return &ChatAdminRoomUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"name":   r.Name,
		"topic":  r.Topic,
		"icon":   r.Icon,
		"color":  r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUpdate) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUpdate) GetTopic() string {
	return r.Topic
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomUpdate) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["topic"]; ok && len(val) > 0 {
				r.Topic, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["icon"]; ok && len(val) > 0 {
				r.Icon, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["color"]; ok && len(val) > 0 {
				r.Color, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["topic"]; ok && len(val) > 0 {
			r.Topic, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["icon"]; ok && len(val) > 0 {
			r.Icon, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["color"]; ok && len(val) > 0 {
			r.Color, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminRoomAssistant request
func NewChatAdminRoomAssistant() *ChatAdminRoomAssistant {
	return &ChatAdminRoomAssistant{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomAssistant) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":          r.RoomID,
		"agentID":         r.AgentID,
		"ownContext":      r.OwnContext,
		"contextMessages": r.ContextMessages,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomAssistant) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomAssistant) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomAssistant) GetOwnContext() bool {
	return r.OwnContext
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomAssistant) GetContextMessages() int {
	return r.ContextMessages
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomAssistant) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["agentID"]; ok && len(val) > 0 {
				r.AgentID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["ownContext"]; ok && len(val) > 0 {
				r.OwnContext, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["contextMessages"]; ok && len(val) > 0 {
				r.ContextMessages, err = payload.ParseInt(val[0]), nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["agentID"]; ok && len(val) > 0 {
			r.AgentID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["ownContext"]; ok && len(val) > 0 {
			r.OwnContext, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["contextMessages"]; ok && len(val) > 0 {
			r.ContextMessages, err = payload.ParseInt(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminMemberAdd request
func NewChatAdminMemberAdd() *ChatAdminMemberAdd {
	return &ChatAdminMemberAdd{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberAdd) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"userID": r.UserID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberAdd) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberAdd) GetUserID() uint64 {
	return r.UserID
}

// Fill processes request and fills internal variables
func (r *ChatAdminMemberAdd) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["userID"]; ok && len(val) > 0 {
				r.UserID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["userID"]; ok && len(val) > 0 {
			r.UserID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminMemberRemove request
func NewChatAdminMemberRemove() *ChatAdminMemberRemove {
	return &ChatAdminMemberRemove{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberRemove) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"userID": r.UserID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberRemove) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberRemove) GetUserID() uint64 {
	return r.UserID
}

// Fill processes request and fills internal variables
func (r *ChatAdminMemberRemove) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "userID")
		r.UserID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminMemberRole request
func NewChatAdminMemberRole() *ChatAdminMemberRole {
	return &ChatAdminMemberRole{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberRole) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"userID": r.UserID,
		"role":   r.Role,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberRole) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberRole) GetUserID() uint64 {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminMemberRole) GetRole() string {
	return r.Role
}

// Fill processes request and fills internal variables
func (r *ChatAdminMemberRole) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["role"]; ok && len(val) > 0 {
				r.Role, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["role"]; ok && len(val) > 0 {
			r.Role, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "userID")
		r.UserID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminRoomDelete request
func NewChatAdminRoomDelete() *ChatAdminRoomDelete {
	return &ChatAdminRoomDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomDelete) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminRoomUndelete request
func NewChatAdminRoomUndelete() *ChatAdminRoomUndelete {
	return &ChatAdminRoomUndelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUndelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomUndelete) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomUndelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminRoomPurge request
func NewChatAdminRoomPurge() *ChatAdminRoomPurge {
	return &ChatAdminRoomPurge{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomPurge) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminRoomPurge) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatAdminRoomPurge) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAdminFileList request
func NewChatAdminFileList() *ChatAdminFileList {
	return &ChatAdminFileList{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminFileList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":  r.RoomID,
		"query":   r.Query,
		"minSize": r.MinSize,
		"unsent":  r.Unsent,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminFileList) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminFileList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminFileList) GetMinSize() uint64 {
	return r.MinSize
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminFileList) GetUnsent() bool {
	return r.Unsent
}

// Fill processes request and fills internal variables
func (r *ChatAdminFileList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["roomID"]; ok && len(val) > 0 {
			r.RoomID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["minSize"]; ok && len(val) > 0 {
			r.MinSize, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["unsent"]; ok && len(val) > 0 {
			r.Unsent, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewChatAdminFileDelete request
func NewChatAdminFileDelete() *ChatAdminFileDelete {
	return &ChatAdminFileDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminFileDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"attachmentID": r.AttachmentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAdminFileDelete) GetAttachmentID() uint64 {
	return r.AttachmentID
}

// Fill processes request and fills internal variables
func (r *ChatAdminFileDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "attachmentID")
		r.AttachmentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
