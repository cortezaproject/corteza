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
	ProjectRequestList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the title)
		Query string

		// Type GET parameter
		//
		// Request type (incident|feature_request|privacy_request|task|review|issue_backlog)
		Type string

		// RevisionID GET parameter
		//
		// Only those raised on this version
		RevisionID uint64 `json:",string"`

		// VersionID GET parameter
		//
		// Only those tagged with this version: raised on it, or carried over to it by a publish
		VersionID uint64 `json:",string"`

		// Status GET parameter
		//
		// Status filter
		Status []string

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

		// RuleID GET parameter
		//
		// Only those a monitoring rule opened
		RuleID uint64 `json:",string"`

		// FiringID GET parameter
		//
		// Only those one firing opened
		FiringID uint64 `json:",string"`

		// ParentID GET parameter
		//
		// Only the backlog items of this request
		ParentID uint64 `json:",string"`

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

	ProjectRequestCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Type POST parameter
		//
		// Request type (incident|feature_request|privacy_request|task|review|issue_backlog)
		Type string

		// RevisionID POST parameter
		//
		// The version it is raised on (default: the project version in the path)
		RevisionID uint64 `json:",string"`

		// Title POST parameter
		//
		// One line a service desk could read at a glance
		Title string

		// Description POST parameter
		//
		// What happened or what is being asked for
		Description string

		// Status POST parameter
		//
		// Status (new|assigned|in_progress|waiting_customer|waiting_third_party|resolved|closed)
		Status string

		// Impact POST parameter
		//
		// Impact (high|medium|low); with urgency it sets the priority through the desk's impact × urgency table
		Impact string

		// Urgency POST parameter
		//
		// Urgency (high|medium|low); with impact it sets the priority through the desk's impact × urgency table
		Urgency string

		// Priority POST parameter
		//
		// Priority (critical|high|medium|low); sent without impact and urgency, the request gets the pair that gives it
		Priority string

		// Queue POST parameter
		//
		// Service Desk queue, one of its type's (first_line|ai_behaviour|problems for an incident, …); routed when left empty on create
		Queue string

		// Source POST parameter
		//
		// Where it came from (desk|portal|api|email|monitoring|automation|agent|import); a request logged with a channel is desk
		Source string

		// Channel POST parameter
		//
		// The intake channel it was received by, one of the desk's enabled ones (phone, walk_in, email, chat, …); a live-contact channel records the first response on creation
		Channel string

		// RequesterID POST parameter
		//
		// Who asked, when they are an end-user of the project (user ID)
		RequesterID uint64 `json:",string"`

		// RequesterName POST parameter
		//
		// Who asked, as typed, when they are not an end-user of the project
		RequesterName string

		// RequesterContact POST parameter
		//
		// How to reach who asked: a phone number or an email address
		RequesterContact string

		// AssigneeID POST parameter
		//
		// Assignee (user ID of a project member)
		AssigneeID uint64 `json:",string"`

		// RiskScenarioID POST parameter
		//
		// A risk scenario of the version it was raised on
		RiskScenarioID uint64 `json:",string"`

		// AiSystemID POST parameter
		//
		// An AI system of the version it was raised on
		AiSystemID uint64 `json:",string"`

		// DueAt POST parameter
		//
		// Fulfilment target
		DueAt *time.Time

		// Tags POST parameter
		//
		// Provider-neutral labels
		Tags []string

		// Fields POST parameter
		//
		// The fields its type adds, by canonical key (incident_category, severity, …)
		Fields map[string]string

		// Resolution POST parameter
		//
		// What was done and why it fixes it; required to resolve
		Resolution string

		// ParentID POST parameter
		//
		// For a backlog item: the request of the same project it belongs to
		ParentID uint64 `json:",string"`

		// Triaged POST parameter
		//
		// The caller classified it as it raised it; without this it waits in Triage
		Triaged bool
	}

	ProjectRequestRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`
	}

	ProjectRequestUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`

		// Title POST parameter
		//
		// One line a service desk could read at a glance
		Title string

		// Description POST parameter
		//
		// What happened or what is being asked for
		Description string

		// Status POST parameter
		//
		// Status (new|assigned|in_progress|waiting_customer|waiting_third_party|resolved|closed)
		Status string

		// Impact POST parameter
		//
		// Impact (high|medium|low); kept when left empty
		Impact string

		// Urgency POST parameter
		//
		// Urgency (high|medium|low); kept when left empty
		Urgency string

		// Priority POST parameter
		//
		// Priority (critical|high|medium|low); a new impact or urgency sets it, a new priority alone sets the pair that gives it
		Priority string

		// Queue POST parameter
		//
		// Service Desk queue, one of its type's (first_line|ai_behaviour|problems for an incident, …); kept when left empty
		Queue string

		// Source POST parameter
		//
		// Where it came from (desk|portal|api|email|monitoring|automation|agent|import); a request logged with a channel is desk
		Source string

		// Channel POST parameter
		//
		// The intake channel it was received by, one of the desk's enabled ones (phone, walk_in, email, chat, …); a live-contact channel records the first response on creation
		Channel string

		// RequesterID POST parameter
		//
		// Who asked, when they are an end-user of the project (user ID)
		RequesterID uint64 `json:",string"`

		// RequesterName POST parameter
		//
		// Who asked, as typed, when they are not an end-user of the project
		RequesterName string

		// RequesterContact POST parameter
		//
		// How to reach who asked: a phone number or an email address
		RequesterContact string

		// AssigneeID POST parameter
		//
		// Assignee (user ID of a project member)
		AssigneeID uint64 `json:",string"`

		// RiskScenarioID POST parameter
		//
		// A risk scenario of the version it was raised on
		RiskScenarioID uint64 `json:",string"`

		// AiSystemID POST parameter
		//
		// An AI system of the version it was raised on
		AiSystemID uint64 `json:",string"`

		// DueAt POST parameter
		//
		// Fulfilment target
		DueAt *time.Time

		// Tags POST parameter
		//
		// Provider-neutral labels
		Tags []string

		// Fields POST parameter
		//
		// The fields its type adds, by canonical key (incident_category, severity, …)
		Fields map[string]string

		// Resolution POST parameter
		//
		// What was done and why it fixes it; required to resolve
		Resolution string

		// Triaged POST parameter
		//
		// Takes it out of Triage: the caller has confirmed or reclassified it. Never puts one back
		Triaged bool

		// TriageReason POST parameter
		//
		// Why it has another priority than the triage advisor recommended; kept when left empty
		TriageReason string

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time
	}

	ProjectRequestDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`
	}

	ProjectRequestAssign struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID POST parameter
		//
		// Requests to assign
		RequestID []string

		// AssigneeID POST parameter
		//
		// The project member to assign (default: the caller)
		AssigneeID uint64 `json:",string"`

		// Triaged POST parameter
		//
		// Also confirm each one awaiting triage
		Triaged bool
	}

	ProjectRequestTriage struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID POST parameter
		//
		// Requests to confirm
		RequestID []string

		// Accept POST parameter
		//
		// Confirm each as the triage advisor recommends, where it recommended something
		Accept bool
	}

	ProjectRequestAdvise struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`
	}

	ProjectRequestTimeline struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`
	}

	ProjectRequestPeople struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`
	}

	ProjectRequestAddPerson struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`

		// UserID POST parameter
		//
		// Who to add (default: the caller)
		UserID uint64 `json:",string"`

		// Kind POST parameter
		//
		// collaborator or watcher
		Kind string
	}

	ProjectRequestRemovePerson struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// Who to take off
		UserID uint64 `json:",string"`
	}

	ProjectRequestMessages struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`
	}

	ProjectRequestPostMessage struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`

		// Body POST parameter
		//
		// Rich text (HTML); mention spans name the people to notify
		Body string
	}

	ProjectRequestEditMessage struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID uint64 `json:",string"`

		// MessageID PATH parameter
		//
		// Message ID
		MessageID uint64 `json:",string"`

		// Body POST parameter
		//
		// Rich text (HTML); people mentioned for the first time are notified
		Body string
	}
)

// NewProjectRequestList request
func NewProjectRequestList() *ProjectRequestList {
	return &ProjectRequestList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"query":      r.Query,
		"type":       r.Type,
		"revisionID": r.RevisionID,
		"versionID":  r.VersionID,
		"status":     r.Status,
		"queue":      r.Queue,
		"channel":    r.Channel,
		"assigneeID": r.AssigneeID,
		"workerID":   r.WorkerID,
		"watcherID":  r.WatcherID,
		"slaHot":     r.SlaHot,
		"untriaged":  r.Untriaged,
		"ruleID":     r.RuleID,
		"firingID":   r.FiringID,
		"parentID":   r.ParentID,
		"deleted":    r.Deleted,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetType() string {
	return r.Type
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetRevisionID() uint64 {
	return r.RevisionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetVersionID() uint64 {
	return r.VersionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetStatus() []string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetQueue() string {
	return r.Queue
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetChannel() string {
	return r.Channel
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetAssigneeID() uint64 {
	return r.AssigneeID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetWorkerID() uint64 {
	return r.WorkerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetWatcherID() uint64 {
	return r.WatcherID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetSlaHot() bool {
	return r.SlaHot
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetUntriaged() bool {
	return r.Untriaged
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetRuleID() uint64 {
	return r.RuleID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetFiringID() uint64 {
	return r.FiringID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetParentID() uint64 {
	return r.ParentID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectRequestList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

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
		if val, ok := tmp["revisionID"]; ok && len(val) > 0 {
			r.RevisionID, err = payload.ParseUint64(val[0]), nil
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
		if val, ok := tmp["ruleID"]; ok && len(val) > 0 {
			r.RuleID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["firingID"]; ok && len(val) > 0 {
			r.FiringID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["parentID"]; ok && len(val) > 0 {
			r.ParentID, err = payload.ParseUint64(val[0]), nil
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

// NewProjectRequestCreate request
func NewProjectRequestCreate() *ProjectRequestCreate {
	return &ProjectRequestCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":        r.ProjectID,
		"type":             r.Type,
		"revisionID":       r.RevisionID,
		"title":            r.Title,
		"description":      r.Description,
		"status":           r.Status,
		"impact":           r.Impact,
		"urgency":          r.Urgency,
		"priority":         r.Priority,
		"queue":            r.Queue,
		"source":           r.Source,
		"channel":          r.Channel,
		"requesterID":      r.RequesterID,
		"requesterName":    r.RequesterName,
		"requesterContact": r.RequesterContact,
		"assigneeID":       r.AssigneeID,
		"riskScenarioID":   r.RiskScenarioID,
		"aiSystemID":       r.AiSystemID,
		"dueAt":            r.DueAt,
		"tags":             r.Tags,
		"fields":           r.Fields,
		"resolution":       r.Resolution,
		"parentID":         r.ParentID,
		"triaged":          r.Triaged,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetType() string {
	return r.Type
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetRevisionID() uint64 {
	return r.RevisionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetImpact() string {
	return r.Impact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetUrgency() string {
	return r.Urgency
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetPriority() string {
	return r.Priority
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetQueue() string {
	return r.Queue
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetSource() string {
	return r.Source
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetChannel() string {
	return r.Channel
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetRequesterID() uint64 {
	return r.RequesterID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetRequesterName() string {
	return r.RequesterName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetRequesterContact() string {
	return r.RequesterContact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetAssigneeID() uint64 {
	return r.AssigneeID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetDueAt() *time.Time {
	return r.DueAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetTags() []string {
	return r.Tags
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetFields() map[string]string {
	return r.Fields
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetResolution() string {
	return r.Resolution
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetParentID() uint64 {
	return r.ParentID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestCreate) GetTriaged() bool {
	return r.Triaged
}

// Fill processes request and fills internal variables
func (r *ProjectRequestCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["type"]; ok && len(val) > 0 {
				r.Type, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["revisionID"]; ok && len(val) > 0 {
				r.RevisionID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["impact"]; ok && len(val) > 0 {
				r.Impact, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["urgency"]; ok && len(val) > 0 {
				r.Urgency, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["priority"]; ok && len(val) > 0 {
				r.Priority, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["queue"]; ok && len(val) > 0 {
				r.Queue, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["source"]; ok && len(val) > 0 {
				r.Source, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["channel"]; ok && len(val) > 0 {
				r.Channel, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requesterID"]; ok && len(val) > 0 {
				r.RequesterID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requesterName"]; ok && len(val) > 0 {
				r.RequesterName, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requesterContact"]; ok && len(val) > 0 {
				r.RequesterContact, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["assigneeID"]; ok && len(val) > 0 {
				r.AssigneeID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["riskScenarioID"]; ok && len(val) > 0 {
				r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["aiSystemID"]; ok && len(val) > 0 {
				r.AiSystemID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dueAt"]; ok && len(val) > 0 {
				r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fields[]"]; ok {
				r.Fields, err = types.ParseProjectRequestFields(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["fields"]; ok {
				r.Fields, err = types.ParseProjectRequestFields(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["resolution"]; ok && len(val) > 0 {
				r.Resolution, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["parentID"]; ok && len(val) > 0 {
				r.ParentID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["triaged"]; ok && len(val) > 0 {
				r.Triaged, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["type"]; ok && len(val) > 0 {
			r.Type, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["revisionID"]; ok && len(val) > 0 {
			r.RevisionID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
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

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["impact"]; ok && len(val) > 0 {
			r.Impact, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["urgency"]; ok && len(val) > 0 {
			r.Urgency, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["priority"]; ok && len(val) > 0 {
			r.Priority, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["queue"]; ok && len(val) > 0 {
			r.Queue, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["source"]; ok && len(val) > 0 {
			r.Source, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["channel"]; ok && len(val) > 0 {
			r.Channel, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requesterID"]; ok && len(val) > 0 {
			r.RequesterID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requesterName"]; ok && len(val) > 0 {
			r.RequesterName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requesterContact"]; ok && len(val) > 0 {
			r.RequesterContact, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["assigneeID"]; ok && len(val) > 0 {
			r.AssigneeID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["riskScenarioID"]; ok && len(val) > 0 {
			r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["aiSystemID"]; ok && len(val) > 0 {
			r.AiSystemID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["dueAt"]; ok && len(val) > 0 {
			r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["tags[]"]; ok && len(val) > 0  {
		//    r.Tags, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["fields[]"]; ok {
			r.Fields, err = types.ParseProjectRequestFields(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["fields"]; ok {
			r.Fields, err = types.ParseProjectRequestFields(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["resolution"]; ok && len(val) > 0 {
			r.Resolution, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["parentID"]; ok && len(val) > 0 {
			r.ParentID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["triaged"]; ok && len(val) > 0 {
			r.Triaged, err = payload.ParseBool(val[0]), nil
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

// NewProjectRequestRead request
func NewProjectRequestRead() *ProjectRequestRead {
	return &ProjectRequestRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestRead) GetRequestID() uint64 {
	return r.RequestID
}

// Fill processes request and fills internal variables
func (r *ProjectRequestRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestUpdate request
func NewProjectRequestUpdate() *ProjectRequestUpdate {
	return &ProjectRequestUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":        r.ProjectID,
		"requestID":        r.RequestID,
		"title":            r.Title,
		"description":      r.Description,
		"status":           r.Status,
		"impact":           r.Impact,
		"urgency":          r.Urgency,
		"priority":         r.Priority,
		"queue":            r.Queue,
		"source":           r.Source,
		"channel":          r.Channel,
		"requesterID":      r.RequesterID,
		"requesterName":    r.RequesterName,
		"requesterContact": r.RequesterContact,
		"assigneeID":       r.AssigneeID,
		"riskScenarioID":   r.RiskScenarioID,
		"aiSystemID":       r.AiSystemID,
		"dueAt":            r.DueAt,
		"tags":             r.Tags,
		"fields":           r.Fields,
		"resolution":       r.Resolution,
		"triaged":          r.Triaged,
		"triageReason":     r.TriageReason,
		"updatedAt":        r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetRequestID() uint64 {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetImpact() string {
	return r.Impact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetUrgency() string {
	return r.Urgency
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetPriority() string {
	return r.Priority
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetQueue() string {
	return r.Queue
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetSource() string {
	return r.Source
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetChannel() string {
	return r.Channel
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetRequesterID() uint64 {
	return r.RequesterID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetRequesterName() string {
	return r.RequesterName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetRequesterContact() string {
	return r.RequesterContact
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetAssigneeID() uint64 {
	return r.AssigneeID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetDueAt() *time.Time {
	return r.DueAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetTags() []string {
	return r.Tags
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetFields() map[string]string {
	return r.Fields
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetResolution() string {
	return r.Resolution
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetTriaged() bool {
	return r.Triaged
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetTriageReason() string {
	return r.TriageReason
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectRequestUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["impact"]; ok && len(val) > 0 {
				r.Impact, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["urgency"]; ok && len(val) > 0 {
				r.Urgency, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["priority"]; ok && len(val) > 0 {
				r.Priority, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["queue"]; ok && len(val) > 0 {
				r.Queue, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["source"]; ok && len(val) > 0 {
				r.Source, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["channel"]; ok && len(val) > 0 {
				r.Channel, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requesterID"]; ok && len(val) > 0 {
				r.RequesterID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requesterName"]; ok && len(val) > 0 {
				r.RequesterName, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requesterContact"]; ok && len(val) > 0 {
				r.RequesterContact, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["assigneeID"]; ok && len(val) > 0 {
				r.AssigneeID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["riskScenarioID"]; ok && len(val) > 0 {
				r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["aiSystemID"]; ok && len(val) > 0 {
				r.AiSystemID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dueAt"]; ok && len(val) > 0 {
				r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fields[]"]; ok {
				r.Fields, err = types.ParseProjectRequestFields(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["fields"]; ok {
				r.Fields, err = types.ParseProjectRequestFields(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["resolution"]; ok && len(val) > 0 {
				r.Resolution, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["triaged"]; ok && len(val) > 0 {
				r.Triaged, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["triageReason"]; ok && len(val) > 0 {
				r.TriageReason, err = val[0], nil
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

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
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

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["impact"]; ok && len(val) > 0 {
			r.Impact, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["urgency"]; ok && len(val) > 0 {
			r.Urgency, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["priority"]; ok && len(val) > 0 {
			r.Priority, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["queue"]; ok && len(val) > 0 {
			r.Queue, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["source"]; ok && len(val) > 0 {
			r.Source, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["channel"]; ok && len(val) > 0 {
			r.Channel, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requesterID"]; ok && len(val) > 0 {
			r.RequesterID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requesterName"]; ok && len(val) > 0 {
			r.RequesterName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requesterContact"]; ok && len(val) > 0 {
			r.RequesterContact, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["assigneeID"]; ok && len(val) > 0 {
			r.AssigneeID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["riskScenarioID"]; ok && len(val) > 0 {
			r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["aiSystemID"]; ok && len(val) > 0 {
			r.AiSystemID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["dueAt"]; ok && len(val) > 0 {
			r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["tags[]"]; ok && len(val) > 0  {
		//    r.Tags, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["fields[]"]; ok {
			r.Fields, err = types.ParseProjectRequestFields(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["fields"]; ok {
			r.Fields, err = types.ParseProjectRequestFields(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["resolution"]; ok && len(val) > 0 {
			r.Resolution, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["triaged"]; ok && len(val) > 0 {
			r.Triaged, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["triageReason"]; ok && len(val) > 0 {
			r.TriageReason, err = val[0], nil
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

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestDelete request
func NewProjectRequestDelete() *ProjectRequestDelete {
	return &ProjectRequestDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestDelete) GetRequestID() uint64 {
	return r.RequestID
}

// Fill processes request and fills internal variables
func (r *ProjectRequestDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestAssign request
func NewProjectRequestAssign() *ProjectRequestAssign {
	return &ProjectRequestAssign{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAssign) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"requestID":  r.RequestID,
		"assigneeID": r.AssigneeID,
		"triaged":    r.Triaged,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAssign) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAssign) GetRequestID() []string {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAssign) GetAssigneeID() uint64 {
	return r.AssigneeID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAssign) GetTriaged() bool {
	return r.Triaged
}

// Fill processes request and fills internal variables
func (r *ProjectRequestAssign) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["assigneeID"]; ok && len(val) > 0 {
				r.AssigneeID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["triaged"]; ok && len(val) > 0 {
				r.Triaged, err = payload.ParseBool(val[0]), nil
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

		//if val, ok := req.Form["requestID[]"]; ok && len(val) > 0  {
		//    r.RequestID, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["assigneeID"]; ok && len(val) > 0 {
			r.AssigneeID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["triaged"]; ok && len(val) > 0 {
			r.Triaged, err = payload.ParseBool(val[0]), nil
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

// NewProjectRequestTriage request
func NewProjectRequestTriage() *ProjectRequestTriage {
	return &ProjectRequestTriage{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestTriage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
		"accept":    r.Accept,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestTriage) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestTriage) GetRequestID() []string {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestTriage) GetAccept() bool {
	return r.Accept
}

// Fill processes request and fills internal variables
func (r *ProjectRequestTriage) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["accept"]; ok && len(val) > 0 {
				r.Accept, err = payload.ParseBool(val[0]), nil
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

		//if val, ok := req.Form["requestID[]"]; ok && len(val) > 0  {
		//    r.RequestID, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["accept"]; ok && len(val) > 0 {
			r.Accept, err = payload.ParseBool(val[0]), nil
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

// NewProjectRequestAdvise request
func NewProjectRequestAdvise() *ProjectRequestAdvise {
	return &ProjectRequestAdvise{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAdvise) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAdvise) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAdvise) GetRequestID() uint64 {
	return r.RequestID
}

// Fill processes request and fills internal variables
func (r *ProjectRequestAdvise) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestTimeline request
func NewProjectRequestTimeline() *ProjectRequestTimeline {
	return &ProjectRequestTimeline{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestTimeline) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestTimeline) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestTimeline) GetRequestID() uint64 {
	return r.RequestID
}

// Fill processes request and fills internal variables
func (r *ProjectRequestTimeline) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestPeople request
func NewProjectRequestPeople() *ProjectRequestPeople {
	return &ProjectRequestPeople{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestPeople) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestPeople) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestPeople) GetRequestID() uint64 {
	return r.RequestID
}

// Fill processes request and fills internal variables
func (r *ProjectRequestPeople) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestAddPerson request
func NewProjectRequestAddPerson() *ProjectRequestAddPerson {
	return &ProjectRequestAddPerson{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAddPerson) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
		"userID":    r.UserID,
		"kind":      r.Kind,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAddPerson) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAddPerson) GetRequestID() uint64 {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAddPerson) GetUserID() uint64 {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestAddPerson) GetKind() string {
	return r.Kind
}

// Fill processes request and fills internal variables
func (r *ProjectRequestAddPerson) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["userID"]; ok && len(val) > 0 {
				r.UserID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["kind"]; ok && len(val) > 0 {
				r.Kind, err = val[0], nil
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

		if val, ok := req.Form["userID"]; ok && len(val) > 0 {
			r.UserID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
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

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestRemovePerson request
func NewProjectRequestRemovePerson() *ProjectRequestRemovePerson {
	return &ProjectRequestRemovePerson{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestRemovePerson) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
		"userID":    r.UserID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestRemovePerson) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestRemovePerson) GetRequestID() uint64 {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestRemovePerson) GetUserID() uint64 {
	return r.UserID
}

// Fill processes request and fills internal variables
func (r *ProjectRequestRemovePerson) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "userID")
		r.UserID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestMessages request
func NewProjectRequestMessages() *ProjectRequestMessages {
	return &ProjectRequestMessages{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestMessages) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestMessages) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestMessages) GetRequestID() uint64 {
	return r.RequestID
}

// Fill processes request and fills internal variables
func (r *ProjectRequestMessages) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestPostMessage request
func NewProjectRequestPostMessage() *ProjectRequestPostMessage {
	return &ProjectRequestPostMessage{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestPostMessage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
		"body":      r.Body,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestPostMessage) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestPostMessage) GetRequestID() uint64 {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestPostMessage) GetBody() string {
	return r.Body
}

// Fill processes request and fills internal variables
func (r *ProjectRequestPostMessage) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["body"]; ok && len(val) > 0 {
				r.Body, err = val[0], nil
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

		if val, ok := req.Form["body"]; ok && len(val) > 0 {
			r.Body, err = val[0], nil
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

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRequestEditMessage request
func NewProjectRequestEditMessage() *ProjectRequestEditMessage {
	return &ProjectRequestEditMessage{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestEditMessage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
		"messageID": r.MessageID,
		"body":      r.Body,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestEditMessage) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestEditMessage) GetRequestID() uint64 {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestEditMessage) GetMessageID() uint64 {
	return r.MessageID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRequestEditMessage) GetBody() string {
	return r.Body
}

// Fill processes request and fills internal variables
func (r *ProjectRequestEditMessage) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["body"]; ok && len(val) > 0 {
				r.Body, err = val[0], nil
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

		if val, ok := req.Form["body"]; ok && len(val) > 0 {
			r.Body, err = val[0], nil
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

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "messageID")
		r.MessageID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
