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
	KnowledgeBaseList struct {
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

		// Deleted GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) deleted knowledge bases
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

	KnowledgeBaseCreate struct {
		// Handle POST parameter
		//
		// Handle
		Handle string

		// ProjectID POST parameter
		//
		// Project this knowledge base belongs to
		ProjectID uint64 `json:",string"`

		// Title POST parameter
		//
		// Title
		Title string

		// Description POST parameter
		//
		// Description
		Description string

		// Context POST parameter
		//
		// Compose context
		Context types.KnowledgeBaseContext

		// AutoRetrieve POST parameter
		//
		// Search this knowledge base for every question before the agent answers
		AutoRetrieve bool

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue
	}

	KnowledgeBaseRead struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`
	}

	KnowledgeBaseUpdate struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`

		// Handle POST parameter
		//
		// Handle
		Handle string

		// Title POST parameter
		//
		// Title
		Title string

		// Description POST parameter
		//
		// Description
		Description string

		// Context POST parameter
		//
		// Compose context
		Context types.KnowledgeBaseContext

		// AutoRetrieve POST parameter
		//
		// Search this knowledge base for every question before the agent answers
		AutoRetrieve bool

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// UpdatedAt POST parameter
		//
		// Last update (used for stale data check)
		UpdatedAt *time.Time
	}

	KnowledgeBaseDelete struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`
	}

	KnowledgeBaseUndelete struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`
	}

	KnowledgeBaseSources struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`
	}

	KnowledgeBaseSourceUpload struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`

		// Upload POST parameter
		//
		// The file
		Upload *multipart.FileHeader

		// Title POST parameter
		//
		// Title; the file name when empty
		Title string

		// AgentID POST parameter
		//
		// The agent whose editor adds it: its ID, or 'new' for an agent not saved yet. Its provider reads scanned pages and pictures
		AgentID string
	}

	KnowledgeBaseSourceAddURL struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`

		// Url POST parameter
		//
		// The page's address
		Url string

		// Title POST parameter
		//
		// Title; the page's own title when empty
		Title string

		// AgentID POST parameter
		//
		// The agent whose editor adds it: its ID, or 'new' for an agent not saved yet. Its provider reads scanned pages and pictures
		AgentID string
	}

	KnowledgeBaseSourceRefresh struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`

		// KnowledgeSourceID PATH parameter
		//
		// Knowledge Source ID
		KnowledgeSourceID uint64 `json:",string"`

		// AgentID POST parameter
		//
		// The agent whose editor adds it: its ID, or 'new' for an agent not saved yet. Its provider reads scanned pages and pictures
		AgentID string
	}

	KnowledgeBaseSourceDelete struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`

		// KnowledgeSourceID PATH parameter
		//
		// Knowledge Source ID
		KnowledgeSourceID uint64 `json:",string"`
	}

	KnowledgeBaseSearch struct {
		// KnowledgeBaseID PATH parameter
		//
		// Knowledge Base ID
		KnowledgeBaseID uint64 `json:",string"`

		// Query GET parameter
		//
		// What to search for
		Query string

		// Limit GET parameter
		//
		// How many passages to return (default 5, at most 20)
		Limit uint
	}
)

// NewKnowledgeBaseList request
func NewKnowledgeBaseList() *KnowledgeBaseList {
	return &KnowledgeBaseList{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"query":      r.Query,
		"projectID":  r.ProjectID,
		"handle":     r.Handle,
		"deleted":    r.Deleted,
		"labels":     r.Labels,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseList) Fill(req *http.Request) (err error) {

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

// NewKnowledgeBaseCreate request
func NewKnowledgeBaseCreate() *KnowledgeBaseCreate {
	return &KnowledgeBaseCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"handle":       r.Handle,
		"projectID":    r.ProjectID,
		"title":        r.Title,
		"description":  r.Description,
		"context":      r.Context,
		"autoRetrieve": r.AutoRetrieve,
		"labels":       r.Labels,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) GetContext() types.KnowledgeBaseContext {
	return r.Context
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) GetAutoRetrieve() bool {
	return r.AutoRetrieve
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseCreate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["description"]; ok && len(val) > 0 {
				r.Description, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["context[]"]; ok {
				r.Context, err = types.ParseKnowledgeBaseContext(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["context"]; ok {
				r.Context, err = types.ParseKnowledgeBaseContext(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["autoRetrieve"]; ok && len(val) > 0 {
				r.AutoRetrieve, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["description"]; ok && len(val) > 0 {
			r.Description, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["context[]"]; ok {
			r.Context, err = types.ParseKnowledgeBaseContext(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["context"]; ok {
			r.Context, err = types.ParseKnowledgeBaseContext(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["autoRetrieve"]; ok && len(val) > 0 {
			r.AutoRetrieve, err = payload.ParseBool(val[0]), nil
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

// NewKnowledgeBaseRead request
func NewKnowledgeBaseRead() *KnowledgeBaseRead {
	return &KnowledgeBaseRead{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseRead) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseUpdate request
func NewKnowledgeBaseUpdate() *KnowledgeBaseUpdate {
	return &KnowledgeBaseUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
		"handle":          r.Handle,
		"title":           r.Title,
		"description":     r.Description,
		"context":         r.Context,
		"autoRetrieve":    r.AutoRetrieve,
		"labels":          r.Labels,
		"updatedAt":       r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetContext() types.KnowledgeBaseContext {
	return r.Context
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetAutoRetrieve() bool {
	return r.AutoRetrieve
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["description"]; ok && len(val) > 0 {
				r.Description, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["context[]"]; ok {
				r.Context, err = types.ParseKnowledgeBaseContext(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["context"]; ok {
				r.Context, err = types.ParseKnowledgeBaseContext(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["autoRetrieve"]; ok && len(val) > 0 {
				r.AutoRetrieve, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["description"]; ok && len(val) > 0 {
			r.Description, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["context[]"]; ok {
			r.Context, err = types.ParseKnowledgeBaseContext(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["context"]; ok {
			r.Context, err = types.ParseKnowledgeBaseContext(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["autoRetrieve"]; ok && len(val) > 0 {
			r.AutoRetrieve, err = payload.ParseBool(val[0]), nil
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

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseDelete request
func NewKnowledgeBaseDelete() *KnowledgeBaseDelete {
	return &KnowledgeBaseDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseDelete) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseUndelete request
func NewKnowledgeBaseUndelete() *KnowledgeBaseUndelete {
	return &KnowledgeBaseUndelete{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUndelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseUndelete) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseUndelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseSources request
func NewKnowledgeBaseSources() *KnowledgeBaseSources {
	return &KnowledgeBaseSources{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSources) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSources) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseSources) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseSourceUpload request
func NewKnowledgeBaseSourceUpload() *KnowledgeBaseSourceUpload {
	return &KnowledgeBaseSourceUpload{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceUpload) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
		"upload":          r.Upload,
		"title":           r.Title,
		"agentID":         r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceUpload) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceUpload) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceUpload) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceUpload) GetAgentID() string {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseSourceUpload) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["agentID"]; ok && len(val) > 0 {
				r.AgentID, err = val[0], nil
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

		if _, r.Upload, err = req.FormFile("upload"); err != nil {
			return fmt.Errorf("error processing uploaded file: %w", err)
		}

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["agentID"]; ok && len(val) > 0 {
			r.AgentID, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseSourceAddURL request
func NewKnowledgeBaseSourceAddURL() *KnowledgeBaseSourceAddURL {
	return &KnowledgeBaseSourceAddURL{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceAddURL) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
		"url":             r.Url,
		"title":           r.Title,
		"agentID":         r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceAddURL) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceAddURL) GetUrl() string {
	return r.Url
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceAddURL) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceAddURL) GetAgentID() string {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseSourceAddURL) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["url"]; ok && len(val) > 0 {
				r.Url, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["agentID"]; ok && len(val) > 0 {
				r.AgentID, err = val[0], nil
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

		if val, ok := req.Form["url"]; ok && len(val) > 0 {
			r.Url, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["agentID"]; ok && len(val) > 0 {
			r.AgentID, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseSourceRefresh request
func NewKnowledgeBaseSourceRefresh() *KnowledgeBaseSourceRefresh {
	return &KnowledgeBaseSourceRefresh{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceRefresh) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID":   r.KnowledgeBaseID,
		"knowledgeSourceID": r.KnowledgeSourceID,
		"agentID":           r.AgentID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceRefresh) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceRefresh) GetKnowledgeSourceID() uint64 {
	return r.KnowledgeSourceID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceRefresh) GetAgentID() string {
	return r.AgentID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseSourceRefresh) Fill(req *http.Request) (err error) {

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
				r.AgentID, err = val[0], nil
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
			r.AgentID, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "knowledgeSourceID")
		r.KnowledgeSourceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseSourceDelete request
func NewKnowledgeBaseSourceDelete() *KnowledgeBaseSourceDelete {
	return &KnowledgeBaseSourceDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID":   r.KnowledgeBaseID,
		"knowledgeSourceID": r.KnowledgeSourceID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceDelete) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSourceDelete) GetKnowledgeSourceID() uint64 {
	return r.KnowledgeSourceID
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseSourceDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "knowledgeSourceID")
		r.KnowledgeSourceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewKnowledgeBaseSearch request
func NewKnowledgeBaseSearch() *KnowledgeBaseSearch {
	return &KnowledgeBaseSearch{}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSearch) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"knowledgeBaseID": r.KnowledgeBaseID,
		"query":           r.Query,
		"limit":           r.Limit,
	}
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSearch) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSearch) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r KnowledgeBaseSearch) GetLimit() uint {
	return r.Limit
}

// Fill processes request and fills internal variables
func (r *KnowledgeBaseSearch) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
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
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "knowledgeBaseID")
		r.KnowledgeBaseID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
