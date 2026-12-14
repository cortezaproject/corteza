---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores
  - lib/vue/src/utils/internalNav.ts
touched-by:
  - client/web/unify/src
tests:
  - lib/vue/src/composables/useHistoryBack.test.ts
  - lib/vue/src/composables/useMinDuration.test.ts
  - lib/vue/src/composables/useRBAC.test.ts
  - lib/vue/src/composables/useResourceList.test.ts
  - lib/vue/src/composables/useChangedAt.test.ts
  - lib/vue/src/composables/useDraftGuard.test.ts
  - lib/vue/src/composables/useSaveConflict.test.ts
  - lib/vue/src/composables/usePresence.test.ts
  - lib/vue/src/composables/useTyping.test.ts
  - lib/vue/src/composables/useFileUpload.test.ts
  - lib/vue/src/composables/useUnsavedGuard.test.ts
  - lib/vue/src/composables/useUserResolver.test.ts
  - lib/vue/src/composables/useTheme.test.ts
  - lib/vue/src/composables/useClientPages.test.ts
---

# Shared composables

## Intention

Reusable Composition-API building blocks for behavior every section needs the
same way: list views, permission checks, navigation guards, uploads, theming.
Sections use these instead of re-implementing per-app variants.

## Map

- useAgentRouteContextProvider.ts — default route-snapshot context provider for CAgentSidebar; apps layer richer context on top.
- useAgentScreen.ts — `useAgentScreen(describe)` registers what a mounted screen shows (kind, ID, name, small state) and `agentScreen()` reads every registration at question time; the shell sends it as context.screen.open.
- useAgentTurn.ts — one agent turn for every chat: request assembly, the approval pause and resume, and — when the chat passes `stream` — `stop()` aborting the read, a stream that was aborted or rejects with `stopped` set reported through `onStopped` (not `onError`), and `onSettled` once the turn is over, however it ended. The server owns a streamed run: aborting the read does not stop it; a chat stops it through the conversation's stop route. A paused run is `pending`: the tool, its label and risk, `allChanges` when approving every change would cover it, and the server's `preview` of what the call would change when its tool gave one. `approve` takes a scope: `once` sends the tool with the resume and forgets it, `tool` and `all` remember the tool, or every change that deletes nothing (`ALL_CHANGES`), for the chat's later turns. A finished run whose output is empty answered with its views alone and has no reply text.
- useLinkPreviews.ts — the links into @Human that agent replies hold, as the server names them for this reader (`aiConversationLinks`): `nameLinks` asks for those not asked yet, in batches, once a page load, shared by every chat on the page; `linkPreview` is a link's name, kind, place and status once known. A chat whose API lacks the route names none.
- useClientPages.ts — `useClientPages(list, { limit, resetOn })`: First / Previous / Next pages over a list already in the browser, for `CPagerBar`. `rows` is the current page, `pagination` carries the total, `visible` is true while the list holds more than the smallest page. A change to what `resetOn` returns (a search, a filter) goes back to page 1; a list that shrinks under the page shows its new last page. A list read from the server a page at a time uses `useCursorPages` instead.
- useConfirmDelete.ts — standardized PrimeVue delete-confirmation dialog (labels, severities).
- useSignedFiles.ts — opening and saving files by their signed addresses (compose attachments): a picture is shown from its address, a PDF fetched into a blob first, since the server serves files sandboxed and a browser will not show a sandboxed PDF in a frame; the blobs are let go when the component goes.
- useFileUpload.ts — drag-and-drop + FormData upload, either through an API client's axios instance (auth + base URL) or by raw fetch against an endpoint URL + token. Both treat an `error` payload as a failure whatever the HTTP status, because the API reports one under 200; the raw path asks for JSON and falls back to reading a plain-text error's first line.
- useHistoryBack.ts — a Back that always lands somewhere: the previous screen when the history holds one, otherwise a fallback route the caller names.
- useInternalLink.ts — router-aware links: client-side nav for internal shell routes, native nav otherwise.
- useOpenNotification.ts — opens what a `record` notification points at: the record on the page it names (`pageID`) or on the module's first record page, or, with only `pageID`, that plain page; in a modal, a new tab or in place per `openMode`. A `commentID` rides along as the `comment` query param in every branch, which the Comments block reads to show that comment. Any other kind has nothing to open.
- useMinDuration.ts — minimum-duration wrapper for async work so spinners don't flash.
- usePermissions.ts — provide/inject context for the app-level permission dialog (`providePermissions` once in App).
- useRBAC.ts — `useRBACStore`: effective permission rules from all APIs; `can(resource, op)` defaults to deny.
- useEmojiShortcodes.ts — the ":" list of a plain-text box (`CChatComposer`'s `emojiShortcodes`): the ":word" before the caret matched over `emojis` (`matchEmoji`), while `enabled`; ↑ ↓, Enter or Tab and Esc (closed until the caret leaves that word) are taken from the box while the list is open, and a pick puts the emoji and a space in place of the ":word".
- useMentionPicker.ts — the @ list of a plain-text box (`CChatComposer`, Messaging's edit box): the "@word" before the caret narrows `candidates` by a word of their name or handle; ↑ ↓, Enter or Tab and Esc (closed until the caret leaves that word) are taken from the box while the list is open. A pick puts "@Name " in the text and is remembered in `picks`, which `reset` starts over with (an edit starts from the mentions the message has).
- useDecoratedMentions.ts — sanitised rich text with each `@mention` chip wearing its user's avatar: the mentioned IDs go to `useUserStore.resolveUsers`, chips fill in as users arrive, a user never found keeps a plain chip, and text without a mention never touches the store.
- useChangedAt.ts — the one "last change" column every resource list ends with: `changedAtField(header)` for the field, `changedAt`/`changedAtText` for the cell, `resourceState` for the row's lifecycle tag (deleted, then suspended, then archived). The value is the most recent of deletedAt/updatedAt/createdAt, read from either a wire row (strings) or a lib/js model (Dates), and Go's zero time counts as no timestamp.
- useResourceList.ts — full list-view state machine: filter/sort/cursor pagination synced to route query (`syncRoute: false` keeps a list embedded in a dialog or panel off the URL), abortable requests; exposes `filterDefaults`. Sorting is `name` ascending when `sorting` is omitted; `sorting: {}` means unsorted, for a resource the server cannot sort; a resource with no sortable `name` must pass its own sort or the server rejects the whole request with `invalid column name: name`. A `{ ...options.sorting }` spread would break the `{}` opt-out. `handleSort` toggles the active field and otherwise selects ascending; `CHANGED_AT_KEY` is the one column a fresh selection starts descending.
- useResourceStatus.ts — a list's one-at-a-time status: `statusOf(filter, states)` reads it, `statusFilter(status, states)` writes the per-state filters (Deleted keeps rows that also carry another state).
- useRightSidebarResize.ts — mouse-drag resize state for the right sidebar: from 280px up to the window less its margins and the docked section navigation (`dockedNavWidth`, set by `CSidebar`), less the room a panel open beside it (`beside`) takes while it is open. Dragged as far as it goes, it keeps filling whatever room there is.
- themeVariables.ts — the palette for a theme: the defaults under the instance's saved `ui.studio.themes` (`setThemes`, `getThemeVariables`), with no PrimeVue or Vue import, so a page that needs only the colours (the public shell) does not carry the component library; `useTheme.ts` re-exports both.
- useTheme.ts — PrimeVue preset construction from theme variables, light/dark handling; exports `currentTheme`, the reactive theme the preset was last built for (the one source for "is the app dark", in place of sniffing `html.dark`), and `useIsDark`, that answer as a reactive boolean. The preset also sets every tooltip's look in one place: its width is `TOOLTIP_MAX_WIDTH` from `directives/tooltip.ts` (20rem, or the viewport less a gutter each side on a phone) and its line height 1.4 through the preset's css, since Aura has no token for it; colour, padding, radius and arrow stay Aura's, and no call site overrides them.
- useBrandLogo.ts — `useBrandLogo(kind, { scheme?, settings? })`: the configured logo (`main`) or icon (`icon`) URL for a theme — dark reads `ui.*LogoDark` and falls back to the light setting when it is empty; follows `currentTheme` unless given another scheme. `useOsColorScheme()` is that other scheme: a singleton ref on `prefers-color-scheme`, for what the browser draws outside the app (tab icon, notifications).
- useDraftGuard.ts — the unsaved-changes guard for a screen editing one resource: owns the baseline, the deep comparison and the busy suppression; `capture()` marks the current state saved, `extra` covers state held beside the draft.
- usePresence.ts — `usePresence(resources, { reload, editing })`: registers the screen's RBAC resource paths with `usePresenceStore` while mounted; the others on the same page see this person only when they may read them. `reload` is the screen's own loader, which the shell's `CLiveChangeStrip` calls when somebody else writes the resource; `editing`, a ref or getter, says the person is changing what they have open, so the others read "is editing" (record screens in edit mode, inline record edits). It returns nothing: the shell's `CPresencePill` shows the people on the page.
- useTyping.ts — `useTyping(resource, thread)`: who else is writing into a thread on a resource the screen declares through `usePresence` (`people`), and how to say this person is: `typed` on every change to what they write pings at once and then every `TYPING_PING_EVERY` while it goes on; `stopped` (sent or cleared), a pause of `TYPING_IDLE`, moving to another thread or unmounting sends a stop. The server passes a ping on only from a session with the resource open, to the others on it who may read the thread, a few at once and then one a second per session.
- useModuleConsequences.ts — `ask({ namespaceID, moduleID, fields | deleting, title, keepable, action })` asks the server what a module save or delete costs; nothing costs `{ go: true }` at once, anything else opens `dialog` (bound to `CConsequencesDialog`) and settles on its `onConfirm` (`confirmed`, with the fields kept, the options kept and the option moves) or `onDiscard` (`go: false`). The screen sends `confirmConsequences` only on a confirmed decision.
- useSaveConflict.ts — the save path of a screen editing one resource, made safe against another person saving in between: `run()` sends the draft with the stamp it was loaded with (`updatedAt`, or `createdAt` until the first update — the server skips the check when none is sent), a `staleData` answer (the error's `type`, kept through production masking) opens `conflict` instead of failing, and the screen then offers `keepEditing`, `reload` (its own loader) or `overwrite` (the same save with no stamp). Any other error is rethrown unchanged. `CSaveConflictDialog` (components/editor) is the one view of that state.
- useUnsavedGuard.ts — dirty-state route-leave + tab-close confirmation; `markSaved()` to bypass after save; `leaves(to, from)` says which navigations take the edited item away (default: leaving the route, or the same route with other params). Asks through `useLeaveConfirm`; tab close gets the browser's own prompt, the only one allowed there. The primitive under `useDraftGuard`, used directly when dirtiness is already a flag rather than a comparison.
- useLeaveConfirm.ts — the one leave dialog: Keep editing (primary, focused, `leave-keep`) or Discard changes (`leave-discard`); `ask()` resolves true on discard. Every unsaved-changes prompt in the app goes through it; none uses `window.confirm`.
- useUserResolver.ts — userID → display name via useUserStore (cache-first, single read fallback; caching is best-effort, so a user the store cannot model is still returned to the caller, just uncached).

## When changing this

- `useRBAC.ts` defines a Pinia store despite living here — the shell preloads
  it; `can()` must stay deny-by-default.
- `useResourceList` owns the URL query contract of list views (limit, cursor,
  sort, filters); changing serialization breaks bookmarked lists. A list
  inside a host page (a dialog, a panel) passes `syncRoute: false`: its query
  keys would otherwise land in the host's URL, where a key such as `page` can
  mean something else. Every query
  param it does not own is assigned into `filter`, declared or not, so any list
  filter is reachable and testable by URL (`?status=archived`). A filter
  declared as a list (`status: []`) goes into the URL as repeated keys
  (`?status=failed&status=cancelled`) and comes back a list, a single value
  included; an empty list is left out of the URL and the request. A filter
  read from the URL goes out with the request that read it: the filter watcher
  asks again only for a filter the latest request did not carry, so a list
  opened on a filtered address fetches once.
- `changedAt` is the one column key `useResourceList` rewrites: it sends
  `coalesce(deletedAt, updatedAt, createdAt)` so the column orders by the value
  it displays. Sorting such a column on `updatedAt` alone gives every
  never-updated row a NULL key, which the database groups at one end.
- `changedAtText` returns '' for a resource with no timestamp. The date filters
  parse through moment, which reads a missing value as _now_ — an unguarded
  call renders today for a record that was never written.
- `usePermissions` throws when no provider exists — keep `providePermissions`
  in the app root.
- `useHistoryBack` reads the router's `state.back`, never `history.length`:
  that counts entries from before the app and never shrinks, so it calls a
  dead end a live one.
- `useDraftGuard.capture()` is the caller's to invoke, and deliberately not
  automatic: a screen's data arrives asynchronously and its field editors
  resolve presets on their own schedule, so any moment the composable picked
  for itself would sometimes land before the form the user was shown and
  report an untouched editor as dirty. Only the screen knows when its draft is
  what the user saw.
- `useDraftGuard` reads `isDirty` as a getter, never a computed: a draft
  mutated through a raw (non-reactive) reference registers no dependency, and a
  cached "clean" would stand while the user's edits went unguarded.
