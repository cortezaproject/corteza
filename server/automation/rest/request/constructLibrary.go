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
	ConstructLibraryFunctions struct {
		// ProjectID GET parameter
		//
		// Offer only the configured connections of this project; 0 offers the ones outside projects
		ProjectID uint64 `json:",string"`
	}

	ConstructLibraryTriggers struct {
		// ProjectID GET parameter
		//
		// Offer only the configured connections of this project; 0 offers the ones outside projects
		ProjectID uint64 `json:",string"`
	}
)

// NewConstructLibraryFunctions request
func NewConstructLibraryFunctions() *ConstructLibraryFunctions {
	return &ConstructLibraryFunctions{}
}

// Auditable returns all auditable/loggable parameters
func (r ConstructLibraryFunctions) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConstructLibraryFunctions) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ConstructLibraryFunctions) Fill(req *http.Request) (err error) {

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

// NewConstructLibraryTriggers request
func NewConstructLibraryTriggers() *ConstructLibraryTriggers {
	return &ConstructLibraryTriggers{}
}

// Auditable returns all auditable/loggable parameters
func (r ConstructLibraryTriggers) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConstructLibraryTriggers) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ConstructLibraryTriggers) Fill(req *http.Request) (err error) {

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
