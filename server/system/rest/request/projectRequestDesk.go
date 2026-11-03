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
	ProjectRequestDeskList struct {
		// ProjectID GET parameter
		//
		// Only this project's chain (any of its versions)
		ProjectID uint64 `json:",string"`

		// VersionID GET parameter
		//
		// Only those tagged with this version of projectID: raised on it, or carried over to it
		VersionID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the title)
		Query string

		// Type GET parameter
		//
		// Request type (incident|feature_request|privacy_request|task|review|issue_backlog)
		Type string

		// Status GET parameter
		//
		// Status filter
		Status []string

		// Priority GET parameter
		//
		// Priority filter (critical|high|medium|low)
		Priority []string

		// Queue GET parameter
		//
		// Service Desk queue filter (first_line, ai_behaviour, …)
		Queue string

		// AssigneeID GET parameter
		//
		// Filter by assignee (user ID)
		AssigneeID uint64 `json:",string"`

		// WorkerID GET parameter
		//
		// Only those this user works: as assignee or collaborator
		WorkerID uint64 `json:",string"`

		// WatcherID GET parameter
		//
		// Only those this user watches
		WatcherID uint64 `json:",string"`

		// SlaHot GET parameter
		//
		// Only those whose running service level clock is at 75% of its target or past it
		SlaHot bool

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

	ProjectRequestDeskApprovals struct {
	}
)

// NewProjectRequestDeskList request
func NewProjectRequestDeskList() *ProjectRequestDeskList {
	return &ProjectRequestDeskList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"versionID":  r.VersionID,
		"query":      r.Query,
		"type":       r.Type,
		"status":     r.Status,
		"priority":   r.Priority,
		"queue":      r.Queue,
		"assigneeID": r.AssigneeID,
		"workerID":   r.WorkerID,
		"watcherID":  r.WatcherID,
		"slaHot":     r.SlaHot,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetVersionID() uint64 {
	return r.VersionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetType() string {
	return r.Type
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetStatus() []string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetPriority() []string {
	return r.Priority
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetQueue() string {
	return r.Queue
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetAssigneeID() uint64 {
	return r.AssigneeID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetWorkerID() uint64 {
	return r.WorkerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetWatcherID() uint64 {
	return r.WatcherID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetSlaHot() bool {
	return r.SlaHot
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectRequestDeskList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["versionID"]; ok && len(val) > 0 {
			r.VersionID, err = payload.ParseUint64(val[0]), nil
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
		if val, ok := tmp["type"]; ok && len(val) > 0 {
			r.Type, err = val[0], nil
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
		if val, ok := tmp["priority[]"]; ok {
			r.Priority, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["priority"]; ok {
			r.Priority, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["queue"]; ok && len(val) > 0 {
			r.Queue, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["assigneeID"]; ok && len(val) > 0 {
			r.AssigneeID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["workerID"]; ok && len(val) > 0 {
			r.WorkerID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["watcherID"]; ok && len(val) > 0 {
			r.WatcherID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["slaHot"]; ok && len(val) > 0 {
			r.SlaHot, err = payload.ParseBool(val[0]), nil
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

// NewProjectRequestDeskApprovals request
func NewProjectRequestDeskApprovals() *ProjectRequestDeskApprovals {
	return &ProjectRequestDeskApprovals{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskApprovals) Auditable() map[string]interface{} {
	return map[string]interface{}{}
}

// Fill processes request and fills internal variables
func (r *ProjectRequestDeskApprovals) Fill(req *http.Request) (err error) {

	return err
}
