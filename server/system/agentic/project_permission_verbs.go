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

type (
	permOp struct {
		Resource string `json:"resource"`
		Op       string `json:"op"`
	}

	permVerb struct {
		Ops   []permOp `json:"ops"`
		Needs []permOp `json:"needs,omitempty"`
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
	}
)

// Permission resources, as the console writes them.
var permRes = struct {
	application, namespace, agent, chatbot, taq, workflow func(id string) string
	module, records, fields, page, layouts                func(ns, id string) string
	composeComponent                                      string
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
	composeComponent: "corteza::compose/",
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
	)
	return verbsOf([]string{"open"}, map[string]permVerb{"open": {Ops: ops}})
}

func recordVerbs(ns, m string) permVerbs {
	writeValues := pop(permRes.fields(ns, m), "record.value.update")
	return verbsOf([]string{"view", "create", "edit", "delete"}, map[string]permVerb{
		"view": {Ops: []permOp{
			pop(permRes.module(ns, m), "read"),
			pop(permRes.module(ns, m), "records.search"),
			pop(permRes.records(ns, m), "read"),
			pop(permRes.fields(ns, m), "record.value.read"),
		}},
		"create": {Ops: []permOp{pop(permRes.module(ns, m), "record.create")}, Needs: []permOp{writeValues}},
		"edit":   {Ops: []permOp{pop(permRes.records(ns, m), "update")}, Needs: []permOp{writeValues}},
		"delete": {Ops: []permOp{pop(permRes.records(ns, m), "delete")}},
	})
}

func pageVerbs(ns, p string) permVerbs {
	return verbsOf([]string{"view"}, map[string]permVerb{
		"view": {Ops: []permOp{pop(permRes.page(ns, p), "read"), pop(permRes.layouts(ns, p), "read")}},
	})
}

func agentVerbs(id string) permVerbs {
	return verbsOf([]string{"use"}, map[string]permVerb{"use": {Ops: []permOp{pop(permRes.agent(id), "read")}}})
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

// all is every operation of the row, each once, in order.
func (vv permVerbs) all() []permOp {
	var (
		out  []permOp
		seen = map[permOp]bool{}
	)
	for _, k := range vv.order {
		v := vv.verbs[k]
		for _, o := range append(append([]permOp{}, v.Ops...), v.Needs...) {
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
)

func held(state string) bool { return state == permAllow }

// verbState is one capability's state for one role: allow, deny, partial or
// unknown. Deny means not held — no rule, or a deny rule.
func verbState(v permVerb, access accessOf) string {
	allowed := 0
	for _, o := range v.Ops {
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
	for _, o := range v.Needs {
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
// capability's ops and needs as allow; revoking removes its ops, and every
// need no other capability of the row that the role holds in full also needs.
// A revoke is an inherit, never a deny: a deny on one role would override
// another role's allow for anyone holding both.
func togglePlan(row permVerbs, verb string, allow bool, access accessOf) []permRule {
	v := row.verbs[verb]
	rule := func(o permOp, a string) permRule { return permRule{Resource: o.Resource, Operation: o.Op, Access: a} }

	var out []permRule
	if allow {
		for _, o := range append(append([]permOp{}, v.Ops...), v.Needs...) {
			out = append(out, rule(o, permAllow))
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
		for _, o := range other.Ops {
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
