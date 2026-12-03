package service

import (
	"context"
	"strconv"
	"strings"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/envoy/platform"
	systemService "github.com/crusttech/human/server/system/service"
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
	return importNotAllowed(importLabel(n) + " (writing it needs " + op + ")")
}

func importNotAllowed(refused string) error {
	return NamespaceErrImportNotAllowed(&namespaceActionProps{refused: refused})
}

// AuthorizeImport refuses an import of any mix of resources the caller could
// not write by hand, after refusing one carrying anything the caller may not
// import (importDenied). A namespace the instance has needs update on it, and
// delete to prune it; a new one needs namespace create. A module, page or
// chart arriving without its namespace needs update on the namespace it
// lands in. Settings need settings manage. A permission rule needs grant on
// its component and has to be on a resource the import itself carries. A
// workflow the instance has needs update, and triggers manage when triggers
// come with it. A TAQ is matched among the TAQs of no project: one the
// instance has needs update, which covers the triggers it carries, a new one
// ng-automation create, and either impersonate on the user it runs as when
// that is not the caller. A role, application or template is matched the way
// the import matches it, among those of no project: one the instance has
// needs update on it, a new one the create operation of its kind, and an
// application's page source manage. A built-in role is not written, so it
// needs nothing and a rule on it is outside the import. Everything else is
// held to checkImportRights.
func (svc namespace) AuthorizeImport(ctx context.Context, nodes envoyx.NodeSet, prune bool) error {
	var (
		s   = svc.store
		ses = rbac.ContextToSession(ctx)
		can = func(op string, res rbac.Resource) bool { return rbac.Global().Can(ses, op, res) }

		rest    envoyx.NodeSet
		carried = make(map[string]bool)
		checked = make(map[uint64]bool)

		held    *platform.Index
		builtin = make(map[*envoyx.Node]bool)
	)

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil || !platform.Kinds[n.ResourceType] {
			continue
		}
		if held == nil {
			var err error
			if held, err = platform.LoadIndex(ctx, s); err != nil {
				return err
			}
		}
		if r, ok := n.Resource.(*systemTypes.Role); ok {
			m, _ := held.Match(n).(*systemTypes.Role)
			builtin[n] = systemService.BuiltinRole(r) || (m != nil && systemService.BuiltinRole(m))
		}
	}

	if err := svc.importDenied(ctx, s, nodes, builtin); err != nil {
		return err
	}

	// update, and delete to prune, on a namespace the instance has
	target := func(ns *types.Namespace) error {
		if checked[ns.ID] {
			return nil
		}
		checked[ns.ID] = true
		if ns.ProjectID != 0 {
			return NamespaceErrImportIntoProject()
		}
		if !svc.ac.CanUpdateNamespace(ctx, ns) {
			return NamespaceErrNotAllowedToUpdate()
		}
		if prune && !svc.ac.CanDeleteNamespace(ctx, ns) {
			return NamespaceErrNotAllowedToDelete()
		}
		return nil
	}

	lookup := func(ii envoyx.Identifiers) (*types.Namespace, error) {
		ids, slugs := ii.Idents()
		for _, slug := range slugs {
			ns, err := store.LookupComposeNamespaceBySlug(ctx, s, slug)
			if err == nil {
				return ns, nil
			} else if err != store.ErrNotFound {
				return nil, err
			}
		}
		if len(slugs) == 0 {
			for _, id := range ids {
				ns, err := store.LookupComposeNamespaceByID(ctx, s, id)
				if err == nil {
					return ns, nil
				} else if err != store.ErrNotFound {
					return nil, err
				}
			}
		}
		return nil, nil
	}

	composed := false
	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil {
			continue
		}
		if !strings.HasPrefix(n.ResourceType, "corteza::compose:") {
			continue
		}
		composed = true

		if n.ResourceType != types.NamespaceResourceType {
			continue
		}
		for _, id := range n.Identifiers.Slice {
			carried[id] = true
		}
		ns, err := lookup(n.Identifiers)
		if err != nil {
			return err
		}
		if ns == nil {
			if !svc.ac.CanCreateNamespace(ctx) {
				return NamespaceErrNotAllowedToCreate()
			}
			continue
		}
		if err = target(ns); err != nil {
			return err
		}
	}
	if composed {
		if err := refuseUngoverned(); err != nil {
			return err
		}
	}

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil {
			continue
		}

		switch {
		case n.ResourceType == systemTypes.SettingValueResourceType:
			if !systemService.DefaultAccessControl.CanManageSettings(ctx) {
				return importNotAllowed("settings")
			}

		case n.ResourceType == rbac.RuleResourceType:
			if err := svc.ruleAllowed(ctx, n, nodes, builtin); err != nil {
				return err
			}

		case platform.Kinds[n.ResourceType]:
			if builtin[n] {
				continue
			}
			if err := platformAllowed(ctx, n, held.Match(n)); err != nil {
				return err
			}

		case n.ResourceType == automationTypes.WorkflowResourceType:
			// matched the way the import matches it
			existing, err := automationEnvoy.InstanceWorkflow(ctx, s, n)
			if err != nil {
				return err
			}
			if existing != nil {
				if !can("update", existing) {
					return importRefused(n, "update")
				}
			} else if !can("workflow.create", rbac.NewResource(automationTypes.ComponentRbacResource())) {
				return importRefused(n, "workflow.create")
			}
			if err = runAsAllowed(ctx, s, n); err != nil {
				return err
			}

		case n.ResourceType == automationTypes.NgAutomationResourceType:
			if err := taqAllowed(ctx, s, n, can); err != nil {
				return err
			}

		case n.ResourceType == automationTypes.TriggerResourceType:
			// with its workflow in the import, a trigger replaces the ones
			// of the workflow the instance has
			ref, has := n.References["WorkflowID"]
			parent := envoyx.NodeForRef(ref, nodes...)
			if !has || parent == nil || parent.Placeholder {
				rest = append(rest, n)
				continue
			}
			existing, err := automationEnvoy.InstanceWorkflow(ctx, s, parent)
			if err != nil {
				return err
			}
			if existing != nil && !can("triggers.manage", existing) {
				return importRefused(parent, "triggers.manage")
			}

		case strings.HasPrefix(n.ResourceType, "corteza::compose:") && n.ResourceType != types.NamespaceResourceType:
			// a resource arriving without its namespace lands in one the
			// instance has
			inFile := false
			for _, id := range n.Scope.Identifiers.Slice {
				inFile = inFile || carried[id]
			}
			if inFile {
				continue
			}
			ns, err := lookup(n.Scope.Identifiers)
			if err != nil {
				return err
			}
			if ns == nil {
				return importNotAllowed("a resource of a namespace neither the import nor this instance holds")
			}
			if err = target(ns); err != nil {
				return err
			}

		default:
			rest = append(rest, n)
		}
	}

	return svc.checkImportRights(ctx, s, rest)
}

