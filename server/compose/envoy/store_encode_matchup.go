package envoy

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
)

// Matchups for compose resources whose identity is narrower than their
// namespace: a field is named within its module, a layout within its page,
// and a record page without a handle is the one page of its module. Handles
// and field names compare whatever their case, as the unique indexes do.
//
// A module, chart or page without a handle that is not found by its ID (a
// release made elsewhere gave it another) is the one stored resource of its
// namespace with no handle and the same name; two that share it on either
// side cannot be told apart and refuse the import.

// matchupIndex loads a namespace's modules, fields, pages and layouts once
type matchupIndex struct {
	ctx context.Context
	s   store.Storer

	modules map[uint64]types.ModuleSet
	charts  map[uint64]types.ChartSet
	fields  map[uint64]types.ModuleFieldSet
	pages   map[uint64]types.PageSet
	layouts map[uint64]types.PageLayoutSet
}

func newMatchupIndex(ctx context.Context, s store.Storer) *matchupIndex {
	return &matchupIndex{
		ctx:     ctx,
		s:       s,
		modules: make(map[uint64]types.ModuleSet),
		charts:  make(map[uint64]types.ChartSet),
		fields:  make(map[uint64]types.ModuleFieldSet),
		pages:   make(map[uint64]types.PageSet),
		layouts: make(map[uint64]types.PageLayoutSet),
	}
}

func (x *matchupIndex) namespaceModules(nsID uint64) (types.ModuleSet, error) {
	if mm, ok := x.modules[nsID]; ok {
		return mm, nil
	}
	mm, _, err := store.SearchComposeModules(x.ctx, x.s, types.ModuleFilter{NamespaceID: nsID})
	x.modules[nsID] = mm
	return mm, err
}

func (x *matchupIndex) namespaceCharts(nsID uint64) (types.ChartSet, error) {
	if cc, ok := x.charts[nsID]; ok {
		return cc, nil
	}
	cc, _, err := store.SearchComposeCharts(x.ctx, x.s, types.ChartFilter{NamespaceID: nsID})
	x.charts[nsID] = cc
	return cc, err
}

func (x *matchupIndex) namespaceFields(nsID uint64) (types.ModuleFieldSet, error) {
	if ff, ok := x.fields[nsID]; ok {
		return ff, nil
	}
	mm, err := x.namespaceModules(nsID)
	if err != nil || len(mm) == 0 {
		return nil, err
	}
	ff, _, err := store.SearchComposeModuleFields(x.ctx, x.s, types.ModuleFieldFilter{ModuleID: mm.IDs()})
	x.fields[nsID] = ff
	return ff, err
}

func (x *matchupIndex) namespacePages(nsID uint64) (types.PageSet, error) {
	if pp, ok := x.pages[nsID]; ok {
		return pp, nil
	}
	pp, _, err := store.SearchComposePages(x.ctx, x.s, types.PageFilter{NamespaceID: nsID})
	x.pages[nsID] = pp
	return pp, err
}

func (x *matchupIndex) namespaceLayouts(nsID uint64) (types.PageLayoutSet, error) {
	if ll, ok := x.layouts[nsID]; ok {
		return ll, nil
	}
	ll, _, err := store.SearchComposePageLayouts(x.ctx, x.s, types.PageLayoutFilter{NamespaceID: nsID})
	x.layouts[nsID] = ll
	return ll, err
}

func isIdentifier(idf string, id uint64, handle string) bool {
	return (handle != "" && strings.EqualFold(handle, idf)) || strconv.FormatUint(id, 10) == idf
}

func findModuleByIdentifiers(mm types.ModuleSet, ii envoyx.Identifiers) *types.Module {
	for _, idf := range ii.Slice {
		for _, m := range mm {
			if isIdentifier(idf, m.ID, m.Handle) {
				return m
			}
		}
	}
	return nil
}

func findChartByIdentifiers(cc types.ChartSet, ii envoyx.Identifiers) *types.Chart {
	for _, idf := range ii.Slice {
		for _, c := range cc {
			if isIdentifier(idf, c.ID, c.Handle) {
				return c
			}
		}
	}
	return nil
}

// byName collects the nodes without a handle left unmatched, to be matched
// by name once every other node has claimed what it matched
type byName struct {
	kind  string
	nodes map[string][]int
	ns    map[string]uint64
	names map[string]string
}

