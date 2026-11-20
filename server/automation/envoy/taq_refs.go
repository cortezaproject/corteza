package envoy

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
	"gopkg.in/yaml.v3"
)

// A TAQ names resources in its step arguments (the kinds
// types.NgAutomationStepParamKinds gives, the same the project revision copy
// repoints), in a connector step's function (conn_<connector>_<operation>)
// and in its trigger constraints. An ID only means something on the instance
// that minted it, so an export writes each ID as the handle (a namespace's
// slug, a configured connection's name) another instance finds it by, keeping
// the value's type, and an import puts the ID it stands for there back.

// connectorStepPrefix starts the function of a step that runs a connector
// operation: conn_<connector ID>_<operation handle>
const connectorStepPrefix = "conn_"

type (
	// taqPlace is one value of a TAQ that names a resource
	taqPlace struct {
		key  string
		kind string

		// idTyped tells the run time reads the value as an ID, whatever the
		// file holds there
		idTyped bool

		// exact is false for a constraint that matches by pattern or negation
		exact bool

		// ns is the namespace a module named by its handle is read within
		ns *taqPlace

		where string
		get   func() string
		set   func(string)
	}

	// UnportableRef is an ID a TAQ holds that an export could not write as a
	// handle: the resource is not on this instance, has no handle, or is of a
	// kind that does not travel by name
	UnportableRef struct {
		Kind  string
		Value string
		Where string
	}
)

func constantExpr(a *types.Expr) bool {
	return a != nil && a.Value != nil && a.Expr == "" && a.Source == ""
}

// idTypedValue tells a value type the run time reads as an ID
func idTypedValue(typ string) bool {
	switch strings.ToLower(typ) {
	case "handle", "string":
		return false
	}
	return true
}

// taqPlaces lists the values of a TAQ that name a resource; a namespace comes
// before the module read within it
func taqPlaces(a *types.NgAutomation) (out []*taqPlace) {
	for i, st := range a.Steps {
		if st == nil {
			continue
		}

		if strings.HasPrefix(st.Ref, connectorStepPrefix) {
			st := st
			out = append(out, &taqPlace{
				key:     fmt.Sprintf("Steps.%d.Ref", i),
				kind:    systemTypes.ConnectionResourceType,
				idTyped: true,
				exact:   true,
				where:   fmt.Sprintf("step %q function", stepLabel(st)),
				get:     func() string { return strings.TrimPrefix(st.Ref, connectorStepPrefix) },
				set:     func(v string) { st.Ref = connectorStepPrefix + v },
			})
		}

		kinds := types.NgAutomationStepParamKinds(st)
		if len(kinds) == 0 {
			continue
		}

		var ns *taqPlace
		var rest []*taqPlace
		for _, arg := range st.Arguments {
			kind, ok := kinds[argKey(arg)]
			if !ok || !constantExpr(arg) {
				continue
			}
			arg := arg
			p := &taqPlace{
				key:     fmt.Sprintf("Steps.%d.Arguments.%s", i, argKey(arg)),
				kind:    kind,
				idTyped: idTypedValue(arg.Type),
				exact:   true,
				where:   fmt.Sprintf("step %q argument %s", stepLabel(st), argKey(arg)),
				get:     func() string { return cast.ToString(arg.Value) },
				set:     func(v string) { arg.Value = v },
			}
			if kind == resourceref.KindComposeNamespace {
				if ns == nil {
					ns = p
				}
				out = append(out, p)
				continue
			}
			rest = append(rest, p)
		}
		for _, p := range rest {
			if p.kind == resourceref.KindComposeModule {
				p.ns = ns
			}
			out = append(out, p)
		}
	}

	for i, t := range a.Triggers {
		if t == nil {
			continue
		}

		var ns *taqPlace
		var rest []*taqPlace
		for j := range t.Constraints {
			c := &t.Constraints[j]
			for k := range c.Values {
				v := &c.Values[k]
				match, ok := types.TriggerConstraintMatchName(c.Name, v.Type)
				if !ok {
					continue
				}
				var kind string
				switch strings.TrimSuffix(strings.TrimSuffix(match, ".id"), ".handle") {
				case "namespace":
					kind = resourceref.KindComposeNamespace
				case "module":
					kind = resourceref.KindComposeModule
				case "configurationID":
					kind = resourceref.KindConfiguredConnection
				default:
					continue
				}
				p := &taqPlace{
					key:     fmt.Sprintf("Triggers.%d.Constraints.%d.Values.%d", i, j, k),
					kind:    kind,
					idTyped: strings.HasSuffix(match, ".id"),
					exact:   equalityOp(c.Op) && len(c.Values) == 1,
					where:   fmt.Sprintf("trigger %q constraint %s", triggerLabel(t), c.Name),
					get:     func() string { return v.Value },
					set:     func(s string) { v.Value = s },
				}
				if kind == resourceref.KindComposeNamespace {
					if ns == nil && p.exact {
						ns = p
					}
					out = append(out, p)
					continue
				}
				rest = append(rest, p)
			}
		}
		for _, p := range rest {
			if p.kind == resourceref.KindComposeModule {
				p.ns = ns
			}
			out = append(out, p)
		}
	}
	return
}