// taqAllowed refuses a TAQ the caller could not write by hand: update on the
// TAQ of no project it is matched to, which covers its triggers, or
// ng-automation create, and impersonate on a user it runs as other than the
// caller
func taqAllowed(ctx context.Context, s store.Storer, n *envoyx.Node, can func(string, rbac.Resource) bool) error {
	existing, err := automationEnvoy.InstanceTAQ(ctx, s, n)
	if err != nil {
		return err
	}
	if existing != nil {
		if !can("update", existing) {
			return importRefused(n, "update")
		}
	} else if !can("ng-automation.create", rbac.NewResource(automationTypes.ComponentRbacResource())) {
		return importRefused(n, "ng-automation.create")
	}

	return runAsAllowed(ctx, s, n)
}

// runAsAllowed refuses a workflow or TAQ that runs as someone other than the
// caller, unless the caller may impersonate that user: the right the
// workflow and TAQ services ask for when one is saved by hand to run as
// another user, or changed while it does
func runAsAllowed(ctx context.Context, s store.Storer, n *envoyx.Node) error {
	u, err := automationEnvoy.RunAsUser(ctx, s, n)
	if err != nil {
		return err
	}
	if _, named := n.References["RunAs"]; u == nil && !named {
		// a run-as the file gives by ID alone
		if wf, ok := n.Resource.(*automationTypes.Workflow); ok && wf.RunAs != 0 {
			u = &systemTypes.User{ID: wf.RunAs}
		}
	}
	if u != nil && u.ID != auth.GetIdentityFromContext(ctx).Identity() && !systemService.DefaultAccessControl.CanImpersonateUser(ctx, u) {
		return importRefused(n, "impersonate on the user it runs as")
	}
	return nil
}

