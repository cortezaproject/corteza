package commands

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// SelectionResourcesPart is where a bundle keeps a chosen set of resources
const SelectionResourcesPart = "resources/selection.yaml"

const (
	// DepthBare exports a chosen namespace as itself, with nothing it holds;
	// any other kind as DepthAlone does
	DepthBare = "bare"
	// DepthAlone exports what was chosen and the parts that cannot exist
	// without it; everything it refers to has to be on the target
	DepthAlone = "alone"
	// DepthRelated also follows what it refers to, until nothing new is found
	DepthRelated = "related"
	// DepthEverything takes the whole namespace of what was chosen; a kind
	// outside any namespace (role, application, template, TAQ) goes as
	// DepthRelated does
	DepthEverything = "everything"

	selectionNamespace = "namespace"
	selectionModule    = "module"
	selectionPage      = "page"
	selectionChart     = "chart"
	selectionWorkflow  = "workflow"

	// SelectionProject names a project by its handle: its live version
	// travels as its package, beside the chosen resources
	SelectionProject = "project"
)

// SelectionKinds are the kinds of resource an export can be asked for
var SelectionKinds = []string{selectionNamespace, selectionModule, selectionPage, selectionChart, selectionWorkflow, selectionTAQ, selectionRole, selectionApplication, selectionTemplate}

type (
	// ExportSelection names one resource outside a project: a namespace, a
	// workflow, a TAQ, a role or a template by its handle, an
	// application by its name, a module, page or chart by its handle and its
	// namespace's
	ExportSelection struct {
		Kind      string `json:"kind"`
		Handle    string `json:"handle"`
		Namespace string `json:"namespace,omitempty"`
	}

	// ExportRequest is what to export and how far to follow what it refers
	// to. Without names what to leave out even when it is referred to; it
	// becomes something the target has to hold.
	ExportRequest struct {
		Select  []ExportSelection `json:"select"`
		Depth   string            `json:"depth,omitempty"`
		Without []ExportSelection `json:"without,omitempty"`
	}

	// ExportAccess is what the caller of an export may take; a nil check
	// allows everything. Namespace is the namespace itself; Module, Page and
	// Chart get the namespace each is in.
	ExportAccess struct {
		Namespace   func(*composeTypes.Namespace) bool
		Module      func(*composeTypes.Namespace, *composeTypes.Module) bool
		Page        func(*composeTypes.Namespace, *composeTypes.Page) bool
		Chart       func(*composeTypes.Namespace, *composeTypes.Chart) bool
		Workflow    func(*automationTypes.Workflow) bool
		TAQ         func(*automationTypes.NgAutomation) bool
		Role        func(*systemTypes.Role) bool
		Application func(*systemTypes.Application) bool
		Template    func(*systemTypes.Template) bool
		// NoRules leaves permissions out, for a caller who may not read them
		NoRules bool
		// NoSystemRules leaves out the permissions on roles, applications
		// and templates
		NoSystemRules bool
		// NoSettings leaves the settings out of an instance export, for a
		// caller who may not read them
		NoSettings bool
	}

	selection struct {
		nodes envoyx.NodeSet
		// what refers to a node, by the node referred to
		usedBy map[*envoyx.Node]envoyx.NodeSet
		// the namespace node of a namespace's ID or slug
		namespaces map[string]*envoyx.Node

		in      map[*envoyx.Node]bool
		without map[*envoyx.Node]bool
	}
)

func (sel ExportSelection) String() string {
	if sel.Namespace != "" {
		return sel.Kind + " " + sel.Namespace + "/" + sel.Handle
	}
	return sel.Kind + " " + sel.Handle
}