func argKey(a *types.Expr) string { return a.ArgKey() }

func stepLabel(st *types.NgAutomationStep) string {
	if st.Handle != "" {
		return st.Handle
	}
	return strconv.FormatUint(st.ID, 10)
}

func triggerLabel(t *types.NgAutomationTrigger) string {
	if t.Handle != "" {
		return t.Handle
	}
	return strconv.FormatUint(t.ID, 10)
}

// splitModule reads a module written as <namespace slug>/<handle>
func splitModule(v string) (ns, handle string) {
	if i := strings.Index(v, "/"); i > 0 && !isID(v) {
		return v[:i], v[i+1:]
	}
	return "", v
}

// taqRefs are the TAQ's places as references, keyed by where they sit; a
// module named by its handle is scoped to the namespace it is read within
func taqRefs(a *types.NgAutomation) map[string]envoyx.Ref {
	refs := make(map[string]envoyx.Ref)
	for _, p := range taqPlaces(a) {
		v := p.get()
		if v == "" || v == "0" {
			continue
		}

		ref := envoyx.Ref{ResourceType: p.kind, Identifiers: envoyx.MakeIdentifiers(v)}
		switch p.kind {
		case resourceref.KindComposeModule:
			if slug, handle := splitModule(v); slug != "" {
				ref.Identifiers = envoyx.MakeIdentifiers(handle)
				ref.Scope = envoyx.Scope{ResourceType: composeTypes.NamespaceResourceType, Identifiers: envoyx.MakeIdentifiers(slug)}
			} else if p.ns != nil && !isID(v) {
				ref.Scope = envoyx.Scope{ResourceType: composeTypes.NamespaceResourceType, Identifiers: envoyx.MakeIdentifiers(p.ns.get())}
			}
		case systemTypes.ConnectionResourceType:
			// only a connector named by its ID can be told from the operation
			id, _, ok := splitConnectorStep(v)
			if !ok {
				continue
			}
			ref.Identifiers = envoyx.MakeIdentifiers(id)
		}
		refs[p.key] = ref
	}
	return refs
}

// splitConnectorStep reads the ID form of a connector step's function
func splitConnectorStep(v string) (id uint64, op string, ok bool) {
	i := strings.Index(v, "_")
	if i <= 0 || !isID(v[:i]) {
		return 0, "", false
	}
	return cast.ToUint64(v[:i]), v[i+1:], true
}

// decodeNgAutomationRefs returns the references a TAQ's steps and triggers
// hold; called by the generated store decoder
func decodeNgAutomationRefs(a *types.NgAutomation) map[string]envoyx.Ref {
	return taqRefs(a)
}

func (d *auxYamlDoc) unmarshalNgAutomationStepsNode(r *types.NgAutomation, n *yaml.Node) (refs map[string]envoyx.Ref, idents envoyx.Identifiers, err error) {
	if err = decodeTAQPart(n, "stepID", &r.Steps); err != nil {
		return nil, idents, fmt.Errorf("steps: %w", err)
	}
	return placeRefs(r, "Steps."), idents, nil
}

func (d *auxYamlDoc) unmarshalNgAutomationTriggersNode(r *types.NgAutomation, n *yaml.Node) (refs map[string]envoyx.Ref, idents envoyx.Identifiers, err error) {
	if err = decodeTAQPart(n, "triggerID", &r.Triggers); err != nil {
		return nil, idents, fmt.Errorf("triggers: %w", err)
	}
	return placeRefs(r, "Triggers."), idents, nil
}

