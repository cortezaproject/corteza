package envoy

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

// A TAQ of a file is matched to one of this instance by ID, then by handle,
// among the TAQs that belong to no project; a project's TAQ is never matched,
// updated or written into. Its triggers are part of it, so an update replaces
// them with the file's. It arrives enabled or disabled as the file has it.

type (
	// TAQImport is a file's TAQs planned for an import: what each becomes,
	// and the node that carries it
	TAQImport struct {
		entries []*taqEntry
	}

	taqEntry struct {
		node *envoyx.Node
		res  *types.NgAutomation

		key      string
		existing *types.NgAutomation
		mode     WorkflowMode
		copyOf   string
	}

	// TAQImportItem is what an import does with one TAQ
	TAQImportItem struct {
		ID     uint64
		Handle string
		Name   string

		// Action is create, update, copy or skip
		Action string

		// CopyOf is the handle of the TAQ a copy was made next to
		CopyOf string
	}
)

const unresolvedInTAQ = "taq"

func (e *taqEntry) name() string {
	if e.res.Meta != nil && e.res.Meta.Short != "" {
		return e.res.Meta.Short
	}
	return e.res.Handle
}

func (e *taqEntry) action() string {
	switch {
	case e.mode == WorkflowModeSkip:
		return workflowActionSkip
	case e.existing == nil:
		return workflowActionCreate
	case e.mode == WorkflowModeCopy:
		return workflowActionCopy
	default:
		return workflowActionUpdate
	}
}

// taqKey is the handle, or the TAQ's ID in the file
func taqKey(n *envoyx.Node, a *types.NgAutomation) string {
	if a.Handle != "" {
		return a.Handle
	}
	if ids, _ := n.Identifiers.Idents(); len(ids) > 0 {
		return strconv.FormatUint(ids[0], 10)
	}
	return ""
}

// InstanceTAQ is the TAQ of no project an imported one updates, by ID and
// then by handle, enabled or not; nil when the import creates it
func InstanceTAQ(ctx context.Context, s store.Storer, n *envoyx.Node) (*types.NgAutomation, error) {
	ids, hh := n.Identifiers.Idents()
	for _, i := range ids {
		a, err := store.LookupAutomationNgAutomationByID(ctx, s, i)
		if err == store.ErrNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		if a.ProjectID == 0 && a.DeletedAt == nil {
			return a, nil
		}
	}
	for _, h := range hh {
		a, err := store.LookupAutomationNgAutomationByProjectIDHandle(ctx, s, 0, h)
		if err == store.ErrNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		return a, nil
	}
	return nil, nil
}

// RunAsUser is the user of this instance an imported workflow or TAQ runs
// as: nil when it names none, or one this instance does not have
func RunAsUser(ctx context.Context, s store.Storer, n *envoyx.Node) (*systemTypes.User, error) {
	u, _, err := runAsUser(ctx, s, n)
	return u, err
}

// PlanTAQImport matches the file's TAQs to this instance and applies the mode
// to the nodes before they are baked: a copy takes a free handle and leaves
// its IDs behind so it matches nothing, and a skipped TAQ leaves the import.
// A TAQ this instance does not hold is created whatever the mode.
func PlanTAQImport(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, mode WorkflowMode) (ti *TAQImport, out envoyx.NodeSet, err error) {
	if mode == "" {
		mode = WorkflowModeUpdate
	}

	ti = &TAQImport{}
	taken := map[string]bool{}
	seen := map[string]bool{}
	for _, n := range nodes {
		a, ok := n.Resource.(*types.NgAutomation)
		if n.Placeholder || !ok {
			continue
		}
		e := &taqEntry{node: n, res: a, key: taqKey(n, a), mode: mode}
		k := strings.ToLower(e.key)
		if k == "" {
			return nil, nil, fmt.Errorf("the import carries a TAQ with neither a handle nor an ID")
		}
		if seen[k] {
			return nil, nil, fmt.Errorf("the import carries TAQ %q more than once", e.key)
		}
		seen[k] = true
		if a.Handle != "" {
			taken[strings.ToLower(a.Handle)] = true
		}
		ti.entries = append(ti.entries, e)
	}

	drop := map[*envoyx.Node]bool{}
	for _, e := range ti.entries {
		if e.existing, err = InstanceTAQ(ctx, s, e.node); err != nil {
			return
		}
		switch {
		case e.existing == nil:
			e.mode = WorkflowModeUpdate
		case e.mode == WorkflowModeUpdate && e.node.Config.MergeAlg == envoyx.OnConflictSkip:
			e.mode = WorkflowModeSkip
		}

		switch {
		case e.mode == WorkflowModeSkip:
			drop[e.node] = true
		case e.mode == WorkflowModeCopy:
			if err = e.makeCopy(ctx, s, nodes, taken); err != nil {
				return
			}
		}
	}

	out = make(envoyx.NodeSet, 0, len(nodes))
	for _, n := range nodes {
		if !drop[n] {
			out = append(out, n)
		}
	}
	return
}