// platformAllowed refuses a role, application or template the caller could
// not write by hand: update on the one it is matched to, or the
// create operation of its kind, and for an application's page source manage
func platformAllowed(ctx context.Context, n *envoyx.Node, existing rbac.Resource) error {
	ac := systemService.DefaultAccessControl
	switch res := n.Resource.(type) {
	case *systemTypes.Role:
		if m, ok := existing.(*systemTypes.Role); ok {
			if !ac.CanUpdateRole(ctx, m) {
				return importRefused(n, "update")
			}
		} else if !ac.CanCreateRole(ctx) {
			return importRefused(n, "role.create")
		}

	case *systemTypes.Application:
		target, ok := existing.(*systemTypes.Application)
		if ok {
			if !ac.CanUpdateApplication(ctx, target) {
				return importRefused(n, "update")
			}
		} else {
			if !ac.CanCreateApplication(ctx) {
				return importRefused(n, "application.create")
			}
			// a new application is held to the rules on every application,
			// under an ID no rule names
			target = &systemTypes.Application{ID: id.Next()}
		}
		if res.Source != "" && !ac.CanManageSourceOnApplication(ctx, target) {
			return importRefused(n, "source.manage")
		}

	case *systemTypes.Template:
		if m, ok := existing.(*systemTypes.Template); ok {
			if !ac.CanUpdateTemplate(ctx, m) {
				return importRefused(n, "update")
			}
		} else if !ac.CanCreateTemplate(ctx) {
			return importRefused(n, "template.create")
		}

	default:
		return importRefused(n, "a kind it cannot read")
	}
	return nil
}

// ruleAllowed refuses a permission rule the caller may not grant, and one on
// anything but a resource the import carries: every segment of its path but
// trailing wildcards has to name a resource, and the last one a resource of
// the import. A rule on a
// system resource is held to the roles, applications and templates the
// import writes.
func (svc namespace) ruleAllowed(ctx context.Context, n *envoyx.Node, nodes envoyx.NodeSet, notWritten map[*envoyx.Node]bool) error {
	r, ok := n.Resource.(*rbac.Rule)
	if !ok {
		return importNotAllowed("a permission rule it cannot read")
	}

	path := strings.Split(r.Resource, "/")
	var component rbac.Resource
	switch {
	case strings.HasPrefix(path[0], "corteza::compose:"):
		component = rbac.NewResource(types.ComponentRbacResource())
	case strings.HasPrefix(path[0], "corteza::automation:"):
		component = rbac.NewResource(automationTypes.ComponentRbacResource())
	case platform.Kinds[path[0]]:
		component = rbac.NewResource(systemTypes.ComponentRbacResource())
	default:
		return importNotAllowed("a permission rule on " + r.Resource)
	}
	if !rbac.Global().Can(rbac.ContextToSession(ctx), "grant", component) {
		return importNotAllowed("permission rules")
	}

	// a trailing * is everything of that kind under the segment before it
	named := len(path)
	for named > 1 && path[named-1] == "*" {
		named--
	}

	inside := named > 1
	for i := 1; inside && i < named; i++ {
		ref, has := n.References["Path."+strconv.Itoa(i-1)]
		if !has {
			inside = false
			break
		}
		if i == named-1 {
			last := envoyx.NodeForRef(ref, nodes...)
			inside = last != nil && !last.Placeholder && !notWritten[last]
		}
	}
	if !inside {
		return importNotAllowed("a permission rule on " + r.Resource + ", outside what it imports")
	}
	return nil
}

// importOps are the operations that let a caller import a resource of each
// kind, held on the component; compose resources inside a namespace are held
// on the namespace they land in (namespaceImportOps)
var importOps = map[string]struct{ op, component string }{
	types.NamespaceResourceType:              {"namespaces.import", types.ComponentRbacResource()},
	automationTypes.WorkflowResourceType:     {"workflows.import", automationTypes.ComponentRbacResource()},
	automationTypes.TriggerResourceType:      {"workflows.import", automationTypes.ComponentRbacResource()},
	automationTypes.NgAutomationResourceType: {"ng-automations.import", automationTypes.ComponentRbacResource()},
	systemTypes.RoleResourceType:             {"roles.import", systemTypes.ComponentRbacResource()},
	systemTypes.ApplicationResourceType:      {"applications.import", systemTypes.ComponentRbacResource()},
	systemTypes.TemplateResourceType:         {"templates.import", systemTypes.ComponentRbacResource()},
	systemTypes.UserResourceType:             {"users.import", systemTypes.ComponentRbacResource()},
}

