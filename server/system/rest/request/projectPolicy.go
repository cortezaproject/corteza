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
	ProjectPolicyList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the title)
		Query string

		// ProjectPolicyID GET parameter
		//
		// Filter by policy IDs
		ProjectPolicyID []string

		// Category GET parameter
		//
		// Category filter (use-conduct|data|oversight|assessments|security|procurement)
		Category string

		// Status GET parameter
		//
		// Status filter (draft|active|archived)
		Status string

		// Kind GET parameter
		//
		// Kind filter (text|pdf)
		Kind string

		// OwnerID GET parameter
		//
		// Filter by owner (user ID)
		OwnerID uint64 `json:",string"`

		// Deleted GET parameter
		//
		// Deleted filter (0=exclude 1=only 2=include)
		Deleted uint

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// IncTotal GET parameter
		//
		// Include total count
		IncTotal bool

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string

		// Sort GET parameter
		//
		// Sort
		Sort string
	}

	ProjectPolicyCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Title POST parameter
		//
		// Policy title
		Title string

		// Category POST parameter
		//
		// Category (use-conduct|data|oversight|assessments|security|procurement)
		Category string

		// Status POST parameter
		//
		// Status (draft|active|archived); draft when empty
		Status string

		// Kind POST parameter
		//
		// Kind (text|pdf); text when empty
		Kind string

		// Version POST parameter
		//
		// Policy version, e.g. 0.1
		Version string

		// Body POST parameter
		//
		// Policy text
		Body string

		// AppVersion POST parameter
		//
		// Application version the policy was written against
		AppVersion string

		// OwnerID POST parameter
		//
		// Accountable project member (user ID)
		OwnerID uint64 `json:",string"`

		// Clauses POST parameter
		//
		// Policy clauses
		Clauses []string

		// History POST parameter
		//
		// Version history
		History []types.ProjectPolicyHistoryEntry

		// FileName POST parameter
		//
		// Attached PDF file name
		FileName string

		// FileSize POST parameter
		//
		// Attached PDF file size
		FileSize string

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectPolicyRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPolicyID PATH parameter
		//
		// Policy ID
		ProjectPolicyID uint64 `json:",string"`
	}

	ProjectPolicyUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPolicyID PATH parameter
		//
		// Policy ID
		ProjectPolicyID uint64 `json:",string"`

		// Title POST parameter
		//
		// Policy title
		Title string

		// Category POST parameter
		//
		// Category (use-conduct|data|oversight|assessments|security|procurement)
		Category string

		// Status POST parameter
		//
		// Status (draft|active|archived)
		Status string

		// Kind POST parameter
		//
		// Kind (text|pdf)
		Kind string

		// Version POST parameter
		//
		// Policy version, e.g. 0.1
		Version string

		// Body POST parameter
		//
		// Policy text
		Body string

		// AppVersion POST parameter
		//
		// Application version the policy was written against
		AppVersion string

		// OwnerID POST parameter
		//
		// Accountable project member (user ID)
		OwnerID uint64 `json:",string"`

		// Clauses POST parameter
		//
		// Policy clauses
		Clauses []string

		// History POST parameter
		//
		// Version history
		History []types.ProjectPolicyHistoryEntry

		// FileName POST parameter
		//
		// Attached PDF file name
		FileName string

		// FileSize POST parameter
		//
		// Attached PDF file size
		FileSize string

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectPolicyDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPolicyID PATH parameter
		//
		// Policy ID
		ProjectPolicyID uint64 `json:",string"`
	}
)

