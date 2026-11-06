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
	ProjectSensitiveDataList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name)
		Query string

		// ProjectSensitiveDataID GET parameter
		//
		// Filter by sensitive data register entry IDs
		ProjectSensitiveDataID []string

		// Category GET parameter
		//
		// Category filter (personal|special-category|financial|credentials|derived|commercial)
		Category string

		// Level GET parameter
		//
		// Level filter (public|internal|confidential|restricted)
		Level string

		// Status GET parameter
		//
		// Status filter (draft|under-review|active|retired)
		Status string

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

	ProjectSensitiveDataCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the data
		Name string

		// Category POST parameter
		//
		// Category (personal|special-category|financial|credentials|derived|commercial)
		Category string

		// Level POST parameter
		//
		// Level (public|internal|confidential|restricted)
		Level string

		// Status POST parameter
		//
		// Status (draft|under-review|active|retired)
		Status string

		// Subject POST parameter
		//
		// Data subject
		Subject string

		// Description POST parameter
		//
		// Description
		Description string

		// Purpose POST parameter
		//
		// Purpose of processing
		Purpose string

		// Source POST parameter
		//
		// Source of the data
		Source string

		// OwnerID POST parameter
		//
		// Accountable project member (user ID)
		OwnerID uint64 `json:",string"`

		// ReviewedAt POST parameter
		//
		// Last reviewed at
		ReviewedAt *time.Time

		// Locations POST parameter
		//
		// Places the data is held
		Locations []types.ProjectSensitiveDataLocation

		// Roles POST parameter
		//
		// Roles with access
		Roles []string

		// Retention POST parameter
		//
		// Retention period
		Retention string

		// Deletion POST parameter
		//
		// Deletion procedure
		Deletion string

		// Controls POST parameter
		//
		// Protective controls
		Controls []string

		// Recipients POST parameter
		//
		// Recipients
		Recipients []string

		// Countries POST parameter
		//
		// Countries the data goes to
		Countries []string

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectSensitiveDataRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectSensitiveDataID PATH parameter
		//
		// Sensitive data register entry ID
		ProjectSensitiveDataID uint64 `json:",string"`
	}

	ProjectSensitiveDataUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectSensitiveDataID PATH parameter
		//
		// Sensitive data register entry ID
		ProjectSensitiveDataID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the data
		Name string

		// Category POST parameter
		//
		// Category (personal|special-category|financial|credentials|derived|commercial)
		Category string

		// Level POST parameter
		//
		// Level (public|internal|confidential|restricted)
		Level string

		// Status POST parameter
		//
		// Status (draft|under-review|active|retired)
		Status string

		// Subject POST parameter
		//
		// Data subject
		Subject string

		// Description POST parameter
		//
		// Description
		Description string

		// Purpose POST parameter
		//
		// Purpose of processing
		Purpose string

		// Source POST parameter
		//
		// Source of the data
		Source string

		// OwnerID POST parameter
		//
		// Accountable project member (user ID)
		OwnerID uint64 `json:",string"`

		// ReviewedAt POST parameter
		//
		// Last reviewed at
		ReviewedAt *time.Time

		// Locations POST parameter
		//
		// Places the data is held
		Locations []types.ProjectSensitiveDataLocation

		// Roles POST parameter
		//
		// Roles with access
		Roles []string

		// Retention POST parameter
		//
		// Retention period
		Retention string

		// Deletion POST parameter
		//
		// Deletion procedure
		Deletion string

		// Controls POST parameter
		//
		// Protective controls
		Controls []string

		// Recipients POST parameter
		//
		// Recipients
		Recipients []string

		// Countries POST parameter
		//
		// Countries the data goes to
		Countries []string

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

	ProjectSensitiveDataDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectSensitiveDataID PATH parameter
		//
		// Sensitive data register entry ID
		ProjectSensitiveDataID uint64 `json:",string"`
	}
)