func (d *auxYamlDoc) unmarshalNgAutomationPathsNode(r *types.NgAutomation, n *yaml.Node) (refs map[string]envoyx.Ref, idents envoyx.Identifiers, err error) {
	if err = decodeTAQPart(n, "", &r.Paths); err != nil {
		return nil, idents, fmt.Errorf("paths: %w", err)
	}
	return nil, idents, nil
}

func placeRefs(r *types.NgAutomation, prefix string) map[string]envoyx.Ref {
	out := make(map[string]envoyx.Ref)
	for k, ref := range taqRefs(r) {
		if strings.HasPrefix(k, prefix) {
			out[k] = ref
		}
	}
	return out
}

func (d StoreDecoder) makeNgAutomationFilter(scope *envoyx.Node, refs map[string]*envoyx.Node, auxf envoyx.ResourceFilter) (out types.NgAutomationFilter) {
	out.Limit = auxf.Limit

	ids, hh := auxf.Identifiers.IdentsAsStrings()
	out.AutomationID = ids
	if len(hh) > 0 {
		out.Handle = hh[0]
	}

	// disabled TAQs travel too
	out.Disabled = filter.StateInclusive

	// an export of everything leaves a project's TAQs to its package
	if len(ids) == 0 && len(hh) == 0 {
		out.Check = func(a *types.NgAutomation) (bool, error) {
			return a.ProjectID == 0, nil
		}
	}
	return
}

// extendedNgAutomationDecoder makes each decoded TAQ fit to travel: what it
// names by ID is named by handle, a credential its steps hold is left out,
// the user it runs as is named by email, and the users who own and changed it
// are left out
func (d StoreDecoder) extendedNgAutomationDecoder(ctx context.Context, s store.Storer, dl dal.FullService, f types.NgAutomationFilter, base envoyx.NodeSet) (out envoyx.NodeSet, err error) {
	for _, b := range base {
		a := b.Resource.(*types.NgAutomation)

		withoutSecrets(a)

		connectors, err := portableTAQ(ctx, s, a)
		if err != nil {
			return nil, err
		}

		refs := make(map[string]envoyx.Ref)
		for k, ref := range b.References {
			if strings.HasPrefix(k, "Steps.") || strings.HasPrefix(k, "Triggers.") || ref.ResourceType == systemTypes.UserResourceType {
				continue
			}
			refs[k] = ref
		}
		for k, ref := range taqRefs(a) {
			refs[k] = ref
		}
		for k, handle := range connectors {
			refs[k] = envoyx.Ref{ResourceType: systemTypes.ConnectionResourceType, Identifiers: envoyx.MakeIdentifiers(handle)}
		}
		b.References = refs

		a.OwnedBy, a.CreatedBy, a.UpdatedBy, a.DeletedBy = 0, 0, 0, 0
		a.Issues = nil
		if err = portableTAQRunAs(ctx, s, a, b); err != nil {
			return nil, err
		}
	}
	return
}

// portableTAQRunAs names the user a TAQ runs as by email, or by handle when it
// has no email; one this instance does not have is left out
func portableTAQRunAs(ctx context.Context, s store.Storer, a *types.NgAutomation, n *envoyx.Node) error {
	if a.RunAs == 0 {
		return nil
	}
	u, err := store.LookupUserByID(ctx, s, a.RunAs)
	if err == store.ErrNotFound {
		a.RunAs = 0
		return nil
	}
	if err != nil {
		return err
	}

	ident := u.Email
	if ident == "" {
		ident = u.Handle
	}
	if ident == "" {
		a.RunAs = 0
		return nil
	}
	n.References["RunAs"] = envoyx.Ref{
		ResourceType: systemTypes.UserResourceType,
		Identifiers:  envoyx.MakeIdentifiers(ident),
	}
	return nil
}

