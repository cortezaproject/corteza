package agentic

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	fedService "github.com/crusttech/human/server/federation/service"
	fedTypes "github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in federation_tools.go, in the same order.
type federationHandler struct {
	reg toolRegistrar
}

func FederationHandler(reg toolRegistrar) *federationHandler {
	h := &federationHandler{reg: reg}
	h.register()
	return h
}

type (
	fedNodeItem struct {
		src          toolkit.Resource
		NodeID       string     `json:"nodeID"`
		Name         string     `json:"name"`
		BaseURL      string     `json:"baseURL"`
		Status       string     `json:"status"`
		SharedNodeID string     `json:"sharedNodeID"`
		DeletedAt    *time.Time `json:"deletedAt"`
	}

	fedExposedItem struct {
		ExposedModuleID    string     `json:"exposedModuleID"`
		Name               string     `json:"name"`
		Handle             string     `json:"handle"`
		ComposeNamespaceID string     `json:"composeNamespaceID"`
		ComposeModuleID    string     `json:"composeModuleID"`
		Fields             []string   `json:"fields"`
		DeletedAt          *time.Time `json:"deletedAt"`
	}

	fedSharedItem struct {
		SharedModuleID string   `json:"sharedModuleID"`
		Name           string   `json:"name"`
		Handle         string   `json:"handle"`
		Fields         []string `json:"fields"`
	}

	fedFieldPair struct {
		Origin      string `json:"origin"`
		Destination string `json:"destination"`
	}
)

// federationAvailable reports whether the federation services exist; they are
// set only when FEDERATION_ENABLED is, and only after the registry is wired.
func federationAvailable() bool {
	return fedService.DefaultNode != nil &&
		fedService.DefaultExposedModule != nil &&
		fedService.DefaultSharedModule != nil &&
		fedService.DefaultModuleMapping != nil
}

// federationOff is the answer of every handler on a server without federation;
// the tools are not listed there, but an in-process call reaches them by name.
func federationOff() error {
	if federationAvailable() {
		return nil
	}
	return toolkit.WithCode(
		fmt.Errorf("federation is off on this server (FEDERATION_ENABLED is not set)"),
		toolkit.CodeFailed,
		"federation is turned on in the server's environment, which no tool can change",
	)
}

func (h *federationHandler) nodeLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := federationOff(); err != nil {
		return nil, err
	}

	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nodeID, err := toolkit.ID(args, "nodeID")
	if err != nil {
		return nil, err
	}
	if nodeID > 0 {
		n, err := fedService.DefaultNode.Read(ctx, nodeID)
		if err != nil {
			return nil, toolkit.Errf("federation node lookup", err)
		}
		return toolkit.JSONResult(n)
	}

	f := fedTypes.NodeFilter{Query: toolkit.Str(args, "query"), Status: toolkit.Str(args, "status")}
	if toolkit.Bool(args, "includeDeleted") {
		f.Deleted = filter.StateInclusive
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := fedService.DefaultNode.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("federation node list", err)
	}

	items := make([]fedNodeItem, 0, len(set))
	for _, n := range set {
		items = append(items, fedNodeItem{
			src:          n,
			NodeID:       strconv.FormatUint(n.ID, 10),
			Name:         n.Name,
			BaseURL:      n.BaseURL,
			Status:       n.Status,
			SharedNodeID: strconv.FormatUint(n.SharedNodeID, 10),
			DeletedAt:    n.DeletedAt,
		})
	}

	return toolkit.JSONResult(map[string]any{
		"nodes":          items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *federationHandler) nodeCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := federationOff(); err != nil {
		return nil, err
	}

	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}
	baseURL, err := toolkit.ReqStr(args, "baseURL")
	if err != nil {
		return nil, err
	}

	n, err := fedService.DefaultNode.Create(ctx, &fedTypes.Node{
		Name:    name,
		BaseURL: baseURL,
		Contact: toolkit.Str(args, "contact"),
	})
	if err != nil {
		return nil, toolkit.Errf("federation node creation", err)
	}

	return toolkit.JSONResultWith(n, withNote(nil,
		"the node is pending; system_federation_node_pair_uri makes the pairing link for the other server"))
}

