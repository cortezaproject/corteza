package commands

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/envoy/platform"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

type (
	// platformImport puts each role, application, template and report an
	// import carries under its match among the ones of no project, or under a
	// new ID. A built-in role is not imported: the instance keeps its own.
	platformImport struct {
		index   *platform.Index
		entries []*platformEntry
		// builtin are the plan's lines for the built-in roles left out
		builtin []ImportItem
	}

	platformEntry struct {
		node *envoyx.Node
		// res is the resource as the import carries it, before matching
		res   any
		oldID uint64
		match rbac.Resource
	}
)

// planPlatformImport matches the import's roles, applications, templates and
// reports, and leaves out the built-in roles it carries, whether by handle or
// by matching one
func planPlatformImport(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) (pi *platformImport, out envoyx.NodeSet, err error) {
	pi = &platformImport{}
	if pi.index, err = platform.LoadIndex(ctx, s); err != nil {
		return
	}

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil || !platform.Kinds[n.ResourceType] {
			out = append(out, n)
			continue
		}

		e := &platformEntry{node: n, match: pi.index.Match(n)}
		switch r := n.Resource.(type) {
		case *systemTypes.Role:
			m, _ := e.match.(*systemTypes.Role)
			if service.BuiltinRole(r) || (m != nil && service.BuiltinRole(m)) {
				pi.builtin = append(pi.builtin, ImportItem{Kind: selectionRole, Handle: r.Handle, Name: r.Name, Action: ImportActionSkip, Reason: "built in; this instance keeps its own"})
				continue
			}
			e.res, e.oldID = r.Clone(), r.ID
		case *systemTypes.Application:
			e.res, e.oldID = r.Clone(), r.ID
		case *systemTypes.Template:
			e.res, e.oldID = r.Clone(), r.ID
		case *systemTypes.Report:
			e.res, e.oldID = r.Clone(), r.ID
		default:
			out = append(out, n)
			continue
		}
		pi.entries = append(pi.entries, e)
		out = append(out, n)
	}
	return
}

