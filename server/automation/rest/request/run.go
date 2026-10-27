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
	RunList struct {
		// Kind GET parameter
		//
		// Filter by engine: taq, workflow or script
		Kind string

		// Script GET parameter
		//
		// Only the runs of this Corredor script, by name
		Script string

		// Status GET parameter
		//
		// Filter by status: running, waiting, completed, failed or cancelled
		Status []string

		// AutomationID GET parameter
		//
		// Filter by TAQ or workflow ID
		AutomationID uint64 `json:",string"`

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// IncTotal GET parameter
		//
		// Include total rows counter
		IncTotal bool

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string
	}

	RunRead struct {
		// RunID PATH parameter
		//
		// Run ID
		RunID uint64 `json:",string"`
	}
)

// NewRunList request
func NewRunList() *RunList {
	return &RunList{}
}

// Auditable returns all auditable/loggable parameters
func (r RunList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"kind":         r.Kind,
		"script":       r.Script,
		"status":       r.Status,
		"automationID": r.AutomationID,
		"limit":        r.Limit,
		"incTotal":     r.IncTotal,
		"pageCursor":   r.PageCursor,
	}
}

// Auditable returns all auditable/loggable parameters
func (r RunList) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r RunList) GetScript() string {
	return r.Script
}

// Auditable returns all auditable/loggable parameters
func (r RunList) GetStatus() []string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r RunList) GetAutomationID() uint64 {
	return r.AutomationID
}

// Auditable returns all auditable/loggable parameters
func (r RunList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r RunList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r RunList) GetPageCursor() string {
	return r.PageCursor
}

// Fill processes request and fills internal variables
func (r *RunList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["script"]; ok && len(val) > 0 {
			r.Script, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["status[]"]; ok {
			r.Status, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["status"]; ok {
			r.Status, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["automationID"]; ok && len(val) > 0 {
			r.AutomationID, err = payload.ParseUint64(val[0]), nil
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
	}

	return err
}

// NewRunRead request
func NewRunRead() *RunRead {
	return &RunRead{}
}

// Auditable returns all auditable/loggable parameters
func (r RunRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"runID": r.RunID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r RunRead) GetRunID() uint64 {
	return r.RunID
}

// Fill processes request and fills internal variables
func (r *RunRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "runID")
		r.RunID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