func (h *federationHandler) nodeUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := federationOff(); err != nil {
		return nil, err
	}

	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nodeID, err := toolkit.ReqID(args, "nodeID")
	if err != nil {
		return nil, err
	}

	n, err := fedService.DefaultNode.Read(ctx, nodeID)
	if err != nil {
		return nil, toolkit.Errf("federation node lookup", err)
	}

	if v, ok := toolkit.OptStr(args, "name"); ok && v != "" {
		n.Name = v
	}
	if v, ok := toolkit.OptStr(args, "baseURL"); ok && v != "" {
		n.BaseURL = v
	}
	if v, ok := toolkit.OptStr(args, "contact"); ok {
		n.Contact = v
	}

	if n.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	res, err := fedService.DefaultNode.Update(ctx, n)
	if err != nil {
		return nil, toolkit.Errf("federation node update", err)
	}
	return toolkit.JSONResult(res)
}

func (h *federationHandler) nodeDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	nodeID, err := fedNodeArg(req)
	if err != nil {
		return nil, err
	}

	if err = fedService.DefaultNode.DeleteByID(ctx, nodeID); err != nil {
		return nil, toolkit.Errf("federation node deletion", err)
	}
	return toolkit.Done("federation node %d deleted", nodeID), nil
}

func (h *federationHandler) nodeUndelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	nodeID, err := fedNodeArg(req)
	if err != nil {
		return nil, err
	}

	if err = fedService.DefaultNode.UndeleteByID(ctx, nodeID); err != nil {
		return nil, toolkit.Errf("federation node undelete", err)
	}
	return toolkit.Done("federation node %d restored", nodeID), nil
}

func (h *federationHandler) nodePairURI(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	nodeID, err := fedNodeArg(req)
	if err != nil {
		return nil, err
	}

	uri, err := fedService.DefaultNode.RegenerateNodeURI(ctx, nodeID)
	if err != nil {
		return nil, toolkit.Errf("federation pairing link", err)
	}

	return toolkit.JSONResultWith(map[string]string{
		"nodeID":     strconv.FormatUint(nodeID, 10),
		"pairingURI": uri,
	}, withNote(nil, "the link pairs once, with whoever holds it; give it only to the other server's administrator, "+
		"who pairs with system_federation_node_pair. Making a new link invalidates this one"))
}

func (h *federationHandler) nodePair(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := federationOff(); err != nil {
		return nil, err
	}

	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	uri := strings.TrimSpace(toolkit.Str(args, "pairingURI"))
	nodeID, err := toolkit.ID(args, "nodeID")
	if err != nil {
		return nil, err
	}

	var n *fedTypes.Node
	switch {
	case uri != "" && nodeID > 0:
		return nil, toolkit.Requiredf("pass either pairingURI or nodeID, not both")
	case uri != "":
		if n, err = fedService.DefaultNode.CreateFromPairingURI(ctx, uri); err != nil {
			return nil, toolkit.Errf("federation node creation from the pairing link", err)
		}
	case nodeID > 0:
		if n, err = fedService.DefaultNode.Read(ctx, nodeID); err != nil {
			return nil, toolkit.Errf("federation node lookup", err)
		}
	default:
		return nil, toolkit.Requiredf("pairingURI is required: the link the other server made with system_federation_node_pair_uri (or nodeID, to send a node's pairing request again)")
	}

	name := strings.TrimSpace(toolkit.Str(args, "name"))
	baseURL := strings.TrimSpace(toolkit.Str(args, "baseURL"))
	if name != "" || baseURL != "" {
		if name != "" {
			n.Name = name
		}
		if baseURL != "" {
			n.BaseURL = baseURL
		}
		n.UpdatedAt = nil
		if n, err = fedService.DefaultNode.Update(ctx, n); err != nil {
			return nil, toolkit.Errf("federation node update", err)
		}
	}

	if err = fedService.DefaultNode.Pair(ctx, n.ID); err != nil {
		return nil, fmt.Errorf(
			"federation pairing request to %s failed: %w — node %d is registered and stays pending; "+
				"correct its address and call system_federation_node_pair again with nodeID %q and baseURL",
			n.BaseURL, err, n.ID, strconv.FormatUint(n.ID, 10))
	}

	if n, err = fedService.DefaultNode.Read(ctx, n.ID); err != nil {
		return nil, toolkit.Errf("federation node lookup", err)
	}

	return toolkit.JSONResultWith(n, withNote(nil,
		"the pairing request was sent; the other server's administrator confirms it with system_federation_node_confirm"))
}

