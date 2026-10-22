package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectMonitoringRuleFilter is the hand-written counterpart of the
	// filter.struct block in system/project_monitoring_rule.cue.
	ProjectMonitoringRuleFilter struct {
		ProjectMonitoringRuleID []uint64 `json:"projectMonitoringRuleID"`
		TenantID                uint64   `json:"tenantID,string,omitempty"`
		ProjectID               uint64   `json:"projectID,string,omitempty"`
		Status                  string   `json:"status,omitempty"`
		Pattern                 string   `json:"pattern,omitempty"`
		RiskScenarioID          uint64   `json:"riskScenarioID,string,omitempty"`
		OwnerID                 uint64   `json:"ownerID,string,omitempty"`
		Query                   string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectMonitoringRule) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}

	// ProjectMonitoringRuleMatchFilter is the hand-written counterpart of the
	// filter.struct block in system/project_monitoring_rule_match.cue.
	ProjectMonitoringRuleMatchFilter struct {
		RuleID uint64 `json:"ruleID,string,omitempty"`
		Limit  uint   `json:"-"`
	}

	// ProjectMonitoringRuleFiringFilter is the hand-written counterpart of the
	// filter.struct block in system/project_monitoring_rule_firing.cue.
	ProjectMonitoringRuleFiringFilter struct {
		RuleID uint64 `json:"ruleID,string,omitempty"`

		filter.Sorting
		filter.Paging
	}
)

const (
	MonitoringRuleActive = "active"
	MonitoringRuleDraft  = "draft"
	MonitoringRulePaused = "paused"

	MonitoringRuleSingle       = "single"
	MonitoringRuleSingleWindow = "single-window"
	MonitoringRuleCount        = "count"
	MonitoringRuleAnySeq       = "any-seq"
	MonitoringRuleStrictSeq    = "strict-seq"

	MonitoringRuleMinutes = "minutes"
	MonitoringRuleHours   = "hours"
	MonitoringRuleDays    = "days"
	MonitoringRuleWeeks   = "weeks"
)