// ExportSelectionFile writes the chosen resources as envoy YAML with their
// permissions and translations. The part that comes back names what the file
// holds, what the target has to hold already, and what on this instance uses
// the resources and was left out.
func ExportSelectionFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, req ExportRequest, access ExportAccess, w io.Writer) (part bundle.Part, err error) {
	part = bundle.Part{Path: SelectionResourcesPart, Kind: bundle.PartResources, Partial: true}

	switch req.Depth {
	case "":
		req.Depth = DepthRelated
	case DepthBare, DepthAlone, DepthRelated, DepthEverything:
	default:
		return part, fmt.Errorf("unknown depth %q: it is %s, %s, %s or %s", req.Depth, DepthBare, DepthAlone, DepthRelated, DepthEverything)
	}
	if len(req.Select) == 0 {
		return part, fmt.Errorf("nothing was chosen to export")
	}

	decode := func(f map[string]envoyx.ResourceFilter) (envoyx.NodeSet, error) {
		nn, _, err := svc.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeStore,
			Params: map[string]any{"storer": s, "dal": dl},
			Filter: f,
		})
		return nn, err
	}

	nodes, _, err := platformNodes(ctx, s, decode)
	if err != nil {
		return
	}
	x := newSelection(nodes)

	for _, sel := range req.Without {
		n, err := x.find(sel)
		if err != nil {
			return part, err
		}
		x.without[n] = true
	}

	var roots envoyx.NodeSet
	for _, sel := range req.Select {
		n, err := x.find(sel)
		if err != nil {
			if p, perr := projectOfNamespace(ctx, s, sel); perr != nil {
				return part, perr
			} else if p != "" {
				return part, fmt.Errorf("%s belongs to project %s: choose %s:%s, whose live version travels as its package", sel, p, SelectionProject, p)
			}
			if sel.Kind == selectionTAQ {
				if owned, perr := projectTAQ(ctx, s, sel.Handle); perr != nil {
					return part, perr
				} else if owned {
					return part, fmt.Errorf("taq %s belongs to a project: it travels in the project's package", sel.Handle)
				}
			}
			return part, err
		}
		part.Chosen = append(part.Chosen, x.item(n))
		if req.Depth == DepthEverything && n.ResourceType != composeTypes.NamespaceResourceType {
			if ns := x.namespaceOf(n); ns != nil {
				n = ns
			}
		}
		roots = append(roots, n)
	}

	for _, n := range roots {
		x.add(n, req.Depth != DepthBare)
	}
	if req.Depth == DepthRelated || req.Depth == DepthEverything {
		x.follow()
	}
	if req.Depth != DepthBare {
		for _, n := range roots {
			if n.ResourceType == composeTypes.NamespaceResourceType && x.whole(n) {
				part.Whole = append(part.Whole, x.item(n).Handle)
			}
		}
		sort.Strings(part.Whole)
	}

	var (
		included envoyx.NodeSet
		required = map[*envoyx.Node]bool{}
		missing  = map[string]bundle.Item{}
	)
	for _, n := range x.nodes {
		if !x.in[n] {
			continue
		}
		included = append(included, n)
		for key, ref := range n.References {
			t := x.resolve(n, key, ref)
			switch {
			case t == nil:
				// a reference by ID alone names nothing on another instance
				if _, names := ref.Identifiers.Idents(); len(names) == 0 {
					continue
				}
				it := bundle.Item{Kind: shortKind(ref.ResourceType), Handle: ref.Identifiers.FriendlyIdentifier()}
				missing[it.Kind+"\x00"+it.Handle] = it
			case !x.in[x.owner(t)]:
				required[x.owner(t)] = true
			}
		}
	}

	for _, n := range included {
		if !access.allows(x, n) {
			it := x.item(x.owner(n))
			return part, fmt.Errorf("not allowed to export %s %s", it.Kind, it.Handle)
		}
	}

	for _, n := range x.nodes {
		switch {
		case x.in[n] && x.owner(n) == n:
			part.Holds = append(part.Holds, x.item(n))
		case required[n]:
			part.Requires = append(part.Requires, x.item(n))
		}
	}
	for _, it := range missing {
		part.Requires = append(part.Requires, it)
	}
	part.Unportable = unportableRefs(included)
	for _, u := range x.leftOutUsers() {
		if access.allows(x, u) {
			part.UsedBy = append(part.UsedBy, x.item(u))
		}
	}
	for _, list := range [][]bundle.Item{part.Holds, part.Requires, part.UsedBy} {
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Kind != list[j].Kind {
				return list[i].Kind < list[j].Kind
			}
			return list[i].Handle < list[j].Handle
		})
	}

	var rules envoyx.NodeSet
	if !access.NoRules {
		if rules, err = encodeRbacRules(ctx, s, included); err != nil {
			return
		}
		if access.NoSystemRules {
			rules = withoutSystemRules(rules)
		}
	}
	translations, err := encodeLocale(ctx, s, included)
	if err != nil {
		return
	}
	out := append(envoyx.NodeSet{}, included...)
	out = append(out, rules...)
	out = append(out, translations...)

	// what is referred to and left out is found on the target, not carried
	for _, n := range x.nodes {
		if !x.in[n] && (required[n] || required[x.owner(n)]) {
			n.Placeholder = true
			out = append(out, n)
		}
	}
	if !access.NoRules {
		roles, err := decode(map[string]envoyx.ResourceFilter{systemTypes.RoleResourceType: {}})
		if err != nil {
			return part, err
		}
		out = append(out, rolePlaceholders(roles, out)...)
	}

	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeIo, Params: map[string]any{}}
	gg, err := svc.Bake(ctx, p, nil, out...)
	if err != nil {
		return
	}
	p.Params["writer"] = w
	return part, svc.Encode(ctx, p, gg)
}