func (h *federationHandler) nodeConfirm(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	nodeID, err := fedNodeArg(req)
	if err != nil {
		return nil, err
	}

	if err = fedService.DefaultNode.HandshakeConfirm(ctx, nodeID); err != nil {
		return nil, toolkit.Errf("federation pairing confirmation", err)
	}

	n, err := fedService.DefaultNode.Read(ctx, nodeID)
	if err != nil {
		return nil, toolkit.Errf("federation node lookup", err)
	}
	return toolkit.JSONResult(n)
}

func (h *federationHandler) exposedLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, nodeID, err := fedNodeArgs(req)
	if err != nil {
		return nil, err
	}

	emID, err := toolkit.ID(args, "exposedModuleID")
	if err != nil {
		return nil, err
	}
	if emID > 0 {
		em, err := fedService.DefaultExposedModule.FindByID(ctx, nodeID, emID)
		if err != nil {
			return nil, toolkit.Errf("exposed module lookup", err)
		}
		return toolkit.JSONResultWith(em, map[string]string{"exposedModuleID": strconv.FormatUint(em.ID, 10)})
	}

	f := fedTypes.ExposedModuleFilter{NodeID: nodeID}
	if f.ComposeModuleID, err = toolkit.ID(args, "composeModuleID"); err != nil {
		return nil, err
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := fedService.DefaultExposedModule.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("exposed module list", err)
	}

	items := make([]fedExposedItem, 0, len(set))
	for _, em := range set {
		items = append(items, fedExposedItem{
			ExposedModuleID:    strconv.FormatUint(em.ID, 10),
			Name:               em.Name,
			Handle:             em.Handle,
			ComposeNamespaceID: strconv.FormatUint(em.ComposeNamespaceID, 10),
			ComposeModuleID:    strconv.FormatUint(em.ComposeModuleID, 10),
			Fields:             fedFieldNames(em.Fields),
			DeletedAt:          em.DeletedAt,
		})
	}

	return toolkit.JSONResult(map[string]any{
		"exposedModules": items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *federationHandler) exposedCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, nodeID, err := fedNodeArgs(req)
	if err != nil {
		return nil, err
	}

	m, err := fedComposeModule(ctx, args)
	if err != nil {
		return nil, err
	}

	fields, err := fedExposedFields(args, m)
	if err != nil {
		return nil, err
	}

	em := &fedTypes.ExposedModule{
		NodeID:             nodeID,
		ComposeNamespaceID: m.NamespaceID,
		ComposeModuleID:    m.ID,
		Name:               m.Name,
		Handle:             m.Handle,
		Fields:             fields,
	}
	if v := strings.TrimSpace(toolkit.Str(args, "name")); v != "" {
		em.Name = v
	}
	if v := strings.TrimSpace(toolkit.Str(args, "handle")); v != "" {
		em.Handle = v
	}

	res, err := fedService.DefaultExposedModule.Create(ctx, em)
	if err != nil {
		return nil, toolkit.Errf("module exposure", err)
	}

	return toolkit.JSONResultWith(res, withNote(
		map[string]string{"exposedModuleID": strconv.FormatUint(res.ID, 10)},
		fmt.Sprintf("records reach the node only once the federation role may read them: system_permission_grant "+
			"to role \"federation\" with rules [{\"resource\":\"corteza::compose:module/%d/%d\",\"operation\":\"records.search\",\"access\":\"allow\"},"+
			"{\"resource\":\"corteza::compose:module-field/%d/%d/*\",\"operation\":\"record.value.read\",\"access\":\"allow\"}]",
			m.NamespaceID, m.ID, m.NamespaceID, m.ID),
	))
}

