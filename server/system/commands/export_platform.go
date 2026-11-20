package commands

import (
	"context"
	"fmt"
	"strconv"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	systemEnvoy "github.com/crusttech/human/server/system/envoy"
	"github.com/crusttech/human/server/system/envoy/platform"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

const (
	selectionRole        = "role"
	selectionApplication = "application"
	selectionTemplate    = "template"
	selectionReport      = "report"
)

// unscopedKind tells a kind chosen by its handle alone, not within a namespace
func unscopedKind(kind string) bool {
	switch kind {
	case selectionNamespace, selectionWorkflow, selectionRole, selectionApplication, selectionTemplate, selectionReport:
		return true
	}
	return false
}

// platformSystemNodes decodes the roles, applications, templates and reports
// outside a project. A built-in role stays behind: every instance has its
// own. Users never travel, so the owner and audit users are left out. A
// report's data sources and an application's page name the namespaces and
// modules they read, a template the header and footer it is laid out with;
// each becomes a reference that an export can follow.
func platformSystemNodes(ctx context.Context, s store.Storer) (nodes envoyx.NodeSet, holds []bundle.Item, err error) {
	x, err := platform.LoadIndex(ctx, s)
	if err != nil {
		return
	}

	for _, r := range x.Roles() {
		if service.BuiltinRole(r) {
			continue
		}
		var n *envoyx.Node
		if n, err = systemEnvoy.RoleToEnvoyNode(r); err != nil {
			return
		}
		nodes = append(nodes, n)
		holds = append(holds, bundle.Item{Kind: selectionRole, Handle: r.Handle, Name: r.Name})
	}

	for _, a := range x.Applications() {
		var n *envoyx.Node
		if n, err = systemEnvoy.ApplicationToEnvoyNode(a); err != nil {
			return
		}
		a.OwnerID = 0
		withoutUsers(n)
		applicationRefs(n, a)
		nodes = append(nodes, n)
		holds = append(holds, bundle.Item{Kind: selectionApplication, Handle: a.Name})
	}

	for _, t := range x.Templates() {
		var n *envoyx.Node
		if n, err = systemEnvoy.TemplateToEnvoyNode(t); err != nil {
			return
		}
		t.OwnerID = 0
		withoutUsers(n)
		templateRefs(n, t)
		nodes = append(nodes, n)
		holds = append(holds, bundle.Item{Kind: selectionTemplate, Handle: t.Handle, Name: t.Meta.Short})
	}

	for _, p := range x.Reports() {
		var n *envoyx.Node
		if n, err = systemEnvoy.ReportToEnvoyNode(p); err != nil {
			return
		}
		p.OwnedBy, p.CreatedBy, p.UpdatedBy, p.DeletedBy = 0, 0, 0, 0
		withoutUsers(n)
		if err = portableReportSources(ctx, s, n, p); err != nil {
			return nil, nil, fmt.Errorf("report %s: %w", p.Handle, err)
		}
		it := bundle.Item{Kind: selectionReport, Handle: p.Handle}
		if it.Handle == "" {
			it.Handle = strconv.FormatUint(p.ID, 10)
		}
		if p.Meta != nil {
			it.Name = p.Meta.Name
		}
		nodes = append(nodes, n)
		holds = append(holds, it)
	}
	return
}

// withoutUsers drops the references to users
func withoutUsers(n *envoyx.Node) {
	for k, ref := range n.References {
		if ref.ResourceType == systemTypes.UserResourceType {
			delete(n.References, k)
		}
	}
}

// namespaceScope is the scope of a resource in the namespace of the slug or ID
func namespaceScope(ns ...any) envoyx.Scope {
	return envoyx.Scope{ResourceType: composeTypes.NamespaceResourceType, Identifiers: envoyx.MakeIdentifiers(ns...)}
}

// applicationRefs names the namespace and the modules a custom application's
// page declares
func applicationRefs(n *envoyx.Node, a *systemTypes.Application) {
	meta := a.SourceMeta
	if meta == nil || (meta.Namespace == "" && meta.NamespaceID == 0) {
		return
	}

	var nsIdents []any
	if meta.Namespace != "" {
		nsIdents = append(nsIdents, meta.Namespace)
	}
	if meta.NamespaceID > 0 {
		nsIdents = append(nsIdents, meta.NamespaceID)
	}
	n.References["SourceMeta.NamespaceID"] = envoyx.Ref{
		ResourceType: composeTypes.NamespaceResourceType,
		Identifiers:  envoyx.MakeIdentifiers(nsIdents...),
	}
	for i, handle := range meta.Modules {
		ii := []any{handle}
		if id, _ := strconv.ParseUint(meta.ModuleIDs[handle], 10, 64); id > 0 {
			ii = append(ii, id)
		}
		n.References[fmt.Sprintf("SourceMeta.Modules.%d", i)] = envoyx.Ref{
			ResourceType: composeTypes.ModuleResourceType,
			Identifiers:  envoyx.MakeIdentifiers(ii...),
			Scope:        namespaceScope(nsIdents...),
		}
	}
}

// templateRefs names the header and footer a template is laid out with
func templateRefs(n *envoyx.Node, t *systemTypes.Template) {
	for key, id := range map[string]uint64{
		"Meta.HeaderTemplateID": t.Meta.HeaderTemplateID,
		"Meta.FooterTemplateID": t.Meta.FooterTemplateID,
	} {
		if id > 0 {
			n.References[key] = envoyx.Ref{ResourceType: systemTypes.TemplateResourceType, Identifiers: envoyx.MakeIdentifiers(id)}
		}
	}
}

// reportLoadSteps are the steps of a report that read a module
func reportLoadSteps(p *systemTypes.Report) (out []*systemTypes.ReportStepLoad) {
	var steps systemTypes.ReportStepSet
	for _, src := range p.Sources {
		if src != nil {
			steps = append(steps, src.Step)
		}
	}
	for _, b := range p.Blocks {
		if b != nil {
			steps = append(steps, b.Sources...)
		}
	}
	for _, st := range steps {
		if st != nil && st.Load != nil && st.Load.Definition != nil {
			out = append(out, st.Load)
		}
	}
	return
}

// portableReportSources names the namespace and module of each data source
// by slug and handle in place of their IDs, which another instance does not
// share, and makes each a reference of the report
func portableReportSources(ctx context.Context, s store.Storer, n *envoyx.Node, p *systemTypes.Report) error {
	for i, load := range reportLoadSteps(p) {
		def := load.Definition

		var (
			nsIdents, modIdents []any
			nsID                = cast.ToUint64(def["namespaceID"])
			modID               = cast.ToUint64(def["moduleID"])
		)
		if slug := cast.ToString(def["namespace"]); slug != "" {
			nsIdents = append(nsIdents, slug)
		}
		if handle := cast.ToString(def["module"]); handle != "" {
			modIdents = append(modIdents, handle)
		}

		if nsID > 0 {
			nsIdents = append(nsIdents, nsID)
			ns, err := store.LookupComposeNamespaceByID(ctx, s, nsID)
			if err != nil && err != store.ErrNotFound {
				return err
			}
			if ns != nil && ns.Slug != "" {
				nsIdents = append([]any{ns.Slug}, nsIdents...)
				def["namespace"] = ns.Slug
				delete(def, "namespaceID")
			}
		}
		if modID > 0 {
			modIdents = append(modIdents, modID)
			m, err := store.LookupComposeModuleByID(ctx, s, modID)
			if err != nil && err != store.ErrNotFound {
				return err
			}
			if m != nil && m.Handle != "" {
				modIdents = append([]any{m.Handle}, modIdents...)
				def["module"] = m.Handle
				delete(def, "moduleID")
			}
		}

		if len(nsIdents) > 0 {
			n.References[fmt.Sprintf("Sources.%d.NamespaceID", i)] = envoyx.Ref{
				ResourceType: composeTypes.NamespaceResourceType,
				Identifiers:  envoyx.MakeIdentifiers(nsIdents...),
			}
		}
		if len(modIdents) > 0 {
			n.References[fmt.Sprintf("Sources.%d.ModuleID", i)] = envoyx.Ref{
				ResourceType: composeTypes.ModuleResourceType,
				Identifiers:  envoyx.MakeIdentifiers(modIdents...),
				Scope:        namespaceScope(nsIdents...),
			}
		}
	}
	return nil
}