// NewProjectPolicyList request
func NewProjectPolicyList() *ProjectPolicyList {
	return &ProjectPolicyList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":       r.ProjectID,
		"query":           r.Query,
		"projectPolicyID": r.ProjectPolicyID,
		"category":        r.Category,
		"status":          r.Status,
		"kind":            r.Kind,
		"ownerID":         r.OwnerID,
		"deleted":         r.Deleted,
		"limit":           r.Limit,
		"incTotal":        r.IncTotal,
		"pageCursor":      r.PageCursor,
		"sort":            r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetProjectPolicyID() []string {
	return r.ProjectPolicyID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetCategory() string {
	return r.Category
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectPolicyList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectPolicyID[]"]; ok {
			r.ProjectPolicyID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectPolicyID"]; ok {
			r.ProjectPolicyID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["category"]; ok && len(val) > 0 {
			r.Category, err = val[0], nil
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
		if val, ok := tmp["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["ownerID"]; ok && len(val) > 0 {
			r.OwnerID, err = payload.ParseUint64(val[0]), nil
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

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPolicyCreate request
func NewProjectPolicyCreate() *ProjectPolicyCreate {
	return &ProjectPolicyCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"title":      r.Title,
		"category":   r.Category,
		"status":     r.Status,
		"kind":       r.Kind,
		"version":    r.Version,
		"body":       r.Body,
		"appVersion": r.AppVersion,
		"ownerID":    r.OwnerID,
		"clauses":    r.Clauses,
		"history":    r.History,
		"fileName":   r.FileName,
		"fileSize":   r.FileSize,
		"icon":       r.Icon,
		"color":      r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetCategory() string {
	return r.Category
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetVersion() string {
	return r.Version
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetBody() string {
	return r.Body
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetAppVersion() string {
	return r.AppVersion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetClauses() []string {
	return r.Clauses
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetHistory() []types.ProjectPolicyHistoryEntry {
	return r.History
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetFileName() string {
	return r.FileName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetFileSize() string {
	return r.FileSize
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyCreate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectPolicyCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["category"]; ok && len(val) > 0 {
				r.Category, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["kind"]; ok && len(val) > 0 {
				r.Kind, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["version"]; ok && len(val) > 0 {
				r.Version, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["body"]; ok && len(val) > 0 {
				r.Body, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["appVersion"]; ok && len(val) > 0 {
				r.AppVersion, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["ownerID"]; ok && len(val) > 0 {
				r.OwnerID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fileName"]; ok && len(val) > 0 {
				r.FileName, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fileSize"]; ok && len(val) > 0 {
				r.FileSize, err = val[0], nil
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

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["category"]; ok && len(val) > 0 {
			r.Category, err = val[0], nil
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

		if val, ok := req.Form["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["version"]; ok && len(val) > 0 {
			r.Version, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["body"]; ok && len(val) > 0 {
			r.Body, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["appVersion"]; ok && len(val) > 0 {
			r.AppVersion, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["ownerID"]; ok && len(val) > 0 {
			r.OwnerID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["clauses[]"]; ok && len(val) > 0  {
		//    r.Clauses, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["history[]"]; ok && len(val) > 0  {
		//    r.History, err = []types.ProjectPolicyHistoryEntry(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["fileName"]; ok && len(val) > 0 {
			r.FileName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["fileSize"]; ok && len(val) > 0 {
			r.FileSize, err = val[0], nil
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

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPolicyRead request
func NewProjectPolicyRead() *ProjectPolicyRead {
	return &ProjectPolicyRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":       r.ProjectID,
		"projectPolicyID": r.ProjectPolicyID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyRead) GetProjectPolicyID() uint64 {
	return r.ProjectPolicyID
}

// Fill processes request and fills internal variables
func (r *ProjectPolicyRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPolicyID")
		r.ProjectPolicyID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPolicyUpdate request
func NewProjectPolicyUpdate() *ProjectPolicyUpdate {
	return &ProjectPolicyUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":       r.ProjectID,
		"projectPolicyID": r.ProjectPolicyID,
		"title":           r.Title,
		"category":        r.Category,
		"status":          r.Status,
		"kind":            r.Kind,
		"version":         r.Version,
		"body":            r.Body,
		"appVersion":      r.AppVersion,
		"ownerID":         r.OwnerID,
		"clauses":         r.Clauses,
		"history":         r.History,
		"fileName":        r.FileName,
		"fileSize":        r.FileSize,
		"updatedAt":       r.UpdatedAt,
		"icon":            r.Icon,
		"color":           r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetProjectPolicyID() uint64 {
	return r.ProjectPolicyID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetCategory() string {
	return r.Category
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetVersion() string {
	return r.Version
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetBody() string {
	return r.Body
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetAppVersion() string {
	return r.AppVersion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetClauses() []string {
	return r.Clauses
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetHistory() []types.ProjectPolicyHistoryEntry {
	return r.History
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetFileName() string {
	return r.FileName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetFileSize() string {
	return r.FileSize
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectPolicyUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["category"]; ok && len(val) > 0 {
				r.Category, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["kind"]; ok && len(val) > 0 {
				r.Kind, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["version"]; ok && len(val) > 0 {
				r.Version, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["body"]; ok && len(val) > 0 {
				r.Body, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["appVersion"]; ok && len(val) > 0 {
				r.AppVersion, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["ownerID"]; ok && len(val) > 0 {
				r.OwnerID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fileName"]; ok && len(val) > 0 {
				r.FileName, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fileSize"]; ok && len(val) > 0 {
				r.FileSize, err = val[0], nil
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

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["category"]; ok && len(val) > 0 {
			r.Category, err = val[0], nil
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

		if val, ok := req.Form["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["version"]; ok && len(val) > 0 {
			r.Version, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["body"]; ok && len(val) > 0 {
			r.Body, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["appVersion"]; ok && len(val) > 0 {
			r.AppVersion, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["ownerID"]; ok && len(val) > 0 {
			r.OwnerID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["clauses[]"]; ok && len(val) > 0  {
		//    r.Clauses, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["history[]"]; ok && len(val) > 0  {
		//    r.History, err = []types.ProjectPolicyHistoryEntry(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["fileName"]; ok && len(val) > 0 {
			r.FileName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["fileSize"]; ok && len(val) > 0 {
			r.FileSize, err = val[0], nil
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

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPolicyID")
		r.ProjectPolicyID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPolicyDelete request
func NewProjectPolicyDelete() *ProjectPolicyDelete {
	return &ProjectPolicyDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":       r.ProjectID,
		"projectPolicyID": r.ProjectPolicyID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPolicyDelete) GetProjectPolicyID() uint64 {
	return r.ProjectPolicyID
}

// Fill processes request and fills internal variables
func (r *ProjectPolicyDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPolicyID")
		r.ProjectPolicyID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
