package envoy

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

// Workflow steps and trigger constraints name modules, namespaces, roles,
// templates and other workflows by ID or by handle. An ID only means something
// on the instance that minted it, so an export writes module and namespace IDs
// as the handles the runtime reads the same way, and an import resolves what
// is left against the import and this instance, refusing what neither holds.

// paramsKeyAllowUnresolved lets an import keep references it cannot resolve
const paramsKeyAllowUnresolved = "allowUnresolved"

var (
	// constraint names that hold IDs, and the name of the same match by handle
	idConstraints = map[string]struct {
		kind   string
		handle string
	}{
		"moduleID":     {resourceref.KindComposeModule, "module.handle"},
		"module.id":    {resourceref.KindComposeModule, "module.handle"},
		"namespaceID":  {resourceref.KindComposeNamespace, "namespace.handle"},
		"namespace.id": {resourceref.KindComposeNamespace, "namespace.handle"},
	}

	handleConstraints = map[string]string{
		"module":           resourceref.KindComposeModule,
		"module.handle":    resourceref.KindComposeModule,
		"namespace":        resourceref.KindComposeNamespace,
		"namespace.slug":   resourceref.KindComposeNamespace,
		"namespace.handle": resourceref.KindComposeNamespace,
	}
)

func constantArg(a *types.Expr) (string, bool) {
	if a == nil || a.Value == nil || a.Expr != "" || a.Source != "" {
		return "", false
	}
	v := cast.ToString(a.Value)
	return v, v != "" && v != "0"
}

func isID(v string) bool {
	_, err := strconv.ParseUint(v, 10, 64)
	return err == nil
}

// portableWorkflowSteps rewrites module and namespace IDs in the steps'
// constant arguments to handles; it returns the paths it rewrote and the
// handle each now holds
func portableWorkflowSteps(ctx context.Context, s store.Storer, wf *types.Workflow) (rewritten map[string]string, err error) {
	rewritten = make(map[string]string)
	for i, st := range wf.Steps {
		kinds := types.WorkflowStepParamKinds(st)
		if len(kinds) == 0 {
			continue
		}

		var ns *composeTypes.Namespace
		for _, a := range st.Arguments {
			if kinds[a.Target] != resourceref.KindComposeNamespace {
				continue
			}
			v, ok := constantArg(a)
			if !ok {
				continue
			}
			if isID(v) {
				ns, err = store.LookupComposeNamespaceByID(ctx, s, cast.ToUint64(v))
			} else {
				ns, err = store.LookupComposeNamespaceBySlug(ctx, s, v)
			}
			if err == store.ErrNotFound {
				ns, err = nil, nil
				continue
			}
			if err != nil {
				return
			}
			if isID(v) && ns.Slug != "" {
				a.Value, a.Type = ns.Slug, "Handle"
				rewritten[fmt.Sprintf("Steps.%d.Arguments.%s", i, a.Target)] = ns.Slug
			}
		}

		for _, a := range st.Arguments {
			if kinds[a.Target] != resourceref.KindComposeModule {
				continue
			}
			v, ok := constantArg(a)
			if !ok || !isID(v) {
				continue
			}
			var m *composeTypes.Module
			m, err = store.LookupComposeModuleByID(ctx, s, cast.ToUint64(v))
			if err == store.ErrNotFound {
				err = nil
				continue
			}
			if err != nil {
				return
			}
			// a handle is read within the step's namespace
			if m.Handle == "" || (ns != nil && ns.ID != m.NamespaceID) {
				continue
			}
			a.Value, a.Type = m.Handle, "Handle"
			rewritten[fmt.Sprintf("Steps.%d.Arguments.%s", i, a.Target)] = m.Handle
		}
	}
	return
}

// portableTriggerConstraints rewrites module and namespace ID constraints to
// the same constraints by handle, when every value has one
func portableTriggerConstraints(ctx context.Context, s store.Storer, t *types.Trigger) (err error) {
	for _, c := range t.Constraints {
		ic, ok := idConstraints[c.Name]
		if !ok || len(c.Values) == 0 {
			continue
		}

		handles := make([]string, 0, len(c.Values))
		for _, v := range c.Values {
			if !isID(v) {
				break
			}
			var h string
			switch ic.kind {
			case resourceref.KindComposeModule:
				var m *composeTypes.Module
				if m, err = store.LookupComposeModuleByID(ctx, s, cast.ToUint64(v)); err == nil {
					h = m.Handle
				}
			case resourceref.KindComposeNamespace:
				var ns *composeTypes.Namespace
				if ns, err = store.LookupComposeNamespaceByID(ctx, s, cast.ToUint64(v)); err == nil {
					h = ns.Slug
				}
			}
			if err == store.ErrNotFound {
				err = nil
			}
			if err != nil {
				return
			}
			if h == "" {
				break
			}
			handles = append(handles, h)
		}

		if len(handles) == len(c.Values) {
			c.Name, c.Values = ic.handle, handles
		}
	}
	return
}

