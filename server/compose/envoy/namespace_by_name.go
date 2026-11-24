package envoy

import (
	"context"
	"fmt"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
)

// MatchNamespacesByName finds each namespace the import carries without a
// slug and this instance does not hold under its ID: the one namespace of no
// project without a slug that has its name. The node is marked as found by
// its name, and the import names it by its ID here as well, so what is in it
// is matched inside it. A name two namespaces share, on either side, cannot
// tell them apart and refuses the import.
func MatchNamespacesByName(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) error {
	var (
		loose []*envoyx.Node
		count = map[string]int{}
	)
	for _, n := range nodes {
		ns, ok := n.Resource.(*types.Namespace)
		if n.Placeholder || !ok || ns.Slug != "" || nameKey(ns.Name) == "" {
			continue
		}
		loose = append(loose, n)
		count[nameKey(ns.Name)]++
	}
	if len(loose) == 0 {
		return nil
	}

	stored, _, err := store.SearchComposeNamespaces(ctx, s, types.NamespaceFilter{})
	if err != nil {
		return err
	}
	held := make(map[uint64]bool, len(stored))
	for _, ns := range stored {
		held[ns.ID] = true
	}

	for _, n := range loose {
		ns := n.Resource.(*types.Namespace)
		ids, _ := n.Identifiers.Idents()
		if held[ns.ID] || anyHeld(held, ids) {
			continue
		}

		var cands []*types.Namespace
		for _, c := range stored {
			if c.ProjectID == 0 && c.Slug == "" && nameKey(c.Name) == nameKey(ns.Name) {
				cands = append(cands, c)
			}
		}
		switch {
		case len(cands) == 0:
			continue
		case len(cands) > 1 || count[nameKey(ns.Name)] > 1:
			return fmt.Errorf(
				"namespace %q: %d without a slug here and %d in the import share this name; give them slugs so a release can tell them apart",
				strings.TrimSpace(ns.Name), len(cands), count[nameKey(ns.Name)],
			)
		}

		nameNamespace(nodes, n, cands[0].ID)
		n.MatchByName()
	}
	return nil
}

// nameNamespace adds the ID the namespace has here to how the import names
// it: the namespace itself, every scope in it and every reference to it
func nameNamespace(nodes envoyx.NodeSet, ns *envoyx.Node, id uint64) {
	was := withID(ns.Identifiers, 0)
	ns.Identifiers = withID(ns.Identifiers, id)

	names := func(ii envoyx.Identifiers) bool { return ii.HasIntersection(was) }
	for _, n := range nodes {
		if n.Scope.ResourceType == types.NamespaceResourceType && names(n.Scope.Identifiers) {
			n.Scope.Identifiers = withID(n.Scope.Identifiers, id)
		}
		for k, r := range n.References {
			if r.ResourceType == types.NamespaceResourceType && names(r.Identifiers) {
				r.Identifiers = withID(r.Identifiers, id)
			}
			if r.Scope.ResourceType == types.NamespaceResourceType && names(r.Scope.Identifiers) {
				r.Scope.Identifiers = withID(r.Scope.Identifiers, id)
			}
			n.References[k] = r
		}
	}
}

// withID is a copy of the identifiers with the ID added; a copy, since
// identifiers copied by value share their index
func withID(ii envoyx.Identifiers, id uint64) (out envoyx.Identifiers) {
	for _, v := range ii.Slice {
		out = out.Add(v)
	}
	return out.Add(id)
}

func anyHeld(held map[uint64]bool, ids []uint64) bool {
	for _, id := range ids {
		if held[id] {
			return true
		}
	}
	return false
}

func nameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
