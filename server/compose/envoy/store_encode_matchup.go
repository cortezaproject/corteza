package envoy

import (
	"context"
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

// matchupIndex loads a namespace's modules, fields, pages and layouts once
type matchupIndex struct {
	ctx context.Context
	s   store.Storer

	modules map[uint64]types.ModuleSet
	fields  map[uint64]types.ModuleFieldSet
	pages   map[uint64]types.PageSet
	layouts map[uint64]types.PageLayoutSet
}

func newMatchupIndex(ctx context.Context, s store.Storer) *matchupIndex {
	return &matchupIndex{
		ctx:     ctx,
		s:       s,
		modules: make(map[uint64]types.ModuleSet),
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
// record page without a handle by its module
func (e StoreEncoder) matchupPagesCustom(ctx context.Context, s store.Storer, uu map[int]types.Page, scopes envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	x := newMatchupIndex(ctx, s)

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

	return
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
