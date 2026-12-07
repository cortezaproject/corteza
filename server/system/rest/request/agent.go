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
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/types"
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
	AgentList struct {
		// Query GET parameter
		//
		// Search query
		Query string

		// ProjectID GET parameter
		//
		// Filter by project ID
		ProjectID uint64 `json:",string"`

		// Handle GET parameter
		//
		// Search by handle
		Handle string

		// Status GET parameter
		//
		// Filter by status
		Status string

		// Deleted GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) deleted agents
		Deleted uint

		// Labels GET parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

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

	AgentCreate struct {
		// Handle POST parameter
		//
		// Agent handle
		Handle string

		// ProjectID POST parameter
		//
		// Project this agent belongs to
		ProjectID uint64 `json:",string"`

		// Status POST parameter
		//
		// Agent status
		Status string

		// Meta POST parameter
		//
		// Agent meta
		Meta types.AgentMeta

		// Behavior POST parameter
		//
		// Agent behavior
		Behavior types.AgentBehavior

		// Execution POST parameter
		//
		// Agent execution
		Execution types.AgentExecution

		// Access POST parameter
		//
		// Agent access
		Access types.AgentAccess

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue
	}

	AgentRead struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`
	}

	AgentUsage struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`
	}

	AgentTokenUsage struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`

		// From GET parameter
		//
		// Start of the range (inclusive); defaults to 30 days before `to`
		From *time.Time

		// To GET parameter
		//
		// End of the range (exclusive); defaults to now
		To *time.Time

		// Bucket GET parameter
		//
		// Series granularity (day
		Bucket string
	}

	AgentSafety struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`
	}

	AgentUpdate struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`

		// Handle POST parameter
		//
		// Agent handle
		Handle string

		// Status POST parameter
		//
		// Agent status
		Status string

		// Meta POST parameter
		//
		// Agent meta
		Meta types.AgentMeta

		// Behavior POST parameter
		//
		// Agent behavior
		Behavior types.AgentBehavior

		// Execution POST parameter
		//
		// Agent execution
		Execution types.AgentExecution

		// Access POST parameter
		//
		// Agent access
		Access types.AgentAccess

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// UpdatedAt POST parameter
		//
		// Last update (or creation) date
		UpdatedAt *time.Time
	}

	AgentDelete struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`
	}

	AgentUndelete struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`
	}

	AgentExec struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`

		// Input POST parameter
		//
		// User input message. Omit it when resuming a run with approvedTools.
		Input string

		// ConversationID POST parameter
		//
		// Conversation ID for multi-turn
		ConversationID uint64 `json:",string"`

		// Context POST parameter
		//
		// Caller-supplied execution context exposed to the agent prompt
		Context map[string]interface{}

		// ApprovedTools POST parameter
		//
		// Tools the user has approved this agent to use in this conversation; *changes approves every tool that deletes nothing
		ApprovedTools []string

		// Files POST parameter
		//
		// Files uploaded to this agent to send with the input, by attachment ID; at most 10
		Files []string
	}

	AgentFileUpload struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`

		// Upload POST parameter
		//
		// File to upload: PDF, Word, CSV, HTML, Markdown or text, at most 25 MB
		Upload *multipart.FileHeader
	}

	AgentFileDiscard struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`

		// AttachmentID PATH parameter
		//
		// Attachment ID
		AttachmentID uint64 `json:",string"`
	}

	AgentExecStream struct {
		// AgentID PATH parameter
		//
		// Agent ID
		AgentID uint64 `json:",string"`

		// Input POST parameter
		//
		// User input message. Omit it when resuming a run with approvedTools.
		Input string

		// ConversationID POST parameter
		//
		// Conversation ID for multi-turn
		ConversationID uint64 `json:",string"`

		// Context POST parameter
		//
		// Caller-supplied execution context exposed to the agent prompt
		Context map[string]interface{}

		// ApprovedTools POST parameter
		//
		// Tools the user has approved this agent to use in this conversation; *changes approves every tool that deletes nothing
		ApprovedTools []string

		// Files POST parameter
		//
		// Files uploaded to this agent to send with the input, by attachment ID; at most 10
		Files []string
	}
)

