package agentic

import (
	"fmt"
	"strings"
)

// The capabilities of Build › Permissions: what an end-user role of a project
// version may do in the running application. This mirrors
// client/web/unify/src/sections/project/config/permissions.js, and
// testdata/project_permission_verbs.json pins both to the same operations and
// toggle plans.
//
// A capability has ops, which are what it is, and needs, operations it shares
// with another capability of the same row (writing a record's field values
// serves both create and edit). Its state comes from its ops; when they are
// all allowed and a need is not, it is partial.
//
// Shares are operations on a platform component that capabilities of several
// rows rely on (talking to any agent starts an AI conversation). Allowing
// writes them and the state needs them, but a revoke leaves them: another row
// may still use them, and on their own they reach nothing.
//
// A record capability has a scoped op, the one "only their own" narrows: held
// by the role it is on every record, held by the role's owner role (an op with
// own set) only on the records the user owns. A field capability hides: off is
// a deny on that one field, on is no rule, so the field follows its module.

type (
	permOp struct {
		Resource string `json:"resource"`
		Op       string `json:"op"`
		// Own: the op is the role's owner role's, not the role's.
		Own bool `json:"own,omitempty"`
	}

	permVerb struct {
		Ops    []permOp `json:"ops"`
		Needs  []permOp `json:"needs,omitempty"`
		Shares []permOp `json:"shares,omitempty"`
		Scoped *permOp  `json:"scoped,omitempty"`
		Hides  bool     `json:"hides,omitempty"`
	}

	// permVerbs are one row's capabilities, in the order they are offered.
	permVerbs struct {
		order []string
		verbs map[string]permVerb
	}

	// permRule is one rule a toggle writes.
	permRule struct {
		Resource  string `json:"resource"`
		Operation string `json:"operation"`
		Access    string `json:"access"`
		Own       bool   `json:"own,omitempty"`
	}
)

// Permission resources, as the console writes them.
var permRes = struct {
	application, namespace, agent, chatbot, taq, workflow func(id string) string
	module, records, fields, page, layouts                func(ns, id string) string
	charts                                                func(ns string) string
	field                                                 func(ns, m, f string) string
	composeComponent, systemComponent                     string
}{
	application:      func(id string) string { return "corteza::system:application/" + id },
	namespace:        func(ns string) string { return "corteza::compose:namespace/" + ns },
	agent:            func(id string) string { return "corteza::system:agent/" + id },
	chatbot:          func(id string) string { return "corteza::system:chatbot/" + id },
	taq:              func(id string) string { return "corteza::automation:ng-automation/" + id },
	workflow:         func(id string) string { return "corteza::automation:workflow/" + id },
	module:           func(ns, m string) string { return fmt.Sprintf("corteza::compose:module/%s/%s", ns, m) },
	records:          func(ns, m string) string { return fmt.Sprintf("corteza::compose:record/%s/%s/*", ns, m) },
	fields:           func(ns, m string) string { return fmt.Sprintf("corteza::compose:module-field/%s/%s/*", ns, m) },
	page:             func(ns, p string) string { return fmt.Sprintf("corteza::compose:page/%s/%s", ns, p) },
	layouts:          func(ns, p string) string { return fmt.Sprintf("corteza::compose:page-layout/%s/%s/*", ns, p) },
	charts:           func(ns string) string { return fmt.Sprintf("corteza::compose:chart/%s/*", ns) },
	field:            func(ns, m, f string) string { return fmt.Sprintf("corteza::compose:module-field/%s/%s/%s", ns, m, f) },
	composeComponent: "corteza::compose/",
	systemComponent:  "corteza::system/",
}

// entryAppURL is the unify URL of the application end-users open a project's
// namespace in.
const entryAppURL = "compose/"

func pop(resource, op string) permOp { return permOp{Resource: resource, Op: op} }

func verbsOf(order []string, verbs map[string]permVerb) permVerbs {
	return permVerbs{order: order, verbs: verbs}
}

// appVerbs lets a role into the application and the project's namespace. The
// entry application and the compose component are the two global resources a
// project role is given anything on.
func appVerbs(ns, entryAppID string) permVerbs {
	var ops []permOp
	if entryAppID != "" {
		ops = append(ops, pop(permRes.application(entryAppID), "read"), pop(permRes.application(entryAppID), "access"))
	}
	ops = append(ops,
		pop(permRes.composeComponent, "namespaces.search"),
		pop(permRes.namespace(ns), "read"),
		pop(permRes.namespace(ns), "pages.search"),
		pop(permRes.namespace(ns), "modules.search"),
		pop(permRes.namespace(ns), "charts.search"),
		// Every chart of the namespace: a chart is a definition, and what it
		// draws is still the records each module row lets the role see.
		pop(permRes.charts(ns), "read"),
	)
	return verbsOf([]string{"open"}, map[string]permVerb{"open": {Ops: ops}})
}

