package agentic

import (
	"context"
	"fmt"
	"strconv"

	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in label_tools.go, in the same order.
type labelHandler struct {
	reg toolRegistrar
}

func LabelHandler(reg toolRegistrar) *labelHandler {
	h := &labelHandler{reg: reg}
	h.register()
	return h
}

// labelItem is the list projection.
type labelItem struct {
	src   toolkit.Resource
	ID    uint64 `json:"labelDefinitionID,string"`
	Key   string `json:"key"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Icon  string `json:"icon"`
	Scope string `json:"scope"`
}

// labelScope names where a label applies: everywhere, or in its project.
func labelScope(d *sysTypes.LabelDefinition) string {
	if d.ProjectID > 0 {
		return "project"
	}
	return "global"
}

// labelCatalogueFilter is the catalogue a call sees: inside a project its own
// labels and the global ones, elsewhere the global ones.
func labelCatalogueFilter(ctx context.Context) sysTypes.LabelDefinitionFilter {
	if pid := projectlink.From(ctx); pid > 0 {
		return sysTypes.LabelDefinitionFilter{ProjectID: pid, IncludeGlobal: true}
	}
	return sysTypes.LabelDefinitionFilter{GlobalOnly: true}
}

// findLabel resolves a label by ID or by key within the catalogue the call
// sees.
func findLabel(ctx context.Context, ref string) (*sysTypes.LabelDefinition, error) {
	if ref == "" {
		return nil, toolkit.Requiredf("label is required")
	}
	if id, err := strconv.ParseUint(ref, 10, 64); err == nil && id > 0 {
		d, err := sysService.DefaultLabelDefinition.FindByID(ctx, id)
		if err != nil {
			return nil, toolkit.Errf("label lookup", err)
		}
		return d, nil
	}

	f := labelCatalogueFilter(ctx)
	f.Key = []string{ref}
	f.Paging = filter.Paging{Limit: 2}
	set, _, err := sysService.DefaultLabelDefinition.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("label lookup", err)
	}
	if len(set) == 0 {
		return nil, toolkit.WithCode(
			fmt.Errorf("no label with key %q here", ref),
			toolkit.CodeNotFound, "call system_label_lookup with no arguments to list the labels, or add it with system_label_create",
		)
	}
	return set[0], nil
}

// labelUsage counts the live resources carrying key, by kind.
func labelUsage(ctx context.Context, key string) (map[string]int, error) {
	if !sysService.DefaultAccessControl.CanSearchLabels(ctx) {
		return nil, nil
	}
	set, _, err := sysService.Label().List(ctx, labelTypes.LabelFilter{Name: key})
	if err != nil {
		return nil, err
	}
	out := make(map[string]int)
	for _, l := range set {
		out[l.Kind]++
	}
	return out, nil
}

func (h *labelHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	if ref := toolkit.Str(args, "label"); ref != "" {
		d, err := findLabel(ctx, ref)
		if err != nil {
			return nil, err
		}
		usage, err := labelUsage(ctx, d.Key)
		if err != nil {
			return nil, toolkit.Errf("label usage", err)
		}
		return toolkit.JSONResultWithAny(d, map[string]any{"scope": labelScope(d), "usage": usage})
	}

	f := labelCatalogueFilter(ctx)
	f.Query = toolkit.Str(args, "query")
	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := sysService.DefaultLabelDefinition.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("label search", err)
	}

	items := make([]labelItem, 0, len(set))
	for _, d := range set {
		items = append(items, labelItem{
			src: d,
			ID:  d.ID, Key: d.Key, Name: d.Name, Color: d.Color, Icon: d.Icon, Scope: labelScope(d),
		})
	}

	return toolkit.JSONResult(map[string]any{
		"labels":         items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *labelHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	d, err := sysService.DefaultLabelDefinition.Create(ctx, &sysTypes.LabelDefinition{
		ProjectID:   projectlink.From(ctx),
		Name:        name,
		Key:         toolkit.Str(args, "key"),
		Color:       toolkit.Str(args, "color"),
		Icon:        toolkit.Str(args, "icon"),
		Description: toolkit.Str(args, "description"),
	})
	if err != nil {
		return nil, toolkit.Errf("label creation", err)
	}

	return toolkit.JSONResultWithAny(d, map[string]any{"scope": labelScope(d)})
}

func (h *labelHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "label")
	if err != nil {
		return nil, err
	}

	d, err := findLabel(ctx, ref)
	if err != nil {
		return nil, err
	}

	if v, ok := toolkit.OptStr(args, "name"); ok && v != "" {
		d.Name = v
	}
	if v, ok := toolkit.OptStr(args, "color"); ok && v != "" {
		d.Color = v
	}
	if v, ok := toolkit.OptStr(args, "icon"); ok && v != "" {
		d.Icon = v
	}
	if v, ok := toolkit.OptStr(args, "description"); ok {
		d.Description = v
	}
	if d.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	d, err = sysService.DefaultLabelDefinition.Update(ctx, d)
	if err != nil {
		return nil, toolkit.Errf("label update", err)
	}

	return toolkit.JSONResultWithAny(d, map[string]any{"scope": labelScope(d)})
}

func (h *labelHandler) del(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "label")
	if err != nil {
		return nil, err
	}

	d, err := findLabel(ctx, ref)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultLabelDefinition.DeleteByID(ctx, d.ID); err != nil {
		return nil, toolkit.Errf("label delete", err)
	}

	return toolkit.Done("Label %q (%s) deleted. Resources that carried it keep the key, which is no longer shown.", d.Name, d.Key), nil
}

func (i labelItem) ItemSource() toolkit.Resource { return i.src }
