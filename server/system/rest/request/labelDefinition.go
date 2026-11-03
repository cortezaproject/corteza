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
	LabelDefinitionList struct {
		// Query GET parameter
		//
		// Search query (matches the key and the name)
		Query string

		// LabelDefinitionID GET parameter
		//
		// Filter by label IDs
		LabelDefinitionID []string

		// ProjectID GET parameter
		//
		// Filter by project ID
		ProjectID uint64 `json:",string"`

		// IncludeGlobal GET parameter
		//
		// With projectID
		IncludeGlobal bool

		// GlobalOnly GET parameter
		//
		// Without projectID
		GlobalOnly bool

		// Key GET parameter
		//
		// Filter by label keys
		Key []string

		// Deleted GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) deleted labels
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

	LabelDefinitionCreate struct {
		// ProjectID POST parameter
		//
		// Project the label belongs to; global when empty
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name shown on the label
		Name string

		// Key POST parameter
		//
		// Key resources store; derived from the name when empty
		Key string

		// Color POST parameter
		//
		// Colour, one of the catalogue hues
		Color string

		// Icon POST parameter
		//
		// Icon, a PrimeIcons class such as "pi pi-flag"
		Icon string

		// Description POST parameter
		//
		// Description
		Description string
	}

	LabelDefinitionRead struct {
		// LabelDefinitionID PATH parameter
		//
		// Label ID
		LabelDefinitionID uint64 `json:",string"`
	}

	LabelDefinitionUpdate struct {
		// LabelDefinitionID PATH parameter
		//
		// Label ID
		LabelDefinitionID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name shown on the label
		Name string

		// Color POST parameter
		//
		// Colour, one of the catalogue hues
		Color string

		// Icon POST parameter
		//
		// Icon, a PrimeIcons class such as "pi pi-flag"
		Icon string

		// Description POST parameter
		//
		// Description
		Description string

		// UpdatedAt POST parameter
		//
		// Last update (used for stale data check)
		UpdatedAt *time.Time
	}

	LabelDefinitionDelete struct {
		// LabelDefinitionID PATH parameter
		//
		// Label ID
		LabelDefinitionID uint64 `json:",string"`
	}
)

// NewLabelDefinitionList request
func NewLabelDefinitionList() *LabelDefinitionList {
	return &LabelDefinitionList{}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"query":             r.Query,
		"labelDefinitionID": r.LabelDefinitionID,
		"projectID":         r.ProjectID,
		"includeGlobal":     r.IncludeGlobal,
		"globalOnly":        r.GlobalOnly,
		"key":               r.Key,
		"deleted":           r.Deleted,
		"limit":             r.Limit,
		"incTotal":          r.IncTotal,
		"pageCursor":        r.PageCursor,
		"sort":              r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetLabelDefinitionID() []string {
	return r.LabelDefinitionID
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetIncludeGlobal() bool {
	return r.IncludeGlobal
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetGlobalOnly() bool {
	return r.GlobalOnly
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetKey() []string {
	return r.Key
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *LabelDefinitionList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["labelDefinitionID[]"]; ok {
			r.LabelDefinitionID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["labelDefinitionID"]; ok {
			r.LabelDefinitionID, err = val, nil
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
		if val, ok := tmp["includeGlobal"]; ok && len(val) > 0 {
			r.IncludeGlobal, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["globalOnly"]; ok && len(val) > 0 {
			r.GlobalOnly, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["key[]"]; ok {
			r.Key, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["key"]; ok {
			r.Key, err = val, nil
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

// NewLabelDefinitionCreate request
func NewLabelDefinitionCreate() *LabelDefinitionCreate {
	return &LabelDefinitionCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":   r.ProjectID,
		"name":        r.Name,
		"key":         r.Key,
		"color":       r.Color,
		"icon":        r.Icon,
		"description": r.Description,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionCreate) GetKey() string {
	return r.Key
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionCreate) GetColor() string {
	return r.Color
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionCreate) GetDescription() string {
	return r.Description
}

// Fill processes request and fills internal variables
func (r *LabelDefinitionCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["projectID"]; ok && len(val) > 0 {
				r.ProjectID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["key"]; ok && len(val) > 0 {
				r.Key, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["icon"]; ok && len(val) > 0 {
				r.Icon, err = val[0], nil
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
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["key"]; ok && len(val) > 0 {
			r.Key, err = val[0], nil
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

		if val, ok := req.Form["icon"]; ok && len(val) > 0 {
			r.Icon, err = val[0], nil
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
	}

	return err
}

// NewLabelDefinitionRead request
func NewLabelDefinitionRead() *LabelDefinitionRead {
	return &LabelDefinitionRead{}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"labelDefinitionID": r.LabelDefinitionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionRead) GetLabelDefinitionID() uint64 {
	return r.LabelDefinitionID
}

// Fill processes request and fills internal variables
func (r *LabelDefinitionRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "labelDefinitionID")
		r.LabelDefinitionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewLabelDefinitionUpdate request
func NewLabelDefinitionUpdate() *LabelDefinitionUpdate {
	return &LabelDefinitionUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"labelDefinitionID": r.LabelDefinitionID,
		"name":              r.Name,
		"color":             r.Color,
		"icon":              r.Icon,
		"description":       r.Description,
		"updatedAt":         r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionUpdate) GetLabelDefinitionID() uint64 {
	return r.LabelDefinitionID
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionUpdate) GetColor() string {
	return r.Color
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionUpdate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *LabelDefinitionUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["color"]; ok && len(val) > 0 {
				r.Color, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["description"]; ok && len(val) > 0 {
				r.Description, err = val[0], nil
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

		if val, ok := req.Form["color"]; ok && len(val) > 0 {
			r.Color, err = val[0], nil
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

		if val, ok := req.Form["description"]; ok && len(val) > 0 {
			r.Description, err = val[0], nil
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

		val = chi.URLParam(req, "labelDefinitionID")
		r.LabelDefinitionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewLabelDefinitionDelete request
func NewLabelDefinitionDelete() *LabelDefinitionDelete {
	return &LabelDefinitionDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"labelDefinitionID": r.LabelDefinitionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LabelDefinitionDelete) GetLabelDefinitionID() uint64 {
	return r.LabelDefinitionID
}

// Fill processes request and fills internal variables
func (r *LabelDefinitionDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "labelDefinitionID")
		r.LabelDefinitionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