// allows reports whether the caller may take n, as the namespace, module,
// page, chart, workflow, TAQ, role, application or template it is or
// belongs to
func (a ExportAccess) allows(x *selection, n *envoyx.Node) bool {
	owner := x.owner(n)
	if nsNode := x.namespaceOf(owner); nsNode != nil {
		ns, _ := nsNode.Resource.(*composeTypes.Namespace)
		return a.composeAllows(ns, owner.Resource)
	}
	switch r := owner.Resource.(type) {
	case *automationTypes.Workflow:
		return a.Workflow == nil || a.Workflow(r)
	case *automationTypes.NgAutomation:
		return a.TAQ == nil || a.TAQ(r)
	case *systemTypes.Role:
		return a.Role == nil || a.Role(r)
	case *systemTypes.Application:
		return a.Application == nil || a.Application(r)
	case *systemTypes.Template:
		return a.Template == nil || a.Template(r)
	}
	return true
}

// composeAllows reports whether the caller may take r, a namespace or a
// module, page or chart of ns; anything else in ns goes as ns does
func (a ExportAccess) composeAllows(ns *composeTypes.Namespace, r any) bool {
	if ns == nil {
		return a.Namespace == nil && a.Module == nil && a.Page == nil && a.Chart == nil
	}
	switch r := r.(type) {
	case *composeTypes.Module:
		return a.Module == nil || a.Module(ns, r)
	case *composeTypes.Page:
		return a.Page == nil || a.Page(ns, r)
	case *composeTypes.Chart:
		return a.Chart == nil || a.Chart(ns, r)
	}
	return a.Namespace == nil || a.Namespace(ns)
}