// portableRunAs names the user a workflow runs as by email, or by handle when
// it has no email; a user ID only means something on this instance
func portableRunAs(ctx context.Context, s store.Storer, wf *types.Workflow, n *envoyx.Node) (err error) {
	if wf.RunAs == 0 {
		return
	}
	u, err := store.LookupUserByID(ctx, s, wf.RunAs)
	if err == store.ErrNotFound {
		return nil
	}
	if err != nil {
		return
	}

	ident := u.Email
	if ident == "" {
		ident = u.Handle
	}
	if ident == "" {
		return
	}
	n.References["RunAs"] = envoyx.Ref{
		ResourceType: systemTypes.UserResourceType,
		Identifiers:  envoyx.MakeIdentifiers(ident),
	}
	return
}

// lookupUser finds a user by email, handle or ID
func lookupUser(ctx context.Context, s store.Storer, ident string) (u *systemTypes.User, err error) {
	switch {
	case isID(ident):
		u, err = store.LookupUserByID(ctx, s, cast.ToUint64(ident))
	case strings.Contains(ident, "@"):
		u, err = store.LookupUserByEmail(ctx, s, ident)
	default:
		u, err = store.LookupUserByHandle(ctx, s, ident)
	}
	if err == store.ErrNotFound {
		return nil, nil
	}
	return
}

// refResolver finds what a reference names in the import, then on this instance
type refResolver struct {
	ctx  context.Context
	s    store.Storer
	tree envoyx.Traverser
}

// fromImport returns the ID a resource the import carries ends up with
func (r refResolver) fromImport(kind, ident string) (uint64, bool) {
	g, ok := r.tree.(interface{ NodeForRef(envoyx.Ref) *envoyx.Node })
	if !ok {
		return 0, false
	}
	n := g.NodeForRef(envoyx.Ref{ResourceType: kind, Identifiers: envoyx.MakeIdentifiers(ident)})
	if n == nil || n.Placeholder || n.Resource == nil {
		return 0, false
	}
	return n.Resource.GetID(), n.Resource.GetID() > 0
}

// resolve returns the ID the reference stands for here; checked is false for
// what cannot be checked (a kind envoy does not carry, a module handle whose
// namespace is only known at run time)
func (r refResolver) resolve(kind, v string, nsID uint64) (id uint64, found, checked bool, err error) {
	if isID(v) {
		if id, found = r.fromImport(kind, v); found {
			return id, true, true, nil
		}
	}

	numeric := isID(v)
	nid := cast.ToUint64(v)
	switch kind {
	case resourceref.KindComposeNamespace:
		var res *composeTypes.Namespace
		if numeric {
			res, err = store.LookupComposeNamespaceByID(r.ctx, r.s, nid)
		} else {
			res, err = store.LookupComposeNamespaceBySlug(r.ctx, r.s, v)
		}
		if err == nil {
			id = res.ID
		}

	case resourceref.KindComposeModule:
		var res *composeTypes.Module
		if numeric {
			res, err = store.LookupComposeModuleByID(r.ctx, r.s, nid)
		} else if nsID > 0 {
			res, err = store.LookupComposeModuleByNamespaceIDHandle(r.ctx, r.s, nsID, v)
		} else {
			return 0, true, false, nil
		}
		if err == nil {
			id = res.ID
		}

	case resourceref.KindRole:
		if numeric {
			_, err = store.LookupRoleByID(r.ctx, r.s, nid)
		} else {
			_, err = store.LookupRoleByHandle(r.ctx, r.s, v)
		}
		id = nid

	case resourceref.KindTemplate:
		if numeric {
			_, err = store.LookupTemplateByID(r.ctx, r.s, nid)
		} else {
			_, err = store.LookupTemplateByHandle(r.ctx, r.s, v)
		}
		id = nid

	case resourceref.KindAutomationWorkflow:
		if !numeric {
			// another workflow of the same import may not be saved yet
			if _, ok := r.fromImport(kind, v); ok {
				return 0, true, true, nil
			}
		}
		if numeric {
			_, err = store.LookupAutomationWorkflowByID(r.ctx, r.s, nid)
		} else {
			// a handle names a workflow of no project, as it does at run time
			_, err = store.LookupAutomationWorkflowByProjectIDHandle(r.ctx, r.s, 0, v)
		}
		id = nid

	default:
		return 0, true, false, nil
	}

	if err == store.ErrNotFound {
		return 0, false, true, nil
	}
	if err != nil {
		return 0, false, true, err
	}
	return id, true, true, nil
}