// portableTAQ writes each ID a TAQ names as the handle another instance
// finds it by. It returns the connectors it named by handle, by where they
// sit.
func portableTAQ(ctx context.Context, s store.Storer, a *types.NgAutomation) (connectors map[string]string, err error) {
	connectors = make(map[string]string)
	nsSlug := make(map[*taqPlace]string)

	for _, p := range taqPlaces(a) {
		v := p.get()
		if p.kind == systemTypes.ConnectionResourceType {
			id, op, ok := splitConnectorStep(v)
			if !ok {
				continue
			}
			var c *systemTypes.Connection
			if c, err = store.LookupConnectionByID(ctx, s, id); err == store.ErrNotFound {
				err = nil
				continue
			} else if err != nil {
				return
			}
			if c.Handle != "" {
				p.set(c.Handle + "_" + op)
				connectors[p.key] = c.Handle
			}
			continue
		}

		if !isID(v) || v == "0" {
			continue
		}
		id := cast.ToUint64(v)

		var handle string
		switch p.kind {
		case resourceref.KindComposeNamespace:
			var ns *composeTypes.Namespace
			if ns, err = store.LookupComposeNamespaceByID(ctx, s, id); err == nil {
				handle = ns.Slug
				nsSlug[p] = ns.Slug
			}

		case resourceref.KindComposeModule:
			var m *composeTypes.Module
			if m, err = store.LookupComposeModuleByID(ctx, s, id); err == nil && m.Handle != "" {
				var ns *composeTypes.Namespace
				if ns, err = store.LookupComposeNamespaceByID(ctx, s, m.NamespaceID); err == nil {
					// a handle is read within the namespace beside it, so a
					// module of another namespace carries its own
					if p.ns != nil && (nsSlug[p.ns] == ns.Slug || strings.EqualFold(p.ns.get(), ns.Slug) || p.ns.get() == strconv.FormatUint(ns.ID, 10)) {
						handle = m.Handle
					} else {
						handle = ns.Slug + "/" + m.Handle
					}
				}
			}

		case resourceref.KindRole:
			var r *systemTypes.Role
			if r, err = store.LookupRoleByID(ctx, s, id); err == nil {
				handle = r.Handle
			}

		case resourceref.KindTemplate:
			var t *systemTypes.Template
			if t, err = store.LookupTemplateByID(ctx, s, id); err == nil {
				handle = t.Handle
			}

		case resourceref.KindAutomationWorkflow:
			var wf *types.Workflow
			if wf, err = store.LookupAutomationWorkflowByID(ctx, s, id); err == nil && wf.ProjectID == 0 {
				handle = wf.Handle
			}

		case resourceref.KindAgent:
			var ag *systemTypes.Agent
			if ag, err = store.LookupAgentByID(ctx, s, id); err == nil && ag.ProjectID == 0 {
				handle = ag.Handle
			}

		case resourceref.KindConfiguredConnection:
			var cc *systemTypes.ConfiguredConnection
			if cc, err = store.LookupConfiguredConnectionByID(ctx, s, id); err == nil && cc.ProjectID == 0 {
				handle = cc.Name
			}
		}
		if err == store.ErrNotFound {
			err = nil
		}
		if err != nil {
			return
		}
		if handle != "" && !isID(handle) {
			p.set(handle)
		}
	}
	return
}

// UnportableTAQRefs lists the IDs an exported TAQ still holds: what its steps
// and triggers name that could not be written as a handle, and the record IDs
// and other IDs its trigger constraints match on
func UnportableTAQRefs(a *types.NgAutomation) (out []UnportableRef) {
	for _, p := range taqPlaces(a) {
		v := p.get()
		if p.kind == systemTypes.ConnectionResourceType {
			if _, _, ok := splitConnectorStep(v); ok {
				out = append(out, UnportableRef{Kind: kindLabel(p.kind), Value: v, Where: p.where})
			}
			continue
		}
		if p.idTyped && isID(v) && v != "0" {
			out = append(out, UnportableRef{Kind: kindLabel(p.kind), Value: v, Where: p.where})
		}
	}

	for _, t := range a.Triggers {
		if t == nil {
			continue
		}
		for _, c := range t.Constraints {
			for _, v := range c.Values {
				match, ok := types.TriggerConstraintMatchName(c.Name, v.Type)
				if !ok || !strings.HasSuffix(match, ".id") || !isID(v.Value) {
					continue
				}
				switch strings.TrimSuffix(match, ".id") {
				case "namespace", "module", "configurationID":
					continue
				}
				out = append(out, UnportableRef{
					Kind:  c.Name,
					Value: v.Value,
					Where: fmt.Sprintf("trigger %q constraint %s", triggerLabel(t), c.Name),
				})
			}
		}
	}
	return
}