func (h *federationHandler) exposedUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, nodeID, err := fedNodeArgs(req)
	if err != nil {
		return nil, err
	}

	emID, err := toolkit.ReqID(args, "exposedModuleID")
	if err != nil {
		return nil, err
	}

	em, err := fedService.DefaultExposedModule.FindByID(ctx, nodeID, emID)
	if err != nil {
		return nil, toolkit.Errf("exposed module lookup", err)
	}

	if _, ok := toolkit.OptStr(args, "fields"); ok {
		m, err := cmpService.DefaultModule.FindByID(ctx, em.ComposeNamespaceID, em.ComposeModuleID)
		if err != nil {
			return nil, toolkit.Errf("exposed module's module lookup", err)
		}
		if em.Fields, err = fedExposedFields(args, m); err != nil {
			return nil, err
		}
	}
	if v := strings.TrimSpace(toolkit.Str(args, "name")); v != "" {
		em.Name = v
	}
	if v := strings.TrimSpace(toolkit.Str(args, "handle")); v != "" {
		em.Handle = v
	}

	if em.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	res, err := fedService.DefaultExposedModule.Update(ctx, em)
	if err != nil {
		return nil, toolkit.Errf("exposed module update", err)
	}
	return toolkit.JSONResultWith(res, map[string]string{"exposedModuleID": strconv.FormatUint(res.ID, 10)})
}

func (h *federationHandler) exposedDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, nodeID, err := fedNodeArgs(req)
	if err != nil {
		return nil, err
	}

	emID, err := toolkit.ReqID(args, "exposedModuleID")
	if err != nil {
		return nil, err
	}

	if err = fedService.DefaultExposedModule.DeleteByID(ctx, nodeID, emID); err != nil {
		return nil, toolkit.Errf("exposed module deletion", err)
	}
	return toolkit.Done("exposed module %d no longer exposed to node %d", emID, nodeID), nil
}

func (h *federationHandler) sharedLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, nodeID, err := fedNodeArgs(req)
	if err != nil {
		return nil, err
	}

	smID, err := toolkit.ID(args, "sharedModuleID")
	if err != nil {
		return nil, err
	}
	if smID > 0 {
		sm, err := fedService.DefaultSharedModule.FindByID(ctx, nodeID, smID)
		if err != nil {
			return nil, toolkit.Errf("shared module lookup", err)
		}
		return toolkit.JSONResultWith(sm, map[string]string{"sharedModuleID": strconv.FormatUint(sm.ID, 10)})
	}

	set, next, err := fedSharedPage(ctx, args, nodeID)
	if err != nil {
		return nil, err
	}

	items := make([]fedSharedItem, 0, len(set))
	for _, sm := range set {
		items = append(items, fedSharedItem{
			SharedModuleID: strconv.FormatUint(sm.ID, 10),
			Name:           sm.Name,
			Handle:         sm.Handle,
			Fields:         fedFieldNames(sm.Fields),
		})
	}

	return toolkit.JSONResult(map[string]any{
		"sharedModules":  items,
		"nextPageCursor": next,
	})
}