// settle runs between Prepare and Encode: it gives each resource the ID of
// its match, or a new one, keeps what the instance owns of a matched one, and
// points what an application, template or report names at this instance's
// namespaces, modules and templates. A reference neither the import nor the
// instance holds refuses the import unless allowUnresolved.
func (pi *platformImport) settle(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, allowUnresolved bool) (err error) {
	var (
		now    = time.Now()
		userID = auth.GetIdentityFromContext(ctx).Identity()

		// a template's ID in the import, and the one it has here
		templateIDs = make(map[uint64]uint64)
	)

	for _, e := range pi.entries {
		if e.match != nil {
			switch e.node.Config.MergeAlg {
			case envoyx.OnConflictPanic:
				return fmt.Errorf("%s %v already exists", shortKind(e.node.ResourceType), e.node.Identifiers.Slice)
			case envoyx.OnConflictSkip:
				keepStored(e.node, e.match)
				if t, ok := e.match.(*systemTypes.Template); ok {
					templateIDs[e.oldID] = t.ID
				}
				continue
			}
		}

		switch res := e.res.(type) {
		case *systemTypes.Role:
			r := res.Clone()
			if m, ok := e.match.(*systemTypes.Role); ok {
				r.ID, r.TenantID, r.CreatedAt = m.ID, m.TenantID, m.CreatedAt
				if strings.EqualFold(r.Handle, m.Handle) {
					r.Handle = m.Handle
				}
				r.UpdatedAt = &now
			} else {
				r.ID, r.TenantID, r.CreatedAt, r.UpdatedAt = id.Next(), 0, now, nil
			}
			r.ProjectID, r.DeletedAt = 0, nil
			e.node.Resource = r

		case *systemTypes.Application:
			a := res.Clone()
			if m, ok := e.match.(*systemTypes.Application); ok {
				a.ID, a.TenantID, a.CreatedAt = m.ID, m.TenantID, m.CreatedAt
				if a.OwnerID == 0 {
					a.OwnerID = m.OwnerID
				}
				// what a page is shared with stays as this instance set it
				a.Public, a.PublicKey = m.Public, m.PublicKey
				a.UpdatedAt = &now
			} else {
				a.ID, a.TenantID, a.CreatedAt, a.UpdatedAt = id.Next(), 0, now, nil
				a.Public, a.PublicKey = nil, ""
				if a.OwnerID == 0 {
					a.OwnerID = userID
				}
			}
			if err = keepAttachments(ctx, s, a, e.match); err != nil {
				return
			}
			if a.Unify != nil && e.oldID > 0 && strings.Trim(a.Unify.Url, "/") == service.CustomApplicationPath(e.oldID) {
				a.Unify.Url = service.CustomApplicationPath(a.ID)
			}
			a.ProjectID, a.DeletedAt = 0, nil
			e.node.Resource = a

		case *systemTypes.Template:
			t := res.Clone()
			if m, ok := e.match.(*systemTypes.Template); ok {
				t.ID, t.TenantID, t.CreatedAt, t.LastUsedAt = m.ID, m.TenantID, m.CreatedAt, m.LastUsedAt
				if t.OwnerID == 0 {
					t.OwnerID = m.OwnerID
				}
				t.UpdatedAt = &now
			} else {
				t.ID, t.TenantID, t.CreatedAt, t.UpdatedAt, t.LastUsedAt = id.Next(), 0, now, nil, nil
				if t.OwnerID == 0 {
					t.OwnerID = userID
				}
			}
			t.ProjectID, t.DeletedAt = 0, nil
			templateIDs[e.oldID] = t.ID
			e.node.Resource = t

		case *systemTypes.Report:
			p := res.Clone()
			if m, ok := e.match.(*systemTypes.Report); ok {
				p.ID, p.TenantID, p.CreatedAt, p.CreatedBy = m.ID, m.TenantID, m.CreatedAt, m.CreatedBy
				if p.OwnedBy == 0 {
					p.OwnedBy = m.OwnedBy
				}
				p.UpdatedAt, p.UpdatedBy = &now, userID
			} else {
				p.ID, p.TenantID, p.CreatedAt, p.CreatedBy = id.Next(), 0, now, userID
				p.UpdatedAt, p.UpdatedBy = nil, 0
				if p.OwnedBy == 0 {
					p.OwnedBy = userID
				}
			}
			p.ProjectID, p.DeletedAt, p.DeletedBy = 0, nil, 0
			e.node.Resource = p
		}

		// what refers to it by the ID it has here finds it in the import
		e.node.Identifiers = e.node.Identifiers.Add(e.node.Resource.GetID())
	}

	refs := platformRefs{ctx: ctx, s: s, nodes: nodes}
	var taken []string
	for _, e := range pi.entries {
		if e.match != nil && e.node.Config.MergeAlg == envoyx.OnConflictSkip {
			continue
		}
		if e.match == nil {
			// a template's and a report's handle is the instance's, a
			// project's included
			if t, err := handleOfProject(ctx, s, e.node.Resource); err != nil {
				return err
			} else if t != "" {
				taken = append(taken, t)
			}
		}
		switch res := e.node.Resource.(type) {
		case *systemTypes.Template:
			label := "template " + res.Handle
			for _, ref := range []*uint64{&res.Meta.HeaderTemplateID, &res.Meta.FooterTemplateID} {
				if *ref == 0 {
					continue
				}
				if to, ok := templateIDs[*ref]; ok {
					*ref = to
				} else if pi.index.Template(*ref) == nil {
					refs.missing = append(refs.missing, fmt.Sprintf("%s: template %d", label, *ref))
				}
			}

		case *systemTypes.Application:
			if err = refs.application(res); err != nil {
				return
			}

		case *systemTypes.Report:
			if err = refs.report(res); err != nil {
				return
			}
		}
	}

	if len(taken) > 0 {
		sort.Strings(taken)
		return &importRefusal{fmt.Sprintf("handles a project's resources hold here, which only its package changes:\n  %s", strings.Join(taken, "\n  "))}
	}
	if len(refs.missing) > 0 && !allowUnresolved {
		sort.Strings(refs.missing)
		return &importRefusal{fmt.Sprintf("references not found in the import or on this instance"+UnresolvedHint+":\n  %s", strings.Join(refs.missing, "\n  "))}
	}
	return nil
}

// handleOfProject names a new template or report whose handle a project's
// one holds here; "" when the handle is free
func handleOfProject(ctx context.Context, s store.Storer, res any) (string, error) {
	var err error
	switch r := res.(type) {
	case *systemTypes.Template:
		if r.Handle == "" {
			return "", nil
		}
		if _, err = store.LookupTemplateByHandle(ctx, s, r.Handle); err == nil {
			return "template " + r.Handle, nil
		}
	case *systemTypes.Report:
		if r.Handle == "" {
			return "", nil
		}
		if _, err = store.LookupReportByHandle(ctx, s, r.Handle); err == nil {
			return "report " + r.Handle, nil
		}
	default:
		return "", nil
	}
	if err == store.ErrNotFound {
		return "", nil
	}
	return "", err
}

// keepStored puts a copy of the stored resource in the node, for an import
// that keeps it as it is
func keepStored(n *envoyx.Node, r rbac.Resource) {
	switch m := r.(type) {
	case *systemTypes.Role:
		n.Resource = m.Clone()
	case *systemTypes.Application:
		n.Resource = m.Clone()
	case *systemTypes.Template:
		n.Resource = m.Clone()
	case *systemTypes.Report:
		n.Resource = m.Clone()
	}
}

