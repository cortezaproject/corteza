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
	ChatRoomList struct {
	}

	ChatRoomCreate struct {
		// Kind POST parameter
		//
		// room or direct
		Kind string

		// Name POST parameter
		//
		// Room name; a private conversation has none
		Name string

		// UserID POST parameter
		//
		// IDs of the other people
		UserID []string

		// Icon POST parameter
		//
		// Icon of the room's tile, one of the preset icons; empty for none
		Icon string

		// Color POST parameter
		//
		// Palette hue of the room's tile; empty for none
		Color string
	}

	ChatRoomRead struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatRoomUpdate struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// Name POST parameter
		//
		// Room name
		Name string

		// Icon POST parameter
		//
		// Icon of the room's tile, one of the preset icons; empty for none
		Icon string

		// Color POST parameter
		//
		// Palette hue of the room's tile; empty for none
		Color string
	}

	ChatRoomAssistant struct {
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

	ChatMemberAdd struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// UserID POST parameter
		//
		// User ID
		UserID uint64 `json:",string"`
	}

	ChatMemberRemove struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// User ID
		UserID uint64 `json:",string"`
	}

	ChatMemberRole struct {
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

	ChatNotifications struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// Level POST parameter
		//
		// all, mentions or muted
		Level string

		// Email POST parameter
		//
		// Whether what the caller has not read is also emailed
		Email bool
	}

	ChatMarkUnread struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatClose struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`
	}

	ChatMessageList struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string
	}

	ChatMessageCreate struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// Body POST parameter
		//
		// Message text; may be empty when files are sent
		Body string

		// AttachmentID POST parameter
		//
		// IDs of the caller's files uploaded to this room, at most 10
		AttachmentID []string

		// ReplyTo POST parameter
		//
		// The message in this room this one replies to
		ReplyTo uint64 `json:",string"`
	}

	ChatMessageUpdate struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// MessageID PATH parameter
		//
		// Message ID
		MessageID uint64 `json:",string"`

		// Body POST parameter
		//
		// Message text
		Body string
	}

	ChatMessageDelete struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// MessageID PATH parameter
		//
		// Message ID
		MessageID uint64 `json:",string"`
	}

	ChatAttachmentUpload struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// Upload POST parameter
		//
		// File to upload, at most 25 MB
		Upload *multipart.FileHeader
	}

	ChatAttachmentDiscard struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// AttachmentID PATH parameter
		//
		// Attachment ID
		AttachmentID uint64 `json:",string"`
	}

	ChatAttachmentOriginal struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// AttachmentID PATH parameter
		//
		// Attachment ID
		AttachmentID uint64 `json:",string"`

		// Download GET parameter
		//
		// Force file download
		Download bool
	}

	ChatAttachmentPreview struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// AttachmentID PATH parameter
		//
		// Attachment ID
		AttachmentID uint64 `json:",string"`
	}

	ChatReactionAdd struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// MessageID PATH parameter
		//
		// Message ID
		MessageID uint64 `json:",string"`

		// Emoji POST parameter
		//
		// One emoji
		Emoji string
	}

	ChatReactionRemove struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// MessageID PATH parameter
		//
		// Message ID
		MessageID uint64 `json:",string"`

		// Emoji GET parameter
		//
		// One emoji
		Emoji string
	}

	ChatRead struct {
		// RoomID PATH parameter
		//
		// Room ID
		RoomID uint64 `json:",string"`

		// Seq POST parameter
		//
		// Sequence number of the last message read
		Seq int
	}

	ChatUnread struct {
	}

	ChatLinks struct {
		// Links POST parameter
		//
		// Links to name, at most 50
		Links []string
	}
)

// NewChatRoomList request
func NewChatRoomList() *ChatRoomList {
	return &ChatRoomList{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomList) Auditable() map[string]interface{} {
	return map[string]interface{}{}
}

// Fill processes request and fills internal variables
func (r *ChatRoomList) Fill(req *http.Request) (err error) {

	return err
}

// NewChatRoomCreate request
func NewChatRoomCreate() *ChatRoomCreate {
	return &ChatRoomCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"kind":   r.Kind,
		"name":   r.Name,
		"userID": r.UserID,
		"icon":   r.Icon,
		"color":  r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomCreate) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomCreate) GetUserID() []string {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomCreate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ChatRoomCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["kind"]; ok && len(val) > 0 {
				r.Kind, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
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

		if val, ok := req.Form["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["userID[]"]; ok && len(val) > 0  {
		//    r.UserID, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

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

	return err
}

// NewChatRoomRead request
func NewChatRoomRead() *ChatRoomRead {
	return &ChatRoomRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomRead) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatRoomRead) Fill(req *http.Request) (err error) {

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

// NewChatRoomUpdate request
func NewChatRoomUpdate() *ChatRoomUpdate {
	return &ChatRoomUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"name":   r.Name,
		"icon":   r.Icon,
		"color":  r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomUpdate) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ChatRoomUpdate) Fill(req *http.Request) (err error) {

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

// NewChatRoomAssistant request
func NewChatRoomAssistant() *ChatRoomAssistant {
	return &ChatRoomAssistant{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomAssistant) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":          r.RoomID,
		"agentID":         r.AgentID,
		"ownContext":      r.OwnContext,
		"contextMessages": r.ContextMessages,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomAssistant) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomAssistant) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomAssistant) GetOwnContext() bool {
	return r.OwnContext
}

// Auditable returns all auditable/loggable parameters
func (r ChatRoomAssistant) GetContextMessages() int {
	return r.ContextMessages
}

// Fill processes request and fills internal variables
func (r *ChatRoomAssistant) Fill(req *http.Request) (err error) {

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

// NewChatMemberAdd request
func NewChatMemberAdd() *ChatMemberAdd {
	return &ChatMemberAdd{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberAdd) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"userID": r.UserID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberAdd) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberAdd) GetUserID() uint64 {
	return r.UserID
}

// Fill processes request and fills internal variables
func (r *ChatMemberAdd) Fill(req *http.Request) (err error) {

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

// NewChatMemberRemove request
func NewChatMemberRemove() *ChatMemberRemove {
	return &ChatMemberRemove{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberRemove) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"userID": r.UserID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberRemove) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberRemove) GetUserID() uint64 {
	return r.UserID
}

// Fill processes request and fills internal variables
func (r *ChatMemberRemove) Fill(req *http.Request) (err error) {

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

// NewChatMemberRole request
func NewChatMemberRole() *ChatMemberRole {
	return &ChatMemberRole{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberRole) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"userID": r.UserID,
		"role":   r.Role,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberRole) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberRole) GetUserID() uint64 {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMemberRole) GetRole() string {
	return r.Role
}

// Fill processes request and fills internal variables
func (r *ChatMemberRole) Fill(req *http.Request) (err error) {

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

// NewChatNotifications request
func NewChatNotifications() *ChatNotifications {
	return &ChatNotifications{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatNotifications) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"level":  r.Level,
		"email":  r.Email,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatNotifications) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatNotifications) GetLevel() string {
	return r.Level
}

// Auditable returns all auditable/loggable parameters
func (r ChatNotifications) GetEmail() bool {
	return r.Email
}

// Fill processes request and fills internal variables
func (r *ChatNotifications) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["level"]; ok && len(val) > 0 {
				r.Level, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["email"]; ok && len(val) > 0 {
				r.Email, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["level"]; ok && len(val) > 0 {
			r.Level, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["email"]; ok && len(val) > 0 {
			r.Email, err = payload.ParseBool(val[0]), nil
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

// NewChatMarkUnread request
func NewChatMarkUnread() *ChatMarkUnread {
	return &ChatMarkUnread{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMarkUnread) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMarkUnread) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatMarkUnread) Fill(req *http.Request) (err error) {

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

// NewChatClose request
func NewChatClose() *ChatClose {
	return &ChatClose{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatClose) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatClose) GetRoomID() uint64 {
	return r.RoomID
}

// Fill processes request and fills internal variables
func (r *ChatClose) Fill(req *http.Request) (err error) {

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

// NewChatMessageList request
func NewChatMessageList() *ChatMessageList {
	return &ChatMessageList{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":     r.RoomID,
		"limit":      r.Limit,
		"pageCursor": r.PageCursor,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageList) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageList) GetPageCursor() string {
	return r.PageCursor
}

// Fill processes request and fills internal variables
func (r *ChatMessageList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["pageCursor"]; ok && len(val) > 0 {
			r.PageCursor, err = val[0], nil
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

// NewChatMessageCreate request
func NewChatMessageCreate() *ChatMessageCreate {
	return &ChatMessageCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":       r.RoomID,
		"body":         r.Body,
		"attachmentID": r.AttachmentID,
		"replyTo":      r.ReplyTo,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageCreate) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageCreate) GetBody() string {
	return r.Body
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageCreate) GetAttachmentID() []string {
	return r.AttachmentID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageCreate) GetReplyTo() uint64 {
	return r.ReplyTo
}

// Fill processes request and fills internal variables
func (r *ChatMessageCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["body"]; ok && len(val) > 0 {
				r.Body, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["replyTo"]; ok && len(val) > 0 {
				r.ReplyTo, err = payload.ParseUint64(val[0]), nil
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

		if val, ok := req.Form["body"]; ok && len(val) > 0 {
			r.Body, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["attachmentID[]"]; ok && len(val) > 0  {
		//    r.AttachmentID, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["replyTo"]; ok && len(val) > 0 {
			r.ReplyTo, err = payload.ParseUint64(val[0]), nil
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

// NewChatMessageUpdate request
func NewChatMessageUpdate() *ChatMessageUpdate {
	return &ChatMessageUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":    r.RoomID,
		"messageID": r.MessageID,
		"body":      r.Body,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageUpdate) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageUpdate) GetMessageID() uint64 {
	return r.MessageID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageUpdate) GetBody() string {
	return r.Body
}

// Fill processes request and fills internal variables
func (r *ChatMessageUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["body"]; ok && len(val) > 0 {
				r.Body, err = val[0], nil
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

		if val, ok := req.Form["body"]; ok && len(val) > 0 {
			r.Body, err = val[0], nil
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

		val = chi.URLParam(req, "messageID")
		r.MessageID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatMessageDelete request
func NewChatMessageDelete() *ChatMessageDelete {
	return &ChatMessageDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":    r.RoomID,
		"messageID": r.MessageID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageDelete) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatMessageDelete) GetMessageID() uint64 {
	return r.MessageID
}

// Fill processes request and fills internal variables
func (r *ChatMessageDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "messageID")
		r.MessageID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAttachmentUpload request
func NewChatAttachmentUpload() *ChatAttachmentUpload {
	return &ChatAttachmentUpload{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentUpload) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"upload": r.Upload,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentUpload) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentUpload) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Fill processes request and fills internal variables
func (r *ChatAttachmentUpload) Fill(req *http.Request) (err error) {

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

			// Ignoring upload as its handled in the POST params section
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if _, r.Upload, err = req.FormFile("upload"); err != nil {
			return fmt.Errorf("error processing uploaded file: %w", err)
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

// NewChatAttachmentDiscard request
func NewChatAttachmentDiscard() *ChatAttachmentDiscard {
	return &ChatAttachmentDiscard{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentDiscard) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":       r.RoomID,
		"attachmentID": r.AttachmentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentDiscard) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentDiscard) GetAttachmentID() uint64 {
	return r.AttachmentID
}

// Fill processes request and fills internal variables
func (r *ChatAttachmentDiscard) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "attachmentID")
		r.AttachmentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAttachmentOriginal request
func NewChatAttachmentOriginal() *ChatAttachmentOriginal {
	return &ChatAttachmentOriginal{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentOriginal) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":       r.RoomID,
		"attachmentID": r.AttachmentID,
		"download":     r.Download,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentOriginal) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentOriginal) GetAttachmentID() uint64 {
	return r.AttachmentID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentOriginal) GetDownload() bool {
	return r.Download
}

// Fill processes request and fills internal variables
func (r *ChatAttachmentOriginal) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["download"]; ok && len(val) > 0 {
			r.Download, err = payload.ParseBool(val[0]), nil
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

		val = chi.URLParam(req, "attachmentID")
		r.AttachmentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatAttachmentPreview request
func NewChatAttachmentPreview() *ChatAttachmentPreview {
	return &ChatAttachmentPreview{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentPreview) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":       r.RoomID,
		"attachmentID": r.AttachmentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentPreview) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatAttachmentPreview) GetAttachmentID() uint64 {
	return r.AttachmentID
}

// Fill processes request and fills internal variables
func (r *ChatAttachmentPreview) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "roomID")
		r.RoomID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "attachmentID")
		r.AttachmentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatReactionAdd request
func NewChatReactionAdd() *ChatReactionAdd {
	return &ChatReactionAdd{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionAdd) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":    r.RoomID,
		"messageID": r.MessageID,
		"emoji":     r.Emoji,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionAdd) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionAdd) GetMessageID() uint64 {
	return r.MessageID
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionAdd) GetEmoji() string {
	return r.Emoji
}

// Fill processes request and fills internal variables
func (r *ChatReactionAdd) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["emoji"]; ok && len(val) > 0 {
				r.Emoji, err = val[0], nil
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

		if val, ok := req.Form["emoji"]; ok && len(val) > 0 {
			r.Emoji, err = val[0], nil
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

		val = chi.URLParam(req, "messageID")
		r.MessageID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatReactionRemove request
func NewChatReactionRemove() *ChatReactionRemove {
	return &ChatReactionRemove{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionRemove) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID":    r.RoomID,
		"messageID": r.MessageID,
		"emoji":     r.Emoji,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionRemove) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionRemove) GetMessageID() uint64 {
	return r.MessageID
}

// Auditable returns all auditable/loggable parameters
func (r ChatReactionRemove) GetEmoji() string {
	return r.Emoji
}

// Fill processes request and fills internal variables
func (r *ChatReactionRemove) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["emoji"]; ok && len(val) > 0 {
			r.Emoji, err = val[0], nil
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

		val = chi.URLParam(req, "messageID")
		r.MessageID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChatRead request
func NewChatRead() *ChatRead {
	return &ChatRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"roomID": r.RoomID,
		"seq":    r.Seq,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatRead) GetRoomID() uint64 {
	return r.RoomID
}

// Auditable returns all auditable/loggable parameters
func (r ChatRead) GetSeq() int {
	return r.Seq
}

// Fill processes request and fills internal variables
func (r *ChatRead) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["seq"]; ok && len(val) > 0 {
				r.Seq, err = payload.ParseInt(val[0]), nil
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

		if val, ok := req.Form["seq"]; ok && len(val) > 0 {
			r.Seq, err = payload.ParseInt(val[0]), nil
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

// NewChatUnread request
func NewChatUnread() *ChatUnread {
	return &ChatUnread{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatUnread) Auditable() map[string]interface{} {
	return map[string]interface{}{}
}

// Fill processes request and fills internal variables
func (r *ChatUnread) Fill(req *http.Request) (err error) {

	return err
}

// NewChatLinks request
func NewChatLinks() *ChatLinks {
	return &ChatLinks{}
}

// Auditable returns all auditable/loggable parameters
func (r ChatLinks) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"links": r.Links,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChatLinks) GetLinks() []string {
	return r.Links
}

// Fill processes request and fills internal variables
func (r *ChatLinks) Fill(req *http.Request) (err error) {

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

		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		//if val, ok := req.Form["links[]"]; ok && len(val) > 0  {
		//    r.Links, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	return err
}
