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
	ProjectPersonalDataGroupList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name)
		Query string

		// ProjectPersonalDataGroupID GET parameter
		//
		// Filter by field group IDs
		ProjectPersonalDataGroupID []string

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

	ProjectPersonalDataGroupCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the field group
		Name string

		// Picks POST parameter
		//
		// The fields of each module the group marks as personal data
		Picks []types.ProjectPersonalDataGroupPick

		// Purposes POST parameter
		//
		// The purposes the fields are processed for
		Purposes []types.ProjectPersonalDataGroupPurpose
	}

	ProjectPersonalDataGroupRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPersonalDataGroupID PATH parameter
		//
		// Field group ID
		ProjectPersonalDataGroupID uint64 `json:",string"`
	}

	ProjectPersonalDataGroupUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPersonalDataGroupID PATH parameter
		//
		// Field group ID
		ProjectPersonalDataGroupID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the field group
		Name string

		// Picks POST parameter
		//
		// The fields of each module the group marks as personal data
		Picks []types.ProjectPersonalDataGroupPick

		// Purposes POST parameter
		//
		// The purposes the fields are processed for
		Purposes []types.ProjectPersonalDataGroupPurpose

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time
	}

	ProjectPersonalDataGroupDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectPersonalDataGroupID PATH parameter
		//
		// Field group ID
		ProjectPersonalDataGroupID uint64 `json:",string"`
	}
)

// NewProjectPersonalDataGroupList request
func NewProjectPersonalDataGroupList() *ProjectPersonalDataGroupList {
	return &ProjectPersonalDataGroupList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"query":                      r.Query,
		"projectPersonalDataGroupID": r.ProjectPersonalDataGroupID,
		"deleted":                    r.Deleted,
		"limit":                      r.Limit,
		"incTotal":                   r.IncTotal,
		"pageCursor":                 r.PageCursor,
		"sort":                       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetProjectPersonalDataGroupID() []string {
	return r.ProjectPersonalDataGroupID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectPersonalDataGroupList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectPersonalDataGroupID[]"]; ok {
			r.ProjectPersonalDataGroupID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectPersonalDataGroupID"]; ok {
			r.ProjectPersonalDataGroupID, err = val, nil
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

// NewProjectPersonalDataGroupCreate request
func NewProjectPersonalDataGroupCreate() *ProjectPersonalDataGroupCreate {
	return &ProjectPersonalDataGroupCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"name":      r.Name,
		"picks":     r.Picks,
		"purposes":  r.Purposes,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupCreate) GetPicks() []types.ProjectPersonalDataGroupPick {
	return r.Picks
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupCreate) GetPurposes() []types.ProjectPersonalDataGroupPurpose {
	return r.Purposes
}

// Fill processes request and fills internal variables
func (r *ProjectPersonalDataGroupCreate) Fill(req *http.Request) (err error) {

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

		//if val, ok := req.Form["picks[]"]; ok && len(val) > 0  {
		//    r.Picks, err = []types.ProjectPersonalDataGroupPick(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["purposes[]"]; ok && len(val) > 0  {
		//    r.Purposes, err = []types.ProjectPersonalDataGroupPurpose(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}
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

// NewProjectPersonalDataGroupRead request
func NewProjectPersonalDataGroupRead() *ProjectPersonalDataGroupRead {
	return &ProjectPersonalDataGroupRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"projectPersonalDataGroupID": r.ProjectPersonalDataGroupID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupRead) GetProjectPersonalDataGroupID() uint64 {
	return r.ProjectPersonalDataGroupID
}

// Fill processes request and fills internal variables
func (r *ProjectPersonalDataGroupRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPersonalDataGroupID")
		r.ProjectPersonalDataGroupID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPersonalDataGroupUpdate request
func NewProjectPersonalDataGroupUpdate() *ProjectPersonalDataGroupUpdate {
	return &ProjectPersonalDataGroupUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"projectPersonalDataGroupID": r.ProjectPersonalDataGroupID,
		"name":                       r.Name,
		"picks":                      r.Picks,
		"purposes":                   r.Purposes,
		"updatedAt":                  r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupUpdate) GetProjectPersonalDataGroupID() uint64 {
	return r.ProjectPersonalDataGroupID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupUpdate) GetPicks() []types.ProjectPersonalDataGroupPick {
	return r.Picks
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupUpdate) GetPurposes() []types.ProjectPersonalDataGroupPurpose {
	return r.Purposes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectPersonalDataGroupUpdate) Fill(req *http.Request) (err error) {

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

		//if val, ok := req.Form["picks[]"]; ok && len(val) > 0  {
		//    r.Picks, err = []types.ProjectPersonalDataGroupPick(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["purposes[]"]; ok && len(val) > 0  {
		//    r.Purposes, err = []types.ProjectPersonalDataGroupPurpose(val), nil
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
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPersonalDataGroupID")
		r.ProjectPersonalDataGroupID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPersonalDataGroupDelete request
func NewProjectPersonalDataGroupDelete() *ProjectPersonalDataGroupDelete {
	return &ProjectPersonalDataGroupDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"projectPersonalDataGroupID": r.ProjectPersonalDataGroupID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPersonalDataGroupDelete) GetProjectPersonalDataGroupID() uint64 {
	return r.ProjectPersonalDataGroupID
}

// Fill processes request and fills internal variables
func (r *ProjectPersonalDataGroupDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectPersonalDataGroupID")
		r.ProjectPersonalDataGroupID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
