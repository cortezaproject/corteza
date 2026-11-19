package envoyx

import (
	"context"
	"sort"
)

func (svc *Service) decodeStore(ctx context.Context, p DecodeParams) (nn NodeSet, err error) {
	var aux NodeSet
	for _, d := range svc.decoders[DecodeTypeStore] {
		aux, err = d.Decode(ctx, p)
		if err != nil {
			return
		}
		nn = append(nn, aux...)
	}

	return
}

// prepareStore matches the graph's nodes to what the store holds, giving a
// matched node the stored resource's ID; it writes nothing and runs once per
// graph
func (svc *Service) prepareStore(ctx context.Context, dg *DepGraph, p EncodeParams) (err error) {
	if dg.prepared {
		return
	}

	// @note this is ok for now but if we add things like importing into
	//       multiple instances at the same time, this won't be ok and each
	//       encoder should get it's own thing
	byType := depNodesByResourceType(dg.allNodes()...)
	for _, rt := range prepareOrder(byType) {
		nn := byType[rt]
		for _, e := range svc.preparers[EncodeTypeStore] {
			err = e.Prepare(ctx, p, rt, OmitPlaceholderNodes(unpackDepNodes(nn...)...))
			if err != nil {
				return
			}
		}
		shareStoredIDs(nn)
	}

	dg.prepared = true
	return
}

func (svc *Service) encodeStore(ctx context.Context, dg *DepGraph, p EncodeParams) (err error) {
	if err = svc.prepareStore(ctx, dg, p); err != nil {
		return
	}

	// Encoding
	nodes := NodesByResourceType(writtenRoots(dg)...)
	for _, rt := range svc.sortResourceTypes(nodes) {
		nn := nodes[rt]
		for _, se := range svc.encoders[EncodeTypeStore] {
			err = se.Encode(ctx, p, rt, OmitPlaceholderNodes(nn...), dg)
			if err != nil {
				return
			}
		}
	}

	return
}

// prepareOrder lists the resource types so that a type comes after the types
// its nodes reference; types that reference each other keep name order
func prepareOrder(byType map[string][]*depNode) (out []string) {
	after := make(map[string]map[string]bool, len(byType))
	for rt, nn := range byType {
		after[rt] = map[string]bool{}
		for _, n := range nn {
			for pn := range n.parents {
				prt := pn.Node.ResourceType
				if _, ok := byType[prt]; ok && prt != rt {
					after[rt][prt] = true
				}
			}
		}
	}

	done := make(map[string]bool, len(byType))
	for len(out) < len(byType) {
		var ready, left []string
		for rt := range byType {
			if done[rt] {
				continue
			}
			left = append(left, rt)
			waits := false
			for prt := range after[rt] {
				waits = waits || !done[prt]
			}
			if !waits {
				ready = append(ready, rt)
			}
		}
		sort.Strings(ready)
		if len(ready) == 0 {
			sort.Strings(left)
			ready = left[:1]
		}
		for _, rt := range ready {
			done[rt] = true
			out = append(out, rt)
		}
	}
	return
}

// shareStoredIDs adds the ID each prepared node will be stored under to the
// references its dependants hold to it, so a node matched to a stored
// resource by something other than its ID is found by theirs too
func shareStoredIDs(nn []*depNode) {
	for _, n := range nn {
		if n.Node.Placeholder || n.Node.Resource == nil {
			continue
		}
		id := n.Node.Resource.GetID()
		if id == 0 {
			continue
		}
		for c := range n.children {
			for field, ref := range c.Node.References {
				if ref.ResourceType != n.Node.ResourceType || !sharesIdentifier(n.Node.Identifiers, ref.Identifiers) {
					continue
				}
				ref.Identifiers = ref.Identifiers.Add(id)
				c.Node.References[field] = ref
			}
		}
	}
}

func sharesIdentifier(a, b Identifiers) bool {
	for _, i := range b.Slice {
		if a.Index[i] {
			return true
		}
	}
	return false
}

func (svc *Service) sortResourceTypes(nn map[string]NodeSet) (out []string) {
	for rt := range nn {
		out = append(out, rt)
	}
	sort.Strings(out)

	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}

	return
}