// Denied names each namespace, module, page, chart, workflow, TAQ, role,
// application and template among the nodes the caller may not export
func (a ExportAccess) Denied(nodes envoyx.NodeSet) (out []string) {
	namespaces := map[uint64]*composeTypes.Namespace{}
	for _, n := range nodes {
		if ns, ok := n.Resource.(*composeTypes.Namespace); ok && !n.Placeholder {
			namespaces[ns.ID] = ns
		}
	}
	within := func(nsID uint64, handle string) string {
		if ns := namespaces[nsID]; ns != nil {
			return ns.Slug + "/" + handle
		}
		return handle
	}

	for _, n := range nodes {
		if n.Placeholder {
			continue
		}
		var (
			ok   = true
			name string
		)
		switch r := n.Resource.(type) {
		case *composeTypes.Namespace:
			ok, name = a.composeAllows(r, r), selectionNamespace+" "+r.Slug
		case *composeTypes.Module:
			ok, name = a.composeAllows(namespaces[r.NamespaceID], r), selectionModule+" "+within(r.NamespaceID, r.Handle)
		case *composeTypes.Page:
			ok, name = a.composeAllows(namespaces[r.NamespaceID], r), selectionPage+" "+within(r.NamespaceID, r.Handle)
		case *composeTypes.Chart:
			ok, name = a.composeAllows(namespaces[r.NamespaceID], r), selectionChart+" "+within(r.NamespaceID, r.Handle)
		case *automationTypes.Workflow:
			ok, name = a.Workflow == nil || a.Workflow(r), selectionWorkflow+" "+r.Handle
		case *automationTypes.NgAutomation:
			ok, name = a.TAQ == nil || a.TAQ(r), selectionTAQ+" "+r.Handle
		case *systemTypes.Role:
			ok, name = a.Role == nil || a.Role(r), selectionRole+" "+r.Handle
		case *systemTypes.Application:
			ok, name = a.Application == nil || a.Application(r), selectionApplication+" "+r.Name
		case *systemTypes.Template:
			ok, name = a.Template == nil || a.Template(r), selectionTemplate+" "+r.Handle
		}
		if !ok {
			if strings.HasSuffix(name, " ") || strings.HasSuffix(name, "/") {
				name += strconv.FormatUint(n.Resource.GetID(), 10)
			}
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return
}

// withoutSystemRules leaves out the rules on system resources
func withoutSystemRules(rules envoyx.NodeSet) (out envoyx.NodeSet) {
	for _, n := range rules {
		if r, ok := n.Resource.(*rbac.Rule); ok && strings.HasPrefix(r.Resource, "corteza::system") {
			continue
		}
		out = append(out, n)
	}
	return
}

// ParseExportSelection reads a selection written as a kind and a handle, a
// module, page or chart as its namespace's handle, a slash and its own
func ParseExportSelection(kind, ref string) (sel ExportSelection) {
	sel = ExportSelection{Kind: kind, Handle: ref}
	if !unscopedKind(kind) {
		if i := strings.Index(ref, "/"); i >= 0 {
			sel.Namespace, sel.Handle = ref[:i], ref[i+1:]
		}
	}
	return
}

// ParseExportSelections reads selections written as kind:handle, several to
// a value when separated by commas. A comma not followed by a kind and a
// colon is part of the name before it, as in an application's name.
func ParseExportSelections(refs []string) (out []ExportSelection, err error) {
	for _, raw := range refs {
		for _, ref := range splitSelections(raw) {
			if ref = strings.TrimSpace(ref); ref == "" {
				continue
			}
			i := strings.Index(ref, ":")
			if i < 0 {
				return nil, fmt.Errorf("%q is not a kind, a colon and a handle", ref)
			}
			out = append(out, ParseExportSelection(ref[:i], ref[i+1:]))
		}
	}
	return
}

// SplitProjects takes the projects out of a selection: their handles, and
// what remains to be exported as resources
func SplitProjects(sel []ExportSelection) (projects []string, rest []ExportSelection) {
	for _, s := range sel {
		if s.Kind == SelectionProject {
			projects = append(projects, s.Handle)
			continue
		}
		rest = append(rest, s)
	}
	return
}

// splitSelections splits a value at each comma that starts another selection
func splitSelections(raw string) (out []string) {
	parts := strings.Split(raw, ",")
	for i, p := range parts {
		if i > 0 && len(out) > 0 && !startsSelection(p) {
			out[len(out)-1] += "," + p
			continue
		}
		out = append(out, p)
	}
	return
}

// startsSelection tells a value that opens with a kind and a colon
func startsSelection(p string) bool {
	p = strings.TrimSpace(p)
	for _, k := range append([]string{SelectionProject}, SelectionKinds...) {
		if strings.HasPrefix(p, k+":") {
			return true
		}
	}
	return false
}

// SelectionExportName names the file of an export after what was chosen:
// its kind and handle, and how many more when there were several
func SelectionExportName(part bundle.Part) string {
	return ReleaseExportName(part.Chosen)
}

// ReleaseExportName names the file of an export after what was chosen, as
// SelectionExportName does
func ReleaseExportName(chosen []bundle.Item) string {
	if len(chosen) == 0 {
		return "export.zip"
	}
	first := chosen[0]
	name := first.Kind + "-" + first.Handle
	if more := len(chosen) - 1; more > 0 {
		name += fmt.Sprintf("-and-%d-more", more)
	}
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
			return r
		}
		return '-'
	}, name)
	return name + ".zip"
}

// WriteSelectionExport writes the chosen resources as a bundle at path, a
// folder or with a .zip name one zip file
func WriteSelectionExport(path string, file []byte, part bundle.Part) (m bundle.Manifest, err error) {
	w, err := bundle.Create(path)
	if err != nil {
		return
	}
	defer w.Abort()

	if err = w.Put(part.Path, file); err != nil {
		return
	}
	m.Parts = append(m.Parts, part)
	m.ExportedAt = time.Now().UTC().Truncate(time.Second)
	return m, w.Close(m)
}

