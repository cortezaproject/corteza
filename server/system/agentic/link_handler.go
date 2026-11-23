package agentic

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/mark3labs/mcp-go/mcp"
)

// resolveLink names a link as the caller may see it.
var resolveLink = weblink.Resolve

// linkLookupTools is the tool that reads each kind of thing a link points at.
var linkLookupTools = map[string]string{
	"compose:record":           "compose_record_lookup",
	"compose:page":             "compose_page_lookup",
	"compose:module":           "compose_module_lookup",
	"compose:chart":            "compose_chart_lookup",
	"compose:namespace":        "compose_namespace_lookup",
	"system:project":           "system_project_lookup",
	"system:project-request":   "system_project_request_lookup",
	"system:user":              "system_user_lookup",
	"system:role":              "system_role_lookup",
	"system:user-group":        "system_user_group_lookup",
	"system:application":       "system_application_lookup",
	"system:agent":             "system_agent_lookup",
	"system:chatbot":           "system_chatbot_lookup",
	"system:auth-client":       "system_auth_client_lookup",
	"automation:workflow":      "automation_workflow_lookup",
	"automation:ng-automation": "automation_taq_lookup",
}

// LinkLookupTools is linkLookupTools, for the registry's tests.
func LinkLookupTools() map[string]string { return linkLookupTools }

// Declarations for these handlers are in link_tools.go.
type linkHandler struct {
	reg toolRegistrar
}

func LinkHandler(reg toolRegistrar) *linkHandler {
	h := &linkHandler{reg: reg}
	h.register()
	return h
}

type linkView struct {
	URL       string `json:"url"`
	Kind      string `json:"kind,omitempty"`
	Readable  bool   `json:"readable"`
	Name      string `json:"name,omitempty"`
	Context   string `json:"context,omitempty"`
	ID        string `json:"id,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	PageID    string `json:"pageID,omitempty"`
	ModuleID  string `json:"moduleID,omitempty"`
	Stage     string `json:"stage,omitempty"`
	Section   string `json:"section,omitempty"`
	Panel     string `json:"panel,omitempty"`
	Lookup    string `json:"lookup,omitempty"`
}

func (h *linkHandler) resolve(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	link, err := toolkit.ReqStr(args, "url")
	if err != nil {
		return nil, err
	}

	p := resolveLink(ctx, link)
	out := linkView{URL: p.URL, Kind: p.Kind, Readable: p.Readable, Name: p.Label, Context: p.Context}
	if p.Kind == "" {
		return toolkit.JSONResult(out)
	}

	ref, _ := weburl.Parse(link)
	id := func(v uint64) string {
		if v == 0 {
			return ""
		}
		return strconv.FormatUint(v, 10)
	}
	out.ID, out.Namespace = id(ref.ID), ref.Slug
	out.PageID, out.ModuleID = id(ref.PageID), id(ref.ModuleID)
	out.Stage, out.Section, out.Panel = ref.Stage, ref.Section, ref.Panel
	out.Lookup = linkLookupTools[p.Kind]
	return toolkit.JSONResult(out)
}
