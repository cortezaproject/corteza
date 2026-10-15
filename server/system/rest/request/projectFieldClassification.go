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
	ProjectFieldClassificationList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ModuleID GET parameter
		//
		// Filter by module
		ModuleID uint64 `json:",string"`

		// FieldName GET parameter
		//
		// Filter by field name
		FieldName string

		// Level GET parameter
		//
		// Level filter (public|internal|confidential|restricted)
		Level string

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

	ProjectFieldClassificationCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ModuleID POST parameter
		//
		// Module the field belongs to
		ModuleID uint64 `json:",string"`

		// FieldName POST parameter
		//
		// Name of the field
		FieldName string

		// Level POST parameter
		//
		// Level (public|internal|confidential|restricted)
		Level string
	}

	ProjectFieldClassificationRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectFieldClassificationID PATH parameter
		//
		// Field classification ID
		ProjectFieldClassificationID uint64 `json:",string"`
	}

	ProjectFieldClassificationUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectFieldClassificationID PATH parameter
		//
		// Field classification ID
		ProjectFieldClassificationID uint64 `json:",string"`

		// Level POST parameter
		//
		// Level (public|internal|confidential|restricted)
		Level string

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time
	}

	ProjectFieldClassificationDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectFieldClassificationID PATH parameter
		//
		// Field classification ID
		ProjectFieldClassificationID uint64 `json:",string"`
	}
)

// NewProjectFieldClassificationList request
func NewProjectFieldClassificationList() *ProjectFieldClassificationList {
	return &ProjectFieldClassificationList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"moduleID":   r.ModuleID,
		"fieldName":  r.FieldName,
		"level":      r.Level,
		"deleted":    r.Deleted,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetModuleID() uint64 {
	return r.ModuleID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetFieldName() string {
	return r.FieldName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetLevel() string {
	return r.Level
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectFieldClassificationList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["moduleID"]; ok && len(val) > 0 {
			r.ModuleID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["fieldName"]; ok && len(val) > 0 {
			r.FieldName, err = val[0], nil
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

// NewProjectFieldClassificationCreate request
func NewProjectFieldClassificationCreate() *ProjectFieldClassificationCreate {
	return &ProjectFieldClassificationCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"moduleID":  r.ModuleID,
		"fieldName": r.FieldName,
		"level":     r.Level,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationCreate) GetModuleID() uint64 {
	return r.ModuleID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationCreate) GetFieldName() string {
	return r.FieldName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationCreate) GetLevel() string {
	return r.Level
}

// Fill processes request and fills internal variables
func (r *ProjectFieldClassificationCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["moduleID"]; ok && len(val) > 0 {
				r.ModuleID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fieldName"]; ok && len(val) > 0 {
				r.FieldName, err = val[0], nil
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
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["moduleID"]; ok && len(val) > 0 {
			r.ModuleID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["fieldName"]; ok && len(val) > 0 {
			r.FieldName, err = val[0], nil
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

// NewProjectFieldClassificationRead request
func NewProjectFieldClassificationRead() *ProjectFieldClassificationRead {
	return &ProjectFieldClassificationRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                    r.ProjectID,
		"projectFieldClassificationID": r.ProjectFieldClassificationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationRead) GetProjectFieldClassificationID() uint64 {
	return r.ProjectFieldClassificationID
}

// Fill processes request and fills internal variables
func (r *ProjectFieldClassificationRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectFieldClassificationID")
		r.ProjectFieldClassificationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectFieldClassificationUpdate request
func NewProjectFieldClassificationUpdate() *ProjectFieldClassificationUpdate {
	return &ProjectFieldClassificationUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                    r.ProjectID,
		"projectFieldClassificationID": r.ProjectFieldClassificationID,
		"level":                        r.Level,
		"updatedAt":                    r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationUpdate) GetProjectFieldClassificationID() uint64 {
	return r.ProjectFieldClassificationID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationUpdate) GetLevel() string {
	return r.Level
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectFieldClassificationUpdate) Fill(req *http.Request) (err error) {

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

		if val, ok := req.Form["level"]; ok && len(val) > 0 {
			r.Level, err = val[0], nil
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

		val = chi.URLParam(req, "projectFieldClassificationID")
		r.ProjectFieldClassificationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectFieldClassificationDelete request
func NewProjectFieldClassificationDelete() *ProjectFieldClassificationDelete {
	return &ProjectFieldClassificationDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                    r.ProjectID,
		"projectFieldClassificationID": r.ProjectFieldClassificationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectFieldClassificationDelete) GetProjectFieldClassificationID() uint64 {
	return r.ProjectFieldClassificationID
}

// Fill processes request and fills internal variables
func (r *ProjectFieldClassificationDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectFieldClassificationID")
		r.ProjectFieldClassificationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
