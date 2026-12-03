package mcpkit

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// MCP Apps (the io.modelcontextprotocol/ui extension, protocol 2026-01-26): a
// tool names a ui:// resource holding an HTML page, and a host that supports
// the extension renders that page in a sandboxed iframe beside the tool's
// result. Hosts without it ignore the metadata and read the text as before.

// UIMimeType is the MIME type of an MCP Apps HTML resource.
const UIMimeType = "text/html;profile=mcp-app"

// MetaUI is the protocol's own _meta key, not namespaced like the human.dev
// tags: hosts look for it by this exact name.
const MetaUI = "ui"

// UICSP lists the origins a UI page may reach beyond itself. Empty means the
// page is self-contained, which is what the host's default policy assumes.
type UICSP struct {
	ConnectDomains  []string `json:"connectDomains,omitempty"`
	ResourceDomains []string `json:"resourceDomains,omitempty"`
	FrameDomains    []string `json:"frameDomains,omitempty"`
}

// UIResource is an MCP Apps page served at a ui:// URI.
//
// Public serves it to MCP clients. A page that is not public is still linked
// for callers inside @Human (ExecuteToolWithView), but an MCP client sees
// neither the page nor the link to it. Chat says @Human's own chat draws it;
// ExecuteToolWithView returns no view for a page it does not.
type UIResource struct {
	URI         string
	Name        string
	Description string
	HTML        []byte
	CSP         UICSP
	Public      bool
	Chat        bool
}

// WithUI links a tool to the UI resource that renders its result.
//
// A tool carrying it also gets structuredContent on its results; see
// structuredForUI.
func WithUI(uri string) mcp.ToolOption {
	return func(t *mcp.Tool) {
		ensureMeta(t)
		t.Meta.AdditionalFields[MetaUI] = map[string]any{"resourceUri": uri}
	}
}

// UIOf reports the UI resource URI a tool is linked to, or "" if none.
func UIOf(t mcp.Tool) string {
	if t.Meta == nil || t.Meta.AdditionalFields == nil {
		return ""
	}
	ui, ok := t.Meta.AdditionalFields[MetaUI].(map[string]any)
	if !ok {
		return ""
	}
	uri, _ := ui["resourceUri"].(string)
	return uri
}

// RegisterUIResource serves an MCP Apps page. The CSP travels on the read
// contents rather than the listing, which is where hosts look for it.
func (r *Registry) RegisterUIResource(ui UIResource) {
	if ui.Public {
		r.publicUI[ui.URI] = true
	} else {
		r.privateUI[ui.URI] = true
	}
	if ui.Chat {
		r.chatUI[ui.URI] = true
	}

	res := mcp.NewResource(ui.URI, ui.Name,
		mcp.WithResourceDescription(ui.Description),
		mcp.WithMIMEType(UIMimeType),
	)

	r.RegisterResource(res, func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      ui.URI,
				MIMEType: UIMimeType,
				Text:     string(ui.HTML),
				Meta:     map[string]any{MetaUI: map[string]any{"csp": ui.CSP}},
			},
		}, nil
	})
}

// asPublic is t as an MCP client may see it: without its UI link when the page
// it links to is not public. t's Meta is shared with the registry, so a tool
// that loses its link gets a copy.
func (r *Registry) asPublic(t mcp.Tool) mcp.Tool {
	uri := UIOf(t)
	if uri == "" || r.publicUI[uri] {
		return t
	}

	fields := make(map[string]any, len(t.Meta.AdditionalFields))
	for k, v := range t.Meta.AdditionalFields {
		if k != MetaUI {
			fields[k] = v
		}
	}
	meta := *t.Meta
	meta.AdditionalFields = fields
	t.Meta = &meta
	return t
}

