package service

import (
	"context"
	"encoding/json"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// searchNamespaces answers, for one search, which namespaces the caller can
// read, looking each one up once
type searchNamespaces struct {
	ctx  context.Context
	seen map[uint64]*types.Namespace
}

func newSearchNamespaces(ctx context.Context) *searchNamespaces {
	return &searchNamespaces{ctx: ctx, seen: make(map[uint64]*types.Namespace)}
}

// get returns the namespace when it exists, is not deleted and the caller can
// read it, else nil
func (c *searchNamespaces) get(id uint64) *types.Namespace {
	if ns, ok := c.seen[id]; ok {
		return ns
	}

	ns, err := store.LookupComposeNamespaceByID(c.ctx, DefaultStore, id)
	if err != nil || ns.DeletedAt != nil || !DefaultAccessControl.CanReadNamespace(c.ctx, ns) {
		ns = nil
	}
	c.seen[id] = ns
	return ns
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
			// a project's own namespace opens in the project, where it is built
			link := weburl.ComposeNamespace(r.Slug)
			if r.ProjectID != 0 {
				link = weburl.ProjectStage(r.ProjectID, "build")
			}
			hits = append(hits, namespaceTile(&systemTypes.SearchHit{Name: name, Link: link, Sub: systemService.SearchSub(name, q, r.Slug), ProjectID: r.ProjectID}, r))
		}
		return hits, err
	})

	// Modules, pages and charts are each found with one query over every
	// namespace; a hit stays when the caller can read it and may search its
	// kind in the namespace it belongs to.
	systemService.RegisterSearchKind("module", "namespaces.search", component, func(ctx context.Context, q string, limit uint) (hits []*systemTypes.SearchHit, err error) {
		nn := newSearchNamespaces(ctx)
		set, _, err := store.SearchComposeModules(ctx, DefaultStore, types.ModuleFilter{
			Query:  q,
			Paging: filter.Paging{Limit: limit},
			Check: func(r *types.Module) (bool, error) {
				ns := nn.get(r.NamespaceID)
				return ns != nil && DefaultAccessControl.CanSearchModulesOnNamespace(ctx, ns) && DefaultAccessControl.CanReadModule(ctx, r), nil
			},
		})
		for _, r := range set {
			name := r.Name
			if name == "" {
				name = r.Handle
			}
			hits = append(hits, moduleTile(&systemTypes.SearchHit{Name: name, Link: weburl.ComposeModuleEdit(nn.get(r.NamespaceID).Slug, r.ID), Sub: systemService.SearchSub(name, q, r.Handle), ProjectID: nn.get(r.NamespaceID).ProjectID}, r))
		}
		return hits, err
	})

	systemService.RegisterSearchKind("page", "namespaces.search", component, func(ctx context.Context, q string, limit uint) (hits []*systemTypes.SearchHit, err error) {
		nn := newSearchNamespaces(ctx)
		set, _, err := store.SearchComposePages(ctx, DefaultStore, types.PageFilter{
			Query:  q,
			Paging: filter.Paging{Limit: limit},
			Check: func(r *types.Page) (bool, error) {
				// a record page shows one record and has no address without it
				if r.ModuleID != 0 {
					return false, nil
				}
				ns := nn.get(r.NamespaceID)
				return ns != nil && DefaultAccessControl.CanSearchPagesOnNamespace(ctx, ns) && DefaultAccessControl.CanReadPage(ctx, r), nil
			},
		})
		for _, r := range set {
			name := r.Title
			if name == "" {
				name = r.Handle
			}
			hit := &systemTypes.SearchHit{Name: name, Link: weburl.ComposePage(nn.get(r.NamespaceID).Slug, r.ID), Sub: systemService.SearchSub(name, q, r.Description, r.Handle), ProjectID: nn.get(r.NamespaceID).ProjectID}
			hits = append(hits, pageTile(hit, r))
		}
		return hits, err
	})

	systemService.RegisterSearchKind("chart", "namespaces.search", component, func(ctx context.Context, q string, limit uint) (hits []*systemTypes.SearchHit, err error) {
		nn := newSearchNamespaces(ctx)
		set, _, err := store.SearchComposeCharts(ctx, DefaultStore, types.ChartFilter{
			Query:  q,
			Paging: filter.Paging{Limit: limit},
			Check: func(r *types.Chart) (bool, error) {
				ns := nn.get(r.NamespaceID)
				return ns != nil && DefaultAccessControl.CanSearchChartsOnNamespace(ctx, ns) && DefaultAccessControl.CanReadChart(ctx, r), nil
			},
		})
		for _, r := range set {
			name := r.Name
			if name == "" {
				name = r.Handle
			}
			var icon, color string
			if r.Meta != nil {
				icon, color = r.Meta.Icon, r.Meta.Color
			}
			hits = append(hits, systemService.SearchTile(&systemTypes.SearchHit{Name: name, Link: weburl.ComposeChartEdit(nn.get(r.NamespaceID).Slug, r.ID), Sub: systemService.SearchSub(name, q, r.Handle), ProjectID: nn.get(r.NamespaceID).ProjectID}, icon, color))
		}
		return hits, err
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
