---
kind: file
covers: Editor.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/composables/useDraftGuard.ts
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests: []
---

# Node Editor view

## Intention

Create or edit a federation node (name, base URL, contact) and produce the
pairing URI that the other instance needs to complete the handshake.

## UX capabilities

- Sectioned editor (`CEditorSections`): a toolbar with New (gated by `node.create`) and the per-node permissions button, a "Basic information" section (server name and contact side by side, base URL full width), and in edit mode a "Pairing" section.
- Validated form: name and baseURL required, baseURL must parse as a URL.
- Pairing section: the status pill (look from `status.js`), one sentence on the next step for that status, and only the action due now — pending or failed: "Generate pairing link" (opens the generate-URI dialog, `nodeGenerateUri`, with copy-to-clipboard); pair_requested: "Confirm pair" (`nodeHandshakeConfirm`, then the node is re-read in place, keeping unsaved field edits); paired: no action. Actions require the node's `canManageNode`.
- Footer: delete (hidden once deleted) and Save. Presence avatars for `corteza::federation:node/<id>`; no save-conflict dialog, since the server has no stale-save check for nodes.
- Unsaved-changes guard (deep diff vs loaded copy); the editor opens clean; create redirects into edit mode; fetch failure redirects back to the list.

## Routes

`federation.nodes.create` at `/federation/nodes/new`; `federation.nodes.edit` at `/federation/nodes/:nodeID` (param watched — reload on change). Back navigates to `federation.nodes`.

## When changing this

- The generated URI is the input to the pair dialog on the other instance — keep it consistent with the server's pairing protocol.
- Payload sends only name/baseURL/contact; pairing state is server-owned.
- Field editing, delete and the pairing actions are gated by the node's `canManageNode`; the permissions button by `canGrant` on the node or the `federation/` component.
