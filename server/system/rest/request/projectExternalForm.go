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
	ProjectExternalFormList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name and URL)
		Query string

		// ProjectExternalFormID GET parameter
		//
		// Filter by external form IDs
		ProjectExternalFormID []string

		// Access GET parameter
		//
		// Access filter (public|signin)
		Access string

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

	ProjectExternalFormCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the form
		Name string

		// Url POST parameter
		//
		// Where the form is served
		Url string

		// Access POST parameter
		//
		// Who may open it (public|signin)
		Access string

		// ClientID POST parameter
		//
		// The project auth client it reaches @Human through; 0 for none yet
		ClientID uint64 `json:",string"`

		// Description POST parameter
		//
		// Who fills it in and what it collects
		Description string

		// Controls POST parameter
		//
		// Keys of the security controls in place
		Controls []string

		// MaintainerType POST parameter
		//
		// Who maintains it (ai|person|org)
		MaintainerType string

		// MaintainerUserID POST parameter
		//
		// The project member who maintains it
		MaintainerUserID uint64 `json:",string"`

		// MaintainerName POST parameter
		//
		// Name of the AI or organisation that maintains it
		MaintainerName string

		// MaintainerContact POST parameter
		//
		// How to reach the maintainer
		MaintainerContact string

		// SourceVersion POST parameter
		//
		// Version label of this version's source
		SourceVersion string

		// SourceRepo POST parameter
		//
		// Repository URL of the source
		SourceRepo string

		// SourceRef POST parameter
		//
		// Tag or commit the source is pinned at
		SourceRef string

		// SourceNote POST parameter
		//
		// What changed in this version
		SourceNote string
	}

	ProjectExternalFormRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectExternalFormID PATH parameter
		//
		// External form ID
		ProjectExternalFormID uint64 `json:",string"`
	}

	ProjectExternalFormUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectExternalFormID PATH parameter
		//
		// External form ID
		ProjectExternalFormID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the form
		Name string

		// Url POST parameter
		//
		// Where the form is served
		Url string

		// Access POST parameter
		//
		// Who may open it (public|signin)
		Access string

		// ClientID POST parameter
		//
		// The project auth client it reaches @Human through; 0 for none yet
		ClientID uint64 `json:",string"`

		// Description POST parameter
		//
		// Who fills it in and what it collects
		Description string

		// Controls POST parameter
		//
		// Keys of the security controls in place
		Controls []string

		// MaintainerType POST parameter
		//
		// Who maintains it (ai|person|org)
		MaintainerType string

		// MaintainerUserID POST parameter
		//
		// The project member who maintains it
		MaintainerUserID uint64 `json:",string"`

		// MaintainerName POST parameter
		//
		// Name of the AI or organisation that maintains it
		MaintainerName string

		// MaintainerContact POST parameter
		//
		// How to reach the maintainer
		MaintainerContact string

		// SourceVersion POST parameter
		//
		// Version label of this version's source
		SourceVersion string

		// SourceRepo POST parameter
		//
		// Repository URL of the source
		SourceRepo string

		// SourceRef POST parameter
		//
		// Tag or commit the source is pinned at
		SourceRef string

		// SourceNote POST parameter
		//
		// What changed in this version
		SourceNote string

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time
	}

	ProjectExternalFormDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectExternalFormID PATH parameter
		//
		// External form ID
		ProjectExternalFormID uint64 `json:",string"`
	}
)