// namespaceImportOps are the operations on a namespace that let a caller
// import a resource of each kind into it; a field goes with its module and a
// layout with its page
var namespaceImportOps = map[string]string{
	types.ModuleResourceType:      "modules.import",
	types.ModuleFieldResourceType: "modules.import",
	types.PageResourceType:        "pages.import",
	types.PageLayoutResourceType:  "pages.import",
	types.ChartResourceType:       "charts.import",
}

// importDenied refuses an import carrying anything whose kind's import
// operation the caller does not hold, naming every such resource. A module,
// page or chart is judged on the namespace it lands in, or, for a namespace
// this instance does not have yet, on the rules every namespace takes. What
// skip holds is not written and needs nothing.
func (svc namespace) importDenied(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, skip map[*envoyx.Node]bool) error {
	var (
		ses    = rbac.ContextToSession(ctx)
		denied []string
		seen   = make(map[string]bool)
		landIn = make(map[string]*types.Namespace)
	)

	deny := func(what, op string) {
		if line := what + " (" + op + ")"; !seen[line] {
			seen[line] = true
			denied = append(denied, line)
		}
	}

	namespaceOf := func(ii envoyx.Identifiers) (*types.Namespace, error) {
		key := strings.Join(ii.Slice, "|")
		if ns, ok := landIn[key]; ok {
			return ns, nil
		}
		var found *types.Namespace
		for _, slug := range ii.Slice {
			ns, err := store.LookupComposeNamespaceBySlug(ctx, s, slug)
			if err == nil {
				found = ns
				break
			} else if err != store.ErrNotFound {
				return nil, err
			}
		}
		if found == nil {
			found = &types.Namespace{ID: id.Next()}
		}
		landIn[key] = found
		return found, nil
	}

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil || skip[n] {
			continue
		}

		if op, ok := namespaceImportOps[n.ResourceType]; ok {
			ns, err := namespaceOf(n.Scope.Identifiers)
			if err != nil {
				return err
			}
			if !rbac.Global().Can(ses, op, ns) {
				deny(importLabel(n), op+" on its namespace")
			}
			continue
		}

		if io, ok := importOps[n.ResourceType]; ok && !rbac.Global().Can(ses, io.op, rbac.NewResource(io.component)) {
			deny(importLabel(n), io.op)
		}
	}

	if len(denied) == 0 {
		return nil
	}
	return NamespaceErrImportNotPermitted(&namespaceActionProps{refused: strings.Join(denied, ", ")})
}

// importLabel names an imported resource by its kind and first identifier
func importLabel(n *envoyx.Node) string {
	what := n.ResourceType
	for _, p := range []string{"corteza::system:", "corteza::automation:", "corteza::compose:"} {
		what = strings.TrimPrefix(what, p)
	}
	if n.ResourceType == automationTypes.NgAutomationResourceType {
		what = "TAQ"
	}
	if len(n.Identifiers.Slice) > 0 {
		what += " " + strconv.Quote(n.Identifiers.Slice[0])
	}
	return what
}

// MayImport tells the caller holds the import operation of at least one kind
// an import can carry: on its component, or for modules, pages and charts on
// every namespace or on one of no project
func (svc namespace) MayImport(ctx context.Context) (bool, error) {
	ses := rbac.ContextToSession(ctx)
	if systemService.DefaultAccessControl.CanImportProjects(ctx) {
		return true, nil
	}
	for _, io := range importOps {
		if rbac.Global().Can(ses, io.op, rbac.NewResource(io.component)) {
			return true, nil
		}
	}

	nsOps := func(ns *types.Namespace) bool {
		for _, op := range namespaceImportOps {
			if rbac.Global().Can(ses, op, ns) {
				return true
			}
		}
		return false
	}
	if nsOps(&types.Namespace{ID: id.Next()}) {
		return true, nil
	}

	nn, _, err := store.SearchComposeNamespaces(ctx, svc.store, types.NamespaceFilter{})
	if err != nil {
		return false, err
	}
	for _, ns := range nn {
		if ns.ProjectID == 0 && nsOps(ns) {
			return true, nil
		}
	}
	return false, nil
}
