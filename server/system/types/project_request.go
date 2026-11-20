package types

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/weburl"
)

type (
	// ProjectRequestFilter is the hand-written counterpart of the
	// filter.struct block in system/project_request.cue.
	ProjectRequestFilter struct {
		ProjectRequestID []uint64 `json:"projectRequestID"`
		TenantID         uint64   `json:"tenantID,string,omitempty"`
		ProjectID        uint64   `json:"projectID,string,omitempty"`
		// narrows to items of any of these projects
		ProjectIDs []uint64 `json:"-"`
		RevisionID uint64   `json:"revisionID,string,omitempty"`
		// Only those tagged with this version: raised on it, or carried over
		// to it. The service turns it into RevisionIDs and LastRevisionIDs.
		VersionID       uint64   `json:"versionID,string,omitempty"`
		RevisionIDs     []uint64 `json:"-"`
		LastRevisionIDs []uint64 `json:"-"`
		Type            string   `json:"type,omitempty"`
		Status          []string `json:"status,omitempty"`
		Priority        []string `json:"priority,omitempty"`
		Queue           string   `json:"queue,omitempty"`
		Channel         string   `json:"channel,omitempty"`
		AssigneeID      uint64   `json:"assigneeID,string,omitempty"`
		// Only those this user works, as assignee or collaborator, and only
		// those this user watches.
		WorkerID  uint64 `json:"workerID,string,omitempty"`
		WatcherID uint64 `json:"watcherID,string,omitempty"`
		RuleID    uint64 `json:"ruleID,string,omitempty"`
		FiringID  uint64 `json:"firingID,string,omitempty"`
		// Only the backlog items of this request.
		ParentID uint64 `json:"parentID,string,omitempty"`
		// Only those whose running clock has reached its warning share or its
		// deadline, at the time of the search.
		SLAHot bool `json:"slaHot,omitempty"`
		// Only the one numbered this within its type; with Type, a reference.
		RefNo int `json:"refNo,omitempty"`
		// Only those awaiting triage.
		Untriaged bool `json:"untriaged,omitempty"`

		// Only those resolved at or after this time.
		ResolvedAfter *time.Time `json:"resolvedAfter,omitempty"`
		Query         string     `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`
		// Test requests: left out by default, the only ones when exclusive.
		Test filter.State `json:"test"`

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

	// ProjectRequestQueues are, by type, the Service Desk queues its requests
	// are worked in; the first takes what Route sends nowhere else.
	ProjectRequestQueues = map[string][]string{
		ProjectRequestIncident: {"first_line", "ai_behaviour", "problems"},
		ProjectRequestFeature:  {"feature_requests"},
		ProjectRequestPrivacy:  {"subject_access", "erasure", "breach", "complaints"},
		ProjectRequestTask:     {"operational_tasks"},
		ProjectRequestReview:   {"oversight_reviews", "post_incident_reviews"},
		ProjectRequestBacklog:  {"corrective_actions", "fixes", "work_items"},
	}

	ProjectRequestPriorities = []string{"critical", "high", "medium", "low"}
	ProjectRequestSources    = []string{"desk", "portal", "api", "email", "monitoring", "automation", "agent", "import"}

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
			"severity":                 {"critical_serious", "major", "minor", "cosmetic"},
			"detection_method":         {"monitoring_rule", "user_report", "agent", "manual_review", "third_party"},
			"detected_at":              nil,
			"affected_users":           nil,
			"affected_data_categories": nil,
			"serious_incident_art73":   {"no", "yes"},
			"serious_incident_case":    {"widespread", "death", "other"},
			"personal_data_affected":   {"no", "yes"},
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
		ProjectRequestPrivacy: {
			"privacy_request_type": {
				"access", "erasure", "rectification", "restriction", "portability",
				"objection", "breach_assessment", "complaint",
			},
			"legal_regime":                 {"gdpr", "uk_gdpr", "eprivacy", "ccpa_cpra", "other"},
			"legal_basis":                  nil,
			"data_subject_name":            nil,
			"contact_method":               nil,
			"identity_verification_status": {"not_started", "pending_evidence", "verified", "failed"},
			"received_at":                  nil,
			"statutory_due_at":             nil,
			"extension_told_at":            nil,
			"extension_reasons":            nil,
			"privacy_outcome":              {"fulfilled", "partly_fulfilled", "refused"},
			"refusal_reasons":              nil,
			"rights_told":                  {"no", "yes"},
			"data_categories":              nil,
			"authority_notification_art33": {"no", "yes"},
		},
		ProjectRequestReview: {
			"review_type": {
				"re_evaluate", "human_oversight", "policy", "risk_scenario", "model_performance",
				"post_incident", "fundamental_rights_impact", "data_protection_impact",
				"conformity_assessment", "periodic_compliance",
			},
			"review_subject_type":   {"ai_system", "risk_scenario", "policy", "model", "incident", "control"},
			"framework":             {"eu_ai_act", "iso_42001", "gdpr", "nist_ai_rmf", "internal"},
			"review_period_start":   nil,
			"review_period_end":     nil,
			"recurrence":            {"one_off", "monthly", "quarterly", "annually"},
			"review_scope":          nil,
			"evidence_requirements": nil,
		},
		ProjectRequestBacklog: {
			"issue_type":         {"bug", "change", "improvement", "technical_debt", "spike"},
			"component":          nil,
			"problem_statement":  nil,
			"proposed_approach":  nil,
			"backlog_state":      {"triage", "ready", "in_sprint", "blocked", "done"},
			"estimate":           nil,
			"target_release":     nil,
			"severity":           {"critical", "high", "medium", "low"},
			"definition_of_done": nil,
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

// Ref is the request's reference, e.g. "INC-0001", or "TEST-INC-0001" for a
// test request.
func (r ProjectRequest) Ref() string {
	ref := fmt.Sprintf("%s-%04d", ProjectRequestTypes[r.Type].Prefix, r.RefNo)
	if r.Test {
		return "TEST-" + ref
	}
	return ref
}

// Link is where the request is opened: a live one in the Service Desk, a
// test one in its draft's Manage stage.
func (r ProjectRequest) Link() string {
	if r.Test {
		return weburl.ProjectRequest(r.RevisionID, r.Section(), r.ID)
	}
	return weburl.DeskRequest(r.ProjectID, r.Section(), r.ID)
}

// Section is the Manage section the request is shown in.
func (r ProjectRequest) Section() string {
	return ProjectRequestTypes[r.Type].Section
}

// Resolved reports whether the request is no longer being worked.
func (r ProjectRequest) Resolved() bool {
	return r.Status == ProjectRequestStatusResolved || r.Status == ProjectRequestStatusClosed
}

// SeriousIncidentField is the incident field answering whether it is a
// serious incident under EU AI Act Art. 73; BreachNotificationField the
// breach assessment's, whether the breach must be notified under GDPR Art. 33.
const (
	SeriousIncidentField    = "serious_incident_art73"
	BreachNotificationField = "authority_notification_art33"
)

// SeriousIncidentCaseField is the incident field naming which Art. 73 case a
// serious incident is: a widespread infringement or a serious and
// irreversible disruption of critical infrastructure (Art. 73(3)), a death
// (Art. 73(4)), or any other (Art. 73(2)).
const SeriousIncidentCaseField = "serious_incident_case"

// PersonalDataField is the incident field answering whether personal data
// was affected, a yes opening a breach assessment under it;
// PrivacyOutcomeField the privacy request's, how it was answered.
const (
	PersonalDataField   = "personal_data_affected"
	PrivacyOutcomeField = "privacy_outcome"
)

// AsksArt73 reports whether an incident about sys asks the EU AI Act Art. 73
// question: one about a high-risk or prohibited system, or one not linked to
// a system or about a system not yet classified, as a serious incident
// cannot then be ruled out.
func AsksArt73(sys *ProjectAiSystem) bool {
	if sys == nil {
		return true
	}
	switch sys.RiskClass {
	case "", AiSystemHigh, AiSystemProhibited:
		return true
	}
	return false
}

// RegulatoryChecks are the fields a request answers before it is resolved,
// in the order they are asked, sys being the AI system it is about: an
// incident whether personal data was affected, when it is a privacy or
// security incident or names affected data, and whether it is a serious
// incident under EU AI Act Art. 73 as AsksArt73 says; a breach assessment
// whether it must be notified under GDPR Art. 33; a data subject's request
// how it was answered (GDPR Art. 12(4)). None for other requests.
func (r ProjectRequest) RegulatoryChecks(sys *ProjectAiSystem) []string {
	f := r.Meta.Fields
	switch {
	case r.Type == ProjectRequestIncident:
		var out []string
		if c := f["incident_category"]; c == "privacy" || c == "security" || strings.TrimSpace(f["affected_data_categories"]) != "" {
			out = append(out, PersonalDataField)
		}
		if AsksArt73(sys) {
			out = append(out, SeriousIncidentField)
		}
		return out
	case r.IsBreachAssessment():
		return []string{BreachNotificationField}
	case r.Type == ProjectRequestPrivacy && f["privacy_request_type"] != "complaint":
		return []string{PrivacyOutcomeField}
	}
	return nil
}

// RegulatoryAnswered reports whether the request has answered what
// RegulatoryChecks asks before it is resolved: a serious incident names its
// Art. 73 case too, and a request not wholly fulfilled its reasons and that
// the person was told their right to complain and to a judicial remedy
// (GDPR Art. 12(4)).
func (r ProjectRequest) RegulatoryAnswered(sys *ProjectAiSystem) bool {
	f := r.Meta.Fields
	for _, key := range r.RegulatoryChecks(sys) {
		switch answer := f[key]; {
		case answer == "":
			return false
		case key == SeriousIncidentField && answer == "yes" && f[SeriousIncidentCaseField] == "":
			return false
		case key == PrivacyOutcomeField && answer != "fulfilled" &&
			(strings.TrimSpace(f["refusal_reasons"]) == "" || f["rights_told"] != "yes"):
			return false
		}
	}
	return true
}

// AwareAt is when the request's organisation became aware of what it
// reports: an incident's detection or a privacy request's receipt when it
// names an earlier time than the request was raised, else when it was raised.
func (r ProjectRequest) AwareAt() time.Time {
	field := "received_at"
	if r.Type == ProjectRequestIncident {
		field = "detected_at"
	}
	if t, ok := parseFieldTime(r.Meta.Fields[field]); ok && t.Before(r.CreatedAt) {
		return t
	}
	return r.CreatedAt
}

// IsBreachAssessment tells whether r is a privacy request assessing a
// personal data breach.
func (r ProjectRequest) IsBreachAssessment() bool {
	return r.Type == ProjectRequestPrivacy && r.Meta.Fields["privacy_request_type"] == "breach_assessment"
}

// ParseProjectRequestFields reads the fields of a request from their JSON
// object form.
func ParseProjectRequestFields(ss []string) (m map[string]string, err error) {
	if len(ss) == 0 || ss[0] == "" {
		return nil, nil
	}

	return m, json.Unmarshal([]byte(ss[0]), &m)
}

// Route is the queue a request is raised into: an incident a monitoring rule
// opened goes to AI behaviour and one a person raised to First line; a
// privacy request, review or backlog item by the kind its fields name; any
// other to its type's only queue.
func (r *ProjectRequest) Route() string {
	field := r.Meta.Fields
	switch r.Type {
	case ProjectRequestIncident:
		if r.RuleID != 0 || r.Source == "monitoring" {
			return "ai_behaviour"
		}
	case ProjectRequestPrivacy:
		switch field["privacy_request_type"] {
		case "erasure", "rectification":
			return "erasure"
		case "breach_assessment":
			return "breach"
		case "complaint":
			return "complaints"
		}
	case ProjectRequestReview:
		if field["review_type"] == "post_incident" {
			return "post_incident_reviews"
		}
	case ProjectRequestBacklog:
		switch field["issue_type"] {
		case "bug", "change":
			return "fixes"
		}
		return "work_items"
	}
	if q := ProjectRequestQueues[r.Type]; len(q) > 0 {
		return q[0]
	}
	return ""
}
