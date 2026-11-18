package commands

import (
	"context"
	"fmt"
	"sort"
	"strings"

	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	ImportOptions struct {
		Envoy envoyx.EnvoyConfig

		// AllowUnresolved imports references neither the import nor this
		// instance holds as they are
		AllowUnresolved bool

		// Prune removes what the namespaces the import updates hold beyond it
		Prune bool
	}

	ImportReport struct {
		// Leftovers are the resources the updated namespaces hold that the
		// import does not carry
		Leftovers composeEnvoy.LeftoverSet

		// Pruned tells the leftovers were removed
		Pruned bool
	}
)

// ImportNodes imports decoded nodes into the store in one transaction. The
// instance's roles stand in for the ones the import names without carrying,
// and a reference that neither the import nor the instance holds refuses the
// import unless AllowUnresolved.
func ImportNodes(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, providers []envoyx.Provider, nodes envoyx.NodeSet, opt ImportOptions) error {
	_, err := ImportNodesReport(ctx, s, dl, svc, providers, nodes, opt)
	return err
}

// ImportNodesReport imports as ImportNodes does and reports what the updated
// namespaces hold beyond the import, removed in the same transaction with
// Prune.
func ImportNodesReport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, providers []envoyx.Provider, nodes envoyx.NodeSet, opt ImportOptions) (report ImportReport, err error) {
	params := map[string]any{
		"storer":          s,
		"dal":             dl,
		"allowUnresolved": opt.AllowUnresolved,
	}

	roles, _, err := svc.Decode(ctx, envoyx.DecodeParams{
		Type:   envoyx.DecodeTypeStore,
		Params: params,
		Filter: map[string]envoyx.ResourceFilter{types.RoleResourceType: {}},
	})
	if err != nil {
		return
	}
	for _, r := range roles {
		if carried(nodes, r) {
			continue
		}
		r.Placeholder = true
		nodes = append(nodes, r)
	}

	// agents and chatbots the page blocks name by handle take their IDs here
	missingBlockRefs, err := composeEnvoy.ResolvePageBlockRefs(ctx, s, nodes)
	if err != nil {
		return
	}

	ep := envoyx.EncodeParams{Type: envoyx.EncodeTypeStore, Params: params}
	ep.Envoy = opt.Envoy

	gg, err := svc.Bake(ctx, ep, providers, nodes...)
	if err != nil {
		return
	}

	if !opt.AllowUnresolved {
		missing, err := unresolvedRefs(ctx, s, dl, svc, gg)
		if err != nil {
			return report, err
		}
		missing = append(missing, missingBlockRefs...)
		if len(missing) > 0 {
			return report, fmt.Errorf("references not found in the import or on this instance (import with --allow-unresolved to keep them as they are):\n  %s", strings.Join(missing, "\n  "))
		}
	}

	err = store.Tx(ctx, s, func(ctx context.Context, s store.Storer) (err error) {
		ep.Params["storer"] = s
		if err = svc.Prepare(ctx, ep, gg); err != nil {
			return
		}
		if report.Leftovers, err = composeEnvoy.Leftovers(ctx, s, gg, nodes); err != nil {
			return
		}
		if err = svc.Encode(ctx, ep, gg); err != nil {
			return
		}
		if opt.Prune && len(report.Leftovers) > 0 {
			if err = composeEnvoy.PruneLeftovers(ctx, s, dl, report.Leftovers); err != nil {
				return
			}
			report.Pruned = true
		}
		return
	})
	return
}

// carried tells whether the import holds a node for the same resource
func carried(nodes envoyx.NodeSet, r *envoyx.Node) bool {
	for _, n := range nodes {
		if n.ResourceType == r.ResourceType && n.Identifiers.HasIntersection(r.Identifiers) {
			return true
		}
	}
	return false
}

// unresolvedRefs lists the references the graph could not resolve that this
// instance does not hold either
func unresolvedRefs(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, gg *envoyx.DepGraph) (out []string, err error) {
	found := make(map[string]bool)
	for n, refs := range gg.NodesMissingRefs() {
		if n.Placeholder {
			continue
		}
		for field, ref := range refs {
			if ref.Optional || len(ref.Identifiers.Slice) == 0 {
				continue
			}
			// step arguments and the run-as user are resolved when the
			// workflow is saved
			if strings.HasPrefix(field, "Steps.") || field == "RunAs" {
				continue
			}
			// agents and chatbots do not travel in an import; the ones page
			// blocks name are looked up by ResolvePageBlockRefs
			if ref.ResourceType == types.AgentResourceType || ref.ResourceType == types.ChatbotResourceType {
				continue
			}

			key := fmt.Sprintf("%s %v %v", ref.ResourceType, ref.Scope.Identifiers.Slice, ref.Identifiers.Slice)
			has, ok := found[key]
			if !ok {
				var nn envoyx.NodeSet
				nn, _, err = svc.Decode(ctx, envoyx.DecodeParams{
					Type:   envoyx.DecodeTypeStore,
					Params: map[string]any{"storer": s, "dal": dl},
					Filter: map[string]envoyx.ResourceFilter{
						ref.ResourceType: {Identifiers: ref.Identifiers, Scope: ref.Scope},
					},
				})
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