// secretArguments are the step arguments that hold a credential, by function
var secretArguments = map[string]map[string]bool{
	"httpRequestSend": {"headerAuthBearer": true, "headerAuthPassword": true},
}

// secretHeaderArguments are the step arguments that hold request headers, by
// function; a header carrying a credential is a secret
var secretHeaderArguments = map[string]string{
	"httpRequestSend": "headers",
}

// secretHeader tells a request header whose value is a credential
func secretHeader(name string) bool {
	n := strings.ToLower(name)
	switch n {
	case "authorization", "proxy-authorization", "cookie":
		return true
	}
	for _, part := range []string{"token", "secret", "password", "api-key", "apikey", "api_key"} {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

// literalExpr tells an expression that is a string written out
func literalExpr(e string) bool {
	e = strings.TrimSpace(e)
	if len(e) < 2 {
		return false
	}
	q := e[0]
	return (q == '"' || q == '\'' || q == '`') && e[len(e)-1] == q
}

// withoutSecrets leaves out the credentials a TAQ's steps hold: the value of
// an argument that is a credential, written out or as a string expression,
// and the headers that carry one
func withoutSecrets(a *types.NgAutomation) {
	for _, st := range a.Steps {
		if st == nil {
			continue
		}
		secret := secretArguments[st.Ref]
		headers := secretHeaderArguments[st.Ref]
		for _, arg := range st.Arguments {
			if arg == nil {
				continue
			}
			switch {
			case secret[arg.ArgKey()]:
				arg.Value = nil
				if literalExpr(arg.Expr) {
					arg.Expr = ""
				}
			case headers != "" && arg.ArgKey() == headers && arg.Value != nil:
				arg.Value = withoutSecretHeaders(arg.Value)
			}
		}
	}
}

func withoutSecretHeaders(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := make(map[string]any, len(m))
	for k, val := range m {
		if !secretHeader(k) {
			out[k] = val
		}
	}
	return out
}

// keepSecrets gives each credential the file leaves out the value the TAQ
// this instance holds has for it, in the step of the same ID
func keepSecrets(a, stored *types.NgAutomation) {
	steps := make(map[uint64]*types.NgAutomationStep, len(stored.Steps))
	for _, st := range stored.Steps {
		if st != nil {
			steps[st.ID] = st
		}
	}

	for _, st := range a.Steps {
		if st == nil {
			continue
		}
		old := steps[st.ID]
		if old == nil || old.Ref != st.Ref {
			continue
		}
		secret := secretArguments[st.Ref]
		headers := secretHeaderArguments[st.Ref]
		for _, arg := range st.Arguments {
			if arg == nil {
				continue
			}
			prev := storedArg(old, arg.ArgKey())
			if prev == nil {
				continue
			}
			switch {
			case secret[arg.ArgKey()]:
				if arg.Value == nil && arg.Expr == "" && arg.Source == "" {
					arg.Value, arg.Expr, arg.Source = prev.Value, prev.Expr, prev.Source
				}
			case headers != "" && arg.ArgKey() == headers:
				arg.Value = withStoredHeaders(arg.Value, prev.Value)
			}
		}
	}
}

func storedArg(st *types.NgAutomationStep, key string) *types.Expr {
	for _, a := range st.Arguments {
		if a != nil && a.ArgKey() == key {
			return a
		}
	}
	return nil
}

func withStoredHeaders(v, stored any) any {
	prev, ok := stored.(map[string]any)
	if !ok {
		return v
	}
	m, _ := v.(map[string]any)
	if m == nil {
		m = make(map[string]any)
	}
	for k, val := range prev {
		if _, has := m[k]; !has && secretHeader(k) {
			m[k] = val
		}
	}
	return m
}

// taqHolder names a TAQ in a message
func taqHolder(a *types.NgAutomation) string {
	switch {
	case a.Handle != "":
		return fmt.Sprintf("TAQ %q", a.Handle)
	case a.Meta != nil && a.Meta.Short != "":
		return fmt.Sprintf("TAQ %q", a.Meta.Short)
	}
	return fmt.Sprintf("TAQ %d", a.ID)
}