func newByName(kind string) *byName {
	return &byName{kind: kind, nodes: map[string][]int{}, ns: map[string]uint64{}, names: map[string]string{}}
}

func (b *byName) add(i int, nsID uint64, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	k := fmt.Sprintf("%d/%s", nsID, strings.ToLower(name))
	b.nodes[k] = append(b.nodes[k], i)
	b.ns[k] = nsID
	b.names[k] = name
}

// match pairs each collected name with the one stored resource of its
// namespace that has no handle, carries that name and nothing else claimed,
// and marks the node as found by its name
func match[T any](b *byName, nn envoyx.NodeSet, uu map[int]T, id func(T) uint64, stored func(nsID uint64) ([]T, error), handle, name func(T) string) error {
	taken := map[uint64]bool{}
	for _, u := range uu {
		taken[id(u)] = true
	}

	for k, ii := range b.nodes {
		all, err := stored(b.ns[k])
		if err != nil {
			return err
		}
		var cands []T
		for _, c := range all {
			if handle(c) == "" && !taken[id(c)] && strings.EqualFold(strings.TrimSpace(name(c)), b.names[k]) {
				cands = append(cands, c)
			}
		}
		switch {
		case len(cands) == 0:
		case len(cands) == 1 && len(ii) == 1:
			uu[ii[0]] = cands[0]
			nn[ii[0]].MatchByName()
		default:
			return fmt.Errorf(
				"%s %q: %d without a handle here and %d in the import share this name; give them handles so a release can tell them apart",
				b.kind, b.names[k], len(cands), len(ii),
			)
		}
	}
	return nil
}

// matchupModulesCustom finds a module by ID or handle in its namespace, and a
// module without a handle by its name
func (e StoreEncoder) matchupModulesCustom(ctx context.Context, s store.Storer, uu map[int]types.Module, scopes envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	x := newMatchupIndex(ctx, s)
	rest := newByName("module")

	for i, n := range nn {
		scope := scopes[i]
		if scope == nil {
			continue
		}
		nsID := scope.Resource.GetID()

		mm, err := x.namespaceModules(nsID)
		if err != nil {
			return err
		}
		if m := findModuleByIdentifiers(mm, n.Identifiers); m != nil {
			uu[i] = *m
			continue
		}
		if res, ok := n.Resource.(*types.Module); ok && res.Handle == "" {
			rest.add(i, nsID, res.Name)
		}
	}

	return match(rest, nn, uu,
		func(m types.Module) uint64 { return m.ID },
		func(nsID uint64) (out []types.Module, err error) {
			mm, err := x.namespaceModules(nsID)
			for _, m := range mm {
				out = append(out, *m)
			}
			return
		},
		func(m types.Module) string { return m.Handle },
		func(m types.Module) string { return m.Name },
	)
}

// matchupChartsCustom finds a chart by ID or handle in its namespace, and a
// chart without a handle by its name
func (e StoreEncoder) matchupChartsCustom(ctx context.Context, s store.Storer, uu map[int]types.Chart, scopes envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	x := newMatchupIndex(ctx, s)
	rest := newByName("chart")

	for i, n := range nn {
		scope := scopes[i]
		if scope == nil {
			continue
		}
		nsID := scope.Resource.GetID()

		cc, err := x.namespaceCharts(nsID)
		if err != nil {
			return err
		}
		if c := findChartByIdentifiers(cc, n.Identifiers); c != nil {
			uu[i] = *c
			continue
		}
		if res, ok := n.Resource.(*types.Chart); ok && res.Handle == "" {
			rest.add(i, nsID, res.Name)
		}
	}

	return match(rest, nn, uu,
		func(c types.Chart) uint64 { return c.ID },
		func(nsID uint64) (out []types.Chart, err error) {
			cc, err := x.namespaceCharts(nsID)
			for _, c := range cc {
				out = append(out, *c)
			}
			return
		},
		func(c types.Chart) string { return c.Handle },
		func(c types.Chart) string { return c.Name },
	)
}

func findPageByIdentifiers(pp types.PageSet, ii envoyx.Identifiers) *types.Page {
	for _, idf := range ii.Slice {
		for _, p := range pp {
			if isIdentifier(idf, p.ID, p.Handle) {
				return p
			}
		}
	}
	return nil
}