func equalityOp(op string) bool {
	switch strings.ToLower(op) {
	case "", "eq", "=", "==", "===":
		return true
	}
	return false
}

func kindLabel(kind string) string {
	if kind == types.NgAutomationResourceType {
		return "taq"
	}
	if i := strings.LastIndex(kind, ":"); i >= 0 {
		return kind[i+1:]
	}
	return kind
}

// UnresolvedRef is a reference a workflow, a trigger or a TAQ holds that
// neither the import nor this instance resolves
type UnresolvedRef struct {
	// Workflow is the handle, or the name, of the workflow holding it
	Workflow string `json:"workflow"`

	// In is where it sits: a step argument ("step"), a trigger constraint
	// ("trigger"), the workflow's run-as user ("workflow") or a place in a
	// TAQ ("taq"), which Argument names
	In string `json:"in"`

	// StepID is the step holding the argument, or the step the trigger starts
	StepID uint64 `json:"stepID,string,omitempty"`

	// Argument is the step argument, the constraint or "runAs"
	Argument string `json:"argument"`

	// Kind is what the reference names: module, namespace, user, ...
	Kind string `json:"kind"`

	Value string `json:"value"`
}

const (
	unresolvedInStep     = "step"
	unresolvedInTrigger  = "trigger"
	unresolvedInWorkflow = "workflow"
)

func (u UnresolvedRef) String() string {
	switch u.In {
	case unresolvedInWorkflow:
		return fmt.Sprintf("run as: user %q", u.Value)
	case unresolvedInTrigger:
		return fmt.Sprintf("constraint %s: %s %q", u.Argument, u.Kind, u.Value)
	case unresolvedInTAQ:
		return fmt.Sprintf("%s: %s %q", u.Argument, u.Kind, u.Value)
	default:
		return fmt.Sprintf("step %d argument %s: %s %q", u.StepID, u.Argument, u.Kind, u.Value)
	}
}

// UnresolvedRefsError refuses a workflow or a trigger whose references
// neither the import nor this instance holds
type UnresolvedRefsError struct {
	// Holder names what holds the references, as a person would
	Holder  string
	Missing []UnresolvedRef
}

// List is the missing references, one after another
func (e UnresolvedRefsError) List() string {
	ss := make([]string, len(e.Missing))
	for i, m := range e.Missing {
		ss[i] = m.String()
	}
	return strings.Join(ss, "; ")
}

func (e UnresolvedRefsError) Error() string {
	return "not found in the import or on this instance: " + e.List()
}

func unresolvedErr(p envoyx.EncodeParams, holder string, missing []UnresolvedRef) error {
	if len(missing) == 0 {
		return nil
	}
	if allow, _ := p.Params[paramsKeyAllowUnresolved].(bool); allow {
		return nil
	}
	return UnresolvedRefsError{Holder: holder, Missing: missing}
}

// workflowHolder names a workflow by its handle, its name or its ID
func workflowHolder(wf *types.Workflow) string {
	switch {
	case wf.Handle != "":
		return fmt.Sprintf("workflow %q", wf.Handle)
	case wf.Meta != nil && wf.Meta.Name != "":
		return fmt.Sprintf("workflow %q", wf.Meta.Name)
	}
	return fmt.Sprintf("workflow %d", wf.ID)
}

// resolveFn returns the ID a reference stands for here (see refResolver.resolve)
type resolveFn func(kind, v string, nsID uint64) (id uint64, found, checked bool, err error)

// stepRefs resolves the steps' constant resource arguments; with apply, an ID
// is rewritten to the one it stands for on this instance
func stepRefs(resolve resolveFn, wf *types.Workflow, apply bool) (missing []UnresolvedRef, err error) {
	for _, st := range wf.Steps {
		if st == nil {
			continue
		}
		kinds := types.WorkflowStepParamKinds(st)
		if len(kinds) == 0 {
			continue
		}

		// the namespace first; a module handle is read within it
		var nsID uint64
		ordered := make([]*types.Expr, 0, len(st.Arguments))
		for _, a := range st.Arguments {
			if a == nil {
				continue
			}
			if kinds[a.Target] == resourceref.KindComposeNamespace {
				ordered = append([]*types.Expr{a}, ordered...)
			} else {
				ordered = append(ordered, a)
			}
		}

		for _, a := range ordered {
			kind, ok := kinds[a.Target]
			if !ok {
				continue
			}
			v, ok := constantArg(a)
			if !ok {
				continue
			}

			var (
				id             uint64
				found, checked bool
			)
			id, found, checked, err = resolve(kind, v, nsID)
			if err != nil {
				return
			}
			if !checked {
				continue
			}
			if !found {
				missing = append(missing, UnresolvedRef{
					In:       unresolvedInStep,
					StepID:   st.ID,
					Argument: a.Target,
					Kind:     kindLabel(kind),
					Value:    v,
				})
				continue
			}
			if kind == resourceref.KindComposeNamespace {
				nsID = id
			}
			if apply && isID(v) && id > 0 {
				a.Value = strconv.FormatUint(id, 10)
			}
		}
	}
	return
}

