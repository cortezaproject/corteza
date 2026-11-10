package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Email server tools: the outgoing mail server this instance sends through.
// Read only: setting one takes its password, and a credential never passes
// through a tool (mcp/CONVENTIONS.md §8.6b), so it is set by hand.
//
// This file holds declarations only. Implementations are in
// email_server_handler.go, in the same order.

func (h *emailServerHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_email_server_lookup",
			mcp.WithDescription(
				"Read the outgoing mail server this instance sends its email through (invitations, password resets, "+
					"notifications): 'configured' says whether one is set, and each server its host, port, user, sender "+
					"address ('from') and whether a password is stored ('passwordSet'). The password itself is never "+
					"returned, and no tool sets one: setting up or changing the server is done by hand at 'url', "+
					"Administration › Email, which also sends a test message. Needs settings read.",
			),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Read the outgoing mail server",
		h.lookup,
	)
}
