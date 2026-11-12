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
	McpSessionList struct {
		// BeforeSessionID GET parameter
		//
		// Only sessions older than this one
		BeforeSessionID uint64 `json:",string"`

		// Limit GET parameter
		//
		// How many sessions to return (default 30, at most 100)
		Limit uint

		// Status GET parameter
		//
		// Only sessions with one of these statuses: applied, readOnly, denied, failed
		Status []string

		// UserID GET parameter
		//
		// Only sessions these people authorised
		UserID []string

		// Client GET parameter
		//
		// Only sessions of these MCP clients
		Client []string

		// ProjectID GET parameter
		//
		// Only sessions with a call into these project chains, by root; 0 for calls naming no project
		ProjectID []string

		// From GET parameter
		//
		// Only sessions started at or after this time
		From *time.Time

		// Query GET parameter
		//
		// Only sessions whose MCP client or a tool names this, or held by a person whose name, email or handle holds it
		Query string

		// TraceID GET parameter
		//
		// Only the sessions of these action-log traces
		TraceID []string
	}

	McpSessionFacets struct {
	}

	McpSessionRead struct {
		// SessionID PATH parameter
		//
		// Session ID
		SessionID uint64 `json:",string"`
	}
)

// NewMcpSessionList request
func NewMcpSessionList() *McpSessionList {
	return &McpSessionList{}
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"beforeSessionID": r.BeforeSessionID,
		"limit":           r.Limit,
		"status":          r.Status,
		"userID":          r.UserID,
		"client":          r.Client,
		"projectID":       r.ProjectID,
		"from":            r.From,
		"query":           r.Query,
		"traceID":         r.TraceID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetBeforeSessionID() uint64 {
	return r.BeforeSessionID
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetStatus() []string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetUserID() []string {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetClient() []string {
	return r.Client
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetProjectID() []string {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetFrom() *time.Time {
	return r.From
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionList) GetTraceID() []string {
	return r.TraceID
}

// Fill processes request and fills internal variables
func (r *McpSessionList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["beforeSessionID"]; ok && len(val) > 0 {
			r.BeforeSessionID, err = payload.ParseUint64(val[0]), nil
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
		if val, ok := tmp["userID[]"]; ok {
			r.UserID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["userID"]; ok {
			r.UserID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["client[]"]; ok {
			r.Client, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["client"]; ok {
			r.Client, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectID[]"]; ok {
			r.ProjectID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectID"]; ok {
			r.ProjectID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["from"]; ok && len(val) > 0 {
			r.From, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["traceID[]"]; ok {
			r.TraceID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["traceID"]; ok {
			r.TraceID, err = val, nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewMcpSessionFacets request
func NewMcpSessionFacets() *McpSessionFacets {
	return &McpSessionFacets{}
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionFacets) Auditable() map[string]interface{} {
	return map[string]interface{}{}
}

// Fill processes request and fills internal variables
func (r *McpSessionFacets) Fill(req *http.Request) (err error) {

	return err
}

// NewMcpSessionRead request
func NewMcpSessionRead() *McpSessionRead {
	return &McpSessionRead{}
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"sessionID": r.SessionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r McpSessionRead) GetSessionID() uint64 {
	return r.SessionID
}

// Fill processes request and fills internal variables
func (r *McpSessionRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "sessionID")
		r.SessionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