func newSelection(nodes envoyx.NodeSet) *selection {
	x := &selection{
		nodes:      nodes,
		usedBy:     map[*envoyx.Node]envoyx.NodeSet{},
		namespaces: map[string]*envoyx.Node{},
		in:         map[*envoyx.Node]bool{},
		without:    map[*envoyx.Node]bool{},
	}
	for _, n := range nodes {
		if n.ResourceType == composeTypes.NamespaceResourceType {
			for _, id := range n.Identifiers.Slice {
				x.namespaces[id] = n
			}
		}
	}
	for _, n := range nodes {
		for key, ref := range n.References {
			if t := x.resolve(n, key, ref); t != nil && t != n {
				x.usedBy[t] = append(x.usedBy[t], n)
			}
		}
	}
	return x
}

// namespaceOf is the namespace a module, page, layout, chart or field is in
func (x *selection) namespaceOf(n *envoyx.Node) *envoyx.Node {
	if n.ResourceType == composeTypes.NamespaceResourceType {
		return n
	}
	for _, id := range n.Scope.Identifiers.Slice {
		if ns := x.namespaces[id]; ns != nil {
			return ns
		}
	}
	return nil
}

// resolve finds the node a reference of n names. A workflow step names a
// module by handle beside the namespace it is in, under the same step.
func (x *selection) resolve(n *envoyx.Node, key string, ref envoyx.Ref) *envoyx.Node {
	if ref.ResourceType == composeTypes.NamespaceResourceType {
		for _, id := range ref.Identifiers.Slice {
			if ns := x.namespaces[id]; ns != nil {
				return ns
			}
		}
		return nil
	}

	var within *envoyx.Node
	switch {
	case !ref.Scope.IsEmpty():
		for _, id := range ref.Scope.Identifiers.Slice {
			if ns := x.namespaces[id]; ns != nil {
				within = ns
			}
		}
	case !n.Scope.IsEmpty():
		within = x.namespaceOf(n)
	default:
		if i := strings.LastIndex(key, "."); i >= 0 {
			for k, r := range n.References {
				if r.ResourceType == composeTypes.NamespaceResourceType && strings.HasPrefix(k, key[:i+1]) {
					within = x.resolve(n, k, r)
				}
			}
		}
	}

	for _, t := range x.nodes {
		if t.ResourceType != ref.ResourceType || !t.Identifiers.HasIntersection(ref.Identifiers) {
			continue
		}
		if !t.Scope.IsEmpty() && (within == nil || x.namespaceOf(t) != within) {
			continue
		}
		return t
	}
	return nil
}

// owner is the resource a part belongs to: a field's module, a layout's
// page, a trigger's workflow; anything else is its own
func (x *selection) owner(n *envoyx.Node) *envoyx.Node {
	var key string
	switch n.ResourceType {
	case composeTypes.ModuleFieldResourceType:
		key = "ModuleID"
	case composeTypes.PageLayoutResourceType:
		key = "PageID"
	case automationTypes.TriggerResourceType:
		key = "WorkflowID"
	default:
		return n
	}
	if ref, ok := n.References[key]; ok {
		if t := x.resolve(n, key, ref); t != nil {
			return t
		}
	}
	return n
}

// parts are what cannot exist without n: a module's fields, a page's layouts
// and child pages, a workflow's triggers
func (x *selection) parts(n *envoyx.Node) (out envoyx.NodeSet) {
	for _, u := range x.usedBy[n] {
		if x.owner(u) == n && u != n {
			out = append(out, u)
			continue
		}
		if n.ResourceType == composeTypes.PageResourceType && u.ResourceType == composeTypes.PageResourceType {
			if ref, ok := u.References["SelfID"]; ok && x.resolve(u, "SelfID", ref) == n {
				out = append(out, u)
			}
		}
	}
	return
}

