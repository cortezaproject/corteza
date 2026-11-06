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
	ProjectDpiaList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name)
		Query string

		// ProjectDpiaID GET parameter
		//
		// Filter by DPIA process IDs
		ProjectDpiaID []string

		// Result GET parameter
		//
		// Screening result filter (out-of-scope|exempt|required|recommended|not-required)
		Result string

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

	ProjectDpiaCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the processing operation
		Name string

		// Purpose POST parameter
		//
		// Purpose of the processing
		Purpose string

		// Subjects POST parameter
		//
		// Whose personal data is processed
		Subjects string

		// Basis POST parameter
		//
		// GDPR Art. 6(1) lawful basis (a|b|c|d|e|f)
		Basis string

		// Resources POST parameter
		//
		// Project resources the processing runs on, as <kind>/<id> references
		Resources []string

		// Classification POST parameter
		//
		// Answers to the GDPR Art. 35 screening questions
		Classification *types.ProjectDpiaClassification

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectDpiaRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectDpiaID PATH parameter
		//
		// DPIA process ID
		ProjectDpiaID uint64 `json:",string"`
	}

	ProjectDpiaUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectDpiaID PATH parameter
		//
		// DPIA process ID
		ProjectDpiaID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the processing operation
		Name string

		// Purpose POST parameter
		//
		// Purpose of the processing
		Purpose string

		// Subjects POST parameter
		//
		// Whose personal data is processed
		Subjects string

		// Basis POST parameter
		//
		// GDPR Art. 6(1) lawful basis (a|b|c|d|e|f)
		Basis string

		// Resources POST parameter
		//
		// Project resources the processing runs on, as <kind>/<id> references
		Resources []string

		// Classification POST parameter
		//
		// Answers to the GDPR Art. 35 screening questions
		Classification *types.ProjectDpiaClassification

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

	ProjectDpiaDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectDpiaID PATH parameter
		//
		// DPIA process ID
		ProjectDpiaID uint64 `json:",string"`
	}
)

// NewProjectDpiaList request
func NewProjectDpiaList() *ProjectDpiaList {
	return &ProjectDpiaList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":     r.ProjectID,
		"query":         r.Query,
		"projectDpiaID": r.ProjectDpiaID,
		"result":        r.Result,
		"deleted":       r.Deleted,
		"limit":         r.Limit,
		"incTotal":      r.IncTotal,
		"pageCursor":    r.PageCursor,
		"sort":          r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetProjectDpiaID() []string {
	return r.ProjectDpiaID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetResult() string {
	return r.Result
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectDpiaList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectDpiaID[]"]; ok {
			r.ProjectDpiaID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectDpiaID"]; ok {
			r.ProjectDpiaID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["result"]; ok && len(val) > 0 {
			r.Result, err = val[0], nil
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

// NewProjectDpiaCreate request
func NewProjectDpiaCreate() *ProjectDpiaCreate {
	return &ProjectDpiaCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":      r.ProjectID,
		"name":           r.Name,
		"purpose":        r.Purpose,
		"subjects":       r.Subjects,
		"basis":          r.Basis,
		"resources":      r.Resources,
		"classification": r.Classification,
		"icon":           r.Icon,
		"color":          r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetPurpose() string {
	return r.Purpose
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetSubjects() string {
	return r.Subjects
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetBasis() string {
	return r.Basis
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetResources() []string {
	return r.Resources
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetClassification() *types.ProjectDpiaClassification {
	return r.Classification
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaCreate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectDpiaCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["purpose"]; ok && len(val) > 0 {
				r.Purpose, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["subjects"]; ok && len(val) > 0 {
				r.Subjects, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["basis"]; ok && len(val) > 0 {
				r.Basis, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["classification[]"]; ok {
				r.Classification, err = types.ParseProjectDpiaClassification(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["classification"]; ok {
				r.Classification, err = types.ParseProjectDpiaClassification(val)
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

		if val, ok := req.Form["purpose"]; ok && len(val) > 0 {
			r.Purpose, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["subjects"]; ok && len(val) > 0 {
			r.Subjects, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["basis"]; ok && len(val) > 0 {
			r.Basis, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["resources[]"]; ok && len(val) > 0  {
		//    r.Resources, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["classification[]"]; ok {
			r.Classification, err = types.ParseProjectDpiaClassification(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["classification"]; ok {
			r.Classification, err = types.ParseProjectDpiaClassification(val)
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

// NewProjectDpiaRead request
func NewProjectDpiaRead() *ProjectDpiaRead {
	return &ProjectDpiaRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":     r.ProjectID,
		"projectDpiaID": r.ProjectDpiaID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaRead) GetProjectDpiaID() uint64 {
	return r.ProjectDpiaID
}

// Fill processes request and fills internal variables
func (r *ProjectDpiaRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectDpiaID")
		r.ProjectDpiaID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectDpiaUpdate request
func NewProjectDpiaUpdate() *ProjectDpiaUpdate {
	return &ProjectDpiaUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":      r.ProjectID,
		"projectDpiaID":  r.ProjectDpiaID,
		"name":           r.Name,
		"purpose":        r.Purpose,
		"subjects":       r.Subjects,
		"basis":          r.Basis,
		"resources":      r.Resources,
		"classification": r.Classification,
		"updatedAt":      r.UpdatedAt,
		"icon":           r.Icon,
		"color":          r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetProjectDpiaID() uint64 {
	return r.ProjectDpiaID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetPurpose() string {
	return r.Purpose
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetSubjects() string {
	return r.Subjects
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetBasis() string {
	return r.Basis
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetResources() []string {
	return r.Resources
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetClassification() *types.ProjectDpiaClassification {
	return r.Classification
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectDpiaUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["purpose"]; ok && len(val) > 0 {
				r.Purpose, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["subjects"]; ok && len(val) > 0 {
				r.Subjects, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["basis"]; ok && len(val) > 0 {
				r.Basis, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["classification[]"]; ok {
				r.Classification, err = types.ParseProjectDpiaClassification(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["classification"]; ok {
				r.Classification, err = types.ParseProjectDpiaClassification(val)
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

		if val, ok := req.Form["purpose"]; ok && len(val) > 0 {
			r.Purpose, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["subjects"]; ok && len(val) > 0 {
			r.Subjects, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["basis"]; ok && len(val) > 0 {
			r.Basis, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["resources[]"]; ok && len(val) > 0  {
		//    r.Resources, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["classification[]"]; ok {
			r.Classification, err = types.ParseProjectDpiaClassification(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["classification"]; ok {
			r.Classification, err = types.ParseProjectDpiaClassification(val)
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

		val = chi.URLParam(req, "projectDpiaID")
		r.ProjectDpiaID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectDpiaDelete request
func NewProjectDpiaDelete() *ProjectDpiaDelete {
	return &ProjectDpiaDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":     r.ProjectID,
		"projectDpiaID": r.ProjectDpiaID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDpiaDelete) GetProjectDpiaID() uint64 {
	return r.ProjectDpiaID
}

// Fill processes request and fills internal variables
func (r *ProjectDpiaDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectDpiaID")
		r.ProjectDpiaID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