// NewProjectExternalFormList request
func NewProjectExternalFormList() *ProjectExternalFormList {
	return &ProjectExternalFormList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":             r.ProjectID,
		"query":                 r.Query,
		"projectExternalFormID": r.ProjectExternalFormID,
		"access":                r.Access,
		"deleted":               r.Deleted,
		"limit":                 r.Limit,
		"incTotal":              r.IncTotal,
		"pageCursor":            r.PageCursor,
		"sort":                  r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetProjectExternalFormID() []string {
	return r.ProjectExternalFormID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetAccess() string {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectExternalFormList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectExternalFormID[]"]; ok {
			r.ProjectExternalFormID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectExternalFormID"]; ok {
			r.ProjectExternalFormID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["access"]; ok && len(val) > 0 {
			r.Access, err = val[0], nil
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

// NewProjectExternalFormCreate request
func NewProjectExternalFormCreate() *ProjectExternalFormCreate {
	return &ProjectExternalFormCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":         r.ProjectID,
		"name":              r.Name,
		"url":               r.Url,
		"access":            r.Access,
		"clientID":          r.ClientID,
		"description":       r.Description,
		"controls":          r.Controls,
		"maintainerType":    r.MaintainerType,
		"maintainerUserID":  r.MaintainerUserID,
		"maintainerName":    r.MaintainerName,
		"maintainerContact": r.MaintainerContact,
		"sourceVersion":     r.SourceVersion,
		"sourceRepo":        r.SourceRepo,
		"sourceRef":         r.SourceRef,
		"sourceNote":        r.SourceNote,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetUrl() string {
	return r.Url
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetAccess() string {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetClientID() uint64 {
	return r.ClientID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetControls() []string {
	return r.Controls
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetMaintainerType() string {
	return r.MaintainerType
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetMaintainerUserID() uint64 {
	return r.MaintainerUserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetMaintainerName() string {
	return r.MaintainerName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetMaintainerContact() string {
	return r.MaintainerContact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetSourceVersion() string {
	return r.SourceVersion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetSourceRepo() string {
	return r.SourceRepo
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetSourceRef() string {
	return r.SourceRef
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormCreate) GetSourceNote() string {
	return r.SourceNote
}

// Fill processes request and fills internal variables
func (r *ProjectExternalFormCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["url"]; ok && len(val) > 0 {
				r.Url, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["access"]; ok && len(val) > 0 {
				r.Access, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["clientID"]; ok && len(val) > 0 {
				r.ClientID, err = payload.ParseUint64(val[0]), nil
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

			if val, ok := req.MultipartForm.Value["maintainerType"]; ok && len(val) > 0 {
				r.MaintainerType, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["maintainerUserID"]; ok && len(val) > 0 {
				r.MaintainerUserID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["maintainerName"]; ok && len(val) > 0 {
				r.MaintainerName, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["maintainerContact"]; ok && len(val) > 0 {
				r.MaintainerContact, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceVersion"]; ok && len(val) > 0 {
				r.SourceVersion, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceRepo"]; ok && len(val) > 0 {
				r.SourceRepo, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceRef"]; ok && len(val) > 0 {
				r.SourceRef, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceNote"]; ok && len(val) > 0 {
				r.SourceNote, err = val[0], nil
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

		if val, ok := req.Form["url"]; ok && len(val) > 0 {
			r.Url, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["access"]; ok && len(val) > 0 {
			r.Access, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["clientID"]; ok && len(val) > 0 {
			r.ClientID, err = payload.ParseUint64(val[0]), nil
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

		//if val, ok := req.Form["controls[]"]; ok && len(val) > 0  {
		//    r.Controls, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["maintainerType"]; ok && len(val) > 0 {
			r.MaintainerType, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["maintainerUserID"]; ok && len(val) > 0 {
			r.MaintainerUserID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["maintainerName"]; ok && len(val) > 0 {
			r.MaintainerName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["maintainerContact"]; ok && len(val) > 0 {
			r.MaintainerContact, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceVersion"]; ok && len(val) > 0 {
			r.SourceVersion, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceRepo"]; ok && len(val) > 0 {
			r.SourceRepo, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceRef"]; ok && len(val) > 0 {
			r.SourceRef, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceNote"]; ok && len(val) > 0 {
			r.SourceNote, err = val[0], nil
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

// NewProjectExternalFormRead request
func NewProjectExternalFormRead() *ProjectExternalFormRead {
	return &ProjectExternalFormRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":             r.ProjectID,
		"projectExternalFormID": r.ProjectExternalFormID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormRead) GetProjectExternalFormID() uint64 {
	return r.ProjectExternalFormID
}

// Fill processes request and fills internal variables
func (r *ProjectExternalFormRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectExternalFormID")
		r.ProjectExternalFormID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectExternalFormUpdate request
func NewProjectExternalFormUpdate() *ProjectExternalFormUpdate {
	return &ProjectExternalFormUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":             r.ProjectID,
		"projectExternalFormID": r.ProjectExternalFormID,
		"name":                  r.Name,
		"url":                   r.Url,
		"access":                r.Access,
		"clientID":              r.ClientID,
		"description":           r.Description,
		"controls":              r.Controls,
		"maintainerType":        r.MaintainerType,
		"maintainerUserID":      r.MaintainerUserID,
		"maintainerName":        r.MaintainerName,
		"maintainerContact":     r.MaintainerContact,
		"sourceVersion":         r.SourceVersion,
		"sourceRepo":            r.SourceRepo,
		"sourceRef":             r.SourceRef,
		"sourceNote":            r.SourceNote,
		"updatedAt":             r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetProjectExternalFormID() uint64 {
	return r.ProjectExternalFormID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetUrl() string {
	return r.Url
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetAccess() string {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetClientID() uint64 {
	return r.ClientID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetControls() []string {
	return r.Controls
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetMaintainerType() string {
	return r.MaintainerType
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetMaintainerUserID() uint64 {
	return r.MaintainerUserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetMaintainerName() string {
	return r.MaintainerName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetMaintainerContact() string {
	return r.MaintainerContact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetSourceVersion() string {
	return r.SourceVersion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetSourceRepo() string {
	return r.SourceRepo
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetSourceRef() string {
	return r.SourceRef
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetSourceNote() string {
	return r.SourceNote
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectExternalFormUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["url"]; ok && len(val) > 0 {
				r.Url, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["access"]; ok && len(val) > 0 {
				r.Access, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["clientID"]; ok && len(val) > 0 {
				r.ClientID, err = payload.ParseUint64(val[0]), nil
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

			if val, ok := req.MultipartForm.Value["maintainerType"]; ok && len(val) > 0 {
				r.MaintainerType, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["maintainerUserID"]; ok && len(val) > 0 {
				r.MaintainerUserID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["maintainerName"]; ok && len(val) > 0 {
				r.MaintainerName, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["maintainerContact"]; ok && len(val) > 0 {
				r.MaintainerContact, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceVersion"]; ok && len(val) > 0 {
				r.SourceVersion, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceRepo"]; ok && len(val) > 0 {
				r.SourceRepo, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceRef"]; ok && len(val) > 0 {
				r.SourceRef, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["sourceNote"]; ok && len(val) > 0 {
				r.SourceNote, err = val[0], nil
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

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["url"]; ok && len(val) > 0 {
			r.Url, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["access"]; ok && len(val) > 0 {
			r.Access, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["clientID"]; ok && len(val) > 0 {
			r.ClientID, err = payload.ParseUint64(val[0]), nil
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

		//if val, ok := req.Form["controls[]"]; ok && len(val) > 0  {
		//    r.Controls, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["maintainerType"]; ok && len(val) > 0 {
			r.MaintainerType, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["maintainerUserID"]; ok && len(val) > 0 {
			r.MaintainerUserID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["maintainerName"]; ok && len(val) > 0 {
			r.MaintainerName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["maintainerContact"]; ok && len(val) > 0 {
			r.MaintainerContact, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceVersion"]; ok && len(val) > 0 {
			r.SourceVersion, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceRepo"]; ok && len(val) > 0 {
			r.SourceRepo, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceRef"]; ok && len(val) > 0 {
			r.SourceRef, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["sourceNote"]; ok && len(val) > 0 {
			r.SourceNote, err = val[0], nil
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

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectExternalFormID")
		r.ProjectExternalFormID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectExternalFormDelete request
func NewProjectExternalFormDelete() *ProjectExternalFormDelete {
	return &ProjectExternalFormDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":             r.ProjectID,
		"projectExternalFormID": r.ProjectExternalFormID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExternalFormDelete) GetProjectExternalFormID() uint64 {
	return r.ProjectExternalFormID
}

// Fill processes request and fills internal variables
func (r *ProjectExternalFormDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectExternalFormID")
		r.ProjectExternalFormID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
