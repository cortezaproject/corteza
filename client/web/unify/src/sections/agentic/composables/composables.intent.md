---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on: []
touched-by:
  - client/web/unify/src/sections/agentic/views/Editor.vue
tests: []
---

# Agentic composables

## Intention

Section-local non-visual logic. Currently one module: the editor's split-pane
behavior, kept out of the (already large) Editor view.

## Map

- `useEditorSplit.js` — drag-resizable chat column: returns `chatWidth`, `showChat` (docked), `chatOpen` (the drawer shown when not docked) and `startChatResize` for the editor's resize handle.

## Data touched

- `localStorage` key `agent-editor-chat-width` — the persisted column width, clamped 320–800px (default 480) on both load and drag.

## When changing this

- Below a 1024px viewport the chat is not docked (`showChat` false): the editor renders no resize handle and the column becomes a drawer shown while `chatOpen` — keep the handle gated on `showChat`.
- Dragging attaches document-level mousemove/mouseup listeners and overrides body cursor/user-select; all of it must be torn down on mouseup and on unmount to avoid leaking global state.