// runAsUser finds the user a workflow node runs as; missing is set when the
// node names one this instance does not have
func runAsUser(ctx context.Context, s store.Storer, n *envoyx.Node) (u *systemTypes.User, missing *UnresolvedRef, err error) {
	ref, ok := n.References["RunAs"]
	if !ok || len(ref.Identifiers.Slice) == 0 {
		return
	}
	for _, ident := range ref.Identifiers.Slice {
		if u, err = lookupUser(ctx, s, ident); err != nil {
			return
		}
		if u != nil {
			return
		}
	}
	return nil, &UnresolvedRef{
		In:       unresolvedInWorkflow,
		Argument: "runAs",
		Kind:     kindLabel(systemTypes.UserResourceType),
		Value:    ref.Identifiers.FriendlyIdentifier(),
	}, nil
}

// triggerRefs resolves the trigger's module and namespace constraints; with
// apply, an ID is rewritten to the one it stands for on this instance
func triggerRefs(resolve resolveFn, t *types.Trigger, apply bool) (missing []UnresolvedRef, err error) {
	var nsID uint64

	// the namespace first; a module handle is read within it
	for _, c := range t.Constraints {
		kind := handleConstraints[c.Name]
		if ic, ok := idConstraints[c.Name]; ok {
			kind = ic.kind
		}
		if kind != resourceref.KindComposeNamespace || len(c.Values) != 1 {
			continue
		}
		if id, found, _, err := resolve(kind, c.Values[0], 0); err != nil {
			return nil, err
		} else if found {
			nsID = id
		}
	}

	for _, c := range t.Constraints {
		kind, byHandle := handleConstraints[c.Name]
		ic, byID := idConstraints[c.Name]
		if byID {
			kind = ic.kind
		}
		if !byHandle && !byID {
			continue
		}
		if !equalityOp(c.Op) {
			// a pattern or negation names no single resource
			continue
		}

		for i, v := range c.Values {
			if byHandle && kind == resourceref.KindComposeModule && nsID == 0 {
				continue
			}
			id, found, checked, err := resolve(kind, v, nsID)
			if err != nil {
				return nil, err
			}
			if !checked {
				continue
			}
			if !found {
				missing = append(missing, UnresolvedRef{
					In:       unresolvedInTrigger,
					StepID:   t.StepID,
					Argument: c.Name,
					Kind:     kindLabel(kind),
					Value:    v,
				})
				continue
			}
			if apply && byID && id > 0 {
				c.Values[i] = strconv.FormatUint(id, 10)
			}
		}
	}

	return
}

// resolveWorkflowRefs points the steps' constant resource arguments at this
// instance
func (e StoreEncoder) resolveWorkflowRefs(ctx context.Context, p envoyx.EncodeParams, s store.Storer, n *envoyx.Node, tree envoyx.Traverser) (err error) {
	wf, ok := n.Resource.(*types.Workflow)
	if !ok {
		return
	}

	r := refResolver{ctx: ctx, s: s, tree: tree}
	missing, err := stepRefs(r.resolve, wf, true)
	if err != nil {
		return
	}

	// the user it runs as; one this instance does not have was left at 0
	u, m, err := runAsUser(ctx, s, n)
	if err != nil {
		return
	}
	if u != nil {
		wf.RunAs = u.ID
	}
	if m != nil {
		missing = append(missing, *m)
	}

	return unresolvedErr(p, workflowHolder(wf), missing)
}

// resolveTriggerRefs points the trigger's module and namespace constraints at
// this instance
func (e StoreEncoder) resolveTriggerRefs(ctx context.Context, p envoyx.EncodeParams, s store.Storer, n *envoyx.Node, tree envoyx.Traverser) (err error) {
	t, ok := n.Resource.(*types.Trigger)
	if !ok {
		return
	}

	r := refResolver{ctx: ctx, s: s, tree: tree}
	missing, err := triggerRefs(r.resolve, t, true)
	if err != nil {
		return
	}
	return unresolvedErr(p, fmt.Sprintf("the %s trigger on %s", t.EventType, t.ResourceType), missing)
}
