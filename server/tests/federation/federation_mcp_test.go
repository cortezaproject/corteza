package federation

import (
	"context"
	"fmt"
	"testing"
	"time"

	ct "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/federation/service"
	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/id"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/store"
	sysAgentic "github.com/crusttech/human/server/system/agentic"
	"github.com/crusttech/human/server/tests/helpers"
)

// The federation MCP tools drive the federation services in-process: nodes,
// exposing a module, shared modules and mapping one onto a local module.
func TestFederationTools(t *testing.T) {
	h := newHelper(t)
	h.clearNodes()

	ctx := context.Background()
	h.noError(store.TruncateFederationExposedModules(ctx, service.DefaultStore))
	h.noError(store.TruncateFederationSharedModules(ctx, service.DefaultStore))
	h.noError(store.TruncateFederationModuleMappings(ctx, service.DefaultStore))

	helpers.AllowMe(h, types.ComponentRbacResource(), "node.create", "nodes.search", "pair")
	helpers.AllowMe(h, types.NodeRbacResource(0), "manage", "module.create")
	helpers.AllowMe(h, types.ExposedModuleRbacResource(0, 0), "manage")
	helpers.AllowMe(h, types.SharedModuleRbacResource(0, 0), "map")
	helpers.AllowMe(h, ct.ComponentRbacResource(), "grant")
	helpers.AllowMe(h, ct.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, ct.ModuleRbacResource(0, 0), "read", "update")

	h.ensureFederationRole()

	reg := hmcp.NewRegistry()
	sysAgentic.FederationHandler(reg)

	call := func(tool string, args map[string]any) map[string]any {
		t.Helper()
		out, err := reg.ExecuteTool(h.secCtx(), tool, args)
		h.noError(err)
		res, ok := out.(map[string]any)
		h.a.Truef(ok, "%s returned %T: %v", tool, out, out)
		return res
	}

	// Nodes: create, look up, update, delete and restore
	created := call("system_federation_node_create", map[string]any{"name": "Peer", "baseURL": "https://peer.example.tld/api/federation"})
	nodeID, _ := created["nodeID"].(string)
	h.a.NotEmpty(nodeID)
	h.a.Equal("pending", created["status"])

	h.a.Equal("Peer", call("system_federation_node_lookup", map[string]any{"nodeID": nodeID})["name"])
	list := call("system_federation_node_lookup", map[string]any{"status": "pending"})
	h.a.Len(list["nodes"], 1)

	updated := call("system_federation_node_update", map[string]any{"nodeID": nodeID, "baseURL": "http://peer.internal/api/federation"})
	h.a.Equal("http://peer.internal/api/federation", updated["baseURL"])
	h.a.Equal("Peer", updated["name"])

	_, err := reg.ExecuteTool(h.secCtx(), "system_federation_node_delete", map[string]any{"nodeID": nodeID})
	h.noError(err)
	h.a.Empty(call("system_federation_node_lookup", map[string]any{})["nodes"])
	h.a.Len(call("system_federation_node_lookup", map[string]any{"includeDeleted": true})["nodes"], 1)

	_, err = reg.ExecuteTool(h.secCtx(), "system_federation_node_undelete", map[string]any{"nodeID": nodeID})
	h.noError(err)
	h.a.Len(call("system_federation_node_lookup", map[string]any{})["nodes"], 1)

	uri := call("system_federation_node_pair_uri", map[string]any{"nodeID": nodeID})["pairingURI"]
	h.a.Contains(uri, "https://")

	// Exposing a module: only the named fields, and the grant the federation role needs
	ns := &ct.Namespace{ID: id.Next(), Slug: "fed_mcp_" + fmt.Sprint(id.Next()), Name: "Fed MCP", Enabled: true, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))
	mod := &ct.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: "contact", Name: "Contact", CreatedAt: time.Now()}
	h.noError(store.CreateComposeModule(ctx, service.DefaultStore, mod))
	h.noError(store.CreateComposeModuleField(ctx, service.DefaultStore,
		&ct.ModuleField{ID: id.Next(), ModuleID: mod.ID, NamespaceID: ns.ID, Name: "Name", Kind: "String", Place: 0, CreatedAt: time.Now()},
		&ct.ModuleField{ID: id.Next(), ModuleID: mod.ID, NamespaceID: ns.ID, Name: "Secret", Kind: "String", Place: 1, CreatedAt: time.Now()},
	))

	_, err = reg.ExecuteTool(h.secCtx(), "system_federation_exposed_module_create", map[string]any{
		"nodeID": nodeID, "namespace": ns.Slug, "module": "contact", "fields": `["Nope"]`,
	})
	h.a.ErrorContains(err, `has no field "Nope"`)

	exposed := call("system_federation_exposed_module_create", map[string]any{
		"nodeID": nodeID, "namespace": ns.Slug, "module": "contact", "fields": `["Name"]`,
	})
	emID, _ := exposed["exposedModuleID"].(string)
	h.a.NotEmpty(emID)
	h.a.Contains(exposed["note"], fmt.Sprintf("corteza::compose:module/%d/%d", ns.ID, mod.ID))

	stored, err := store.LookupFederationExposedModuleByID(ctx, service.DefaultStore, mustID(h, emID))
	h.noError(err)
	h.a.Len(stored.Fields, 1)
	h.a.Equal("Name", stored.Fields[0].Name)

	exposedList := call("system_federation_exposed_module_lookup", map[string]any{"nodeID": nodeID})
	h.a.Len(exposedList["exposedModules"], 1)

	upd := call("system_federation_exposed_module_update", map[string]any{"nodeID": nodeID, "exposedModuleID": emID, "fields": `["Name","Secret"]`})
	h.a.Len(upd["fields"], 2)

	_, err = reg.ExecuteTool(h.secCtx(), "system_federation_exposed_module_delete", map[string]any{"nodeID": nodeID, "exposedModuleID": emID})
	h.noError(err)
	stored, err = store.LookupFederationExposedModuleByID(ctx, service.DefaultStore, mustID(h, emID))
	h.noError(err)
	h.a.NotNil(stored.DeletedAt)

	// Shared modules and mapping one onto a local module
	sm := h.createSharedModule(mustID(h, nodeID))
	sm.Fields = types.ModuleFieldSet{{Kind: "String", Name: "Name"}, {Kind: "String", Name: "Other"}}
	h.noError(store.UpdateFederationSharedModule(ctx, service.DefaultStore, sm))
	smID := fmt.Sprint(sm.ID)

	shared := call("system_federation_shared_module_lookup", map[string]any{"nodeID": nodeID})
	h.a.Len(shared["sharedModules"], 1)
	h.a.Equal(smID, call("system_federation_shared_module_lookup", map[string]any{"nodeID": nodeID, "sharedModuleID": smID})["sharedModuleID"])

	unmapped := call("system_federation_module_mapping_lookup", map[string]any{"nodeID": nodeID})
	h.a.Len(unmapped["unmappedSharedModules"], 1)

	mapped := call("system_federation_module_mapping_create", map[string]any{
		"nodeID": nodeID, "sharedModuleID": smID, "namespace": fmt.Sprint(ns.ID), "module": "contact",
	})
	h.a.Len(mapped["fields"], 1, "only the field with a namesake is paired")

	lookup := call("system_federation_module_mapping_lookup", map[string]any{"nodeID": nodeID})
	h.a.Len(lookup["mappings"], 1)
	h.a.Empty(lookup["unmappedSharedModules"])

	remapped := call("system_federation_module_mapping_update", map[string]any{
		"nodeID": nodeID, "sharedModuleID": smID, "namespace": fmt.Sprint(ns.ID), "module": "contact",
		"fields": `[{"origin":"Other","destination":"Secret"}]`,
	})
	h.a.Len(remapped["fields"], 1)
	mm, err := store.LookupFederationModuleMappingByFederationModuleID(ctx, service.DefaultStore, sm.ID)
	h.noError(err)
	h.a.Equal("Secret", mm.FieldMapping[0].Destination.Name)
}

// Without manage permission on the node, the tools answer what the service does.
func TestFederationToolsRefuseWithoutPermission(t *testing.T) {
	h := newHelper(t)
	h.clearNodes()
	n := h.createNode()

	reg := hmcp.NewRegistry()
	sysAgentic.FederationHandler(reg)

	_, err := reg.ExecuteTool(h.secCtx(), "system_federation_node_lookup", map[string]any{"nodeID": fmt.Sprint(n.ID)})
	h.a.ErrorContains(err, "not allowed to manage this node")

	_, err = reg.ExecuteTool(h.secCtx(), "system_federation_shared_module_lookup", map[string]any{"nodeID": fmt.Sprint(n.ID)})
	h.a.ErrorContains(err, "not allowed to manage this module")
}

func mustID(h helper, s string) uint64 {
	var v uint64
	_, err := fmt.Sscan(s, &v)
	h.noError(err)
	return v
}
