package envoy

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
)

type (
	// Leftover is a resource a namespace holds that an import into it does
	// not carry
	Leftover struct {
		ResourceType string `json:"resourceType"`
		ID           uint64 `json:"resourceID,string"`
		NamespaceID  uint64 `json:"namespaceID,string"`
		// Namespace is the slug of the namespace that holds it
		Namespace string `json:"namespace"`
		// Parent names the module of a field and the page of a layout
		Parent   string `json:"parent,omitempty"`
		ParentID uint64 `json:"-"`
		Name     string `json:"name"`
	}

	LeftoverSet []*Leftover
)

// Label names the leftover the way the import prints it
func (l Leftover) Label() string {
	kind := map[string]string{
		types.ModuleResourceType:      "module",
		types.ModuleFieldResourceType: "field",
		types.PageResourceType:        "page",
		types.PageLayoutResourceType:  "page layout",
		types.ChartResourceType:       "chart",
	}[l.ResourceType]

	name := l.Name
	if l.Parent != "" {
		name = l.Parent + "." + name
	}
	return fmt.Sprintf("%s %s/%s", kind, l.Namespace, name)
}

// Leftovers lists what the namespaces a prepared import updates hold beyond
// it: modules, pages and charts of the namespace, the fields of the modules
// and the layouts of the pages it carries. A kind the import carries none of
// for a namespace is not compared there, so a partial bundle leaves the rest
// of the namespace out of the list.
func Leftovers(ctx context.Context, s store.Storer, gg *envoyx.DepGraph, nodes envoyx.NodeSet) (out LeftoverSet, err error) {
	var (
		// the stored IDs the import carries, by resource type and by parent
		carried = make(map[string]map[uint64]map[uint64]bool)

		parentID = func(n *envoyx.Node, ref string) uint64 {
			p := gg.ParentForRef(n, n.References[ref])
			if p == nil || p.Resource == nil {
				return 0
			}
			return p.Resource.GetID()
		}

		parentRef = map[string]string{
			types.ModuleResourceType:      "NamespaceID",
			types.PageResourceType:        "NamespaceID",
			types.ChartResourceType:       "NamespaceID",
			types.ModuleFieldResourceType: "ModuleID",
			types.PageLayoutResourceType:  "PageID",
		}

		namespaces []*types.Namespace
	)

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil {
			continue
		}

		if n.ResourceType == types.NamespaceResourceType {
			ns, err := store.LookupComposeNamespaceByID(ctx, s, n.Resource.GetID())
			if err == store.ErrNotFound {
				continue
			} else if err != nil {
				return nil, err
			}
			namespaces = append(namespaces, ns)
			continue
		}

		ref, ok := parentRef[n.ResourceType]
		if !ok {
			continue
		}
		pID := parentID(n, ref)
		if carried[n.ResourceType] == nil {
			carried[n.ResourceType] = make(map[uint64]map[uint64]bool)
		}
		if carried[n.ResourceType][pID] == nil {
			carried[n.ResourceType][pID] = make(map[uint64]bool)
		}
		carried[n.ResourceType][pID][n.Resource.GetID()] = true
	}

	left := func(ns *types.Namespace, rt string, parent uint64, id uint64, parentName, name string) {
		// nothing of the kind under the parent: not compared
		if len(carried[rt][parent]) == 0 || carried[rt][parent][id] {
			return
		}
		out = append(out, &Leftover{
			ResourceType: rt,
			ID:           id,
			NamespaceID:  ns.ID,
			Namespace:    ns.Slug,
			Parent:       parentName,
			ParentID:     parent,
			Name:         name,
		})
	}

	for _, ns := range namespaces {
		mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: ns.ID})
		if err != nil {
			return nil, err
		}
		for _, m := range mm {
			left(ns, types.ModuleResourceType, ns.ID, m.ID, "", firstOf(m.Handle, m.Name))

			ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{m.ID}})
			if err != nil {
				return nil, err
			}
			for _, f := range ff {
				left(ns, types.ModuleFieldResourceType, m.ID, f.ID, firstOf(m.Handle, m.Name), f.Name)
			}
		}

		pp, _, err := store.SearchComposePages(ctx, s, types.PageFilter{NamespaceID: ns.ID})
		if err != nil {
			return nil, err
		}
		for _, p := range pp {
			left(ns, types.PageResourceType, ns.ID, p.ID, "", firstOf(p.Handle, p.Title))

			ll, _, err := store.SearchComposePageLayouts(ctx, s, types.PageLayoutFilter{NamespaceID: ns.ID, PageID: p.ID})
			if err != nil {
				return nil, err
			}
			for _, l := range ll {
				left(ns, types.PageLayoutResourceType, p.ID, l.ID, firstOf(p.Handle, p.Title), firstOf(l.Handle, l.Meta.Title))
			}
		}

		cc, _, err := store.SearchComposeCharts(ctx, s, types.ChartFilter{NamespaceID: ns.ID})
		if err != nil {
			return nil, err
		}
		for _, c := range cc {
			left(ns, types.ChartResourceType, ns.ID, c.ID, "", firstOf(c.Handle, c.Name))
		}
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Label() < out[j].Label() })
	return
}

