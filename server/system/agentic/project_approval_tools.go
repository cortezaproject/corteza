package agentic

import (
	"context"
	"time"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project approval tools: the gate requests of every project the caller reads,
// as the Service Desk's Approvals lists them. Read only; raising and signing
// are done by people in the console.

var (
	deskApprovals = func(ctx context.Context) ([]*sysTypes.ProjectApprovalItem, error) {
		return sysService.DefaultProject.DeskApprovals(ctx)
	}
	approvalsWaitingOnCaller = func(ctx context.Context, items []*sysTypes.ProjectApprovalItem) ([]*sysTypes.ProjectApprovalItem, error) {
		return sysService.DefaultProject.WaitingOnCaller(ctx, items)
	}
)

func (h *projectHandler) registerApprovals() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_approval_lookup",
			mcp.WithDescription(
				"List the approval gate requests of every project the caller reads, newest first: the Service Desk's "+
					"Approvals. Each names its project and version, the gate (a stage, or a section keyed '<stage>.<section>'), its 'state' (open, signed, "+
					"sent-back, lapsed or closed), who raised it and when, the roles that sign it ('signatories'), the "+
					"roles that have ('signed'), how many must ('needed') and 'decideBy', when a decision is due. "+
					"'waitingOnMe' keeps those waiting on the caller's signature: open, not raised by them, and naming a "+
					"role they hold that has not signed. One version's gates and settings are system_project_gate_lookup. "+
					"Read only: raising and signing are done by people in the console, at each request's url.",
			),
			mcp.WithBoolean("waitingOnMe", mcp.Description("Only those waiting on the caller's signature.")),
			mcp.WithString("state", mcp.Enum("open", "signed", "sent-back", "lapsed", "closed"), mcp.Description("Only those in this state.")),
			mcp.WithString("projectID", mcp.Description("Only those of this project, as a string: any of its versions.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50; 'truncated' says when more matched.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup approval requests",
		h.approvalLookup,
	)
}

type approvalItem struct {
	ID          string                       `json:"id"`
	ProjectID   string                       `json:"projectID"`
	VersionID   string                       `json:"versionID"`
	Revision    int                          `json:"revision"`
	Gate        string                       `json:"gate"`
	State       string                       `json:"state"`
	ChangeType  string                       `json:"changeType,omitempty"`
	Note        string                       `json:"note,omitempty"`
	RequestedBy string                       `json:"requestedBy"`
	RequestedAt *time.Time                   `json:"requestedAt,omitempty"`
	DecideBy    *time.Time                   `json:"decideBy,omitempty"`
	Signatories []sysTypes.ProjectMemberRole `json:"signatories"`
	Signed      []sysTypes.ProjectMemberRole `json:"signed"`
	Needed      int                          `json:"needed"`
	URL         string                       `json:"url,omitempty"`
}

func newApprovalItem(i *sysTypes.ProjectApprovalItem) approvalItem {
	signed := make([]sysTypes.ProjectMemberRole, 0, len(i.Signatures))
	for _, s := range i.Signatures {
		signed = append(signed, s.Role)
	}
	return approvalItem{
		ID:          i.ID,
		ProjectID:   idStr(i.ProjectID),
		VersionID:   idStr(i.VersionID),
		Revision:    i.Revision,
		Gate:        i.Gate,
		State:       i.State,
		ChangeType:  i.ChangeType,
		Note:        i.Note,
		RequestedBy: idStr(i.RequestedBy),
		RequestedAt: i.RequestedAt,
		DecideBy:    i.DecideBy,
		Signatories: nonNil(i.Signatories),
		Signed:      signed,
		Needed:      i.Needed,
		URL:         weburl.DeskApproval(i.VersionID, i.ID),
	}
}

func (h *projectHandler) approvalLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	projectID, err := toolkit.ID(args, "projectID")
	if err != nil {
		return nil, err
	}
	state := toolkit.Str(args, "state")

	items, err := deskApprovals(ctx)
	if err != nil {
		return nil, toolkit.Errf("approval lookup", err)
	}
	if toolkit.Bool(args, "waitingOnMe") {
		if items, err = approvalsWaitingOnCaller(ctx, items); err != nil {
			return nil, toolkit.Errf("approval lookup", err)
		}
	}

	root := uint64(0)
	if projectID > 0 {
		root = requestService().RootOf(ctx, projectID)
	}
	limit := int(toolkit.Page(args).Limit)
	out, truncated := make([]approvalItem, 0, limit), false
	for _, i := range items {
		if (root > 0 && i.ProjectID != root) || (state != "" && i.State != state) {
			continue
		}
		if len(out) == limit {
			truncated = true
			break
		}
		out = append(out, newApprovalItem(i))
	}
	return toolkit.JSONResult(map[string]any{"approvals": out, "truncated": truncated})
}
