package types

import (
	"encoding/json"
	"fmt"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectRequestFilter is the hand-written counterpart of the
	// filter.struct block in system/project_request.cue.
	ProjectRequestFilter struct {
		ProjectRequestID []uint64 `json:"projectRequestID"`
		TenantID         uint64   `json:"tenantID,string,omitempty"`
		ProjectID        uint64   `json:"projectID,string,omitempty"`
		RevisionID       uint64   `json:"revisionID,string,omitempty"`
		// Only those tagged with this version: raised on it, or carried over
		// to it. The service turns it into RevisionIDs and LastRevisionIDs.
		VersionID       uint64   `json:"versionID,string,omitempty"`
		RevisionIDs     []uint64 `json:"-"`
		LastRevisionIDs []uint64 `json:"-"`
		Type            string   `json:"type,omitempty"`
		Status          []string `json:"status,omitempty"`
		AssigneeID      uint64   `json:"assigneeID,string,omitempty"`
		RuleID          uint64   `json:"ruleID,string,omitempty"`
		FiringID        uint64   `json:"firingID,string,omitempty"`
		Query           string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectRequest) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

const (
	ProjectRequestIncident       = "incident"
	ProjectRequestFeature        = "feature_request"
	ProjectRequestPrivacy        = "privacy_request"
	ProjectRequestTask           = "task"
	ProjectRequestReview         = "review"
	ProjectRequestBacklog        = "issue_backlog"
	ProjectRequestStatusNew      = "new"
	ProjectRequestStatusAssigned = "assigned"
	ProjectRequestStatusResolved = "resolved"
	ProjectRequestStatusClosed   = "closed"
)

var (
	// ProjectRequestTypes are the request types, each with the reference
	// prefix it is numbered under and the Manage section it is shown in.
	ProjectRequestTypes = map[string]struct{ Prefix, Section string }{
		ProjectRequestIncident: {"INC", "manage.incidents"},
		ProjectRequestFeature:  {"FR", "manage.features"},
		ProjectRequestPrivacy:  {"PRV", "manage.privacy"},
		ProjectRequestTask:     {"TSK", "manage.tasks"},
		ProjectRequestReview:   {"REV", "manage.reviews"},
		ProjectRequestBacklog:  {"BLG", "manage.backlog"},
	}

	// ProjectRequestStatuses in the order a request moves through them.
	ProjectRequestStatuses = []string{
		ProjectRequestStatusNew, "assigned", "in_progress", "waiting_customer",
		"waiting_third_party", ProjectRequestStatusResolved, ProjectRequestStatusClosed,
	}

	// ProjectRequestOpenStatuses are those of a request still being worked.
	ProjectRequestOpenStatuses = ProjectRequestStatuses[:5]

	ProjectRequestPriorities = []string{"critical", "high", "medium", "low"}
	ProjectRequestSources    = []string{"portal", "api", "email", "monitoring", "automation", "agent", "import"}

	// ProjectRequestFields are, by type, the canonical fields it adds to the
	// envelope with the values each allows; nil allows any text.
	ProjectRequestFields = map[string]map[string][]string{
		ProjectRequestIncident: {
			"incident_category": {
				"availability", "data_quality", "safety", "security", "privacy",
				"bias_or_discrimination", "oversight", "transparency",
			},
			"service_or_component":     nil,
			"environment":              {"production", "staging", "development"},
			"impact":                   {"widespread", "multiple_users", "single_user", "no_user_impact"},
			"urgency":                  {"high", "medium", "low"},
			"severity":                 {"critical_serious", "major", "minor", "cosmetic"},
			"detection_method":         {"monitoring_rule", "user_report", "agent", "manual_review", "third_party"},
			"detected_at":              nil,
			"affected_users":           nil,
			"affected_data_categories": nil,
		},
		ProjectRequestFeature: {
			"category": {
				"safeguard", "oversight_control", "logging_and_audit", "reporting",
				"data_quality", "user_experience", "other",
			},
			"product_area": {
				"pages", "modules", "agents", "chatbots", "automations", "reporting", "platform",
			},
			"component":           nil,
			"problem_statement":   nil,
			"desired_outcome":     nil,
			"affected_user_roles": nil,
			"business_value": {
				"risk_reduction", "compliance_obligation", "user_experience",
				"revenue_or_retention", "efficiency",
			},
			"acceptance_criteria":        nil,
			"target_release":             nil,
			"ai_governance_implications": nil,
		},
		ProjectRequestTask: {
			"task_type": {
				"investigation", "remediation", "verification", "documentation", "communication",
			},
			"objective":           nil,
			"instructions":        nil,
			"start_at":            nil,
			"estimated_effort":    nil,
			"acceptance_criteria": nil,
			"approval_required":   {"not_required", "required"},
		},
	}
)

// RevisionRef is the version the request was raised on; it implements
// actionlog.RevisionResourcer.
func (r ProjectRequest) RevisionRef() uint64 {
	return r.RevisionID
}

// LastVersion is the newest version the request is tagged with.
func (r ProjectRequest) LastVersion() uint64 {
	if r.LastRevisionID != 0 {
		return r.LastRevisionID
	}
	return r.RevisionID
}

// Ref is the request's reference, e.g. "INC-0001".
func (r ProjectRequest) Ref() string {
	return fmt.Sprintf("%s-%04d", ProjectRequestTypes[r.Type].Prefix, r.RefNo)
}

// Section is the Manage section the request is shown in.
func (r ProjectRequest) Section() string {
	return ProjectRequestTypes[r.Type].Section
}

// Resolved reports whether the request is no longer being worked.
func (r ProjectRequest) Resolved() bool {
	return r.Status == ProjectRequestStatusResolved || r.Status == ProjectRequestStatusClosed
}

// ParseProjectRequestFields reads the fields of a request from their JSON
// object form.
func ParseProjectRequestFields(ss []string) (m map[string]string, err error) {
	if len(ss) == 0 || ss[0] == "" {
		return nil, nil
	}

	return m, json.Unmarshal([]byte(ss[0]), &m)
}
