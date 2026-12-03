package service

import (
	"context"

	"github.com/crusttech/human/server/system/types"
)

// ProjectAsRead is p as the current user may read it: the parts of its
// configuration that their own sections' endpoints guard are left out for a
// member whose roles do not read those sections, by the same rule as
// ReadsProjectSection. The gate set and the approval requests need Setup ›
// Approval gates, permitted connectors either Connections section, permitted
// AI providers Setup › AI Providers or Build › Agents, declared
// infrastructure Setup › Infrastructure Providers, and the cdnjs switch Setup ›
// Content Delivery Networks. p itself is never changed; it is returned as it
// is when nothing is left out.
func ProjectAsRead(ctx context.Context, p *types.Project) *types.Project {
	if p == nil {
		return nil
	}

	var (
		gates   = p.Config.Gates == nil && len(p.Approvals.Requests) == 0 || ReadsProjectSection(ctx, p.ID, "setup.gates")
		conns   = p.Config.ResourceManagement.Connections == nil || ReadsProjectSection(ctx, p.ID, types.ConfiguredConnectionSections...)
		ai      = p.Config.ResourceManagement.AI == nil || ReadsProjectSection(ctx, p.ID, aiProviderSections...)
		infra   = p.Config.ResourceManagement.Infra == nil || ReadsProjectSection(ctx, p.ID, "setup.infraProviders")
		cdnjs   = !p.Config.CdnjsOff || ReadsProjectSection(ctx, p.ID, types.ProjectCdnSections...)
		readAll = gates && conns && ai && infra && cdnjs
	)
	if readAll {
		return p
	}

	out := *p
	if !gates {
		out.Config.Gates = nil
		out.Approvals = types.ProjectApprovals{}
	}
	if !conns {
		out.Config.ResourceManagement.Connections = nil
	}
	if !ai {
		out.Config.ResourceManagement.AI = nil
	}
	if !infra {
		out.Config.ResourceManagement.Infra = nil
	}
	if !cdnjs {
		out.Config.CdnjsOff = false
	}
	return &out
}