// keepAttachments drops an application's icon and logo the instance does not
// hold, keeping the matched application's own in their place
func keepAttachments(ctx context.Context, s store.Storer, a *systemTypes.Application, match rbac.Resource) error {
	if a.Unify == nil {
		return nil
	}
	m, _ := match.(*systemTypes.Application)
	for _, f := range []struct {
		id   *uint64
		kept func(*systemTypes.ApplicationUnify) uint64
	}{
		{&a.Unify.IconID, func(u *systemTypes.ApplicationUnify) uint64 { return u.IconID }},
		{&a.Unify.LogoID, func(u *systemTypes.ApplicationUnify) uint64 { return u.LogoID }},
	} {
		if *f.id == 0 {
			continue
		}
		_, err := store.LookupAttachmentByID(ctx, s, *f.id)
		if err == nil {
			continue
		} else if err != store.ErrNotFound {
			return err
		}
		*f.id = 0
		if m != nil && m.Unify != nil {
			*f.id = f.kept(m.Unify)
		}
	}
	return nil
}

// platformRefs finds the namespaces and modules an application or report
// names, in the import first and then on this instance
type platformRefs struct {
	ctx     context.Context
	s       store.Storer
	nodes   envoyx.NodeSet
	missing []string
}

// namespace is the ID the namespace of the slug has, in the import or here
func (r *platformRefs) namespace(slug string) (*envoyx.Node, uint64, error) {
	for _, n := range r.nodes {
		if ns, ok := n.Resource.(*composeTypes.Namespace); ok && !n.Placeholder && strings.EqualFold(ns.Slug, slug) {
			return n, ns.ID, nil
		}
	}
	ns, err := store.LookupComposeNamespaceBySlug(r.ctx, r.s, slug)
	if err == store.ErrNotFound || (err == nil && ns.DeletedAt != nil) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	return nil, ns.ID, nil
}

// module is the ID the module of the handle has in the namespace
func (r *platformRefs) module(nsNode *envoyx.Node, nsID uint64, handle string) (uint64, error) {
	if nsNode != nil {
		for _, n := range r.nodes {
			m, ok := n.Resource.(*composeTypes.Module)
			if !ok || n.Placeholder || !strings.EqualFold(m.Handle, handle) {
				continue
			}
			if n.Scope.Identifiers.HasIntersection(nsNode.Identifiers) {
				return m.ID, nil
			}
		}
	}
	m, err := store.LookupComposeModuleByNamespaceIDHandle(r.ctx, r.s, nsID, handle)
	if err == store.ErrNotFound || (err == nil && m.DeletedAt != nil) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return m.ID, nil
}

// application points a custom application's page at the namespace and the
// modules it declares, as they are here
func (r *platformRefs) application(a *systemTypes.Application) error {
	meta := a.SourceMeta
	if meta == nil || meta.Namespace == "" {
		return nil
	}
	label := "application " + strconv.Quote(a.Name)

	nsNode, nsID, err := r.namespace(meta.Namespace)
	if err != nil {
		return err
	}
	if nsID == 0 {
		r.missing = append(r.missing, fmt.Sprintf("%s: namespace %s", label, meta.Namespace))
		return nil
	}

	ids := make(map[string]string, len(meta.Modules))
	for _, handle := range meta.Modules {
		mID, err := r.module(nsNode, nsID, handle)
		if err != nil {
			return err
		}
		if mID == 0 {
			r.missing = append(r.missing, fmt.Sprintf("%s: module %s/%s", label, meta.Namespace, handle))
			return nil
		}
		ids[handle] = strconv.FormatUint(mID, 10)
	}
	meta.NamespaceID, meta.ModuleIDs = nsID, ids
	return nil
}

// report points each data source named by slug and handle at the namespace
// and module as they are here, by ID
func (r *platformRefs) report(p *systemTypes.Report) error {
	label := "report " + p.Handle
	for _, load := range reportLoadSteps(p) {
		def := load.Definition
		slug := cast.ToString(def["namespace"])
		if slug == "" || def["namespaceID"] != nil {
			continue
		}
		nsNode, nsID, err := r.namespace(slug)
		if err != nil {
			return err
		}
		if nsID == 0 {
			r.missing = append(r.missing, fmt.Sprintf("%s: namespace %s", label, slug))
			continue
		}

		handle := cast.ToString(def["module"])
		var mID uint64
		if handle != "" && def["moduleID"] == nil {
			if mID, err = r.module(nsNode, nsID, handle); err != nil {
				return err
			}
			if mID == 0 {
				r.missing = append(r.missing, fmt.Sprintf("%s: module %s/%s", label, slug, handle))
				continue
			}
		}

		def["namespaceID"] = strconv.FormatUint(nsID, 10)
		delete(def, "namespace")
		if mID > 0 {
			def["moduleID"] = strconv.FormatUint(mID, 10)
			delete(def, "module")
		}
	}
	return nil
}
