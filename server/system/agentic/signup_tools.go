package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Sign-up tools: who may create an account on this instance and how people
// sign in. Settings-backed, so the segment is named for what the caller reads
// and changes rather than for a REST resource (mcp/RESOURCES.md).
//
// This file holds declarations only. Implementations are in signup_handler.go,
// in the same order.

func (h *signupHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_signup_lookup",
			mcp.WithDescription(
				"Read who can get into this instance: whether sign-in with an email and password is on ('passwordSignIn'), "+
					"whether anyone may create an account themselves ('signupOpen'; when it is closed only people an "+
					"administrator adds or invites get in), whether a new account must confirm its email first, whether "+
					"people may reset a forgotten password, and the external sign-in providers switched on (SSO, SAML), "+
					"through which people with an account there sign in. 'url' is Administration › Settings, where all of it "+
					"is changed by hand. Needs settings read.",
			),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Read sign-up settings",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_signup_update",
			mcp.WithDescription(
				"Open or close self sign-up on this instance, and say whether a new account must confirm its email. "+
					"Instance-wide: it decides whether anyone who reaches the sign-in page can create an account, so "+
					"confirm with the person first. Closing it leaves existing accounts alone; people then get in only when "+
					"an administrator adds or invites them. Fields not sent keep their value. Needs settings manage.",
			),
			mcp.WithBoolean("signupOpen", mcp.Description("true lets anyone create an account themselves; false keeps it to people an administrator adds.")),
			mcp.WithBoolean("emailConfirmationRequired", mcp.Description("true makes a new account confirm its email before it can sign in.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Change sign-up settings",
		h.update,
	)
}
