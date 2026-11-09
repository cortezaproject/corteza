package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Federation shares records between two @Human servers: nodes are the servers
// this one pairs with, exposed modules are what this server sends a node,
// shared modules are what a node sends this server, and module mappings say
// which local module a shared module's records land in.
//
// The federation services exist only when FEDERATION_ENABLED is set and are
// initialised after the registry is wired, so every tool here is listed only
// while they exist and every handler reads them at call time.
//
// This file holds declarations only. Implementations are in
// federation_handler.go, in the same order.

const fedNodeIDDoc = "Federation node ID as a string, to prevent precision loss. system_federation_node_lookup lists the nodes."

func (h *federationHandler) register() {
	available := hmcp.Available(federationAvailable)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_lookup",
			mcp.WithDescription(
				"Look up a federation node by ID, or list the nodes. A node is this server's record of one "+
					"other @Human server it federates with — shares records with in one direction or both. "+
					"Provide 'nodeID' to fetch one, which returns it whole; omit it to list, which returns a "+
					"compact form (nodeID, name, baseURL, status, sharedNodeID, deletedAt). "+
					"'status' is where pairing stands: \"pending\" (created, waiting for the other server to "+
					"pair), \"pair_requested\" (the other server asked to pair; confirm it with "+
					"system_federation_node_confirm), \"paired\" (both sides agreed and sync runs) or "+
					"\"failed\". Only a paired node syncs. "+
					"Only nodes you may manage are returned. Soft-deleted nodes are hidden unless you set "+
					"'includeDeleted'. "+
					"Exists only while FEDERATION_ENABLED is set on this server.",
			),
			mcp.WithString("nodeID", mcp.Description("Node ID as a string, to prevent precision loss. Omit to list instead.")),
			mcp.WithString("query", mcp.Description("List only nodes whose name contains this text. Ignored when 'nodeID' is given.")),
			mcp.WithString("status", mcp.Enum("pending", "pair_requested", "paired", "failed"), mcp.Description("List only nodes in this pairing state. Ignored when 'nodeID' is given.")),
			mcp.WithBoolean("includeDeleted", mcp.Description("Include soft-deleted nodes, which are hidden by default. This is how you find one to restore with system_federation_node_undelete.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup federation node",
		h.nodeLookup,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_create",
			mcp.WithDescription(
				"Create a federation node: this server's record of another @Human server it is going to "+
					"pair with. This is the first step of pairing, on the server that starts it. The node is "+
					"created \"pending\"; next, system_federation_node_pair_uri on it makes the pairing link "+
					"the other server's administrator pairs with. "+
					"The server that receives a pairing link does not create its node with this tool — "+
					"system_federation_node_pair creates it from the link. "+
					"'baseURL' is the other server's federation address, its API base followed by "+
					"/federation, e.g. https://crm.example.com/api/federation. "+
					"This server's own address and name, the ones the pairing link carries, are not set here: "+
					"they come from FEDERATION_HOST and FEDERATION_LABEL in this server's environment.",
			),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the other server, shown in listings and in the module editor's Federation Settings.")),
			mcp.WithString("baseURL", mcp.Required(), mcp.Description("The other server's federation address: its API base URL followed by /federation, e.g. https://crm.example.com/api/federation.")),
			mcp.WithString("contact", mcp.Description("Email of the other server's administrator, for whoever needs to reach them about this pairing.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create federation node",
		h.nodeCreate,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_update",
			mcp.WithDescription(
				"Update a federation node's name, base URL or contact. Omit a field to leave it unchanged. "+
					"The usual reason to call this is the base URL: a pairing link always says https, so "+
					"when the other server is reached at a different address the node made from the link "+
					"needs its 'baseURL' corrected before it can pair or sync. "+
					"Pairing state and tokens are not changed here; pairing goes through "+
					"system_federation_node_pair_uri, system_federation_node_pair and "+
					"system_federation_node_confirm.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("name", mcp.Description("New name of the other server.")),
			mcp.WithString("baseURL", mcp.Description("New federation address of the other server: its API base URL followed by /federation.")),
			mcp.WithString("contact", mcp.Description("New contact email. Empty clears it.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update federation node",
		h.nodeUpdate,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_delete",
			mcp.WithDescription(
				"Delete a federation node. Sync with that server stops: nothing more is sent to it and "+
					"nothing more is received from it. Records already received stay where they landed. "+
					"The delete is soft: the node is listed again with includeDeleted on "+
					"system_federation_node_lookup and restored by system_federation_node_undelete.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete federation node",
		h.nodeDelete,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_undelete",
			mcp.WithDescription(
				"Restore a soft-deleted federation node, with its pairing intact: a node that was paired "+
					"before it was deleted syncs again without being paired again. "+
					"Find it first with system_federation_node_lookup and includeDeleted set; a deleted "+
					"node is hidden from a plain listing.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Undelete federation node",
		h.nodeUndelete,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_pair_uri",
			mcp.WithDescription(
				"Make the pairing link for a node, on the server that created it. The link carries this "+
					"server's address and name and a one-time pairing token; the other server's "+
					"administrator hands it to system_federation_node_pair (or pastes it into Pair Node in "+
					"the admin UI) to pair with this server. "+
					"THE LINK IS A CREDENTIAL: whoever holds it can pair with this node, so pass it only to "+
					"the administrator of the server the node is for. It works once, and calling this again "+
					"makes a new one and invalidates the previous. "+
					"The link always says https and uses FEDERATION_HOST for the address; when the servers "+
					"reach each other differently, the other side corrects the base URL with the 'baseURL' "+
					"argument of system_federation_node_pair.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc+" The node is the one made for the other server with system_federation_node_create.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Make federation pairing link",
		h.nodePairURI,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_pair",
			mcp.WithDescription(
				"Pair with another server from the pairing link its administrator made with "+
					"system_federation_node_pair_uri. This creates this server's node for the other server "+
					"from the link and sends the other server the pairing request; the other server's node "+
					"then shows \"pair_requested\" and its administrator finishes with "+
					"system_federation_node_confirm. Both nodes become \"paired\" only then. "+
					"The link always says https. When the other server is reached at a different address, "+
					"pass the right one as 'baseURL' and it is set on the node before the request is sent. "+
					"To try again after a failed request — the node exists, still \"pending\" — pass that "+
					"node's 'nodeID' instead of the link, together with a corrected 'baseURL' if that was "+
					"the problem.",
			),
			mcp.WithString("pairingURI", mcp.Description("The pairing link the other server made. Required unless 'nodeID' is given.")),
			mcp.WithString("nodeID", mcp.Description("A node already made from a pairing link, to send its pairing request again. Use instead of 'pairingURI'.")),
			mcp.WithString("baseURL", mcp.Description("The other server's federation address, when it differs from the one in the link: its API base URL followed by /federation.")),
			mcp.WithString("name", mcp.Description("Name for the node, when the one the other server introduces itself by is not the one wanted here.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Pair with federation node",
		h.nodePair,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_node_confirm",
			mcp.WithDescription(
				"Confirm a pairing request, on the server that made the pairing link. Once the other "+
					"server has called system_federation_node_pair, this server's node for it is "+
					"\"pair_requested\"; confirming makes both nodes \"paired\", and sync between the two "+
					"servers starts. The pairing link stops working. "+
					"Confirm only a request you expect: a paired server receives whatever this server "+
					"exposes to it.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc+" Its status should be \"pair_requested\".")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Confirm federation pairing",
		h.nodeConfirm,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_exposed_module_lookup",
			mcp.WithDescription(
				"Look up what this server exposes to a node: the modules whose records the node receives, "+
					"and which of their fields. Provide 'exposedModuleID' to fetch one with its fields; omit "+
					"it to list, which returns a compact form (exposedModuleID, name, handle, "+
					"composeNamespaceID, composeModuleID, field names, deletedAt). "+
					"An exposed module is not the module itself: it is the module's federation settings for "+
					"one node. The modules a node exposes to this server are "+
					"system_federation_shared_module_lookup.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("exposedModuleID", mcp.Description("Exposed module ID as a string, to prevent precision loss. Omit to list instead.")),
			mcp.WithString("composeModuleID", mcp.Description("List only the exposures of this module (module ID as a string). Ignored when 'exposedModuleID' is given.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup exposed module",
		h.exposedLookup,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_exposed_module_create",
			mcp.WithDescription(
				"Expose a module to a paired node: from now on the node receives the module's records, "+
					"with only the fields named here. A field not exposed is removed from every record before "+
					"it is sent. Resolve the namespace and module with compose_namespace_lookup and "+
					"compose_module_lookup, and the node with system_federation_node_lookup. "+
					"EXPOSING IS NOT ENOUGH FOR RECORDS TO ARRIVE. The node reads the records as this "+
					"server's federation role, and nothing grants that role access to them: give it "+
					"'records.search' on the module (corteza::compose:module/<namespaceID>/<moduleID>) and "+
					"'record.value.read' on the exposed fields (corteza::compose:module-field/<namespaceID>/"+
					"<moduleID>/*) with system_permission_grant. Without the first no records are sent; "+
					"without the second they arrive with those fields empty, and nothing reports an error. "+
					"The receiving server sees the module after its next structure sync and maps it there "+
					"with system_federation_module_mapping_create.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc+" The node should be \"paired\".")),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace of the module: ID as a string (to prevent precision loss), slug or handle.")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module to expose: ID as a string (to prevent precision loss), handle or name.")),
			mcp.WithString("fields", mcp.Description("JSON array of the names of the fields to expose, e.g. [\"Name\",\"Email\"]. Omit to expose every field of the module.")),
			mcp.WithString("name", mcp.Description("Name the node sees the module by. Defaults to the module's name.")),
			mcp.WithString("handle", mcp.Description("Handle the node sees the module by. Defaults to the module's handle.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Expose module",
		h.exposedCreate,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_exposed_module_update",
			mcp.WithDescription(
				"Change which fields of a module are exposed to a node, or the name and handle the node "+
					"sees it by. Omit an argument to leave it unchanged; 'fields' replaces the exposed set "+
					"whole. "+
					"Changing the fields of a module the node has already mapped stops its records syncing "+
					"there: the receiving server's mapping was made for the old fields, and it resumes only "+
					"once the fields match again or the mapping is redone with "+
					"system_federation_module_mapping_update. A newly exposed field also needs "+
					"'record.value.read' for the federation role, or it arrives empty.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("exposedModuleID", mcp.Required(), mcp.Description("Exposed module ID as a string, to prevent precision loss. system_federation_exposed_module_lookup lists them.")),
			mcp.WithString("fields", mcp.Description("JSON array of the names of the fields to expose, replacing the current set, e.g. [\"Name\",\"Email\"].")),
			mcp.WithString("name", mcp.Description("New name the node sees the module by.")),
			mcp.WithString("handle", mcp.Description("New handle the node sees the module by.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update exposed module",
		h.exposedUpdate,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_exposed_module_delete",
			mcp.WithDescription(
				"Stop exposing a module to a node. The node receives no more of its records; records it "+
					"has already received stay on that server. The module itself and its records here are "+
					"untouched. "+
					"There is no undelete: to share the module with the node again, expose it again with "+
					"system_federation_exposed_module_create, after which the receiving server maps it anew.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("exposedModuleID", mcp.Required(), mcp.Description("Exposed module ID as a string, to prevent precision loss. system_federation_exposed_module_lookup lists them.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete exposed module",
		h.exposedDelete,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_shared_module_lookup",
			mcp.WithDescription(
				"Look up the modules a paired node shares with this server — the ones it exposes to us — "+
					"so one can be mapped onto a local module with system_federation_module_mapping_create. "+
					"Provide 'sharedModuleID' to fetch one with its fields; omit it to list, which returns a "+
					"compact form (sharedModuleID, name, handle, field names). "+
					"A shared module appears only after a structure sync with the node, which runs every "+
					"FEDERATION_SYNC_STRUCTURE_MONITOR_INTERVAL (two minutes by default) once the node is "+
					"paired, so an empty list right after the other server exposed a module usually means "+
					"waiting. What this server exposes to a node is system_federation_exposed_module_lookup.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("sharedModuleID", mcp.Description("Shared module ID as a string, to prevent precision loss. Omit to list instead.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup shared module",
		h.sharedLookup,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_module_mapping_lookup",
			mcp.WithDescription(
				"Look up where the modules a node shares with this server land: for each shared module, "+
					"the local module its records are written to and which shared field fills which local "+
					"field. The result lists the mappings of one page of the node's shared modules, and "+
					"names the shared modules on that page with no mapping, whose records are not received "+
					"anywhere yet. "+
					"Pass 'sharedModuleID' to look at one shared module. Records sync only into mapped "+
					"fields; a local field left out of the mapping stays empty on received records.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("sharedModuleID", mcp.Description("Shared module ID as a string, to prevent precision loss. Omit for every shared module of the node.")),
			mcp.WithString("limit", mcp.Description("Maximum shared modules to cover, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup module mapping",
		h.mappingLookup,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_module_mapping_create",
			mcp.WithDescription(
				"Map a module a node shares with this server onto a local module, so its records are "+
					"received there: created, updated and deleted as they are on the other server. "+
					"Find the shared module with system_federation_shared_module_lookup and the local one "+
					"with compose_namespace_lookup and compose_module_lookup. "+
					"'fields' pairs each shared field with the local field it fills. Omitted, every shared "+
					"field is paired with the local field of the same name, and the call fails when no names "+
					"match. Local fields left unpaired stay empty on received records. "+
					"The first records arrive with the next data sync, every "+
					"FEDERATION_SYNC_DATA_MONITOR_INTERVAL (one minute by default). A shared module already "+
					"mapped onto the same local module is changed with "+
					"system_federation_module_mapping_update instead.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("sharedModuleID", mcp.Required(), mcp.Description("Shared module ID as a string, to prevent precision loss. system_federation_shared_module_lookup lists them.")),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace of the local module: ID as a string (to prevent precision loss), slug or handle.")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Local module the records land in: ID as a string (to prevent precision loss), handle or name.")),
			mcp.WithString("fields", mcp.Description(fedFieldMappingDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create module mapping",
		h.mappingCreate,
		available,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_federation_module_mapping_update",
			mcp.WithDescription(
				"Change which shared field fills which local field in an existing mapping of a shared "+
					"module onto a local module. 'fields' replaces the pairing whole; omitted, every shared "+
					"field is paired with the local field of the same name. The mapping is named by the shared "+
					"module and the local module together, as system_federation_module_mapping_lookup shows "+
					"it. Records already received keep their values until the other server next changes them. "+
					"Mappings cannot be deleted.",
			),
			mcp.WithString("nodeID", mcp.Required(), mcp.Description(fedNodeIDDoc)),
			mcp.WithString("sharedModuleID", mcp.Required(), mcp.Description("Shared module ID as a string, to prevent precision loss.")),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace of the local module: ID as a string (to prevent precision loss), slug or handle.")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Local module of the mapping: ID as a string (to prevent precision loss), handle or name.")),
			mcp.WithString("fields", mcp.Description(fedFieldMappingDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update module mapping",
		h.mappingUpdate,
		available,
	)
}

const fedFieldMappingDoc = "JSON array pairing shared fields with local ones by name: " +
	"[{\"origin\":\"Name\",\"destination\":\"FullName\"}]. 'origin' is a field of the shared module, " +
	"'destination' a field of the local module. Omit to pair fields of the same name."