// add takes n with its parts. A namespace taken whole brings everything in
// it; one only referred to comes as itself.
func (x *selection) add(n *envoyx.Node, whole bool) {
	if x.in[n] || x.without[n] {
		return
	}
	x.in[n] = true

	if n.ResourceType == composeTypes.NamespaceResourceType {
		if !whole {
			return
		}
		for _, m := range x.nodes {
			if m != n && !m.Scope.IsEmpty() && x.namespaceOf(m) == n {
				x.add(m, false)
			}
		}
		return
	}
	for _, p := range x.parts(n) {
		x.add(p, false)
	}
}

// follow takes what the chosen resources refer to, and what that refers to,
// until nothing new is found. It also takes a module's record pages, and the
// workflows and TAQs that work on a namespace taken whole.
func (x *selection) follow() {
	whole := map[*envoyx.Node]bool{}
	for n := range x.in {
		if n.ResourceType == composeTypes.NamespaceResourceType {
			whole[n] = true
		}
	}

	for grown := true; grown; {
		before := len(x.in)
		for _, n := range x.nodes {
			if !x.in[n] {
				continue
			}
			for key, ref := range n.References {
				if t := x.resolve(n, key, ref); t != nil {
					x.add(x.owner(t), false)
				}
			}

			for _, u := range x.usedBy[n] {
				switch {
				case n.ResourceType == composeTypes.ModuleResourceType && u.ResourceType == composeTypes.PageResourceType:
					if ref, ok := u.References["ModuleID"]; ok && x.resolve(u, "ModuleID", ref) == n {
						x.add(u, false)
					}
				case (u.ResourceType == automationTypes.WorkflowResourceType || u.ResourceType == automationTypes.NgAutomationResourceType) && whole[x.namespaceOf(n)]:
					x.add(u, false)
				}
			}
		}
		grown = len(x.in) > before
	}
}

// whole reports whether everything ns holds was taken, nothing left out
func (x *selection) whole(ns *envoyx.Node) bool {
	if !x.in[ns] {
		return false
	}
	for _, n := range x.nodes {
		if !n.Scope.IsEmpty() && x.namespaceOf(n) == ns && !x.in[n] {
			return false
		}
	}
	return true
}

// leftOutUsers lists what uses the chosen resources and is not among them
func (x *selection) leftOutUsers() (out envoyx.NodeSet) {
	seen := map[*envoyx.Node]bool{}
	for _, n := range x.nodes {
		if !x.in[n] || n.ResourceType == composeTypes.NamespaceResourceType {
			continue
		}
		for _, u := range x.usedBy[n] {
			o := x.owner(u)
			if x.in[o] || seen[o] || o == x.owner(n) {
				continue
			}
			seen[o] = true
			out = append(out, o)
		}
	}
	return
}

// find is the node a selection names
func (x *selection) find(sel ExportSelection) (*envoyx.Node, error) {
	var rt string
	switch sel.Kind {
	case selectionNamespace:
		rt = composeTypes.NamespaceResourceType
	case selectionModule:
		rt = composeTypes.ModuleResourceType
	case selectionPage:
		rt = composeTypes.PageResourceType
	case selectionChart:
		rt = composeTypes.ChartResourceType
	case selectionWorkflow:
		rt = automationTypes.WorkflowResourceType
	case selectionTAQ:
		rt = automationTypes.NgAutomationResourceType
	case selectionRole:
		rt = systemTypes.RoleResourceType
	case selectionApplication:
		rt = systemTypes.ApplicationResourceType
	case selectionTemplate:
		rt = systemTypes.TemplateResourceType
	case SelectionProject:
		return nil, fmt.Errorf("a project travels as its package, not among chosen resources")
	default:
		return nil, fmt.Errorf("unknown kind %q: it is one of %s", sel.Kind, strings.Join(SelectionKinds, ", "))
	}
	if sel.Handle == "" {
		if sel.Kind == selectionApplication {
			return nil, fmt.Errorf("an application is chosen by its name")
		}
		return nil, fmt.Errorf("a %s is chosen by its handle", sel.Kind)
	}
	if sel.Kind == selectionRole && systemService.BuiltinRole(&systemTypes.Role{Handle: sel.Handle}) {
		return nil, fmt.Errorf("role %s is built in: every instance has its own, and it does not travel", sel.Handle)
	}

	scoped := !unscopedKind(sel.Kind)
	var within *envoyx.Node
	if scoped {
		if sel.Namespace == "" {
			return nil, fmt.Errorf("a %s is chosen with the namespace it is in", sel.Kind)
		}
		if within = x.namespaces[sel.Namespace]; within == nil {
			return nil, fmt.Errorf("no namespace %q outside a project", sel.Namespace)
		}
	}

	for _, n := range x.nodes {
		if n.ResourceType != rt || !n.Identifiers.Index[sel.Handle] {
			continue
		}
		if scoped && x.namespaceOf(n) != within {
			continue
		}
		return n, nil
	}
	return nil, fmt.Errorf("no %s outside a project", sel)
}