// makeCopy turns the entry into a new TAQ next to the existing one: a free
// handle, " (copy)" after its name, and identifiers nothing matches; what the
// file holds for it (its permissions) follows it
func (e *taqEntry) makeCopy(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, taken map[string]bool) (err error) {
	e.copyOf = e.existing.Handle

	if e.res.Handle != "" {
		var h string
		if h, err = freeTAQHandle(ctx, s, e.res.Handle, taken); err != nil {
			return
		}
		taken[strings.ToLower(h)] = true
		e.res.Handle = h
	}

	if e.res.Meta == nil {
		e.res.Meta = &types.NgAutomationMeta{}
	}
	if e.res.Meta.Short == "" {
		e.res.Meta.Short = e.copyOf
	}
	e.res.Meta.Short = strings.TrimSpace(e.res.Meta.Short + " (copy)")
	e.res.ID = 0

	old := e.node.Identifiers
	fresh := envoyx.MakeIdentifiers(strconv.FormatUint(id.Next(), 10), e.res.Handle)
	e.node.Identifiers = fresh

	for _, n := range nodes {
		if n == e.node {
			continue
		}
		for k, ref := range n.References {
			if ref.ResourceType != types.NgAutomationResourceType || !ref.Identifiers.HasIntersection(old) {
				continue
			}
			ref.Identifiers = fresh
			n.References[k] = ref
		}
	}
	return
}

