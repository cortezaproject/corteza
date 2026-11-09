---
name: federation
description: Pairing two @Human servers and sharing a module's records between them — the order the steps go in, which server each runs on, and the read grant without which records sync empty.
triggers:
  - system_federation_node_lookup
  - system_federation_node_create
  - system_federation_node_update
  - system_federation_node_pair_uri
  - system_federation_node_pair
  - system_federation_node_confirm
  - system_federation_exposed_module_lookup
  - system_federation_exposed_module_create
  - system_federation_exposed_module_update
  - system_federation_shared_module_lookup
  - system_federation_module_mapping_lookup
  - system_federation_module_mapping_create
  - system_federation_module_mapping_update
---

# Federation

Federation shares records between two @Human servers. Call them **A**, the
server that has the records, and **B**, the one that receives them. Every step
below runs on one of the two, through that server's own MCP connection; a
session connected to one server cannot do the other's half. When you hold only
one connection, do your half and tell the person exactly what the other
server's administrator has to do next.

## Before anything: the environment

Federation exists only on a server started with `FEDERATION_ENABLED=true`.
`FEDERATION_HOST` is the host (and port) other servers reach it under, and
`FEDERATION_LABEL` the name it introduces itself by. No tool sets these: they
are the server's environment, changed by whoever runs it. Without
`FEDERATION_ENABLED` the `system_federation` tools are not listed, and called
by name they answer that federation is off.

## The order

1. **A: create the node** for B with `system_federation_node_create` — B's
   name and its federation address, its API base followed by `/federation`
   (`https://b.example.com/api/federation`). The node is `pending`.
2. **A: make the pairing link** with `system_federation_node_pair_uri`. The
   link is a one-time credential: give it only to B's administrator. A new
   link invalidates the old one.
3. **B: pair** with `system_federation_node_pair`, passing the link. This
   creates B's node for A and sends A the request. The link always says
   `https` and carries `FEDERATION_HOST`; when A is reached differently, pass
   the right address as `baseURL`. If the request fails, the node stays
   `pending` — call again with its `nodeID` and a corrected `baseURL`.
4. **A: confirm** with `system_federation_node_confirm`. A's node was
   `pair_requested`; both nodes are now `paired`, and sync starts.
5. **A: expose the module** with `system_federation_exposed_module_create`,
   naming the fields to send (omit `fields` for all). Fields not exposed never
   leave A.
6. **A: grant the read access.** B reads A's records as A's `federation` role,
   and nothing grants it access by default. With `system_permission_grant` to
   role `federation`:
   - `records.search` on `corteza::compose:module/<namespaceID>/<moduleID>` —
     without it no records are sent;
   - `record.value.read` on
     `corteza::compose:module-field/<namespaceID>/<moduleID>/*` (or on each
     exposed field) — without it records arrive with those fields **empty, and
     nothing reports an error**.

   The create result's `note` spells out these two rules with the IDs filled
   in.

7. **B: wait for the structure sync.** The exposed module appears on B as a
   shared module after the next structure sync, every
   `FEDERATION_SYNC_STRUCTURE_MONITOR_INTERVAL` (two minutes by default).
   Poll `system_federation_shared_module_lookup` on B's node for A; an empty
   list right after step 5 means waiting, not failure.
8. **B: map it** with `system_federation_module_mapping_create`: the shared
   module, the local module the records land in, and which shared field fills
   which local field (`[{"origin":"Name","destination":"FullName"}]`; omitted,
   fields pair by equal name). Records arrive with the next data sync, every
   `FEDERATION_SYNC_DATA_MONITOR_INTERVAL` (one minute by default).

## When records do not arrive

- Check both nodes are `paired` with `system_federation_node_lookup`.
- Records arrive but fields are empty: step 6's `record.value.read` is
  missing on A, or the field is not in the mapping on B.
- Nothing arrives at all: `records.search` is missing on A, the shared module
  is not mapped on B (`system_federation_module_mapping_lookup` lists it under
  `unmappedSharedModules`), or the data sync has not run yet.
- Syncing stopped after A changed the exposed fields: B's mapping was made for
  the old fields. Redo it with `system_federation_module_mapping_update`.

A received record keeps where it came from in its meta: `federation` is A's
address and `federation_extrecord` the original record's ID. Records written by
federation are never sent on, so two servers sharing both ways do not echo
each other.