// item names a node for a person
func (x *selection) item(n *envoyx.Node) bundle.Item {
	it := bundle.Item{Kind: shortKind(n.ResourceType), Handle: n.Identifiers.FriendlyIdentifier()}
	switch r := n.Resource.(type) {
	case *composeTypes.Namespace:
		it.Handle, it.Name = r.Slug, r.Name
	case *composeTypes.Module:
		it.Handle, it.Name = r.Handle, r.Name
	case *composeTypes.Page:
		it.Name = r.Title
		if r.Handle != "" {
			it.Handle = r.Handle
		}
	case *composeTypes.Chart:
		it.Handle, it.Name = r.Handle, r.Name
	case *automationTypes.Workflow:
		if r.Handle != "" {
			it.Handle = r.Handle
		}
		if r.Meta != nil {
			it.Name = r.Meta.Name
		}
	case *automationTypes.NgAutomation:
		it.Handle = r.Handle
		if r.Meta != nil {
			it.Name = r.Meta.Short
		}
	case *systemTypes.Role:
		it.Handle, it.Name = r.Handle, r.Name
	case *systemTypes.Application:
		it.Handle = r.Name
	case *systemTypes.Template:
		it.Name = r.Meta.Short
		if r.Handle != "" {
			it.Handle = r.Handle
		}
	}
	if ns := x.namespaceOf(n); ns != nil && ns != n {
		it.Handle = x.item(ns).Handle + "/" + it.Handle
	}
	return it
}

// shortKind is a resource type as a manifest names it
func shortKind(rt string) string {
	switch rt {
	case composeTypes.NamespaceResourceType:
		return selectionNamespace
	case composeTypes.ModuleResourceType:
		return selectionModule
	case composeTypes.PageResourceType:
		return selectionPage
	case composeTypes.ChartResourceType:
		return selectionChart
	case automationTypes.WorkflowResourceType:
		return selectionWorkflow
	case automationTypes.NgAutomationResourceType:
		return selectionTAQ
	case systemTypes.RoleResourceType:
		return selectionRole
	case systemTypes.ApplicationResourceType:
		return selectionApplication
	case systemTypes.TemplateResourceType:
		return selectionTemplate
	}
	if i := strings.LastIndex(rt, ":"); i >= 0 {
		return rt[i+1:]
	}
	return rt
}

// projectOfNamespace is the handle of the project the namespace a selection
// names or is in belongs to; "" when it belongs to none
func projectOfNamespace(ctx context.Context, s store.Storer, sel ExportSelection) (string, error) {
	slug := sel.Namespace
	if sel.Kind == selectionNamespace {
		slug = sel.Handle
	}
	if slug == "" {
		return "", nil
	}
	ns, err := store.LookupComposeNamespaceBySlug(ctx, s, slug)
	if errors.IsNotFound(err) {
		return "", nil
	} else if err != nil || ns.ProjectID == 0 {
		return "", err
	}
	p, err := store.LookupProjectByID(ctx, s, ns.ProjectID)
	if errors.IsNotFound(err) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	if p.RootProjectID() != p.ID {
		if p, err = store.LookupProjectByID(ctx, s, p.RootProjectID()); err != nil {
			return "", err
		}
	}
	return p.Handle, nil
}

// projectTAQ tells a TAQ of that handle belongs to a project
func projectTAQ(ctx context.Context, s store.Storer, handle string) (bool, error) {
	aa, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		Handle:   handle,
		Disabled: filter.StateInclusive,
	})
	if err != nil {
		return false, err
	}
	for _, a := range aa {
		if a.ProjectID != 0 && strings.EqualFold(a.Handle, handle) {
			return true, nil
		}
	}
	return false, nil
}
