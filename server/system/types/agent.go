package types

import (
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
)

type (
	AgentFilter struct {
		AgentID   []string `json:"agentID"`
		ProjectID uint64   `json:"projectID,string,omitempty"`
		Handle    string   `json:"handle"`
		Status    string   `json:"status"`
		Query     string   `json:"query"`

		Deleted filter.State `json:"deleted"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*Agent) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

// Prefixes of the access.tools names that grant one TAQ or one workflow.
const (
	AgentToolTAQPrefix      = "taq_"
	AgentToolWorkflowPrefix = "workflow_"
)

// AgentMintedTool is the TAQ or workflow an access.tools name grants.
type AgentMintedTool struct {
	Workflow bool
	// ID is 0 when the name carries no valid ID.
	ID uint64
}

// ParseAgentMintedTool reads a "taq_<id>" or "workflow_<id>" tool name; ok
// reports whether the name has one of those prefixes at all.
func ParseAgentMintedTool(name string) (m AgentMintedTool, ok bool) {
	rest, isTAQ := strings.CutPrefix(name, AgentToolTAQPrefix)
	if !isTAQ {
		if rest, ok = strings.CutPrefix(name, AgentToolWorkflowPrefix); !ok {
			return m, false
		}
		m.Workflow = true
	}
	if id, err := strconv.ParseUint(rest, 10, 64); err == nil && strconv.FormatUint(id, 10) == rest {
		m.ID = id
	}
	return m, true
}

// AgentMintedToolName is the access.tools name that grants a TAQ or workflow.
func AgentMintedToolName(workflow bool, id uint64) string {
	if workflow {
		return AgentToolWorkflowPrefix + strconv.FormatUint(id, 10)
	}
	return AgentToolTAQPrefix + strconv.FormatUint(id, 10)
}

// Name is the access.tools name of the grant.
func (m AgentMintedTool) Name() string { return AgentMintedToolName(m.Workflow, m.ID) }

// Kind is what the grant names: "TAQ" or "workflow".
func (m AgentMintedTool) Kind() string {
	if m.Workflow {
		return "workflow"
	}
	return "TAQ"
}