// NewProjectSensitiveDataList request
func NewProjectSensitiveDataList() *ProjectSensitiveDataList {
	return &ProjectSensitiveDataList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"query":                  r.Query,
		"projectSensitiveDataID": r.ProjectSensitiveDataID,
		"category":               r.Category,
		"level":                  r.Level,
		"status":                 r.Status,
		"ownerID":                r.OwnerID,
		"deleted":                r.Deleted,
		"limit":                  r.Limit,
		"incTotal":               r.IncTotal,
		"pageCursor":             r.PageCursor,
		"sort":                   r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetProjectSensitiveDataID() []string {
	return r.ProjectSensitiveDataID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetCategory() string {
	return r.Category
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetLevel() string {
	return r.Level
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectSensitiveDataList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectSensitiveDataID[]"]; ok {
			r.ProjectSensitiveDataID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectSensitiveDataID"]; ok {
			r.ProjectSensitiveDataID, err = val, nil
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
		if val, ok := tmp["level"]; ok && len(val) > 0 {
			r.Level, err = val[0], nil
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

// NewProjectSensitiveDataCreate request
func NewProjectSensitiveDataCreate() *ProjectSensitiveDataCreate {
	return &ProjectSensitiveDataCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":   r.ProjectID,
		"name":        r.Name,
		"category":    r.Category,
		"level":       r.Level,
		"status":      r.Status,
		"subject":     r.Subject,
		"description": r.Description,
		"purpose":     r.Purpose,
		"source":      r.Source,
		"ownerID":     r.OwnerID,
		"reviewedAt":  r.ReviewedAt,
		"locations":   r.Locations,
		"roles":       r.Roles,
		"retention":   r.Retention,
		"deletion":    r.Deletion,
		"controls":    r.Controls,
		"recipients":  r.Recipients,
		"countries":   r.Countries,
		"icon":        r.Icon,
		"color":       r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetCategory() string {
	return r.Category
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetLevel() string {
	return r.Level
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetSubject() string {
	return r.Subject
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetPurpose() string {
	return r.Purpose
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetSource() string {
	return r.Source
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetReviewedAt() *time.Time {
	return r.ReviewedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetLocations() []types.ProjectSensitiveDataLocation {
	return r.Locations
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetRoles() []string {
	return r.Roles
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetRetention() string {
	return r.Retention
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetDeletion() string {
	return r.Deletion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetControls() []string {
	return r.Controls
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetRecipients() []string {
	return r.Recipients
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetCountries() []string {
	return r.Countries
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataCreate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectSensitiveDataCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["category"]; ok && len(val) > 0 {
				r.Category, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["level"]; ok && len(val) > 0 {
				r.Level, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["subject"]; ok && len(val) > 0 {
				r.Subject, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["purpose"]; ok && len(val) > 0 {
				r.Purpose, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["source"]; ok && len(val) > 0 {
				r.Source, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["reviewedAt"]; ok && len(val) > 0 {
				r.ReviewedAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["retention"]; ok && len(val) > 0 {
				r.Retention, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["deletion"]; ok && len(val) > 0 {
				r.Deletion, err = val[0], nil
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

		if val, ok := req.Form["category"]; ok && len(val) > 0 {
			r.Category, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["level"]; ok && len(val) > 0 {
			r.Level, err = val[0], nil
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

		if val, ok := req.Form["subject"]; ok && len(val) > 0 {
			r.Subject, err = val[0], nil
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

		if val, ok := req.Form["purpose"]; ok && len(val) > 0 {
			r.Purpose, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["source"]; ok && len(val) > 0 {
			r.Source, err = val[0], nil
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

		if val, ok := req.Form["reviewedAt"]; ok && len(val) > 0 {
			r.ReviewedAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["locations[]"]; ok && len(val) > 0  {
		//    r.Locations, err = []types.ProjectSensitiveDataLocation(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["roles[]"]; ok && len(val) > 0  {
		//    r.Roles, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["retention"]; ok && len(val) > 0 {
			r.Retention, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["deletion"]; ok && len(val) > 0 {
			r.Deletion, err = val[0], nil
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

		//if val, ok := req.Form["recipients[]"]; ok && len(val) > 0  {
		//    r.Recipients, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["countries[]"]; ok && len(val) > 0  {
		//    r.Countries, err = val, nil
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

// NewProjectSensitiveDataRead request
func NewProjectSensitiveDataRead() *ProjectSensitiveDataRead {
	return &ProjectSensitiveDataRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"projectSensitiveDataID": r.ProjectSensitiveDataID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataRead) GetProjectSensitiveDataID() uint64 {
	return r.ProjectSensitiveDataID
}

// Fill processes request and fills internal variables
func (r *ProjectSensitiveDataRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectSensitiveDataID")
		r.ProjectSensitiveDataID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSensitiveDataUpdate request
func NewProjectSensitiveDataUpdate() *ProjectSensitiveDataUpdate {
	return &ProjectSensitiveDataUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"projectSensitiveDataID": r.ProjectSensitiveDataID,
		"name":                   r.Name,
		"category":               r.Category,
		"level":                  r.Level,
		"status":                 r.Status,
		"subject":                r.Subject,
		"description":            r.Description,
		"purpose":                r.Purpose,
		"source":                 r.Source,
		"ownerID":                r.OwnerID,
		"reviewedAt":             r.ReviewedAt,
		"locations":              r.Locations,
		"roles":                  r.Roles,
		"retention":              r.Retention,
		"deletion":               r.Deletion,
		"controls":               r.Controls,
		"recipients":             r.Recipients,
		"countries":              r.Countries,
		"updatedAt":              r.UpdatedAt,
		"icon":                   r.Icon,
		"color":                  r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetProjectSensitiveDataID() uint64 {
	return r.ProjectSensitiveDataID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetCategory() string {
	return r.Category
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetLevel() string {
	return r.Level
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetSubject() string {
	return r.Subject
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetPurpose() string {
	return r.Purpose
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetSource() string {
	return r.Source
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetReviewedAt() *time.Time {
	return r.ReviewedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetLocations() []types.ProjectSensitiveDataLocation {
	return r.Locations
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetRoles() []string {
	return r.Roles
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetRetention() string {
	return r.Retention
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetDeletion() string {
	return r.Deletion
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetControls() []string {
	return r.Controls
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetRecipients() []string {
	return r.Recipients
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetCountries() []string {
	return r.Countries
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectSensitiveDataUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["category"]; ok && len(val) > 0 {
				r.Category, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["level"]; ok && len(val) > 0 {
				r.Level, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["subject"]; ok && len(val) > 0 {
				r.Subject, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["purpose"]; ok && len(val) > 0 {
				r.Purpose, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["source"]; ok && len(val) > 0 {
				r.Source, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["reviewedAt"]; ok && len(val) > 0 {
				r.ReviewedAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["retention"]; ok && len(val) > 0 {
				r.Retention, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["deletion"]; ok && len(val) > 0 {
				r.Deletion, err = val[0], nil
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

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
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

		if val, ok := req.Form["level"]; ok && len(val) > 0 {
			r.Level, err = val[0], nil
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

		if val, ok := req.Form["subject"]; ok && len(val) > 0 {
			r.Subject, err = val[0], nil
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

		if val, ok := req.Form["purpose"]; ok && len(val) > 0 {
			r.Purpose, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["source"]; ok && len(val) > 0 {
			r.Source, err = val[0], nil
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

		if val, ok := req.Form["reviewedAt"]; ok && len(val) > 0 {
			r.ReviewedAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["locations[]"]; ok && len(val) > 0  {
		//    r.Locations, err = []types.ProjectSensitiveDataLocation(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["roles[]"]; ok && len(val) > 0  {
		//    r.Roles, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["retention"]; ok && len(val) > 0 {
			r.Retention, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["deletion"]; ok && len(val) > 0 {
			r.Deletion, err = val[0], nil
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

		//if val, ok := req.Form["recipients[]"]; ok && len(val) > 0  {
		//    r.Recipients, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["countries[]"]; ok && len(val) > 0  {
		//    r.Countries, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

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

		val = chi.URLParam(req, "projectSensitiveDataID")
		r.ProjectSensitiveDataID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSensitiveDataDelete request
func NewProjectSensitiveDataDelete() *ProjectSensitiveDataDelete {
	return &ProjectSensitiveDataDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"projectSensitiveDataID": r.ProjectSensitiveDataID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSensitiveDataDelete) GetProjectSensitiveDataID() uint64 {
	return r.ProjectSensitiveDataID
}

// Fill processes request and fills internal variables
func (r *ProjectSensitiveDataDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectSensitiveDataID")
		r.ProjectSensitiveDataID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
