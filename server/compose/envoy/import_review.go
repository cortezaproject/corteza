package envoy

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
)

type (
	// ImportReview is what a baked import does to the store it is matched
	// against
	ImportReview struct {
		// Creates and Updates label the modules, pages and charts the import
		// adds and the ones it finds here
		Creates []string
		Updates []string

		// Leftovers are what the updated namespaces hold beyond the import
		Leftovers LeftoverSet

		// Unresolved are the references neither the import nor the store holds
		Unresolved []string
	}
)

// ReviewImport matches a baked import against the store without writing, and
// leaves the graph prepared: an Encode of it writes what was reviewed.
func ReviewImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, gg *envoyx.DepGraph, nodes envoyx.NodeSet) (r ImportReview, err error) {
	missing, err := ResolvePageBlockRefs(ctx, s, nodes)
	if err != nil {
		return
	}

	if r.Unresolved, err = UnresolvedRefs(ctx, s, dl, svc, gg); err != nil {
		return
	}
	r.Unresolved = append(r.Unresolved, missing...)

	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeStore, Params: map[string]any{"storer": s, "dal": dl}}
	if err = svc.Prepare(ctx, p, gg); err != nil {
		return
	}

	if r.Leftovers, err = Leftovers(ctx, s, gg, nodes); err != nil {
		return
	}

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil {
			continue
		}

		var (
			l      = Leftover{ResourceType: n.ResourceType}
			id     = n.Resource.GetID()
			stored uint64
		)

		if ns := gg.ParentForRef(n, n.References["NamespaceID"]); ns != nil && ns.Resource != nil {
			l.NamespaceID = ns.Resource.GetID()
			l.Namespace = ns.Resource.(*types.Namespace).Slug
		}

		switch res := n.Resource.(type) {
		case *types.Module:
			l.Name = firstOf(res.Handle, res.Name)
			if m, err := store.LookupComposeModuleByID(ctx, s, id); err == nil {
				stored = m.NamespaceID
			} else if err != store.ErrNotFound {
				return r, err
			}
		case *types.Page:
			l.Name = firstOf(res.Handle, res.Title)
			if pg, err := store.LookupComposePageByID(ctx, s, id); err == nil {
				stored = pg.NamespaceID
			} else if err != store.ErrNotFound {
				return r, err
			}
		case *types.Chart:
			l.Name = firstOf(res.Handle, res.Name)
			if c, err := store.LookupComposeChartByID(ctx, s, id); err == nil {
				stored = c.NamespaceID
			} else if err != store.ErrNotFound {
				return r, err
			}
		default:
			continue
		}

		if stored != 0 && stored == l.NamespaceID {
			r.Updates = append(r.Updates, l.Label())
		} else {
			r.Creates = append(r.Creates, l.Label())
		}
	}

	sort.Strings(r.Creates)
	sort.Strings(r.Updates)
	return
}

// UnresolvedRefs lists the references the graph could not resolve that this
// instance does not hold either
func UnresolvedRefs(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, gg *envoyx.DepGraph) (out []string, err error) {
	found := make(map[string]bool)
	for n, refs := range gg.NodesMissingRefs() {
		if n.Placeholder {
			continue
		}
		for field, ref := range refs {
			if ref.Optional || len(ref.Identifiers.Slice) == 0 {
				continue
			}
			// step arguments, a TAQ's triggers and the run-as user are
			// resolved when the workflow or TAQ is saved
			if strings.HasPrefix(field, "Steps.") || strings.HasPrefix(field, "Triggers.") || field == "RunAs" {
				continue
			}
			// agents and chatbots do not travel in an import; the ones page
			// blocks name are looked up by ResolvePageBlockRefs
			if ref.ResourceType == systemTypes.AgentResourceType || ref.ResourceType == systemTypes.ChatbotResourceType {
				continue
			}

			key := fmt.Sprintf("%s %v %v", ref.ResourceType, ref.Scope.Identifiers.Slice, ref.Identifiers.Slice)
			has, ok := found[key]
			if !ok {
				var nn envoyx.NodeSet
				nn, err = LookupRef(ctx, s, dl, svc, ref)
				if err != nil {
					return nil, fmt.Errorf("cannot look up %s %v: %w", ref.ResourceType, ref.Identifiers.Slice, err)
				}
				has = len(nn) > 0
				found[key] = has
			}
			if !has {
				out = append(out, fmt.Sprintf("%s %v %s: %s %v", n.ResourceType, n.Identifiers.Slice, field, ref.ResourceType, ref.Identifiers.Slice))
			}
		}
	}
	sort.Strings(out)
	return
}

// ProjectNamespaces names the namespaces a prepared import updates that
// belong to a project
func ProjectNamespaces(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) (out []string, err error) {
	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil || n.ResourceType != types.NamespaceResourceType {
			continue
		}

		ns, err := store.LookupComposeNamespaceByID(ctx, s, n.Resource.GetID())
		if err == store.ErrNotFound {
			continue
		} else if err != nil {
			return nil, err
		}
		if ns.ProjectID != 0 {
			out = append(out, ns.Slug)
		}
	}
	return
}

// LookupRef decodes what a reference names on this instance; nothing when the
// namespace it is scoped to is not here either
func LookupRef(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, ref envoyx.Ref) (envoyx.NodeSet, error) {
	if ref.Scope.ResourceType == types.NamespaceResourceType {
		held := false
		ids, slugs := ref.Scope.Identifiers.Idents()
		for _, slug := range slugs {
			if _, err := store.LookupComposeNamespaceBySlug(ctx, s, slug); err == nil {
				held = true
			} else if err != store.ErrNotFound {
				return nil, err
			}
		}
		for _, id := range ids {
			if _, err := store.LookupComposeNamespaceByID(ctx, s, id); err == nil {
				held = true
			} else if err != store.ErrNotFound {
				return nil, err
			}
		}
		if !held {
			return nil, nil
		}
	}

	nn, _, err := svc.Decode(ctx, envoyx.DecodeParams{
		Type:   envoyx.DecodeTypeStore,
		Params: map[string]any{"storer": s, "dal": dl},
		Filter: map[string]envoyx.ResourceFilter{
			ref.ResourceType: {Identifiers: ref.Identifiers, Scope: ref.Scope},
		},
	})
	return nn, err
}
