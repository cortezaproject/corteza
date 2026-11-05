package agentic

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// requestPersonKinds are who a person is on a request.
var requestPersonKinds = []string{sysTypes.RequestPersonCollaborator, sysTypes.RequestPersonWatcher}

// requestPeopleResult is a request's people as the person tools return them.
type requestPeopleResult struct {
	RequestID string                    `json:"requestID"`
	People    *sysService.RequestPeople `json:"people"`
}

// requestMessageResult is one message of a request's discussion.
type requestMessageResult struct {
	RequestID string                          `json:"requestID"`
	Message   *sysTypes.ProjectRequestMessage `json:"message"`
}

// requestTarget is the request the call names, in the chain projectID
// belongs to.
func requestTarget(ctx context.Context, req mcp.CallToolRequest) (map[string]any, *sysTypes.ProjectRequest, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, nil, err
	}
	id, err := toolkit.ID(args, "requestID")
	if err != nil {
		return nil, nil, err
	}
	if id == 0 {
		return nil, nil, toolkit.Requiredf("requestID is required: the request, from system_project_request_lookup")
	}
	r, err := requestInProject(ctx, projectID, id)
	return args, r, err
}

// personArg is the user the call names, the caller when it names none.
func personArg(ctx context.Context, args map[string]any) (uint64, error) {
	id, err := toolkit.ID(args, "userID")
	if err != nil || id > 0 {
		return id, err
	}
	return a.GetIdentityFromContext(ctx).Identity(), nil
}

func (h *projectHandler) requestPersonAdd(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, r, err := requestTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	var kind string
	if err = setRequestEnum(args, "kind", requestPersonKinds, &kind); err != nil {
		return nil, err
	}
	if kind == "" {
		return nil, toolkit.Requiredf("kind is required: collaborator or watcher")
	}
	userID, err := personArg(ctx, args)
	if err != nil {
		return nil, err
	}
	people, err := requestService().AddPerson(ctx, r.ID, userID, kind)
	if err != nil {
		return nil, toolkit.Errf("request person add", err)
	}
	return toolkit.JSONResultWith(requestPeopleResult{RequestID: idStr(r.ID), People: people}, requestLinks(r))
}

func (h *projectHandler) requestPersonRemove(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, r, err := requestTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	userID, err := personArg(ctx, args)
	if err != nil {
		return nil, err
	}
	people, err := requestService().RemovePerson(ctx, r.ID, userID)
	if err != nil {
		return nil, toolkit.Errf("request person remove", err)
	}
	return toolkit.JSONResultWith(requestPeopleResult{RequestID: idStr(r.ID), People: people}, requestLinks(r))
}

func (h *projectHandler) requestMessageCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, r, err := requestTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	m, err := requestService().PostMessage(ctx, r.ID, toolkit.Str(args, "body"))
	if err != nil {
		return nil, toolkit.Errf("request message create", err)
	}
	return toolkit.JSONResultWith(requestMessageResult{RequestID: idStr(r.ID), Message: m}, requestLinks(r))
}

func (h *projectHandler) requestMessageUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, r, err := requestTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	messageID, err := toolkit.ID(args, "messageID")
	if err != nil {
		return nil, err
	}
	if messageID == 0 {
		return nil, toolkit.Requiredf("messageID is required: the message, from the request's discussion in system_project_request_lookup")
	}
	m, err := requestService().EditMessage(ctx, r.ID, messageID, toolkit.Str(args, "body"))
	if err != nil {
		return nil, toolkit.Errf("request message update", err)
	}
	return toolkit.JSONResultWith(requestMessageResult{RequestID: idStr(r.ID), Message: m}, requestLinks(r))
}