// ToolView is the page a tool result is drawn with and what that page needs
// beside the result: the UI resource the tool links to and the result's view
// data, nil when the handler attached none.
type ToolView struct {
	Resource string `json:"resource"`
	Data     any    `json:"data,omitempty"`
	// Shown is what the person sees the result drawn as, in words for the
	// model ("a map of 8 records"); empty when the handler did not say.
	Shown string `json:"-"`

	// viewOnly are the result's keys only the view needs (WithViewOnly).
	viewOnly []string
}

// MetaViewData is the result _meta key carrying what a UI resource renders
// beyond the result itself — column definitions, links. Hosts pass result
// _meta to the page and keep it out of the model's context.
const MetaViewData = "human.dev/view"

// WithViewData attaches v to a tool result for its UI resource. A nil result
// or a nil v leaves the result as it was.
func WithViewData(res *mcp.CallToolResult, v any) *mcp.CallToolResult {
	if res == nil || v == nil {
		return res
	}
	if res.Meta == nil {
		res.Meta = &mcp.Meta{}
	}
	if res.Meta.AdditionalFields == nil {
		res.Meta.AdditionalFields = map[string]any{}
	}
	res.Meta.AdditionalFields[MetaViewData] = v
	return res
}

// MetaViewShown is the result _meta key carrying, in words, what @Human's chat
// draws the result as. Only the chat reads it; an MCP client never gets it.
const MetaViewShown = "human.dev/shown"

// WithViewShown says what the chat draws a result as. An empty text or a nil
// result leaves the result as it was.
func WithViewShown(res *mcp.CallToolResult, text string) *mcp.CallToolResult {
	if res == nil || text == "" {
		return res
	}
	if res.Meta == nil {
		res.Meta = &mcp.Meta{}
	}
	if res.Meta.AdditionalFields == nil {
		res.Meta.AdditionalFields = map[string]any{}
	}
	res.Meta.AdditionalFields[MetaViewShown] = text
	return res
}

// MetaViewOnly is the result _meta key naming the top-level keys of a JSON
// object result that only its view needs. Only the chat reads it; an MCP
// client never gets it.
const MetaViewOnly = "human.dev/viewOnly"

// WithViewOnly names keys of the result that the chat's view draws and the
// model need not read: a result drawn in the chat reaches the model without
// them. No keys or a nil result leaves the result as it was.
func WithViewOnly(res *mcp.CallToolResult, keys ...string) *mcp.CallToolResult {
	if res == nil || len(keys) == 0 {
		return res
	}
	if res.Meta == nil {
		res.Meta = &mcp.Meta{}
	}
	if res.Meta.AdditionalFields == nil {
		res.Meta.AdditionalFields = map[string]any{}
	}
	res.Meta.AdditionalFields[MetaViewOnly] = keys
	return res
}

// structuredForUI copies a UI-linked tool's JSON text result into
// structuredContent, which the host hands to the page and keeps out of the
// model's context. The text content is left exactly as the handler wrote it.
//
// Results that are not a single JSON object stay text-only: structuredContent
// must be an object, and a page has nothing to render from an error string.
func (m *MCPServer) structuredForUI() server.ToolHandlerMiddleware {
	return func(next server.ToolHandlerFunc) server.ToolHandlerFunc {
		return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			res, err := next(ctx, req)
			if res != nil && res.Meta != nil {
				delete(res.Meta.AdditionalFields, MetaViewShown)
				delete(res.Meta.AdditionalFields, MetaViewOnly)
			}
			if err != nil || res == nil || res.IsError || res.StructuredContent != nil {
				return res, err
			}

			t, ok := m.reg.tools[ResolveToolAlias(req.Params.Name)]
			if !ok || !m.reg.publicUI[UIOf(t.Tool)] || len(res.Content) != 1 {
				return res, err
			}

			text, ok := res.Content[0].(mcp.TextContent)
			if !ok || !strings.HasPrefix(strings.TrimSpace(text.Text), "{") || !json.Valid([]byte(text.Text)) {
				return res, err
			}

			res.StructuredContent = json.RawMessage(text.Text)
			return res, err
		}
	}
}
