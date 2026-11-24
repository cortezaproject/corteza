package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	systemEnvoy "github.com/crusttech/human/server/system/envoy"
	"github.com/crusttech/human/server/system/envoy/platform"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

const (
	selectionRole        = "role"
	selectionApplication = "application"
	selectionTemplate    = "template"
	selectionTAQ         = "taq"
)

// unscopedKind tells a kind chosen by its handle alone, not within a namespace
func unscopedKind(kind string) bool {
	switch kind {
	case selectionNamespace, selectionWorkflow, selectionRole, selectionApplication, selectionTemplate, selectionTAQ:
		return true
	}
	return false
}

// platformSystemNodes decodes the roles, applications and templates outside a
// project. A built-in role stays behind: every instance has its own. Users
// never travel, so the owner and audit users are left out. An application's
// page names the namespace and modules it reads, a template the header and
// footer it is laid out with; each becomes a reference that an export can
// follow.
func platformSystemNodes(ctx context.Context, s store.Storer) (nodes envoyx.NodeSet, holds []bundle.Item, err error) {
	x, err := platform.LoadIndex(ctx, s)
	if err != nil {
		return
	}

	for _, r := range x.Roles() {
		if service.BuiltinRole(r) || unnamedRole(r) {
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

// unnamedRole is a role with neither a handle nor a name: nothing finds it on
// another instance, so it is not exported
func unnamedRole(r *systemTypes.Role) bool {
	return r.Handle == "" && strings.TrimSpace(r.Name) == ""
}
