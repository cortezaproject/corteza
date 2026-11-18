package service

import (
	"context"
	"strconv"
	"strings"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// importChildOf names the parent a child resource is written under: a trigger
// needs the right to manage its workflow's triggers, a filter the right to
// change its route.
var importChildOf = map[string]struct{ ref, op string }{
	automationTypes.TriggerResourceType: {ref: "WorkflowID", op: "triggers.manage"},
	systemTypes.ApigwFilterResourceType: {ref: "ApigwRouteID", op: "update"},
}

// checkImportRights refuses an import whose resources outside the compose
// namespace the caller could not write by hand: a resource the instance
// already has needs update (and an application's page source.manage), a new
// one the create operation of its component, and any permission rule needs
// grant.
func (svc namespace) checkImportRights(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) error {
	ses := rbac.ContextToSession(ctx)
	can := func(op string, res rbac.Resource) bool {
		return rbac.Global().Can(ses, op, res)
	}

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil {
			continue
		}

		switch {
		case n.ResourceType == rbac.RuleResourceType:
			if !svc.ac.CanGrant(ctx) {
				return importNotAllowed("permission rules")
			}
			if err := ruleInsideImport(n, nodes); err != nil {
				return err
			}
			continue

		case strings.HasPrefix(n.ResourceType, "corteza::compose:"),
			n.ResourceType == systemTypes.ResourceTranslationResourceType:
			continue
		}

		if child, ok := importChildOf[n.ResourceType]; ok {
			ref, has := n.References[child.ref]
			if !has {
				continue
			}
			if parent := envoyx.NodeForRef(ref, nodes...); parent != nil && !parent.Placeholder {
				// the parent comes with the file and is checked on its own
				continue
			}
			existing, err := svc.importExisting(ctx, s, ref.ResourceType, ref.Identifiers)
			if err != nil {
				return err
			}
			if existing == nil || !can(child.op, existing) {
				return importRefused(n, child.op+" on its parent")
			}
			continue
		}

		existing, err := svc.importExisting(ctx, s, n.ResourceType, n.Identifiers)
		if err != nil {
			return err
		}

		if existing != nil {
			if !can("update", existing) {
				return importRefused(n, "update")
			}
		} else {
			op, component := importCreateOp(n.ResourceType)
			if op == "" || !can(op, rbac.NewResource(component)) {
				return importRefused(n, op)
			}
		}

		if app, ok := n.Resource.(*systemTypes.Application); ok && app.Source != "" {
			target := rbac.Resource(app)
			if existing != nil {
				target = existing
			}
			if !can("source.manage", target) {
				return importRefused(n, "source.manage")
			}
		}
	}

	return nil
}

// ruleInsideImport refuses a rule on anything but the namespace the file
// brings and the resources inside it: every segment of its path has to name a
// compose resource of the same file, so a wildcard or a resource the instance
// already holds is outside.
func ruleInsideImport(n *envoyx.Node, nodes envoyx.NodeSet) error {
	r, ok := n.Resource.(*rbac.Rule)
	if !ok {
		return importNotAllowed("a permission rule it cannot read")
	}

	path := strings.Split(r.Resource, "/")
	inside := strings.HasPrefix(path[0], "corteza::compose:") && len(path) > 1
	for i := 1; inside && i < len(path); i++ {
		ref, has := n.References["Path."+strconv.Itoa(i-1)]
		if !has {
			inside = false
			break
		}
		target := envoyx.NodeForRef(ref, nodes...)
		inside = target != nil && !target.Placeholder && strings.HasPrefix(target.ResourceType, "corteza::compose:")
	}

	if !inside {
		return importNotAllowed("a permission rule on " + r.Resource + ", outside the namespace it imports")
	}
	return nil
}

// importExisting is the stored resource an imported one would replace, nil
// when the instance has none by those identifiers.
func (svc namespace) importExisting(ctx context.Context, s store.Storer, rt string, ii envoyx.Identifiers) (rbac.Resource, error) {
	if len(ii.Slice) == 0 {
		return nil, nil
	}

	nn, _, err := svc.services.envoy.Decode(ctx, envoyx.DecodeParams{
		Type: envoyx.DecodeTypeStore,
		Params: map[string]any{
			"storer": s,
			"dal":    dal.Service(),
		},
		Filter: map[string]envoyx.ResourceFilter{rt: {Identifiers: ii, Limit: 1}},
	})
	if err != nil {
		return nil, err
	}

	for _, n := range nn {
		if n.ResourceType != rt {
			continue
		}
		if res, ok := n.Resource.(rbac.Resource); ok {
			return res, nil
		}
	}
	return nil, nil
}

// importCreateOp is the operation, and the component it is held on, that lets
// a caller create a resource of type rt.
func importCreateOp(rt string) (op, component string) {
	switch {
	case strings.HasPrefix(rt, "corteza::system:"):
		return strings.TrimPrefix(rt, "corteza::system:") + ".create", systemTypes.ComponentRbacResource()
	case strings.HasPrefix(rt, "corteza::automation:"):
		return strings.TrimPrefix(rt, "corteza::automation:") + ".create", automationTypes.ComponentRbacResource()
	}
	return "", ""
}

// importRefused names the resource and the operation it would have needed.
func importRefused(n *envoyx.Node, op string) error {
	what := strings.TrimPrefix(strings.TrimPrefix(n.ResourceType, "corteza::system:"), "corteza::automation:")
	if len(n.Identifiers.Slice) > 0 {
		what += " " + strconv.Quote(n.Identifiers.Slice[0])
	}
	return importNotAllowed(what + " (writing it needs " + op + ")")
}

func importNotAllowed(refused string) error {
	return NamespaceErrImportNotAllowed(&namespaceActionProps{refused: refused})
}
