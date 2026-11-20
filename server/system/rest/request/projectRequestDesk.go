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

		// Channel GET parameter
		//
		// Only those received by this intake channel
		Channel string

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

		// Untriaged GET parameter
		//
		// Only those awaiting triage: filed by a rule, an agent, the API or an automation and not yet confirmed
		Untriaged bool

		// ResolvedAfter GET parameter
		//
		// Only those resolved at or after this time
		ResolvedAfter *time.Time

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

	ProjectRequestDeskOverview struct {
	}

	ProjectRequestDeskSettings struct {
		// Sla POST parameter
		//
		// Service levels: targets by priority, warning percent, which waits pause
		Sla types.DeskSLASettings

		// Queues POST parameter
		//
		// Each queue's owner and next review, by the queue
		Queues map[string]types.DeskQueueSettings

		// Advisor POST parameter
		//
		// The triage advisor: on, and the LLM provider and model it runs on (none: the default provider); kept when not sent
		Advisor *types.DeskAdvisorSettings

		// Approvals POST parameter
		//
		// Gate request decision targets: normalDays (1, 2, 3, 5 or 10) and emergencyHours (1, 2, 4 or 8); kept when not sent
		Approvals *types.DeskApprovalSettings

		// Intake POST parameter
		//
		// Intake channels New request offers: id, name, enabled and liveContact each; at least one enabled, and one used by a request cannot be removed; kept when not sent
		Intake *types.DeskIntakeSettings

		// Reason POST parameter
		//
		// Why the settings change
		Reason string
	}
)

// NewProjectRequestDeskList request
func NewProjectRequestDeskList() *ProjectRequestDeskList {
	return &ProjectRequestDeskList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":     r.ProjectID,
		"versionID":     r.VersionID,
		"query":         r.Query,
		"type":          r.Type,
		"status":        r.Status,
		"priority":      r.Priority,
		"queue":         r.Queue,
		"channel":       r.Channel,
		"assigneeID":    r.AssigneeID,
		"workerID":      r.WorkerID,
		"watcherID":     r.WatcherID,
		"slaHot":        r.SlaHot,
		"untriaged":     r.Untriaged,
		"resolvedAfter": r.ResolvedAfter,
		"limit":         r.Limit,
		"incTotal":      r.IncTotal,
		"pageCursor":    r.PageCursor,
		"sort":          r.Sort,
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
func (r ProjectRequestDeskList) GetChannel() string {
	return r.Channel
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
func (r ProjectRequestDeskList) GetUntriaged() bool {
	return r.Untriaged
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskList) GetResolvedAfter() *time.Time {
	return r.ResolvedAfter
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
		if val, ok := tmp["channel"]; ok && len(val) > 0 {
			r.Channel, err = val[0], nil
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
		if val, ok := tmp["untriaged"]; ok && len(val) > 0 {
			r.Untriaged, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["resolvedAfter"]; ok && len(val) > 0 {
			r.ResolvedAfter, err = payload.ParseISODatePtrWithErr(val[0])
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

// NewProjectRequestDeskOverview request
func NewProjectRequestDeskOverview() *ProjectRequestDeskOverview {
	return &ProjectRequestDeskOverview{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskOverview) Auditable() map[string]interface{} {
	return map[string]interface{}{}
}

// Fill processes request and fills internal variables
func (r *ProjectRequestDeskOverview) Fill(req *http.Request) (err error) {

	return err
}

// NewProjectRequestDeskSettings request
func NewProjectRequestDeskSettings() *ProjectRequestDeskSettings {
	return &ProjectRequestDeskSettings{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskSettings) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"sla":       r.Sla,
		"queues":    r.Queues,
		"advisor":   r.Advisor,
		"approvals": r.Approvals,
		"intake":    r.Intake,
		"reason":    r.Reason,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskSettings) GetSla() types.DeskSLASettings {
	return r.Sla
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskSettings) GetQueues() map[string]types.DeskQueueSettings {
	return r.Queues
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskSettings) GetAdvisor() *types.DeskAdvisorSettings {
	return r.Advisor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskSettings) GetApprovals() *types.DeskApprovalSettings {
	return r.Approvals
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskSettings) GetIntake() *types.DeskIntakeSettings {
	return r.Intake
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDeskSettings) GetReason() string {
	return r.Reason
}

// Fill processes request and fills internal variables
func (r *ProjectRequestDeskSettings) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["sla[]"]; ok {
				r.Sla, err = types.ParseDeskSLASettings(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["sla"]; ok {
				r.Sla, err = types.ParseDeskSLASettings(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["queues[]"]; ok {
				r.Queues, err = types.ParseDeskQueues(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["queues"]; ok {
				r.Queues, err = types.ParseDeskQueues(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["advisor[]"]; ok {
				r.Advisor, err = types.ParseDeskAdvisor(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["advisor"]; ok {
				r.Advisor, err = types.ParseDeskAdvisor(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["approvals[]"]; ok {
				r.Approvals, err = types.ParseDeskApprovals(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["approvals"]; ok {
				r.Approvals, err = types.ParseDeskApprovals(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["intake[]"]; ok {
				r.Intake, err = types.ParseDeskIntake(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["intake"]; ok {
				r.Intake, err = types.ParseDeskIntake(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["reason"]; ok && len(val) > 0 {
				r.Reason, err = val[0], nil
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

		if val, ok := req.Form["sla[]"]; ok {
			r.Sla, err = types.ParseDeskSLASettings(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["sla"]; ok {
			r.Sla, err = types.ParseDeskSLASettings(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["queues[]"]; ok {
			r.Queues, err = types.ParseDeskQueues(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["queues"]; ok {
			r.Queues, err = types.ParseDeskQueues(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["advisor[]"]; ok {
			r.Advisor, err = types.ParseDeskAdvisor(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["advisor"]; ok {
			r.Advisor, err = types.ParseDeskAdvisor(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["approvals[]"]; ok {
			r.Approvals, err = types.ParseDeskApprovals(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["approvals"]; ok {
			r.Approvals, err = types.ParseDeskApprovals(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["intake[]"]; ok {
			r.Intake, err = types.ParseDeskIntake(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["intake"]; ok {
			r.Intake, err = types.ParseDeskIntake(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["reason"]; ok && len(val) > 0 {
			r.Reason, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	return err
}