func (h *federationHandler) mappingLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, nodeID, err := fedNodeArgs(req)
	if err != nil {
		return nil, err
	}

	smID, err := toolkit.ID(args, "sharedModuleID")
	if err != nil {
		return nil, err
	}

	var (
		set  fedTypes.SharedModuleSet
		next *filter.PagingCursor
	)
	if smID > 0 {
		sm, err := fedService.DefaultSharedModule.FindByID(ctx, nodeID, smID)
		if err != nil {
			return nil, toolkit.Errf("shared module lookup", err)
		}
		set = fedTypes.SharedModuleSet{sm}
	} else if set, next, err = fedSharedPage(ctx, args, nodeID); err != nil {
		return nil, err
	}

	mappings := make([]*fedTypes.ModuleMapping, 0, len(set))
	unmapped := make([]fedSharedItem, 0)
	for _, sm := range set {
		mm, _, err := fedService.DefaultModuleMapping.Search(ctx, fedTypes.ModuleMappingFilter{FederationModuleID: sm.ID})
		if err != nil {
			return nil, toolkit.Errf("module mapping lookup", err)
		}
		if len(mm) == 0 {
			unmapped = append(unmapped, fedSharedItem{
				SharedModuleID: strconv.FormatUint(sm.ID, 10),
				Name:           sm.Name,
				Handle:         sm.Handle,
				Fields:         fedFieldNames(sm.Fields),
			})
			continue
		}
		for _, m := range mm {
			m.NodeID = nodeID
			mappings = append(mappings, m)
		}
	}

	return toolkit.JSONResult(map[string]any{
		"mappings":              mappings,
		"unmappedSharedModules": unmapped,
		"nextPageCursor":        next,
	})
}

func (h *federationHandler) mappingCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	mm, err := fedMappingArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	res, err := fedService.DefaultModuleMapping.Create(ctx, mm)
	if err != nil {
		return nil, toolkit.Errf("module mapping creation", err)
	}
	return toolkit.JSONResult(res)
}

func (h *federationHandler) mappingUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	mm, err := fedMappingArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	res, err := fedService.DefaultModuleMapping.Update(ctx, mm)
	if err != nil {
		return nil, toolkit.Errf("module mapping update", err)
	}
	return toolkit.JSONResult(res)
}

// fedNodeArg reads the required node of the single-node tools.
func fedNodeArg(req mcp.CallToolRequest) (uint64, error) {
	_, nodeID, err := fedNodeArgs(req)
	return nodeID, err
}

// fedNodeArgs unwraps the arguments and the required node every tool past the
// node lookup takes.
func fedNodeArgs(req mcp.CallToolRequest) (map[string]any, uint64, error) {
	if err := federationOff(); err != nil {
		return nil, 0, err
	}

	args, err := toolkit.Args(req)
	if err != nil {
		return nil, 0, err
	}

	nodeID, err := toolkit.ReqID(args, "nodeID")
	if err != nil {
		return nil, 0, err
	}
	return args, nodeID, nil
}

// fedSharedPage lists one page of the modules a node shares with this server.
func fedSharedPage(ctx context.Context, args map[string]any, nodeID uint64) (fedTypes.SharedModuleSet, *filter.PagingCursor, error) {
	f := fedTypes.SharedModuleFilter{NodeID: nodeID}

	var err error
	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := fedService.DefaultSharedModule.Search(ctx, f)
	if err != nil {
		return nil, nil, toolkit.Errf("shared module list", err)
	}
	return set, out.NextPage, nil
}

// fedComposeModule resolves the namespace and module arguments to a module
// with its fields.
func fedComposeModule(ctx context.Context, args map[string]any) (*cmpTypes.Module, error) {
	nsRef, err := toolkit.ReqRef(args, "namespace")
	if err != nil {
		return nil, err
	}
	modRef, err := toolkit.ReqRef(args, "module")
	if err != nil {
		return nil, err
	}

	ns, err := cmpService.DefaultNamespace.FindByAny(ctx, nsRef)
	if err != nil {
		return nil, toolkit.Errf("namespace lookup", err)
	}
	m, err := cmpService.DefaultModule.FindByAny(ctx, ns.ID, modRef)
	if err != nil {
		return nil, toolkit.Errf("module lookup", err)
	}
	return m, nil
}

// fedExposedFields picks the module fields named in 'fields', or all of them.
func fedExposedFields(args map[string]any, m *cmpTypes.Module) (fedTypes.ModuleFieldSet, error) {
	var names []string
	present, err := toolkit.JSONArg(args, "fields", "fields", &names)
	if err != nil {
		return nil, toolkit.WithCode(fmt.Errorf("fields must be a JSON array of field names, e.g. [\"Name\",\"Email\"]"), toolkit.CodeInvalidArgument, "")
	}

	out := fedTypes.ModuleFieldSet{}
	if !present {
		for _, f := range m.Fields {
			out = append(out, fedModuleField(f))
		}
		return out, nil
	}

	for _, name := range names {
		f := m.Fields.FindByName(name)
		if f == nil {
			return nil, toolkit.NotFoundf("module %q has no field %q; its fields are %s", m.Handle, name, strings.Join(fedComposeFieldNames(m), ", "))
		}
		out = append(out, fedModuleField(f))
	}

	if len(out) == 0 {
		return nil, toolkit.Requiredf("fields names no field; omit it to expose every field of the module")
	}
	return out, nil
}