// freeTAQHandle returns <handle>_copy, or the first of <handle>_copy2,
// _copy3, ... that no TAQ of no project and no TAQ of the import holds
func freeTAQHandle(ctx context.Context, s store.Storer, base string, taken map[string]bool) (string, error) {
	for i := 1; i < 1000; i++ {
		h := base + "_copy"
		if i > 1 {
			h += strconv.Itoa(i)
		}
		if taken[strings.ToLower(h)] {
			continue
		}
		_, err := store.LookupAutomationNgAutomationByProjectIDHandle(ctx, s, 0, h)
		if err == store.ErrNotFound {
			return h, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("TAQ %q: no free handle for a copy", base)
}

// newID is the ID a TAQ new to this instance takes: the one the file knows it
// by while no TAQ here has it, so the next import of the file finds it again;
// a copy is known by the new one makeCopy gave it
func (e *taqEntry) newID(ctx context.Context, s store.Storer) (uint64, error) {
	ids, _ := e.node.Identifiers.Idents()
	for _, i := range ids {
		if i == 0 {
			continue
		}
		_, err := store.LookupAutomationNgAutomationByID(ctx, s, i)
		if err == store.ErrNotFound {
			return i, nil
		}
		if err != nil {
			return 0, err
		}
	}
	return id.Next(), nil
}

// Items lists what the import does with each TAQ
func (ti *TAQImport) Items() (out []TAQImportItem) {
	if ti == nil {
		return nil
	}
	for _, e := range ti.entries {
		it := TAQImportItem{ID: e.res.ID, Handle: e.res.Handle, Name: e.name(), Action: e.action(), CopyOf: e.copyOf}
		if it.Action == workflowActionSkip && e.existing != nil {
			it.ID = e.existing.ID
		}
		out = append(out, it)
	}
	return
}

// Settle runs after the import is prepared and before it is encoded. It puts
// each TAQ under the ID this instance holds it by, or a new one, keeps the
// credentials the file leaves out, and points what the TAQ names at this
// instance: what the import carries first, then what the instance holds. A
// reference neither holds refuses the import unless allowUnresolved. userID
// creates and owns what is new.
func (ti *TAQImport) Settle(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, userID uint64, allowUnresolved bool) (err error) {
	if ti == nil {
		return
	}
	now := time.Now()

	for _, e := range ti.entries {
		if e.mode == WorkflowModeSkip {
			continue
		}

		a := e.res
		ex := e.existing
		if e.mode == WorkflowModeCopy {
			ex = nil
		}

		if ex != nil {
			switch e.node.Config.MergeAlg {
			case envoyx.OnConflictPanic:
				return fmt.Errorf("%s already exists", taqHolder(a))
			case envoyx.OnConflictSkip:
				e.node.Resource = ex.Clone()
				continue
			}

			if strings.EqualFold(a.Handle, ex.Handle) {
				a.Handle = ex.Handle
			} else if a.Handle != "" {
				other, err := store.LookupAutomationNgAutomationByProjectIDHandle(ctx, s, 0, a.Handle)
				if err != nil && err != store.ErrNotFound {
					return err
				}
				if other != nil && other.ID != ex.ID {
					return fmt.Errorf("%s: another TAQ outside a project holds the handle", taqHolder(a))
				}
			}

			a.ID = ex.ID
			a.TenantID = ex.TenantID
			a.CreatedAt = ex.CreatedAt
			a.CreatedBy = ex.CreatedBy
			if a.OwnedBy == 0 {
				a.OwnedBy = ex.OwnedBy
			}
			a.UpdatedAt = &now
			a.UpdatedBy = userID
			keepSecrets(a, ex)
		} else {
			if a.ID, err = e.newID(ctx, s); err != nil {
				return
			}
			a.TenantID = 0
			a.CreatedAt = now
			a.CreatedBy = userID
			if a.OwnedBy == 0 {
				a.OwnedBy = userID
			}
			a.UpdatedAt = nil
			a.UpdatedBy = 0
		}
		a.ProjectID = 0
		a.DeletedAt = nil
		a.DeletedBy = 0
		a.Issues = nil

		// a trigger and a step carry an ID their TAQ's paths name
		for _, t := range a.Triggers {
			if t != nil && t.ID == 0 {
				t.ID = id.Next()
			}
		}

		if err = validTAQ(a); err != nil {
			return
		}

		r := &taqResolver{ctx: ctx, s: s, nodes: nodes}
		missing, err := r.apply(a)
		if err != nil {
			return err
		}

		u, m, err := runAsUser(ctx, s, e.node)
		if err != nil {
			return err
		}
		a.RunAs = 0
		if u != nil {
			a.RunAs = u.ID
		}
		if m != nil {
			missing = append(missing, *m)
		}

		if len(missing) > 0 && !allowUnresolved {
			return UnresolvedRefsError{Holder: taqHolder(a), Missing: missing}
		}

		e.node.Resource = a
		e.node.Identifiers = e.node.Identifiers.Add(a.ID)
	}
	return
}

// validTAQ refuses a TAQ the service would not save: one without a name or
// with a handle that is not one
func validTAQ(a *types.NgAutomation) error {
	if a.Meta == nil || a.Meta.Short == "" {
		return fmt.Errorf("%s has no name", taqHolder(a))
	}
	if !handle.IsValid(a.Handle) {
		return fmt.Errorf("%s: %q is not a valid handle", taqHolder(a), a.Handle)
	}
	return nil
}

// taqResolver finds what a TAQ names: in the import, then on this instance
type taqResolver struct {
	ctx context.Context
	s   store.Storer

	// nodes are what the import carries, prepared; without them a value
	// that is an ID is taken as it is
	nodes envoyx.NodeSet
}

// apply points each place of the TAQ at what it names here and lists what
// neither the import nor this instance holds. A place the run time reads as
// an ID takes the ID; a handle is only checked.
func (r *taqResolver) apply(a *types.NgAutomation) (missing []UnresolvedRef, err error) {
	nsIDs := make(map[*taqPlace]uint64)
	nsNodes := make(map[*taqPlace]*envoyx.Node)

	for _, p := range taqPlaces(a) {
		v := p.get()
		if v == "" || v == "0" || (!p.idTyped && !p.exact) {
			continue
		}

		var nsID uint64
		var nsNode *envoyx.Node
		if p.ns != nil {
			nsID, nsNode = nsIDs[p.ns], nsNodes[p.ns]
		}

		res, err := r.resolve(p, v, nsID, nsNode)
		if err != nil {
			return nil, err
		}
		if !res.checked {
			continue
		}
		if !res.found {
			missing = append(missing, UnresolvedRef{
				In:       unresolvedInTAQ,
				Argument: p.where,
				Kind:     kindLabel(p.kind),
				Value:    v,
			})
			continue
		}
		if p.kind == resourceref.KindComposeNamespace {
			nsIDs[p], nsNodes[p] = res.id, res.node
		}
		if p.idTyped && res.value != "" {
			p.set(res.value)
		}
	}
	return
}

type taqResolved struct {
	id    uint64
	value string
	node  *envoyx.Node

	found, checked bool
}

// carried is the node of the import the value names, of the kind
func (r *taqResolver) carried(kind, v string, within func(*envoyx.Node) bool) *envoyx.Node {
	for _, n := range r.nodes {
		if n.ResourceType != kind || n.Resource == nil || n.Resource.GetID() == 0 {
			continue
		}
		if !n.Identifiers.Index[v] {
			continue
		}
		if within != nil && !within(n) {
			continue
		}
		return n
	}
	return nil
}

// resolve finds what one value names; checked is false for what cannot be
// told (a module handle with no namespace beside it)
func (r *taqResolver) resolve(p *taqPlace, v string, nsID uint64, nsNode *envoyx.Node) (out taqResolved, err error) {
	out.checked = true
	numeric := isID(v)
	nid := cast.ToUint64(v)

	if numeric && r.nodes == nil && p.kind != systemTypes.ConnectionResourceType {
		out.found, out.id = true, nid
		return
	}

	found := func(id uint64) {
		out.found, out.id, out.value = true, id, strconv.FormatUint(id, 10)
	}
	fromImport := func(within func(*envoyx.Node) bool) bool {
		if n := r.carried(p.kind, v, within); n != nil {
			found(n.Resource.GetID())
			out.node = n
			return true
		}
		return false
	}

	switch p.kind {
	case resourceref.KindComposeNamespace:
		if fromImport(nil) {
			return
		}
		var ns *composeTypes.Namespace
		if numeric {
			ns, err = store.LookupComposeNamespaceByID(r.ctx, r.s, nid)
		} else {
			ns, err = store.LookupComposeNamespaceBySlug(r.ctx, r.s, v)
		}
		if err == nil {
			found(ns.ID)
		}

	case resourceref.KindComposeModule:
		slug, h := splitModule(v)
		var nsIdents []string
		if slug != "" {
			nsIdents = append(nsIdents, slug)
			nsNode = r.carried(resourceref.KindComposeNamespace, slug, nil)
			nsID = 0
			if nsNode != nil {
				nsID = nsNode.Resource.GetID()
			} else if ns, nerr := store.LookupComposeNamespaceBySlug(r.ctx, r.s, slug); nerr == nil {
				nsID = ns.ID
			} else if nerr != store.ErrNotFound {
				return out, nerr
			}
		} else if p.ns != nil {
			nsIdents = append(nsIdents, p.ns.get())
		}
		if nsNode != nil {
			nsIdents = append(nsIdents, nsNode.Identifiers.Slice...)
		}
		within := func(n *envoyx.Node) bool {
			for _, i := range nsIdents {
				if n.Scope.Identifiers.Index[i] {
					return true
				}
			}
			return numeric
		}
		if n := r.carried(p.kind, h, within); n != nil {
			found(n.Resource.GetID())
			return
		}

		var m *composeTypes.Module
		switch {
		case numeric:
			m, err = store.LookupComposeModuleByID(r.ctx, r.s, nid)
		case nsID > 0:
			m, err = store.LookupComposeModuleByNamespaceIDHandle(r.ctx, r.s, nsID, h)
		case slug != "" || (p.ns != nil && p.idTyped):
			// the namespace it is read within is held by neither
			return
		default:
			out.checked = false
			return
		}
		if err == nil {
			found(m.ID)
		}

	case resourceref.KindRole:
		if fromImport(nil) {
			return
		}
		if numeric {
			var res *systemTypes.Role
			if res, err = store.LookupRoleByID(r.ctx, r.s, nid); err == nil {
				found(res.ID)
			}
			break
		}
		var rr systemTypes.RoleSet
		rr, _, err = store.SearchRoles(r.ctx, r.s, systemTypes.RoleFilter{Handle: v, Archived: filter.StateInclusive})
		for _, res := range rr {
			if res.ProjectID == 0 && strings.EqualFold(res.Handle, v) {
				found(res.ID)
				break
			}
		}

	case resourceref.KindTemplate:
		if fromImport(nil) {
			return
		}
		var res *systemTypes.Template
		if numeric {
			res, err = store.LookupTemplateByID(r.ctx, r.s, nid)
		} else {
			res, err = store.LookupTemplateByHandle(r.ctx, r.s, v)
		}
		if err == nil {
			found(res.ID)
		}

	case resourceref.KindAutomationWorkflow:
		if fromImport(nil) {
			return
		}
		var res *types.Workflow
		if numeric {
			res, err = store.LookupAutomationWorkflowByID(r.ctx, r.s, nid)
		} else {
			// a handle names a workflow of no project, as it does at run time
			res, err = store.LookupAutomationWorkflowByProjectIDHandle(r.ctx, r.s, 0, v)
		}
		if err == nil {
			found(res.ID)
		}

	case resourceref.KindAgent:
		var res *systemTypes.Agent
		if numeric {
			res, err = store.LookupAgentByID(r.ctx, r.s, nid)
		} else {
			res, err = store.LookupAgentByProjectIDHandle(r.ctx, r.s, 0, v)
		}
		if err == nil {
			found(res.ID)
		}

	case resourceref.KindConfiguredConnection:
		if numeric {
			var res *systemTypes.ConfiguredConnection
			if res, err = store.LookupConfiguredConnectionByID(r.ctx, r.s, nid); err == nil {
				found(res.ID)
			}
			break
		}
		var cc systemTypes.ConfiguredConnectionSet
		cc, _, err = store.SearchConfiguredConnections(r.ctx, r.s, systemTypes.ConfiguredConnectionFilter{})
		for _, res := range cc {
			if res.ProjectID == 0 && strings.EqualFold(res.Name, v) {
				found(res.ID)
				break
			}
		}

	case systemTypes.ConnectionResourceType:
		return r.resolveConnector(v)

	default:
		out.checked = false
		return
	}

	if err == store.ErrNotFound {
		err = nil
	}
	return
}

// resolveConnector finds the connector a connector step's function names,
// conn_<connector ID or handle>_<operation>, and writes it by ID
func (r *taqResolver) resolveConnector(v string) (out taqResolved, err error) {
	out.checked = true
	if cid, op, ok := splitConnectorStep(v); ok {
		if r.nodes == nil {
			out.found, out.id, out.value = true, cid, v
			return
		}
		if _, err = store.LookupConnectionByID(r.ctx, r.s, cid); err == nil {
			out.found, out.id, out.value = true, cid, strconv.FormatUint(cid, 10)+"_"+op
		}
		if err == store.ErrNotFound {
			err = nil
		}
		return
	}

	cc, _, err := store.SearchConnections(r.ctx, r.s, systemTypes.ConnectionFilter{})
	if err != nil {
		return
	}
	var best *systemTypes.Connection
	for _, c := range cc {
		if c.Handle == "" || !strings.HasPrefix(v, c.Handle+"_") {
			continue
		}
		if best == nil || len(c.Handle) > len(best.Handle) {
			best = c
		}
	}
	if best != nil {
		out.found, out.id = true, best.ID
		out.value = strconv.FormatUint(best.ID, 10) + "_" + strings.TrimPrefix(v, best.Handle+"_")
	}
	return
}

func (e StoreEncoder) setNgAutomationDefaults(res *types.NgAutomation) (err error) {
	if res.CreatedAt.IsZero() {
		res.CreatedAt = time.Now()
	}
	return
}

func (e StoreEncoder) validateNgAutomation(res *types.NgAutomation) (err error) {
	return validTAQ(res)
}

// matchupNgAutomationsCustom finds the stored TAQ each node stands for among
// the TAQs of no project
func (e StoreEncoder) matchupNgAutomationsCustom(ctx context.Context, s store.Storer, uu map[int]types.NgAutomation, scopes envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	for i, n := range nn {
		var ex *types.NgAutomation
		if ex, err = InstanceTAQ(ctx, s, n); err != nil {
			return
		}
		if ex != nil {
			uu[i] = *ex
		}
	}
	return
}

// resolveNgAutomationRefs points the handles a TAQ still holds where an ID is
// read, and the user it runs as, at this instance
func (e StoreEncoder) resolveNgAutomationRefs(ctx context.Context, p envoyx.EncodeParams, s store.Storer, n *envoyx.Node, tree envoyx.Traverser) (err error) {
	a, ok := n.Resource.(*types.NgAutomation)
	if !ok {
		return
	}

	r := &taqResolver{ctx: ctx, s: s}
	missing, err := r.apply(a)
	if err != nil {
		return
	}

	if ref, has := n.References["RunAs"]; has && len(ref.Identifiers.Slice) > 0 {
		u, m, err := runAsUser(ctx, s, n)
		if err != nil {
			return err
		}
		if u != nil {
			a.RunAs = u.ID
		}
		if m != nil {
			missing = append(missing, *m)
		}
	}

	return unresolvedErr(p, taqHolder(a), missing)
}
