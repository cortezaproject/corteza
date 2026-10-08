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
	ChartColorSchemeList struct {
		// ProjectID GET parameter
		//
		// Project whose own schemes to include besides the shared ones
		ProjectID uint64 `json:",string"`
	}

	ChartColorSchemeCreate struct {
		// Name POST parameter
		//
		// Name
		Name string

		// Colors POST parameter
		//
		// Hex colours, in the order series take them
		Colors []string

		// ProjectID POST parameter
		//
		// Project to tie the scheme to; omit for a scheme every namespace sees
		ProjectID uint64 `json:",string"`
	}

	ChartColorSchemeUpdate struct {
		// SchemeID PATH parameter
		//
		// Scheme ID
		SchemeID string

		// Name POST parameter
		//
		// Name
		Name string

		// Colors POST parameter
		//
		// Hex colours, in the order series take them
		Colors []string
	}

	ChartColorSchemeDelete struct {
		// SchemeID PATH parameter
		//
		// Scheme ID
		SchemeID string
	}
)

// NewChartColorSchemeList request
func NewChartColorSchemeList() *ChartColorSchemeList {
	return &ChartColorSchemeList{}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeList) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ChartColorSchemeList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewChartColorSchemeCreate request
func NewChartColorSchemeCreate() *ChartColorSchemeCreate {
	return &ChartColorSchemeCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"name":      r.Name,
		"colors":    r.Colors,
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeCreate) GetColors() []string {
	return r.Colors
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ChartColorSchemeCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["projectID"]; ok && len(val) > 0 {
				r.ProjectID, err = payload.ParseUint64(val[0]), nil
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

		//if val, ok := req.Form["colors[]"]; ok && len(val) > 0  {
		//    r.Colors, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewChartColorSchemeUpdate request
func NewChartColorSchemeUpdate() *ChartColorSchemeUpdate {
	return &ChartColorSchemeUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"schemeID": r.SchemeID,
		"name":     r.Name,
		"colors":   r.Colors,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeUpdate) GetSchemeID() string {
	return r.SchemeID
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeUpdate) GetColors() []string {
	return r.Colors
}

// Fill processes request and fills internal variables
func (r *ChartColorSchemeUpdate) Fill(req *http.Request) (err error) {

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

		//if val, ok := req.Form["colors[]"]; ok && len(val) > 0  {
		//    r.Colors, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "schemeID")
		r.SchemeID, err = val, nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewChartColorSchemeDelete request
func NewChartColorSchemeDelete() *ChartColorSchemeDelete {
	return &ChartColorSchemeDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"schemeID": r.SchemeID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ChartColorSchemeDelete) GetSchemeID() string {
	return r.SchemeID
}

// Fill processes request and fills internal variables
func (r *ChartColorSchemeDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "schemeID")
		r.SchemeID, err = val, nil
		if err != nil {
			return err
		}

	}

	return err
}