// fedMappingArgs builds the mapping the create and update tools write: the
// shared module, the local module and the field pairs between them.
func fedMappingArgs(ctx context.Context, req mcp.CallToolRequest) (*fedTypes.ModuleMapping, error) {
	args, nodeID, err := fedNodeArgs(req)
	if err != nil {
		return nil, err
	}

	smID, err := toolkit.ReqID(args, "sharedModuleID")
	if err != nil {
		return nil, err
	}

	sm, err := fedService.DefaultSharedModule.FindByID(ctx, nodeID, smID)
	if err != nil {
		return nil, toolkit.Errf("shared module lookup", err)
	}

	m, err := fedComposeModule(ctx, args)
	if err != nil {
		return nil, err
	}

	var pairs []fedFieldPair
	present, err := toolkit.JSONArg(args, "fields", "fields", &pairs)
	if err != nil {
		return nil, toolkit.WithCode(fmt.Errorf("fields must be a JSON array of {\"origin\":\"<shared field>\",\"destination\":\"<local field>\"} objects"), toolkit.CodeInvalidArgument, "")
	}

	if !present {
		for _, f := range sm.Fields {
			if m.Fields.FindByName(f.Name) != nil {
				pairs = append(pairs, fedFieldPair{Origin: f.Name, Destination: f.Name})
			}
		}
		if len(pairs) == 0 {
			return nil, toolkit.Requiredf(
				"no field of shared module %q (%s) has a namesake in module %q (%s); pair them with 'fields'",
				sm.Handle, strings.Join(fedFieldNames(sm.Fields), ", "), m.Handle, strings.Join(fedComposeFieldNames(m), ", "))
		}
	}

	mapping := fedTypes.ModuleFieldMappingSet{}
	for _, p := range pairs {
		var origin *fedTypes.ModuleField
		for _, f := range sm.Fields {
			if f.Name == p.Origin {
				origin = f
			}
		}
		if origin == nil {
			return nil, toolkit.NotFoundf("shared module %q has no field %q; its fields are %s", sm.Handle, p.Origin, strings.Join(fedFieldNames(sm.Fields), ", "))
		}

		dest := m.Fields.FindByName(p.Destination)
		if dest == nil {
			return nil, toolkit.NotFoundf("module %q has no field %q; its fields are %s", m.Handle, p.Destination, strings.Join(fedComposeFieldNames(m), ", "))
		}

		mapping = append(mapping, &fedTypes.ModuleFieldMapping{Origin: *origin, Destination: *fedModuleField(dest)})
	}

	return &fedTypes.ModuleMapping{
		NodeID:             nodeID,
		FederationModuleID: sm.ID,
		ComposeModuleID:    m.ID,
		ComposeNamespaceID: m.NamespaceID,
		FieldMapping:       mapping,
	}, nil
}

func fedModuleField(f *cmpTypes.ModuleField) *fedTypes.ModuleField {
	return &fedTypes.ModuleField{Kind: f.Kind, Name: f.Name, Label: f.Label, IsMulti: f.Multi}
}

func fedFieldNames(ff fedTypes.ModuleFieldSet) []string {
	out := make([]string, 0, len(ff))
	for _, f := range ff {
		out = append(out, f.Name)
	}
	return out
}

func fedComposeFieldNames(m *cmpTypes.Module) []string {
	out := make([]string, 0, len(m.Fields))
	for _, f := range m.Fields {
		out = append(out, f.Name)
	}
	return out
}

func (i fedNodeItem) ItemSource() toolkit.Resource { return i.src }
