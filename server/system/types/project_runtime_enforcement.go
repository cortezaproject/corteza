package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectRuntimeEnforcementFilter is the hand-written counterpart of the
	// filter.struct block in system/project_runtime_enforcement.cue.
	ProjectRuntimeEnforcementFilter struct {
		ProjectRuntimeEnforcementID []uint64 `json:"projectRuntimeEnforcementID"`
		TenantID                    uint64   `json:"tenantID,string,omitempty"`
		ProjectID                   uint64   `json:"projectID,string,omitempty"`
		Status                      string   `json:"status,omitempty"`
		AiSystemID                  uint64   `json:"aiSystemID,string,omitempty"`
		RiskScenarioID              uint64   `json:"riskScenarioID,string,omitempty"`
		ResourceRef                 string   `json:"resourceRef,omitempty"`
		OwnerID                     uint64   `json:"ownerID,string,omitempty"`
		Query                       string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectRuntimeEnforcement) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

const (
	RuntimeEnforcementActive = "active"
	RuntimeEnforcementDraft  = "draft"
	RuntimeEnforcementPaused = "paused"

	RuntimeEnforcementStageInput      = "input"
	RuntimeEnforcementStageToolCall   = "toolCall"
	RuntimeEnforcementStageToolResult = "toolResult"
	RuntimeEnforcementStageOutput     = "output"

	RuntimeEnforcementKindTerms      = "terms"
	RuntimeEnforcementKindRegex      = "regex"
	RuntimeEnforcementKindPII        = "pii"
	RuntimeEnforcementKindClassifier = "classifier"

	RuntimeEnforcementBlock    = "block"
	RuntimeEnforcementRephrase = "rephrase"
	RuntimeEnforcementRedact   = "redact"
	RuntimeEnforcementFlag     = "flag"

	RuntimeEnforcementDetectorEmail = "email"
	RuntimeEnforcementDetectorPhone = "phone"
	RuntimeEnforcementDetectorIBAN  = "iban"
	RuntimeEnforcementDetectorCard  = "card"

	RuntimeEnforcementStem  = "stem"
	RuntimeEnforcementExact = "exact"
)
