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
	"time"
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
	AiConversationList struct {
		// AgentID GET parameter
		//
		// Filter by agent ID
		AgentID uint64 `json:",string"`

		// Mine GET parameter
		//
		// Only the conversations the person asking started
		Mine bool

		// StartedBy GET parameter
		//
		// Only the conversations this person started, by user ID; website for the public chat's visitors
		StartedBy string

		// CreatedFrom GET parameter
		//
		// Only conversations started at or after this time
		CreatedFrom *time.Time

		// Query GET parameter
		//
		// Only conversations whose title holds this
		Query string

		// Deleted GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) deleted conversations
		Deleted uint

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// IncTotal GET parameter
		//
		// Include total counter
		IncTotal bool

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string

		// Sort GET parameter
		//
		// Sort items
		Sort string
	}

	AiConversationStarters struct {
		// AgentID GET parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`
	}

	AiConversationLinks struct {
		// Links POST parameter
		//
		// Links to name, at most 50
		Links []string
	}

	AiConversationRead struct {
		// AiConversationID PATH parameter
		//
		// AI Conversation ID
		AiConversationID uint64 `json:",string"`
	}

	AiConversationDelete struct {
		// AiConversationID PATH parameter
		//
		// AI Conversation ID
		AiConversationID uint64 `json:",string"`
	}

	AiConversationFileOriginal struct {
		// AiConversationID PATH parameter
		//
		// AI Conversation ID
		AiConversationID uint64 `json:",string"`

		// AttachmentID PATH parameter
		//
		// Attachment ID
		AttachmentID uint64 `json:",string"`
	}

	AiConversationUndelete struct {
		// AiConversationID PATH parameter
		//
		// AI Conversation ID
		AiConversationID uint64 `json:",string"`
	}

	AiConversationContinue struct {
		// AiConversationID PATH parameter
		//
		// AI Conversation ID
		AiConversationID uint64 `json:",string"`

		// Input POST parameter
		//
		// User input message
		Input string
	}

	AiConversationRunning struct {
	}

	AiConversationStream struct {
		// AiConversationID PATH parameter
		//
		// AI Conversation ID
		AiConversationID uint64 `json:",string"`
	}

	AiConversationStop struct {
		// AiConversationID PATH parameter
		//
		// AI Conversation ID
		AiConversationID uint64 `json:",string"`
	}
)

// NewAiConversationList request
func NewAiConversationList() *AiConversationList {
	return &AiConversationList{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID":     r.AgentID,
		"mine":        r.Mine,
		"startedBy":   r.StartedBy,
		"createdFrom": r.CreatedFrom,
		"query":       r.Query,
		"deleted":     r.Deleted,
		"limit":       r.Limit,
		"incTotal":    r.IncTotal,
		"pageCursor":  r.PageCursor,
		"sort":        r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetMine() bool {
	return r.Mine
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetStartedBy() string {
	return r.StartedBy
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetCreatedFrom() *time.Time {
	return r.CreatedFrom
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *AiConversationList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["agentID"]; ok && len(val) > 0 {
			r.AgentID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["mine"]; ok && len(val) > 0 {
			r.Mine, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["startedBy"]; ok && len(val) > 0 {
			r.StartedBy, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["createdFrom"]; ok && len(val) > 0 {
			r.CreatedFrom, err = payload.ParseISODatePtrWithErr(val[0])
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
		if val, ok := tmp["deleted"]; ok && len(val) > 0 {
			r.Deleted, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["incTotal"]; ok && len(val) > 0 {
			r.IncTotal, err = payload.ParseBool(val[0]), nil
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
		if val, ok := tmp["sort"]; ok && len(val) > 0 {
			r.Sort, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewAiConversationStarters request
func NewAiConversationStarters() *AiConversationStarters {
	return &AiConversationStarters{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationStarters) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationStarters) GetAgentID() uint64 {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *AiConversationStarters) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["agentID"]; ok && len(val) > 0 {
			r.AgentID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewAiConversationLinks request
func NewAiConversationLinks() *AiConversationLinks {
	return &AiConversationLinks{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationLinks) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"links": r.Links,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationLinks) GetLinks() []string {
	return r.Links
}

// Fill processes request and fills internal variables
func (r *AiConversationLinks) Fill(req *http.Request) (err error) {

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

// NewAiConversationRead request
func NewAiConversationRead() *AiConversationRead {
	return &AiConversationRead{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"aiConversationID": r.AiConversationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationRead) GetAiConversationID() uint64 {
	return r.AiConversationID
}

// Fill processes request and fills internal variables
func (r *AiConversationRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "aiConversationID")
		r.AiConversationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAiConversationDelete request
func NewAiConversationDelete() *AiConversationDelete {
	return &AiConversationDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"aiConversationID": r.AiConversationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationDelete) GetAiConversationID() uint64 {
	return r.AiConversationID
}

// Fill processes request and fills internal variables
func (r *AiConversationDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "aiConversationID")
		r.AiConversationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAiConversationFileOriginal request
func NewAiConversationFileOriginal() *AiConversationFileOriginal {
	return &AiConversationFileOriginal{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationFileOriginal) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"aiConversationID": r.AiConversationID,
		"attachmentID":     r.AttachmentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationFileOriginal) GetAiConversationID() uint64 {
	return r.AiConversationID
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationFileOriginal) GetAttachmentID() uint64 {
	return r.AttachmentID
}

// Fill processes request and fills internal variables
func (r *AiConversationFileOriginal) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "aiConversationID")
		r.AiConversationID, err = payload.ParseUint64(val), nil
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

// NewAiConversationUndelete request
func NewAiConversationUndelete() *AiConversationUndelete {
	return &AiConversationUndelete{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationUndelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"aiConversationID": r.AiConversationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationUndelete) GetAiConversationID() uint64 {
	return r.AiConversationID
}

// Fill processes request and fills internal variables
func (r *AiConversationUndelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "aiConversationID")
		r.AiConversationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAiConversationContinue request
func NewAiConversationContinue() *AiConversationContinue {
	return &AiConversationContinue{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationContinue) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"aiConversationID": r.AiConversationID,
		"input":            r.Input,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationContinue) GetAiConversationID() uint64 {
	return r.AiConversationID
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationContinue) GetInput() string {
	return r.Input
}

// Fill processes request and fills internal variables
func (r *AiConversationContinue) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["input"]; ok && len(val) > 0 {
				r.Input, err = val[0], nil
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

		if val, ok := req.Form["input"]; ok && len(val) > 0 {
			r.Input, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "aiConversationID")
		r.AiConversationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAiConversationRunning request
func NewAiConversationRunning() *AiConversationRunning {
	return &AiConversationRunning{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationRunning) Auditable() map[string]interface{} {
	return map[string]interface{}{}
}

// Fill processes request and fills internal variables
func (r *AiConversationRunning) Fill(req *http.Request) (err error) {

	return err
}

// NewAiConversationStream request
func NewAiConversationStream() *AiConversationStream {
	return &AiConversationStream{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationStream) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"aiConversationID": r.AiConversationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationStream) GetAiConversationID() uint64 {
	return r.AiConversationID
}

// Fill processes request and fills internal variables
func (r *AiConversationStream) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "aiConversationID")
		r.AiConversationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAiConversationStop request
func NewAiConversationStop() *AiConversationStop {
	return &AiConversationStop{}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationStop) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"aiConversationID": r.AiConversationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AiConversationStop) GetAiConversationID() uint64 {
	return r.AiConversationID
}

// Fill processes request and fills internal variables
func (r *AiConversationStop) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "aiConversationID")
		r.AiConversationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