func recordVerbs(ns, m string) permVerbs {
	var (
		writeValues = pop(permRes.fields(ns, m), "record.value.update")
		read        = pop(permRes.records(ns, m), "read")
		update      = pop(permRes.records(ns, m), "update")
		del         = pop(permRes.records(ns, m), "delete")
	)
	return verbsOf([]string{"view", "create", "edit", "delete"}, map[string]permVerb{
		"view": {Ops: []permOp{
			pop(permRes.module(ns, m), "read"),
			pop(permRes.module(ns, m), "records.search"),
			read,
			pop(permRes.fields(ns, m), "record.value.read"),
		}, Scoped: &read},
		"create": {Ops: []permOp{pop(permRes.module(ns, m), "record.create")}, Needs: []permOp{writeValues}},
		"edit":   {Ops: []permOp{update}, Needs: []permOp{writeValues}, Scoped: &update},
		"delete": {Ops: []permOp{del}, Scoped: &del},
	})
}

// fieldVerbs are one module field's: view and edit its value.
func fieldVerbs(ns, m, f string) permVerbs {
	return verbsOf([]string{"view", "edit"}, map[string]permVerb{
		"view": {Ops: []permOp{pop(permRes.field(ns, m, f), "record.value.read")}, Hides: true},
		"edit": {Ops: []permOp{pop(permRes.field(ns, m, f), "record.value.update")}, Hides: true},
	})
}

func pageVerbs(ns, p string) permVerbs {
	return verbsOf([]string{"view"}, map[string]permVerb{
		"view": {Ops: []permOp{pop(permRes.page(ns, p), "read"), pop(permRes.layouts(ns, p), "read")}},
	})
}

func agentVerbs(id string) permVerbs {
	return verbsOf([]string{"use"}, map[string]permVerb{"use": {
		Ops:    []permOp{pop(permRes.agent(id), "read")},
		Shares: []permOp{pop(permRes.systemComponent, "ai-conversation.create")},
	}})
}

func chatbotVerbs(id string) permVerbs {
	return verbsOf([]string{"answer"}, map[string]permVerb{"answer": {Ops: []permOp{
		pop(permRes.chatbot(id), "read"),
		pop(permRes.chatbot(id), "sessions.view"),
		pop(permRes.chatbot(id), "sessions.manage"),
		pop(permRes.chatbot(id), "sessions.handoff.manage"),
	}}})
}

func taqVerbs(id string) permVerbs {
	return verbsOf([]string{"run"}, map[string]permVerb{"run": {Ops: []permOp{
		pop(permRes.taq(id), "read"), pop(permRes.taq(id), "execute"),
	}}})
}

func workflowVerbs(id string) permVerbs {
	return verbsOf([]string{"run"}, map[string]permVerb{"run": {Ops: []permOp{
		pop(permRes.workflow(id), "read"), pop(permRes.workflow(id), "execute"),
	}}})
}

// customAppVerbs: read to list a custom app of the version, access to open it.
func customAppVerbs(id string) permVerbs {
	return verbsOf([]string{"open"}, map[string]permVerb{"open": {Ops: []permOp{
		pop(permRes.application(id), "read"), pop(permRes.application(id), "access"),
	}}})
}

// all is every operation of the row, each once, in order, the owner role's
// scoped ones included.
func (vv permVerbs) all() []permOp {
	var (
		out  []permOp
		seen = map[permOp]bool{}
	)
	for _, k := range vv.order {
		v := vv.verbs[k]
		ops := append(append(append([]permOp{}, v.Ops...), v.Needs...), v.Shares...)
		if v.Scoped != nil {
			ops = append(ops, ownOp(*v.Scoped))
		}
		for _, o := range ops {
			if !seen[o] {
				seen[o] = true
				out = append(out, o)
			}
		}
	}
	return out
}

// accessOf answers allow, deny or inherit for one operation, and false when
// it was not read.
type accessOf func(permOp) (string, bool)

const (
	permAllow   = "allow"
	permDeny    = "deny"
	permPartial = "partial"
	permUnknown = "unknown"
	permInherit = "inherit"
	permHidden  = "hidden"

	scopeAll = "all"
	scopeOwn = "own"
)

