package agentic

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"strconv"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

type (
	agentService interface {
		Search(ctx context.Context, f sysTypes.AgentFilter) (sysTypes.AgentSet, sysTypes.AgentFilter, error)
		Update(ctx context.Context, upd *sysTypes.Agent) (*sysTypes.Agent, error)
	}

	namespaceHandler struct {
		reg    toolRegistrar
		agents agentService
	}

	// nsItem is the slim list projection. A namespace's meta, labels and
	// translations are incidental to picking one out of a list, so a list drops
	// them; a single-namespace lookup returns the full service type.
	nsItem struct {
		src    toolkit.Resource
		ID     uint64   `json:"namespaceID,string"`
		Name   string   `json:"name"`
		Slug   string   `json:"slug"`
		Labels []string `json:"labels,omitempty"`
	}
)

// Declarations for these handlers are in namespace_tools.go, in the same order.
func NamespaceHandler(reg toolRegistrar, agents agentService) *namespaceHandler {
	h := &namespaceHandler{reg: reg, agents: agents}
	h.register()
	return h
}

// searchNamespaces returns a page of the slim projection plus the cursor for the
// next page, or nil when there is none.
func (h *namespaceHandler) searchNamespaces(ctx context.Context, args map[string]any, page toolkit.Paging) ([]nsItem, *filter.PagingCursor, error) {
	f := cmpTypes.NamespaceFilter{}

	var err error
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, nil, err
	}
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := cmpService.DefaultNamespace.Search(ctx, f)
	if err != nil {
		return nil, nil, toolkit.Errf("namespace list", err)
	}

	items := make([]nsItem, len(set))
	for i, ns := range set {
		items[i] = nsItem{src: ns, ID: ns.ID, Name: ns.Name, Slug: ns.Slug, Labels: labelargs.Keys(ns.Labels)}
	}

	return items, out.NextPage, nil
}

func (h *namespaceHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	page := toolkit.Page(args)

	// The reference is optional: without one this lists, which is how a caller
	// discovers what exists in the first place.
	nsRef := toolkit.Str(args, "namespace")
	if nsRef == "" {
		items, next, err := h.searchNamespaces(ctx, args, page)
		if err != nil {
			return nil, err
		}

		// The cursor goes in as the value, not as a string: marshalling a
		// PagingCursor emits the encoded form that pageCursor accepts back,
		// while its String method is a debug rendering that does not round-trip.
		return toolkit.JSONResult(map[string]any{
			"namespaces":     items,
			"nextPageCursor": next,
		})
	}

	// The same rule the runtime resolves an argument by: an unambiguous partial
	// name is the namespace that was meant, so "mtg" fetches MTG Collection
	// rather than costing a listing to scan.
	ns, err := resolveNamespaceRef(ctx, toolkit.Str(args, "namespace"))
	if err != nil {
		// Ambiguous or absent — return the list alongside the error so the caller
		// can pick the correct one without a second round trip.
		items, next, listErr := h.searchNamespaces(ctx, args, page)
		if listErr != nil {
			return nil, toolkit.Errf("namespace lookup", err)
		}

		return toolkit.JSONResult(map[string]any{
			"error":          err.Error(),
			"namespaces":     items,
			"nextPageCursor": next,
		})
	}

	return toolkit.JSONResultWith(ns, namespaceLinks(ctx, ns))
}

func (h *namespaceHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	slug, err := toolkit.ReqStr(args, "slug")
	if err != nil {
		return nil, err
	}

	ns := &cmpTypes.Namespace{
		Name:           name,
		Slug:           slug,
		Enabled:        parseBoolArg(args["enabled"], true),
		CreatedByAgent: a.GetAgentIDFromContext(ctx),
	}
	if err = iconargs.Apply(args, &ns.Meta.Icon, &ns.Meta.Color); err != nil {
		return nil, err
	}
	if ns.Labels, err = labelargs.Apply(ctx, args, 0, ns); err != nil {
		return nil, err
	}

	ns, err = cmpService.DefaultNamespace.Create(ctx, ns)
	if errors.Is(err, cmpService.NamespaceErrGovernedOnly()) {
		return nil, toolkit.WithCode(err, toolkit.CodeForbidden,
			"build it as a project instead: system_project_create, after reading the project_setup skill")
	}
	if err != nil {
		return nil, toolkit.Errf("namespace creation", err)
	}

	return toolkit.JSONResultWith(ns, namespaceLinks(ctx, ns))
}