// NewAgentList request
func NewAgentList() *AgentList {
	return &AgentList{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"query":      r.Query,
		"projectID":  r.ProjectID,
		"handle":     r.Handle,
		"status":     r.Status,
		"deleted":    r.Deleted,
		"labels":     r.Labels,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r AgentList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *AgentList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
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
		if val, ok := tmp["deleted"]; ok && len(val) > 0 {
			r.Deleted, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := tmp["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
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

// NewAgentCreate request
func NewAgentCreate() *AgentCreate {
	return &AgentCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"handle":    r.Handle,
		"projectID": r.ProjectID,
		"status":    r.Status,
		"meta":      r.Meta,
		"behavior":  r.Behavior,
		"execution": r.Execution,
		"access":    r.Access,
		"labels":    r.Labels,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetMeta() types.AgentMeta {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetBehavior() types.AgentBehavior {
	return r.Behavior
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetExecution() types.AgentExecution {
	return r.Execution
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetAccess() types.AgentAccess {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r AgentCreate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Fill processes request and fills internal variables
func (r *AgentCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["handle"]; ok && len(val) > 0 {
				r.Handle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["projectID"]; ok && len(val) > 0 {
				r.ProjectID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta[]"]; ok {
				r.Meta, err = types.ParseAgentMeta(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["meta"]; ok {
				r.Meta, err = types.ParseAgentMeta(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["behavior[]"]; ok {
				r.Behavior, err = types.ParseAgentBehavior(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["behavior"]; ok {
				r.Behavior, err = types.ParseAgentBehavior(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["execution[]"]; ok {
				r.Execution, err = types.ParseAgentExecution(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["execution"]; ok {
				r.Execution, err = types.ParseAgentExecution(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["access[]"]; ok {
				r.Access, err = types.ParseAgentAccess(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["access"]; ok {
				r.Access, err = types.ParseAgentAccess(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = label.ParseStrings(val)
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

		if val, ok := req.Form["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta[]"]; ok {
			r.Meta, err = types.ParseAgentMeta(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["meta"]; ok {
			r.Meta, err = types.ParseAgentMeta(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["behavior[]"]; ok {
			r.Behavior, err = types.ParseAgentBehavior(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["behavior"]; ok {
			r.Behavior, err = types.ParseAgentBehavior(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["execution[]"]; ok {
			r.Execution, err = types.ParseAgentExecution(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["execution"]; ok {
			r.Execution, err = types.ParseAgentExecution(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["access[]"]; ok {
			r.Access, err = types.ParseAgentAccess(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["access"]; ok {
			r.Access, err = types.ParseAgentAccess(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewAgentRead request
func NewAgentRead() *AgentRead {
	return &AgentRead{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentRead) GetAgentID() uint64 {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *AgentRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentUsage request
func NewAgentUsage() *AgentUsage {
	return &AgentUsage{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentUsage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentUsage) GetAgentID() uint64 {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *AgentUsage) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentTokenUsage request
func NewAgentTokenUsage() *AgentTokenUsage {
	return &AgentTokenUsage{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentTokenUsage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
		"from":    r.From,
		"to":      r.To,
		"bucket":  r.Bucket,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentTokenUsage) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r AgentTokenUsage) GetFrom() *time.Time {
	return r.From
}

// Auditable returns all auditable/loggable parameters
func (r AgentTokenUsage) GetTo() *time.Time {
	return r.To
}

// Auditable returns all auditable/loggable parameters
func (r AgentTokenUsage) GetBucket() string {
	return r.Bucket
}

// Fill processes request and fills internal variables
func (r *AgentTokenUsage) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["from"]; ok && len(val) > 0 {
			r.From, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["to"]; ok && len(val) > 0 {
			r.To, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["bucket"]; ok && len(val) > 0 {
			r.Bucket, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentSafety request
func NewAgentSafety() *AgentSafety {
	return &AgentSafety{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentSafety) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentSafety) GetAgentID() uint64 {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *AgentSafety) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentUpdate request
func NewAgentUpdate() *AgentUpdate {
	return &AgentUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID":   r.AgentID,
		"handle":    r.Handle,
		"status":    r.Status,
		"meta":      r.Meta,
		"behavior":  r.Behavior,
		"execution": r.Execution,
		"access":    r.Access,
		"labels":    r.Labels,
		"updatedAt": r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetMeta() types.AgentMeta {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetBehavior() types.AgentBehavior {
	return r.Behavior
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetExecution() types.AgentExecution {
	return r.Execution
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetAccess() types.AgentAccess {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r AgentUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *AgentUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["handle"]; ok && len(val) > 0 {
				r.Handle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta[]"]; ok {
				r.Meta, err = types.ParseAgentMeta(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["meta"]; ok {
				r.Meta, err = types.ParseAgentMeta(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["behavior[]"]; ok {
				r.Behavior, err = types.ParseAgentBehavior(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["behavior"]; ok {
				r.Behavior, err = types.ParseAgentBehavior(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["execution[]"]; ok {
				r.Execution, err = types.ParseAgentExecution(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["execution"]; ok {
				r.Execution, err = types.ParseAgentExecution(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["access[]"]; ok {
				r.Access, err = types.ParseAgentAccess(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["access"]; ok {
				r.Access, err = types.ParseAgentAccess(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["updatedAt"]; ok && len(val) > 0 {
				r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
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

		if val, ok := req.Form["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta[]"]; ok {
			r.Meta, err = types.ParseAgentMeta(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["meta"]; ok {
			r.Meta, err = types.ParseAgentMeta(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["behavior[]"]; ok {
			r.Behavior, err = types.ParseAgentBehavior(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["behavior"]; ok {
			r.Behavior, err = types.ParseAgentBehavior(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["execution[]"]; ok {
			r.Execution, err = types.ParseAgentExecution(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["execution"]; ok {
			r.Execution, err = types.ParseAgentExecution(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["access[]"]; ok {
			r.Access, err = types.ParseAgentAccess(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["access"]; ok {
			r.Access, err = types.ParseAgentAccess(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["updatedAt"]; ok && len(val) > 0 {
			r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentDelete request
func NewAgentDelete() *AgentDelete {
	return &AgentDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentDelete) GetAgentID() uint64 {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *AgentDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentUndelete request
func NewAgentUndelete() *AgentUndelete {
	return &AgentUndelete{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentUndelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentUndelete) GetAgentID() uint64 {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *AgentUndelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentExec request
func NewAgentExec() *AgentExec {
	return &AgentExec{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentExec) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID":        r.AgentID,
		"input":          r.Input,
		"conversationID": r.ConversationID,
		"context":        r.Context,
		"approvedTools":  r.ApprovedTools,
		"files":          r.Files,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentExec) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r AgentExec) GetInput() string {
	return r.Input
}

// Auditable returns all auditable/loggable parameters
func (r AgentExec) GetConversationID() uint64 {
	return r.ConversationID
}

// Auditable returns all auditable/loggable parameters
func (r AgentExec) GetContext() map[string]interface{} {
	return r.Context
}

// Auditable returns all auditable/loggable parameters
func (r AgentExec) GetApprovedTools() []string {
	return r.ApprovedTools
}

// Auditable returns all auditable/loggable parameters
func (r AgentExec) GetFiles() []string {
	return r.Files
}

// Fill processes request and fills internal variables
func (r *AgentExec) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["conversationID"]; ok && len(val) > 0 {
				r.ConversationID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["context[]"]; ok {
				r.Context, err = parseMapStringInterface(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["context"]; ok {
				r.Context, err = parseMapStringInterface(val)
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

		if val, ok := req.Form["conversationID"]; ok && len(val) > 0 {
			r.ConversationID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["context[]"]; ok {
			r.Context, err = parseMapStringInterface(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["context"]; ok {
			r.Context, err = parseMapStringInterface(val)
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["approvedTools[]"]; ok && len(val) > 0  {
		//    r.ApprovedTools, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["files[]"]; ok && len(val) > 0  {
		//    r.Files, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentFileUpload request
func NewAgentFileUpload() *AgentFileUpload {
	return &AgentFileUpload{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentFileUpload) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID": r.AgentID,
		"upload":  r.Upload,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentFileUpload) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r AgentFileUpload) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Fill processes request and fills internal variables
func (r *AgentFileUpload) Fill(req *http.Request) (err error) {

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

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewAgentFileDiscard request
func NewAgentFileDiscard() *AgentFileDiscard {
	return &AgentFileDiscard{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentFileDiscard) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID":      r.AgentID,
		"attachmentID": r.AttachmentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentFileDiscard) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r AgentFileDiscard) GetAttachmentID() uint64 {
	return r.AttachmentID
}

// Fill processes request and fills internal variables
func (r *AgentFileDiscard) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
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

// NewAgentExecStream request
func NewAgentExecStream() *AgentExecStream {
	return &AgentExecStream{}
}

// Auditable returns all auditable/loggable parameters
func (r AgentExecStream) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"agentID":        r.AgentID,
		"input":          r.Input,
		"conversationID": r.ConversationID,
		"context":        r.Context,
		"approvedTools":  r.ApprovedTools,
		"files":          r.Files,
	}
}

// Auditable returns all auditable/loggable parameters
func (r AgentExecStream) GetAgentID() uint64 {
	return r.AgentID
}

// Auditable returns all auditable/loggable parameters
func (r AgentExecStream) GetInput() string {
	return r.Input
}

// Auditable returns all auditable/loggable parameters
func (r AgentExecStream) GetConversationID() uint64 {
	return r.ConversationID
}

// Auditable returns all auditable/loggable parameters
func (r AgentExecStream) GetContext() map[string]interface{} {
	return r.Context
}

// Auditable returns all auditable/loggable parameters
func (r AgentExecStream) GetApprovedTools() []string {
	return r.ApprovedTools
}

// Auditable returns all auditable/loggable parameters
func (r AgentExecStream) GetFiles() []string {
	return r.Files
}

// Fill processes request and fills internal variables
func (r *AgentExecStream) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["conversationID"]; ok && len(val) > 0 {
				r.ConversationID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["context[]"]; ok {
				r.Context, err = parseMapStringInterface(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["context"]; ok {
				r.Context, err = parseMapStringInterface(val)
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

		if val, ok := req.Form["conversationID"]; ok && len(val) > 0 {
			r.ConversationID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["context[]"]; ok {
			r.Context, err = parseMapStringInterface(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["context"]; ok {
			r.Context, err = parseMapStringInterface(val)
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["approvedTools[]"]; ok && len(val) > 0  {
		//    r.ApprovedTools, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["files[]"]; ok && len(val) > 0  {
		//    r.Files, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "agentID")
		r.AgentID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