func held(state string) bool { return state == permAllow }

func ownOp(o permOp) permOp { return permOp{Resource: o.Resource, Op: o.Op, Own: true} }

// opsFor are a capability's ops in a scope: own puts its scoped op on the
// owner role.
func opsFor(v permVerb, scope string) []permOp {
	ops := append([]permOp{}, v.Ops...)
	if scope != scopeOwn || v.Scoped == nil {
		return ops
	}
	for i, o := range ops {
		if o == *v.Scoped {
			ops[i] = ownOp(o)
		}
	}
	return ops
}

// verbScope is the scope a capability is held in: own when its scoped op is
// held by the owner role and not by the role, all otherwise; empty for a
// capability without one.
func verbScope(v permVerb, access accessOf) string {
	if v.Scoped == nil {
		return ""
	}
	if s, _ := access(*v.Scoped); held(s) {
		return scopeAll
	}
	if s, _ := access(ownOp(*v.Scoped)); held(s) {
		return scopeOwn
	}
	return scopeAll
}

// verbState is one capability's state for one role: allow, deny, partial or
// unknown, in the scope it is held in. Deny means not held — no rule, or a
// deny rule. A field capability is hidden when its field is denied.
func verbState(v permVerb, access accessOf) string {
	if v.Hides {
		for _, o := range v.Ops {
			if s, ok := access(o); !ok {
				return permUnknown
			} else if s == permDeny {
				return permHidden
			}
		}
	}

	allowed := 0
	for _, o := range opsFor(v, verbScope(v, access)) {
		s, ok := access(o)
		if !ok {
			return permUnknown
		}
		if held(s) {
			allowed++
		}
	}
	switch {
	case allowed == 0:
		return permDeny
	case allowed < len(v.Ops):
		return permPartial
	}
	state := permAllow
	for _, o := range append(append([]permOp{}, v.Needs...), v.Shares...) {
		s, ok := access(o)
		if !ok {
			return permUnknown
		}
		if !held(s) {
			state = permPartial
		}
	}
	return state
}

// togglePlan is the rules one toggle writes for a role: allowing writes the
// capability's ops, needs and shares as allow, in the scope given (all when
// empty), and clears its scoped op from the other scope; revoking removes its
// ops in both scopes, and every need no other capability of the row that the
// role holds in full also needs, and leaves its shares. A revoke is an
// inherit, never a deny: a deny on
// one role would override another role's allow for anyone holding both.
//
// A field capability is the one exception: hiding it (revoke) is a deny on
// that field, showing it (allow) removes the deny.
func togglePlan(row permVerbs, verb string, allow bool, access accessOf, scope string) []permRule {
	v := row.verbs[verb]
	rule := func(o permOp, a string) permRule {
		return permRule{Resource: o.Resource, Operation: o.Op, Access: a, Own: o.Own}
	}

	var out []permRule
	if v.Hides {
		access := permDeny
		if allow {
			access = permInherit
		}
		for _, o := range v.Ops {
			out = append(out, rule(o, access))
		}
		return out
	}

	if allow {
		if scope != scopeOwn {
			scope = scopeAll
		}
		for _, o := range append(append(opsFor(v, scope), v.Needs...), v.Shares...) {
			out = append(out, rule(o, permAllow))
		}
		if v.Scoped != nil {
			other := *v.Scoped
			if scope == scopeAll {
				other = ownOp(other)
			}
			out = append(out, rule(other, permInherit))
		}
		return out
	}

	kept := map[permOp]bool{}
	for _, k := range row.order {
		if k == verb {
			continue
		}
		other := row.verbs[k]
		full := true
		for _, o := range opsFor(other, verbScope(other, access)) {
			if s, _ := access(o); !held(s) {
				full = false
				break
			}
		}
		if !full {
			continue
		}
		for _, o := range append(append([]permOp{}, other.Ops...), other.Needs...) {
			kept[o] = true
		}
	}

	for _, o := range v.Ops {
		out = append(out, rule(o, permInherit))
	}
	if v.Scoped != nil {
		out = append(out, rule(ownOp(*v.Scoped), permInherit))
	}
	for _, o := range v.Needs {
		if !kept[o] {
			out = append(out, rule(o, permInherit))
		}
	}
	return out
}

// permComponent is the API component that owns a resource.
func permComponent(resource string) string {
	for _, c := range []string{"system", "compose", "automation"} {
		if strings.HasPrefix(resource, "corteza::"+c+":") || strings.HasPrefix(resource, "corteza::"+c+"/") {
			return c
		}
	}
	return ""
}
