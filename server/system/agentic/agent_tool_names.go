package agentic

import (
	"context"
	"errors"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// knownTools is the slice of the registry needed to tell a real tool name from
// a typo. Narrow on purpose: toolRegistrar is shared by every agentic handler
// and only registers.
type knownTools = sysService.AgentToolCatalog

// groupLister is the part of the registry that can expand a group grant.
type groupLister = sysService.AgentToolGroups

// validateAgentAccess refuses an agent naming an unknown tool or a TAQ /
// workflow that does not exist, checked against this handler's registrar. A
// malformed "taq_<id>" or "workflow_<id>" entry is an invalid argument.
func (h *agentHandler) validateAgentAccess(ctx context.Context, a *sysTypes.Agent) error {
	err := sysService.ValidateAgentAccess(ctx, h.reg, a)
	if errors.Is(err, sysService.ErrAgentAccessMintedName) {
		return toolkit.WithCode(err, toolkit.CodeInvalid, "")
	}
	return err
}
