package service

import (
	"context"
	"encoding/json"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/weburl"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// searchNamespaceCap bounds how many namespaces one search looks inside
const searchNamespaceCap = 25

// searchInNamespaces runs find in each namespace the caller can read until
// limit hits are collected; a namespace the caller may not search is skipped
func searchInNamespaces(ctx context.Context, limit uint, find func(ns *types.Namespace, left uint) ([]*systemTypes.SearchHit, error)) (hits []*systemTypes.SearchHit, err error) {
	nn, _, err := DefaultNamespace.Find(ctx, types.NamespaceFilter{Paging: filter.Paging{Limit: searchNamespaceCap}})
	if err != nil {
		return nil, err
	}

	for _, ns := range nn {
		if uint(len(hits)) >= limit {
			break
		}
		if err = ctx.Err(); err != nil {
			return nil, err
		}

		found, err := find(ns, limit-uint(len(hits)))
		if err != nil {
			continue
		}
		hits = append(hits, found...)
	}

	return hits, nil
}

func init() {
	component := &types.Component{}

	systemService.RegisterSearchKind("namespace", "namespaces.search", component, func(ctx context.Context, q string, limit uint) (hits []*systemTypes.SearchHit, err error) {
		set, _, err := DefaultNamespace.Find(ctx, types.NamespaceFilter{Query: q, Paging: filter.Paging{Limit: limit}})
		for _, r := range set {
			name := r.Name
			if name == "" {
				name = r.Slug
			}
			hits = append(hits, namespaceTile(&systemTypes.SearchHit{Name: name, Link: weburl.ComposeNamespace(r.Slug)}, r))
		}
		return hits, err
	})

	systemService.RegisterSearchKind("module", "namespaces.search", component, func(ctx context.Context, q string, limit uint) ([]*systemTypes.SearchHit, error) {
		return searchInNamespaces(ctx, limit, func(ns *types.Namespace, left uint) (hits []*systemTypes.SearchHit, err error) {
			set, _, err := DefaultModule.Find(ctx, types.ModuleFilter{NamespaceID: ns.ID, Query: q, Paging: filter.Paging{Limit: left}})
			for _, r := range set {
				name := r.Name
				if name == "" {
					name = r.Handle
				}
				hits = append(hits, moduleTile(&systemTypes.SearchHit{Name: name, Link: weburl.ComposeModuleEdit(ns.Slug, r.ID)}, r))
			}
			return hits, err
		})
	})

	systemService.RegisterSearchKind("page", "namespaces.search", component, func(ctx context.Context, q string, limit uint) ([]*systemTypes.SearchHit, error) {
		return searchInNamespaces(ctx, limit, func(ns *types.Namespace, left uint) (hits []*systemTypes.SearchHit, err error) {
			set, _, err := DefaultPage.Find(ctx, types.PageFilter{NamespaceID: ns.ID, Query: q, Paging: filter.Paging{Limit: left}})
			for _, r := range set {
				// a record page shows one record and has no address without it
				if r.ModuleID != 0 {
					continue
				}
				name := r.Title
				if name == "" {
					name = r.Handle
				}
				hits = append(hits, pageTile(&systemTypes.SearchHit{Name: name, Link: weburl.ComposePage(ns.Slug, r.ID)}, r))
			}
			return hits, err
		})
	})

	systemService.RegisterSearchKind("chart", "namespaces.search", component, func(ctx context.Context, q string, limit uint) ([]*systemTypes.SearchHit, error) {
		return searchInNamespaces(ctx, limit, func(ns *types.Namespace, left uint) (hits []*systemTypes.SearchHit, err error) {
			set, _, err := DefaultChart.Find(ctx, types.ChartFilter{NamespaceID: ns.ID, Query: q, Paging: filter.Paging{Limit: left}})
			for _, r := range set {
				name := r.Name
				if name == "" {
					name = r.Handle
				}
				var icon, color string
				if r.Meta != nil {
					icon, color = r.Meta.Icon, r.Meta.Color
				}
				hits = append(hits, systemService.SearchTile(&systemTypes.SearchHit{Name: name, Link: weburl.ComposeChartEdit(ns.Slug, r.ID)}, icon, color))
			}
			return hits, err
		})
	})
}

// A namespace's tile: its preset icon, else its logo when it shows one
func namespaceTile(h *systemTypes.SearchHit, r *types.Namespace) *systemTypes.SearchHit {
	var logo string
	if r.Meta.LogoEnabled {
		logo = r.Meta.Logo
	}
	return systemService.SearchTile(h, r.Meta.Icon, r.Meta.Color, logo)
}

// A module's tile, from the icon and colour in its meta
func moduleTile(h *systemTypes.SearchHit, r *types.Module) *systemTypes.SearchHit {
	var meta struct {
		Icon  string `json:"icon"`
		Color string `json:"color"`
	}
	_ = json.Unmarshal(r.Meta, &meta)
	return systemService.SearchTile(h, meta.Icon, meta.Color)
}

// A page's tile, from its navigation icon: a library icon is a preset whose
// style names its colour, a link or an attachment an image
func pageTile(h *systemTypes.SearchHit, r *types.Page) *systemTypes.SearchHit {
	icon := r.Config.NavItem.Icon
	if icon == nil || icon.Src == "" {
		return h
	}
	switch icon.Type {
	case types.IconTypeLibrary:
		return systemService.SearchTile(h, icon.Src, icon.Style["hue"])
	case types.IconTypeLink, types.IconTypeAttachment, "":
		return systemService.SearchTile(h, "", "", icon.Src)
	}
	return h
}
