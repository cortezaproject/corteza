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
	ProjectPwaList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name and URL)
		Query string

		// ProjectPwaID GET parameter
		//
		// Filter by progressive web app IDs
		ProjectPwaID []string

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

	ProjectPwaCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the app
		Name string

		// Url POST parameter
		//
		// The URL the app starts at
		Url string

		// Access POST parameter
		//
		// Who may open it (public|signin)
		Access string

		// ClientID POST parameter
		//
		// The project auth client it signs people in through; 0 for none yet
		ClientID uint64 `json:",string"`

		// Description POST parameter
		//
		// Who uses it and what they do with it
		Description string

		// Controls POST parameter
		//
		// Keys of the security controls in place
		Controls []string

		// Stores POST parameter
		//
		// What it keeps on the device, and how each store is encrypted
		Stores []types.ProjectPwaStore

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

	ProjectPwaRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPwaID PATH parameter
		//
		// Progressive web app ID
		ProjectPwaID uint64 `json:",string"`
	}

	ProjectPwaUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPwaID PATH parameter
		//
		// Progressive web app ID
		ProjectPwaID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the app
		Name string

		// Url POST parameter
		//
		// The URL the app starts at
		Url string

		// Access POST parameter
		//
		// Who may open it (public|signin)
		Access string

		// ClientID POST parameter
		//
		// The project auth client it signs people in through; 0 for none yet
		ClientID uint64 `json:",string"`

		// Description POST parameter
		//
		// Who uses it and what they do with it
		Description string

		// Controls POST parameter
		//
		// Keys of the security controls in place
		Controls []string

		// Stores POST parameter
		//
		// What it keeps on the device, and how each store is encrypted
		Stores []types.ProjectPwaStore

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

	ProjectPwaDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPwaID PATH parameter
		//
		// Progressive web app ID
		ProjectPwaID uint64 `json:",string"`
	}
)

// NewProjectPwaList request
func NewProjectPwaList() *ProjectPwaList {
	return &ProjectPwaList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"query":        r.Query,
		"projectPwaID": r.ProjectPwaID,
		"access":       r.Access,
		"deleted":      r.Deleted,
		"limit":        r.Limit,
		"incTotal":     r.IncTotal,
		"pageCursor":   r.PageCursor,
		"sort":         r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetProjectPwaID() []string {
	return r.ProjectPwaID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetAccess() string {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectPwaList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectPwaID[]"]; ok {
			r.ProjectPwaID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectPwaID"]; ok {
			r.ProjectPwaID, err = val, nil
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

// NewProjectPwaCreate request
func NewProjectPwaCreate() *ProjectPwaCreate {
	return &ProjectPwaCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":         r.ProjectID,
		"name":              r.Name,
		"url":               r.Url,
		"access":            r.Access,
		"clientID":          r.ClientID,
		"description":       r.Description,
		"controls":          r.Controls,
		"stores":            r.Stores,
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
func (r ProjectPwaCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetUrl() string {
	return r.Url
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetAccess() string {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetClientID() uint64 {
	return r.ClientID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetControls() []string {
	return r.Controls
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetStores() []types.ProjectPwaStore {
	return r.Stores
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetMaintainerType() string {
	return r.MaintainerType
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetMaintainerUserID() uint64 {
	return r.MaintainerUserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetMaintainerName() string {
	return r.MaintainerName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetMaintainerContact() string {
	return r.MaintainerContact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetSourceVersion() string {
	return r.SourceVersion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetSourceRepo() string {
	return r.SourceRepo
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetSourceRef() string {
	return r.SourceRef
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaCreate) GetSourceNote() string {
	return r.SourceNote
}

// Fill processes request and fills internal variables
func (r *ProjectPwaCreate) Fill(req *http.Request) (err error) {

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

		//if val, ok := req.Form["stores[]"]; ok && len(val) > 0  {
		//    r.Stores, err = []types.ProjectPwaStore(val), nil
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

// NewProjectPwaRead request
func NewProjectPwaRead() *ProjectPwaRead {
	return &ProjectPwaRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"projectPwaID": r.ProjectPwaID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaRead) GetProjectPwaID() uint64 {
	return r.ProjectPwaID
}

// Fill processes request and fills internal variables
func (r *ProjectPwaRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPwaID")
		r.ProjectPwaID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPwaUpdate request
func NewProjectPwaUpdate() *ProjectPwaUpdate {
	return &ProjectPwaUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":         r.ProjectID,
		"projectPwaID":      r.ProjectPwaID,
		"name":              r.Name,
		"url":               r.Url,
		"access":            r.Access,
		"clientID":          r.ClientID,
		"description":       r.Description,
		"controls":          r.Controls,
		"stores":            r.Stores,
		"maintainerType":    r.MaintainerType,
		"maintainerUserID":  r.MaintainerUserID,
		"maintainerName":    r.MaintainerName,
		"maintainerContact": r.MaintainerContact,
		"sourceVersion":     r.SourceVersion,
		"sourceRepo":        r.SourceRepo,
		"sourceRef":         r.SourceRef,
		"sourceNote":        r.SourceNote,
		"updatedAt":         r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetProjectPwaID() uint64 {
	return r.ProjectPwaID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetUrl() string {
	return r.Url
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetAccess() string {
	return r.Access
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetClientID() uint64 {
	return r.ClientID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetControls() []string {
	return r.Controls
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetStores() []types.ProjectPwaStore {
	return r.Stores
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetMaintainerType() string {
	return r.MaintainerType
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetMaintainerUserID() uint64 {
	return r.MaintainerUserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetMaintainerName() string {
	return r.MaintainerName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetMaintainerContact() string {
	return r.MaintainerContact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetSourceVersion() string {
	return r.SourceVersion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetSourceRepo() string {
	return r.SourceRepo
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetSourceRef() string {
	return r.SourceRef
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetSourceNote() string {
	return r.SourceNote
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectPwaUpdate) Fill(req *http.Request) (err error) {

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

		//if val, ok := req.Form["stores[]"]; ok && len(val) > 0  {
		//    r.Stores, err = []types.ProjectPwaStore(val), nil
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

		val = chi.URLParam(req, "projectPwaID")
		r.ProjectPwaID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPwaDelete request
func NewProjectPwaDelete() *ProjectPwaDelete {
	return &ProjectPwaDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"projectPwaID": r.ProjectPwaID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPwaDelete) GetProjectPwaID() uint64 {
	return r.ProjectPwaID
}

// Fill processes request and fills internal variables
func (r *ProjectPwaDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPwaID")
		r.ProjectPwaID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