func (h *namespaceHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsRef, err := toolkit.ReqStr(args, "namespace")
	if err != nil {
		return nil, err
	}

	ns, err := cmpService.DefaultNamespace.FindByAny(ctx, nsRef)
	if err != nil {
		return nil, toolkit.Errf("namespace lookup", err)
	}

	// An absent argument leaves the field unchanged; one sent as an empty string
	// clears it. The assertion fails for a missing key and for a JSON null, both
	// of which count as absent.
	if v, ok := args["name"].(string); ok {
		ns.Name = v
	}
	if v, ok := args["slug"].(string); ok {
		ns.Slug = v
	}
	if v, ok := args["enabled"]; ok {
		ns.Enabled = parseBoolArg(v, ns.Enabled)
	}
	if err = iconargs.Apply(args, &ns.Meta.Icon, &ns.Meta.Color); err != nil {
		return nil, err
	}
	if ns.Labels, err = labelargs.Apply(ctx, args, ns.ProjectID, ns); err != nil {
		return nil, err
	}

	if ns.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	ns, err = cmpService.DefaultNamespace.Update(ctx, ns)
	if err != nil {
		return nil, toolkit.Errf("namespace update", err)
	}

	return toolkit.JSONResultWith(ns, namespaceLinks(ctx, ns))
}

func (h *namespaceHandler) undelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// An ID rather than the name-or-slug every other namespace tool takes: a
	// deleted namespace is excluded from every search path, so there is nothing
	// FindByAny could resolve it against.
	nsID, err := toolkit.ReqID(args, "namespace")
	if err != nil {
		return nil, err
	}

	if err = cmpService.DefaultNamespace.UndeleteByID(ctx, nsID); err != nil {
		return nil, toolkit.Errf("namespace undelete", err)
	}

	ns, err := cmpService.DefaultNamespace.FindByID(ctx, nsID)
	if err != nil {
		return nil, toolkit.Errf("namespace lookup after undelete", err)
	}

	return toolkit.JSONResult(map[string]any{
		"namespaceID": strconv.FormatUint(ns.ID, 10),
		"name":        ns.Name,
		"slug":        ns.Slug,
		"restored":    true,
	})
}

func (h *namespaceHandler) del(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsRef, err := toolkit.ReqStr(args, "namespace")
	if err != nil {
		return nil, err
	}

	ns, err := cmpService.DefaultNamespace.FindByAny(ctx, nsRef)
	if err != nil {
		return nil, toolkit.Errf("namespace lookup", err)
	}

	if err = cmpService.DefaultNamespace.DeleteByID(ctx, ns.ID); err != nil {
		return nil, toolkit.Errf("namespace delete", err)
	}

	if h.agents != nil {
		h.pruneNamespaceFromAgents(ctx, ns.ID)
	}

	return toolkit.Done("namespace %d deleted", ns.ID), nil
}

// pruneNamespaceFromAgents removes all allow-list entries referencing the deleted
// namespace from every agent's tool configuration.
func (h *namespaceHandler) pruneNamespaceFromAgents(ctx context.Context, namespaceID uint64) {
	// Use service-user context so RBAC checks inside Search/Update pass regardless
	// of who invoked the agent that triggered the delete.
	svcCtx := a.SetIdentityToContext(ctx, a.ServiceUser())

	agents, _, err := h.agents.Search(svcCtx, sysTypes.AgentFilter{})
	if err != nil {
		return
	}

	for _, ag := range agents {
		changed := false
		for i := range ag.Access.Tools {
			filtered := ag.Access.Tools[i].Allow[:0]
			for _, allow := range ag.Access.Tools[i].Allow {
				if allow.NamespaceID != namespaceID {
					filtered = append(filtered, allow)
				} else {
					changed = true
				}
			}
			ag.Access.Tools[i].Allow = filtered
		}
		if changed {
			_, _ = h.agents.Update(svcCtx, ag)
		}
	}
}

// nsResult is the result shape for the write ops: the list projection plus the
// enabled flag, with the ID as a string to survive a JavaScript client.
// parseBoolArg returns the bool value of v, or fallback if v is absent or unrecognised.
func parseBoolArg(v any, fallback bool) bool {
	switch b := v.(type) {
	case bool:
		return b
	case string:
		parsed, err := strconv.ParseBool(b)
		if err != nil {
			return fallback
		}
		return parsed
	default:
		return fallback
	}
}

func (i nsItem) ItemSource() toolkit.Resource { return i.src }