// PruneLeftovers removes the leftovers: modules, pages, layouts and charts are
// marked deleted and can be restored, a field is removed from its module. The
// records and their values stay where they are stored.
func PruneLeftovers(ctx context.Context, s store.Storer, dl dal.FullService, ll LeftoverSet) (err error) {
	var (
		now = time.Now().Round(time.Second)

		// modules that lost a field, whose model is built again
		changed = make(map[uint64]bool)
	)

	for _, l := range ll {
		switch l.ResourceType {
		case types.ModuleResourceType:
			m, err := store.LookupComposeModuleByID(ctx, s, l.ID)
			if err != nil {
				return err
			}
			m.DeletedAt = &now
			if err = store.UpdateComposeModule(ctx, s, m); err != nil {
				return err
			}
			if err = service.DalModelRemove(ctx, dl, m); err != nil {
				return err
			}

		case types.ModuleFieldResourceType:
			if err = store.DeleteComposeModuleFieldByID(ctx, s, l.ID); err != nil {
				return err
			}
			changed[l.ParentID] = true

		case types.PageResourceType:
			p, err := store.LookupComposePageByID(ctx, s, l.ID)
			if err != nil {
				return err
			}
			p.DeletedAt = &now
			if err = store.UpdateComposePage(ctx, s, p); err != nil {
				return err
			}

		case types.PageLayoutResourceType:
			pl, err := store.LookupComposePageLayoutByID(ctx, s, l.ID)
			if err != nil {
				return err
			}
			pl.DeletedAt = &now
			if err = store.UpdateComposePageLayout(ctx, s, pl); err != nil {
				return err
			}

		case types.ChartResourceType:
			c, err := store.LookupComposeChartByID(ctx, s, l.ID)
			if err != nil {
				return err
			}
			c.DeletedAt = &now
			if err = store.UpdateComposeChart(ctx, s, c); err != nil {
				return err
			}
		}
	}

	for moduleID := range changed {
		m, err := store.LookupComposeModuleByID(ctx, s, moduleID)
		if err != nil {
			return err
		}
		if m.Fields, _, err = store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{m.ID}}); err != nil {
			return err
		}
		ns, err := store.LookupComposeNamespaceByID(ctx, s, m.NamespaceID)
		if err != nil {
			return err
		}
		models, err := service.ModulesToModelSet(dl, ns, m)
		if err != nil {
			return err
		}
		for _, model := range models {
			if _, err = dl.ReplaceModel(ctx, nil, model); err != nil {
				return err
			}
		}
	}

	return nil
}

func firstOf(vv ...string) string {
	for _, v := range vv {
		if v != "" {
			return v
		}
	}
	return ""
}