// matchupModuleFieldsCustom finds a field by name inside its own module, the
// module being found in the field's namespace by its reference; a field whose
// module is not found that way is still found by its ID
func (e StoreEncoder) matchupModuleFieldsCustom(ctx context.Context, s store.Storer, uu map[int]types.ModuleField, scopes envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	x := newMatchupIndex(ctx, s)

	for i, n := range nn {
		scope := scopes[i]
		if scope == nil {
			continue
		}
		nsID := scope.Resource.GetID()

		mm, err := x.namespaceModules(nsID)
		if err != nil {
			return err
		}
		ff, err := x.namespaceFields(nsID)
		if err != nil {
			return err
		}

		var mod *types.Module
		if ref, ok := n.References["ModuleID"]; ok {
			mod = findModuleByIdentifiers(mm, ref.Identifiers)
		}

	identifiers:
		for _, idf := range n.Identifiers.Slice {
			for _, f := range ff {
				if strconv.FormatUint(f.ID, 10) == idf || (mod != nil && f.ModuleID == mod.ID && strings.EqualFold(f.Name, idf)) {
					uu[i] = *f
					break identifiers
				}
			}
		}
	}

	return
}

// matchupPagesCustom finds a page by ID or handle in its namespace, and a
// record page without a handle by its module, any other by its title
func (e StoreEncoder) matchupPagesCustom(ctx context.Context, s store.Storer, uu map[int]types.Page, scopes envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	x := newMatchupIndex(ctx, s)
	rest := newByName("page")

	for i, n := range nn {
		scope := scopes[i]
		if scope == nil {
			continue
		}
		nsID := scope.Resource.GetID()

		pp, err := x.namespacePages(nsID)
		if err != nil {
			return err
		}
		if p := findPageByIdentifiers(pp, n.Identifiers); p != nil {
			uu[i] = *p
			continue
		}

		res, ok := n.Resource.(*types.Page)
		if !ok || res.Handle != "" {
			continue
		}
		ref, ok := n.References["ModuleID"]
		if !ok {
			rest.add(i, nsID, res.Title)
			continue
		}
		mm, err := x.namespaceModules(nsID)
		if err != nil {
			return err
		}
		mod := findModuleByIdentifiers(mm, ref.Identifiers)
		if mod == nil {
			continue
		}
		for _, p := range pp {
			if p.ModuleID == mod.ID {
				uu[i] = *p
				break
			}
		}
	}

	// a page that is not a record page goes by its title
	return match(rest, nn, uu,
		func(p types.Page) uint64 { return p.ID },
		func(nsID uint64) (out []types.Page, err error) {
			pp, err := x.namespacePages(nsID)
			for _, p := range pp {
				if p.ModuleID == 0 {
					out = append(out, *p)
				}
			}
			return
		},
		func(p types.Page) string { return p.Handle },
		func(p types.Page) string { return p.Title },
	)
}

// matchupPageLayoutsCustom finds a layout by ID in its namespace, or by handle
// within its page; a handle the namespace holds once stands for that layout
// when the page is not found
func (e StoreEncoder) matchupPageLayoutsCustom(ctx context.Context, s store.Storer, uu map[int]types.PageLayout, scopes envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	x := newMatchupIndex(ctx, s)

	for i, n := range nn {
		scope := scopes[i]
		if scope == nil {
			continue
		}
		nsID := scope.Resource.GetID()

		ll, err := x.namespaceLayouts(nsID)
		if err != nil {
			return err
		}
		pp, err := x.namespacePages(nsID)
		if err != nil {
			return err
		}

		var page *types.Page
		if ref, ok := n.References["PageID"]; ok {
			page = findPageByIdentifiers(pp, ref.Identifiers)
		}

		var match *types.PageLayout
	identifiers:
		for _, idf := range n.Identifiers.Slice {
			var byHandle []*types.PageLayout
			for _, l := range ll {
				if strconv.FormatUint(l.ID, 10) == idf {
					match = l
					break identifiers
				}
				if l.Handle == "" || !strings.EqualFold(l.Handle, idf) {
					continue
				}
				if page != nil && l.PageID == page.ID {
					match = l
					break identifiers
				}
				byHandle = append(byHandle, l)
			}
			if page == nil && len(byHandle) == 1 {
				match = byHandle[0]
				break
			}
		}

		if match != nil {
			uu[i] = *match
		}
	}

	return
}
