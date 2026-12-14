# Frontend gotchas

Traps in the unify webapp, lib/vue, Vue 3, PrimeVue, Tailwind, CodeMirror and i18n.

## Vue

- **A watch whose source reads what its callback writes freezes the page.** A getter that returns a fresh array (`ids.filter(id => !(id in counts.value))`) never compares equal, so every write to `counts` re-runs it and the callback, forever: the tab paints, then every click hangs at "performing click action" and every `toContainText` reads `""`. Watch a primitive (`ids.join(' ')`) and filter inside the callback.
- **An immediate watcher runs before later consts exist.** In `<script setup>`, `watch(…, { immediate: true })` fires at its line, so a `const` declared below is in its temporal dead zone and throws; a surrounding `try/catch` (say, for localStorage) swallows it and tests stay green. Helpers reached from it are `function` declarations or sit above it.
- **Kebab attributes camelize to lowerCamel.** `:role-id` becomes `roleId`, never `roleID`, so it misses a `roleID` prop and falls through as an attribute. Bind acronym-tailed props in camelCase.
- **Fallthrough attrs override the root component's bound prop.** An undeclared attribute falls through to a root component as a prop and beats what the template binds. Vue 2 only set such attrs on the DOM, so a Corteza port can turn a dead attr live.
- **Untyped-prop wrappers turn bare booleans into `""`.** `VueDraggable` declares `props: [names]`, so a bare `force-fallback` reaches SortableJS falsy; bind `:force-fallback="true"`.
- **v-for'd inline elements render with no space between them** (`whitespace: 'condense'`). Assert on `textContent.replace(/\s+/g, ' ')`.
- **Prettier can put a space before punctuation that follows an element.** `<CKeys … />{{ after }}` written tight inside a `whitespace-nowrap` span is reflowed with `{{ after }}` on its own line, and condense keeps that newline as a space: "K ." instead of "K.". Put the punctuation in its own element (`<span>{{ after }}</span>`); whitespace between two elements on separate lines is dropped.
- **A line-wrapped `:deep()` selector matches every descendant.** Prettier breaking `.a :deep(\n…\n)::before` emits a descendant `::before`; `content: ''` there wipes every PrimeIcons glyph. Keep `:deep()` selectors on one line.
- **Converting `{{ $t('k') }} ({{ n }})` to `:label="…"`** yields `$t('k')(n)`, a call on a string no check catches; two-part labels need the `#label` slot.
- **A watcher on local state can run before a props watcher in the same flush.** Text typed and a `draftKey` prop changed in one tick: the text watcher ran first, read the new key off `props` and saved the old room's text under the new room, which the key watcher then "restored". State that belongs to a key remembers its own key (`textKey` in `CChatComposer`) instead of reading the prop at save time.
- **Opening a past Assistant conversation takes over an empty New chat tab** (`openConversationFromHistory`), so per-tab state keyed by the tab's `id` is orphaned; key a new chat per agent instead.
- **Pinia `$onAction` misses actions called inside the store**; listen for the outer action and inspect its `args`.
- **`useChatStore` has its own `watch(roomID)`** (a screen showing a room, read as messages arrive), which shadows an imported Vue `watch` inside the store: a Vue watch written there calls it and throws `Cannot access 'hearingVisibility' before initialization` at store creation. Import Vue's as `watch as watchValue`.
- **A record picker clears itself when its namespace blinks.** `CInputRecord` emits `null` whenever its namespace or module ID changes, `undefined` included; resolve first and assign field and namespace together (`ConditionRow.vue`).
- **A section body that redirects while it mounts crashes the patch.** A `router.replace` from a body's setup (an immediate watcher) tears it down while its deferred `Teleport`s mount: `Cannot read properties of null (reading 'parentNode')`, and the page can end on Home. Redirect in `ProjectShell`'s route-normalising watcher instead (the old `setup/gates?panel=` link).
- **A panel placed beside a drawer that slides in is measured after `afterSlide(drawer)`** (`lib/vue/src/utils/slideEnd.ts`), never on a timer: a 320 ms timer against the drawer's 300 ms slide fired mid-slide on a busy first open, and a `ResizeObserver` never reports the drawer moving, so the list stayed over the drawer. Two frames are not enough from a child's `onMounted`: its frames are asked for before the parent `<Transition>`'s, so it measures just before the slide starts; reproduce with CDP `Emulation.setCPUThrottlingRate` (4–10×).
- **A reactive object posted to a frame throws `DataCloneError`.** Block options are a reactive draft in the page builder and plain on the page, so a frame-backed block works on the page and fails in the builder; post `toRaw`/a JSON copy.

## PrimeVue

- **Toasts are not PrimeVue's `<Toast>`**: `$toast.*` and `useToast()` still emit on PrimeVue's `ToastEventBus`, but `CToastStack` (lib/vue `components/toast`) renders them, together with workflow prompts, arriving notifications and due compose reminders. A message with a `group` is skipped, since it belongs to a `<Toast group>` of its own. e2e finds a card by `[data-toast="success|error|warn|info|notification|reminder"]` and `[data-toast-title]`, a workflow prompt's card also by `[data-toast-prompt]` (its severity comes from the step's variant), never `.p-toast-*`, which matches nothing: a "no toast" assertion on `.p-toast-message` passes whatever happens and a "toast shown" one always fails. Each card is also a `[role="alert"]`; a repeat is one card with `[data-toast-count]`, and an error stays until it is closed. Fanned out, the list scrolls inside `[data-toast-scroller]` under `[data-toast-header]` (total, `[data-toast-clear-all]`); a wheel over the header scrolls nothing, and the list only becomes scrollable (`overflow-y-auto`) 450ms after the deck starts fanning out, so a check that wheels it waits for that class.
- **Tooltip look is preset tokens, not CSS**: `components.tooltip` in `useTheme.ts` reaches all ~290 `v-tooltip` sites; `maxWidth` takes a CSS `min()`. Aura has no line-height token (use the preset's `css`). 4.5 stops a top/bottom tooltip at the viewport edge and never shifts left/right ones; `directives/tooltip.ts` adds the gutter by wrapping `align` on the instance PrimeVue exposes as `el.$tooltip`, since no post-align hook exists.
- **An icon-only `Button` stretched in a row grows tall**: its `::after` (`content: "\0A0"`, width 0) is mis-escaped in `@primeuix/styles` 2.0 and renders as the text `�A0`, wrapping to three lines (a ~77px button beside a 34px one). `rounded` hides it with a fixed height (`.p-button-icon-only.p-button-rounded` sets `height`); otherwise add `after:!hidden`. So dropping `rounded` from an icon-only `size="small"` button turns it 30×33.3 unless it carries `!w-8 !h-8`. Note that `!w-6` is 22.5px at the 15px root, under the 24px target minimum; use `!w-[1.6rem]`.
- **A `Button` given `absolute` stays in the flow**: `.p-button` sets `position: relative`, and it wins over Tailwind's `absolute`, so the button lands after its siblings, often clipped out of sight by an `overflow` box. Write `!absolute` (`ChartBlock`'s live filter button, `SetupChecklist`).
- **Something to stand beside a modal `CDialog`** goes into the dialog's mask: PrimeVue's `.p-dialog-mask` is a flex row (centred, top-aligned for `position="top"`), so a sibling teleported into it sits next to the dialog and stays clickable, since `dismissableMask` is off. Mark the mask through `pt.mask` and find it on the dialog's `show`; the page builder's block preview card does this.
- **A shared popup `TieredMenu` never re-anchors** (4.5 keeps its first `target`), and anchors to (0,0) once that element detaches. Use `Menu` with `show(event, event.currentTarget)`; `Menu` cannot do tiers (a third level is dropped).
- **A popup `Menu`'s `@show`/`@hide` never fire in a unit test**: they come from its transition hooks, and Vue Test Utils stubs `<transition>`, so state set there (an `aria-expanded`) stays at rest while the items render. Assert it in the browser, or mount with `global.stubs: { transition: false }`.
- **A filtered `Select` opened without `autoFilterFocus` keeps only the last key typed**: focus stays on the trigger and PrimeVue sets the search to each printable key pressed there (`filterValue = event.key`), so "j" then "o" searches "o". `PrimeVueComponentsPlugin` defaults it on in PrimeVue's own `Select` and `MultiSelect` definitions, not in a wrapper: a wrapper registered as `Select` is a different component, and every test that finds PrimeVue's by import (`findComponent(Select)`) finds nothing. The overlay's enter hook that moves the focus never runs under jsdom, even with `transition` and `teleport` unstubbed: drive it in the browser.
- **`Select`/`MultiSelect` overlays size to their widest option** (`li` is `nowrap`). Cap with `:pt="{ overlay: { class: 'max-w-lg' } }"` and wrap options with `w-full min-w-0 whitespace-normal break-words`; `CInputPickers.descriptions.test.ts` asserts it.
- **`CInputUser` with `clear-on-select` reports the pick through `@select`** (the whole user), and emits `update:modelValue` only with `null` afterwards; a handler on `update:modelValue` runs with nothing and adds nobody, without an error.
- **A `#value` slot taller than the text grows the `Select`**, and an `inline-flex` row (`CUserAvatar with-name`) does even at text height, since it sits on its own baseline. Give the row `align-top h-[1lh]` and let the picture overflow into the padding (`CInputUser`).
- **A `Select` is named by its placeholder, not by a `<label for>`**: it puts `inputId` on a `<span role=combobox>` and sets `aria-label` to the placeholder unless `ariaLabelledby` or `ariaLabel` is given, and that outranks the label. Point it at the label: `CFormGroup` gives its label the id `<inputId>-label`. A wrapper with `inheritAttrs: false` must bind `$attrs` for the attribute to arrive.
- **A filtered `Select` shows the placeholder** while the filter hides the current option (4.5 labels from `visibleOptions`); render through a `#value` slot. `CInputSelect` already does, from its full option list, so only a raw `Select` needs it. Enter right after typing closes without selecting. Tests mount PrimeVue `unstyled: true`, so select by `[data-pc-section]`, not `p-*` classes.
- **A manual `:invalid` inside a resolver `<Form>` is a second rule** nothing checks at submit. Put the rule in the resolver (`admin/views/system/UserGroup/Editor.vue`).
- **A `Dialog` with a flex-column `content-class` squeezes its `overflow-hidden` children**: an item that is not `overflow: visible` may shrink to nothing, so a long list of rounded cards collapses to border lines while a short, filtered one looks fine. Give each card `shrink-0` (`EventLogReference.vue`).
- **DataTable row hover also greys an expanded row's panel**: PrimeVue's `.p-datatable-hoverable` rule matches the `p-datatable-row-expansion` row too, darkening its text. `CResourceList` pins that row to the table's row colours through `pt.rowExpansion`; a raw DataTable with `row-hover` and expansions needs the same.
- **DataTable**: table-level `pt.headerCell` is a no-op — use `pt: { column: { headerCell } }`; `multiSortMeta` is mutated in place before `@sort` and carries no clicked column; the loading mask fades over ~300 ms (`useTableBusy` defers it).
- **Loading placeholders wait 150 ms.** `CCardGrid` and `CTableSkeleton` draw nothing until loading has lasted their `delay`, so a test asserting skeletons right after mount sees none: pass `delay: 0` or advance fake timers. Once drawn they stay at least 500 ms only where the view branches on `useHeldLoading(loading)`, not raw `loading`: the parent's `v-if` unmounts them otherwise. A list view shows its columns while loading by feeding the DataTable `[]` and putting `CTableSkeleton` in `#empty`; it measures `thead th`, so in jsdom (no layout) it falls back to one bar per row.
- **List columns are pinned by `useGrowOnlyColumns`**, which holds each one at its widest natural (max-content) width as the header's inline `min-width`, so CSS on the table changes nothing until those are cleared. A cell's one-line width is its column's floor: text that should wrap needs `whitespace-normal` (the resizable table's cells are `nowrap`) and `[overflow-wrap:anywhere]` for unbroken strings, and `break-words` alone never lowers it. `CResourceList` never pins the `name` column or a field marked `wrap: true` (`flexible`), so that one takes the room the others leave; a chip column left unpinned gets squeezed until its labels wrap or clip; `sections/list-subtitle-cap.test.js` holds name-cell subtitles to it.
- **Chrome keeps loading an `<img>` after Vue removes it**, holding one of the six HTTP/1.1 connections per host; a list of slow pictures then stalls the next view's API calls (Chrome shows them as "Stalled"). `CAvatar` clears the `src` of a picture still loading on unmount, which cancels it; a new component that loads many images needs the same.
- **Record-list cells fill in after the first render**: every field viewer is `defineAsyncComponent`, so a layout measurement after the first flush sees header-only widths.
- **Tree drop zones are the row's height bands** (top/bottom 25 %); gaps between rows are no target. Make rows taller, not gaps wider.
- **`ColorPicker` has no hue for black, white, grey or transparent** (`localHue` is only set by the hue bar or a chromatic value, still so in 5.0), so a click on its colour square computes NaN and writes black: the picker looks dead until the hue bar is touched. `CInputColorPicker` seeds the hue on open; it reads `pageX || touches`, so a test clicks at 1, never 0, and finds the square through the instance's `colorSelector` (unstyled, no `p-*` class).
- **`InputNumber` with `class="w-full"` still overflows a narrow cell**: the class lands on the wrapper, and the inner input keeps the browser's default width (317.5px) as its minimum, so it runs over the next field or out of the card. Pass `fluid` (`CFieldNumberEditor`). A unit test renders no PrimeVue styled classes (`p-inputtext-fluid` is absent), so assert the prop: `findComponent({ name: 'InputNumber' }).props('fluid')`.

## Drag and drop

- `CDraggableList` (`lib/vue/src/components/drag/`) is the one flat-list primitive. vue-draggable-plus clones a crossing item with `JSON.parse(JSON.stringify(item))`, which `compose.Record.toJSON` turns into a blank card, so `clone` defaults to identity. Never wrap the `v-for` in a `v-if` on length, never put `a` in `filter`; give `<a>`/`<img>` items `draggable="false"`.
- SortableJS re-evaluates only on pointer moves; drop areas that appear at drag start must take no room; a refused `onMove` bubbles to the parent list; wrapping `options.onMove` before a drag is undone at drag start; a prop-backed `defineModel` lags the DOM until `nextTick`. Pace playwright moves (8 px, 25 ms).
- After a `page.reload()` the app's loading splash (`CLoaderLogo`, a `fixed inset-0 z-[9999]` overlay) still covers the page while the screen under it has rendered: `toBeVisible()` ignores what covers an element and passes, and a `mouse.down` lands on the splash, so a SortableJS drag never starts and nothing errors. Wait with `locator.click({ trial: true })`, which checks the hit target, before driving the mouse by coordinates (`e2e/sections/project/service-desk.spec.ts`).
- A list keyed to remount on every data refresh (`:key="…-${renders}"`) drops a drag in flight: SortableJS is torn down under the pointer. vue-draggable-plus puts the DOM back itself on add/remove, so rebuild the model instead, and hold a rebuild that arrives mid-drag until the drop (`DeskBoard.vue`).
- `CResourceTable`'s `reorderableRows` is PrimeVue's HTML5 row drag. Bound to an RBAC computed, the handle column (`[data-pc-section="reorderablerowhandle"]`) appears only after the store loads, a beat after the rows do; playwright must wait for the handle and `networkidle` before `mouse.down`, or the drag silently does nothing (`e2e/sections/admin/code-snippets.spec.ts`).
- A drag fires `click` on the common ancestor of mousedown and mouseup targets, and PrimeVue `Slider` releases on `document`, so `@click.stop` on the slider never sees it (`CInputToggleCard` compares the `pointerdown` target).

## Expressions, CodeMirror and dates

- **`CInputExpression`** is the one expression input; each call site has its own scope (templates, visibility, sanitizer `value`, validator `value`/`oldValue`/`values.<field>`, value expression field names plus `new`/`old`). An unknown root or function is an error — in visibility that hides the block — and an unknown member is null.
- **CodeMirror inside a PrimeVue dialog**: the keymap does not stop propagation, so Escape on the completion popup also closes the dialog; stop it with a `Prec.highest` `domEventHandlers` keydown when `completionStatus` is active. A completion range starting at punctuation filters out every option — set `filter: false`.
- **A completion source is told apart by identity**: a provider returning a new function per transaction has its results thrown away. Make it once. Tooltips placed on `document.body` sit under a PrimeVue dialog (z-index 500), and an `EditorView.theme` rule on `&` styles that container too — size the editor with `&.cm-editor`.
- **A mounted expression editor lints 750 ms later.** `@codemirror/lint` dispatches from a `setTimeout`, so a test that leaves `CInputExpression` mounted can fire into a closed jsdom window (`this.win.requestAnimationFrame is not a function`, an unhandled error that fails CI with every test green). Both lib/vue's and unify's test setup auto-unmount after each test.
- **`ensureSyntaxTree` does not change `syntaxTree(state)`.** It finishes the parse in the state's parse context, but the state keeps the tree its first 20 ms produced, and `languageDataAt` reads that one. On a busy machine a test then finds `<script>` still parsed as HTML and no JavaScript completion. Take `state.update({}).state` after it (`app/hints.test.js` `stateFor`); a `Date.now` spy stepping 1000 ms per call while the state is created reproduces the slow parse.
- **Dates come from `Intl`** (`lib/vue/src/plugins/primevue-locale.ts`). PrimeVue tokens are jQuery-UI's (`yy` is the four-digit year), its `firstDayOfWeek` is 0..6 from Sunday while Intl is 1..7 from Monday, Node 22 has `weekInfo` but not `getWeekInfo()`, and week start must use the raw locale tag.
- **The system locale is the `Intl` default, not `navigator.language`** (`systemLocale()`): the two differ whenever the browser's UI language and the top of its preferred-languages list differ. A browser check sets one with `drive.mjs --locale` (dev-toolkit.md). Page direction comes from it through `applyPageDirection()`; FullCalendar must be handed `direction` itself (`usePageDirection()`).
- **`:dir()` and `[dir]` follow the attribute, not computed `direction`.** VueFlow's CSS already computes `ltr` on its canvas, yet `:dir(rtl)` (PrimeVue's RTL rules) and the icon mirroring in `styles.css` still match inside it until an ancestor carries `dir="ltr"`. Assert `el.matches(':dir(ltr)')`, not `getComputedStyle(el).direction`.
- **The UI ratchet lives at `src/ui-ratchet.test.js`, outside every section.** A run scoped to the section you changed (`npx vitest run src/sections/project`) never reaches it, so a raw `ToggleSwitch` or a hand-spelled `text-sm text-color` lands green and fails on main. Run it with the section: `npx vitest run src/ui-ratchet.test.js src/sections/<area>`.
- **The `text-roles` ratchet reads a whole `:class` binding as one bundle.** Branches of one array or ternary count together, so a size (`text-xs`) beside a state colour (`text-muted-color`) and a wrap pair (`whitespace-normal break-words`) in the same `:class` reads as a hand-spelled text role even though no element gets all three. Keep a variant's size classes in a computed (`CSegmented`'s `sizeClass`) or the static `class`.
- **The physical-direction ratchet reads `.vue` files only.** A class string in a `.ts` file (a column's `class:`, a gallery's `h()`) and a plain `.css` file are not counted, so they need a hand pass; `dev/agent/rtl-codemod.py` rewrites the `.vue` side. A component class named like a utility (`right-sidebar`) is neither a hit nor rewritten: `left-`/`right-` count only before a value (`0`, `[6px]`, `auto`, `full`, `px`).

## Tailwind and theming

- **`space-x-*` and `divide-x` are physical in Tailwind 3.4**, unlike `ms-`/`border-s`: they set `margin-left`/`border-left-width` on every child after the first, so right to left the gap or line lands on the far side. Write `gap-*`, `[&>*+*]:-ms-1` for an overlap, `[&>*+*]:border-s` for a divider; the ratchet counts both.
- **A side panel's position, slide and resize each need the direction.** PrimeVue's Drawer keeps `position="left"` on the left right to left, so pass it from `usePageDirection()`; a slide-in `translate-x-full` needs `rtl:-translate-x-full` beside it; and a drag-to-resize that measures from one edge (`innerWidth - clientX`) measures from the other right to left. None of the three is a ratchet hit; `dev/agent/checks/rtl-layout.mjs` drives the shell's.
- **A right sidebar is `fixed` to the window, and the docked section navigation sits above it.** On Admin and other sections with the navigation docked open, anything measured from the window's start edge lands under the navigation, where its controls cannot be clicked (Playwright reports the `p-drawer-mask` intercepting). `useRightSidebarResize` subtracts `dockedNavWidth`, which `CSidebar` sets; a panel opened against a sidebar's start edge passes its width as `beside` so the sidebar makes way for it.
- **`dark:` with `!` loses to the light class**: utilities are layered, variants are not, and `!important` flips the precedence. Skip `!` when recolouring PrimeVue.
- **Tailwind turns generic class names into rules**: a literal `block` class emitted `.block { display: block }` and broke every Card. Check hook class names against Tailwind's utilities; assert on `getComputedStyle`.
- **`bg-surface` takes no variant.** It is a PrimeVue-layer class (`var(--p-content-background)`), not a Tailwind utility, so `hover:bg-surface` generates nothing and the hover does nothing; `bg-emphasis` is a utility and does take one. For a theme-aware white on hover write `hover:bg-[var(--p-content-background)]`. In the light theme `bg-emphasis` is the canvas colour, `rgb(244, 244, 245)`.
- **Theme tokens are not Tailwind's palette** (`--p-green-500` is `rgb(67, 170, 139)`), and the root font is 15 px. Read the computed value once and paste it.
- **Theme defaults in code do not reach an existing instance**: provisioning writes a full palette into `ui.studio.themes` once, and `useTheme.ts` merges it over the code defaults. Change the stored value too (`system_theme_update`).
- **A table in a flex column stretches** to the container; add `self-start`.
- **An absolutely placed hidden copy still scrolls the page**: `invisible` keeps its box, so a `w-max` measuring row wider than its parent adds to the nearest `overflow-auto` ancestor's `scrollWidth` and the page scrolls sideways. Clip the parent (`overflow-hidden`); `FieldChips one-line` measures its chips this way to fit its "+N more".
- **`sticky` measures from inside the scroller's padding**: a `top-6` element in a padded `overflow-hidden` column sits the padding plus 24px below where it would rest, and that column never scrolls with the wheel either. A fixed-height editor page needs `CEditorSections fill` (or a toolbar slot) so the sections get a scroller of their own.
- **A resource kind's icon comes from `resourceKind()`** (`lib/vue/src/utils/resourceKinds.ts`, keyed by RBAC type: `compose:module`, `corteza::system:agent/1`; a destination that lists no resource is `console:<name>`, e.g. `console:permissions`). Never write a kind's glyph literally: pass `resource=` to `CResourceList`, `CResourceListHeading`, `CEditorSection` and `CTypeChip`, and read `resourceKind(type)` anywhere else. One glyph names one kind (its test enforces it), so a glyph already in the table means that kind wherever it appears. A kind's hue is its concern's (`CONCERN_HUES`), unless it names its own (charts and reports are teal); `CPageHeader` with `resource=` takes it over the page hue, and a nav entry, section hue or route `meta.hue` reads `resourceKind(type).hue` rather than a colour name. The `kind-tile` and `concern-hue` ratchet rules flag a kind's glyph written on a tile, or a `CONCERN_HUES` lookup, outside the table; a sub-type chip that reuses a kind glyph (a system user, a database connection) is allowlisted, not rewritten. A test that pins a colour by name (`'amber'`, `'teal'`) breaks when a kind's concern moves, so assert `resourceKind(type).hue` instead. A page block's glyph and hue come from `pageBlock(kind)` (`lib/vue/src/utils/pageBlocks.ts`), read by both the compose page builder and a project's page preview.
- **A resource key is printed through `plainKeys()`** (`lib/vue/src/utils/resourceKinds.ts`). The server sends keys with a `corteza::` prefix in `resource`, `resourceType`, delta values, `meta` and MCP call arguments, and older rows without it, so a screen that prints one as sent shows both forms. `plain-keys.test.js` fails a template printing `x.resource` or `x.resourceType` directly and any `locale/en` message holding the prefix; a value printed through a computed or a helper is not seen by it. An input bound to a stored key (the data source type) shows it through a computed that adds the prefix back on write.
- **Page widths are one container-query rule**: `CViewContainer` (`list`), `CEditorSections` and the project console's `PanelBody` size their column from the same numbers (1392px, or up to 1296px with the rail's room once 1549px wide). `PanelBody` drops the rail's room, since its container already excludes the section menu: its main column is a list page's width (`min(1296px, 100%)`, less the aside's 320px minimum when there is one) and its `aside` fills the rest of the body. Change them together (`PanelBody.test.js` holds `PanelBody` to `CViewContainer`); jsdom does not run container queries, so check widths in the browser.
- **A `flex-wrap` container taller than its content spreads its rows**: `align-content` defaults to `stretch`, so every line takes a share of the spare height and the second row sits lower the taller the container is. Add `content-start` (the Record block's wrap layout).

## i18n

- Each `locale/en/human-webapp/<name>.yaml` mounts under `<name>`; never wrap a file in its own name. Plurals are `a | b` with a numeric choice. Edits are live in development (`GET /system/locale/en/human-webapp`). Parse locale YAML with a 1.2 loader: PyYAML turns `yes/no/on/off` into booleans.
- `{x}`, `@` and `|` are vue-i18n syntax; write literals as `{'{'}b{'}'}`, `{'@'}`, `{'||'}` in a double-quoted YAML string. Look at the string in the browser — the test `t` mock returns the key. A raw `@` still renders, but every use logs "Message compilation error"; `src/brand-name.test.js` compiles every message with vue-i18n's own compiler and names the broken key. A value that then starts with `{` is a YAML flow mapping, so quote it; inside a single-quoted value the escape is `{''@''}`.
- **The plural form follows a numeric named `count`, else a numeric `n`, else the third argument** (`@intlify/core-base` `getPluralIndex`). So `t(k, { count: 1, total: 5 }, 5)` picks by `count`: a message whose noun agrees with another number names its first number otherwise (`{selected} of {total}`). A formatted string (`'1,234'`) picks nothing, so pass the raw number third. A `a | b` message with no number at all always reads `a`. `src/locale-plurals.test.js` holds counted messages to their call shape.
- `prettier --write` on `locale/en/human-webapp/project.yaml` requotes about 140 lines nobody touched (the file is not prettier-clean). Format a locale edit by hand, or rebuild the file from `git show HEAD:` plus your own block.
- Keys nothing references were backfilled from Corteza and mark unported features. The nested YAML means a grep line does not give the dotted path; resolve it with a parser, and a wrong path renders the raw key with no error.

## Webapp structure

- **Two RBAC mechanisms**: `useRBACStore.can('system/', 'x.create')` answers component ops only; rows and editors gate on `can*` flags in the payload. A hand-written lib/js model that omits a flag the server ships hides the control from everyone.
- **lib/js API clients require fields REST does not**: `namespaceCreate`/`moduleCreate` need `meta` (`{}` passes), `userCreate` `userGroupID` (`'0'` passes); `workflowCreate` has an entry of its own below. Read the generated method's guard block.
- **A guard's redirect is still the first navigation.** Until a navigation settles, `from` stays `START_LOCATION` through every redirect, the catch-all's to `/` included, so a guard keyed on "first load of `/`" that redirects to a path landing back on `/` loops forever and freezes the tab. Exercise such a guard on a real `createRouter` with the catch-all, not a mocked call.
- **`#topbar-title`** is the page heading hook views `<Teleport>` into; its first text node is an empty Teleport anchor.
- **Create, save, permissions and restore controls are swept by tests** (`sections/permission-controls.test.js`, `restore-controls.test.js`): a new control needs its gate, and restore is `general.label.restore` with `pi pi-replay`.
- **OS notifications** cannot show in headless Chromium; replace `window.Notification` via `addInitScript`. The human's browser runs as their own account, so look that account up before sending them a test notification.
- **A custom app's link opens from the shell, on the click's activation, and only with `links` on.** The inner frame has no `allow-popups`, so `INERT_NAVIGATION` (`sections/app/host.js`) cancels the click and posts `human:link` up; the shell's new tab still passes the popup blocker because a click in a nested frame activates its ancestors too, but only for a few seconds — a link opened after a slow call is blocked silently. A page cancelling with an inline `onclick="…; return false"` is not seen (it never calls `preventDefault`), so that link still opens.
- **`CustomAppDeclaration` bound to a namespace emits no `namespace`.** With the `namespace` prop the value it emits leaves the slug out, so comparing it to the stored `sourceMeta` always differs and saving it stores no namespace. `useCustomAppSource({ namespace })` (`sections/app/customAppSource.js`) leaves a bound namespace out of the comparison and adds it on save.
- **Playwright's `getByTestId` reads `data-testid`; the webapp writes most hooks as `data-test-id`.** No `testIdAttribute` is configured, so locate those with `[data-test-id="…"]`. A minority are `data-testid` and do answer `getByTestId`: the shell landmarks (`app-sidebar`, `app-topbar`), messaging, the agent components and the agentic section. A shared input inside those still writes its own: `CSegmented`'s `test-id` comes out as `data-test-id="<id>-<value>"` on each choice, so `[data-testid="<id>"]` (messaging's kind switch) matches nothing and a count-of-0 check passes whatever is drawn; match `[data-test-id^="<id>"]`.
- **`toHaveText` matches `textContent`, never `innerText`.** A table row's `innerText` carries the tabs and newlines between its cells, so `expect(row).toHaveText(await row.innerText())` fails on the very same row; read the expected text with `textContent()`.
- **A user an e2e spec grants `read` on one resource still lands on home.** Every section but home is entered through its registry application (`app:` in the section's `index.js`), which takes `read` and `access` on `corteza::system:application/<id>`. Without them the router sends the user to `/?denied=<section>`. Find the application by `unify.url` (e.g. `agentic/`) and grant both. The agentic section and its components mark hooks `data-testid`, not `data-test-id`, so `byTestId` misses them.
- **Editor cards are `CEditorSection`, not `Panel`.** e2e finds one by `getByRole('region', { name: <title> })`, which works because the section is `aria-labelledby` its title. The rail measures against the nearest scroller of the first section, and a jump lands under sticky headers only with a `scroll-mt-*` on the section. The current section is the first whose header is in view, so in a jsdom test (every rect 0) the first is current before any mocked layout: assert on a middle one, and mock the scroller's height, since a header below its bottom edge does not count.

### `workflowCreate` in the JS client refuses what REST accepts

`POST /automation/workflows/` with only `projectID`, `handle` and `meta` makes a workflow (the server fills `runAs` and `ownedBy`), but `$AutomationAPI.workflowCreate` throws `field runAs is empty` / `field ownedBy is empty` before it sends anything. An `api.sh` probe passing therefore says nothing about the webapp call. `ngAutomationCreate` has no such checks.

**How to apply:** send `runAs: '0'` (run as whoever starts it) and `ownedBy` the current user, as `sections/workflow/views/Home.vue` does; verify a new create through the webapp, not only through `api.sh`.

### The JS API clients drop a parameter they do not know, silently

Each generated client method destructures the parameters its endpoint takes and sends only those. `recordList` takes the QL as `query`; a `filter` key is not an error, it is simply never sent, so the list comes back unfiltered. Record pickers sent their prefilter and search that way for months, and an `api.sh` probe with `query=` passed the whole time.

**How to apply:** pass a list call's QL as `query`; check a new parameter against the method in `lib/js/src/api-clients/`, and verify the filter in the browser's request, not only in the result.

### A tab the app opens passes through sign-in on its way

A tab opened with `window.open` loads the target route, detours through `/auth/callback?code=…`, and lands back on the route seconds later. A check that reads `tab.url()` after `waitForURL(pattern)` can catch it mid-detour and report the callback address. A tab opened after an `await` is blocked as a popup, so the app opens it on the click and points it at the editor later (`utils/newTab.js`).

**How to apply:** record every main-frame navigation and take the first that matches, as `checks/console/_shared.mjs` `newInTab` does.

### A shared popup `Menu` will not reopen from another trigger's click

One `<Menu popup>` serving several buttons (a row's Add menu) closes itself on a click elsewhere, and that click is the next trigger's: calling `show()` in the handler, even after `nextTick`, is undone by the menu's own outside-click handler. Call `show(event, target)` in a `setTimeout` so it runs after the click has finished.

### The webapp never mounts for a visitor who is not signed in

`setupAndAuthenticate` hands an anonymous browser to the auth flow before anything mounts, so no route of the SPA can serve a public page. A page for visitors is a second Vite entry with its own HTML (`public.html`, `src/public/`), built into the same dist; the Go webapp server needs a route for it (`/p/{key}` in `pkg/webapp/serve.go`) and Vite a dev rewrite (`publicLinks` in `vite.config.js`). Import from `lib/vue` by file path there, not the package root, or the whole component library comes along.

### A PrimeVue `Select` shows nothing for an option valued `''`

`Select` reads `''` as nothing chosen, so an option like "Any role", "None" or "Not unique" with value `''` never shows as selected and the field renders empty; inside a `<Form>` it is never selected at all, since `$formDefaultValue` treats `''` as empty. Give that option a stand-in value and map it back on change (through a computed in a form), the way the companion's `FieldsKind.vue` does (`NONE`).

### A PrimeVue `Select` bound to whole objects needs a `data-key`

Without `option-value` or `data-key`, `Select` finds the chosen option by deep equality, so an object fetched by ID next to options fetched as a list never matches when the two responses differ by a field (a list's `memberCount`), and the field renders empty while the model holds a valid ID. `CInputUserGroup` sets `data-key="userGroupID"`; a picker that keeps whole objects names its ID field the same way.

### `bg-emphasis` sets the text colour too

The tailwindcss-primeui `bg-emphasis` (and `hover:bg-emphasis`) sets `color: var(--p-content-hover-color)` as well as the background, and it sorts after `text-primary`, `text-color` and `text-muted-color`, so a text colour on the same element loses. Put the colour on a child (the label span), or the element shows the hover colour whatever class it carries.

### A test that mocks `@planetcrust/human-vue` with a fixed factory breaks when a screen gains a lib import

`vi.mock('@planetcrust/human-vue', () => ({ useX: ... }))` replaces the whole library, so the next composable a screen imports from it (`useSaveConflict`, say) fails with `No "useSaveConflict" export is defined on the mock` in every test mounting that screen — a dozen files for one lib change. Prefer `vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({ ...(await importOriginal()), useX: ... }))`, which keeps the real library behind the stubs; when a test must stay fully stubbed, a pass-through conflict is `useSaveConflict: ({ save }) => ({ run: () => save(undefined), overwrite: () => save(undefined), reload: vi.fn(), keepEditing: vi.fn(), open: ref(false), conflict: ref(null), busy: ref(false) })` plus a `CSaveConflictDialog` stub under `components`.

### A unit test sees no component CSS unless vitest is told to load it

Vitest gives every stylesheet, an SFC's `<style>` included, an empty body unless its id matches `test.css.include`, so `getComputedStyle` in jsdom reports none of a component's own rules. `lib/vue/vitest.config.ts` lists the components whose tests read styles back (`CFormSection`). Once loaded, jsdom matches sibling and scoped selectors but leaves a shorthand holding a `var()` unexpanded: `border-top: 1px solid var(--x)` reads back from `borderTop`, while `borderTopStyle` is `''`.

### An inactive PrimeVue TabPanel is not `hidden`

PrimeVue keeps every `TabPanel` of a `Tabs` in the DOM and marks the shown one `data-p-active="true"`; the others carry no `hidden` attribute. A playwright or DOM query scoped to `[role=tabpanel]:not([hidden])` matches all of them. Scope to `[role=tabpanel][data-p-active=true]`, and take `.first()` when tabs nest (the block dialog's Automation tab holds its own TAQ / workflow / script tabs).

### A static boolean attribute reaches a slot's vnode as the attribute

A slot function rendered in a test returns raw vnodes, so `<CUserAvatar with-name />` carries `'with-name': ''` in `node.props`, not `withName: true`; Vue normalises it only on mount. Assert on the attribute form, or mount the vnode.

### `makeUser` keeps four fields

The `@planetcrust/human-test-utils` user fixture returns only `userID`, `name`, `handle` and `email`; an override such as `meta` is dropped without an error. Spread what else the test needs over the result.

### A user cell wraps as its table decides

`CUserAvatar with-name` puts no white-space rule on the name. The record list's cells are `nowrap` and its columns are pinned at the cell's one-line width (`useGrowOnlyColumns`), so a `whitespace-normal` inside the avatar row shrank every User column to its longest word and stacked the name in four lines. A cell that should wrap sets `whitespace-normal break-words` on the wrapper, as the admin user list's name cell does.

### The unit suite passes over a template that does not compile

Vitest compiles only the SFCs some test imports, so a template syntax error in any other file — a stray `\'` inside a binding, an unclosed tag — leaves `dev_test_run` green and shows up only as vite's error overlay in the browser. After an edit made by script, compile the touched files: `parse` and `compileTemplate` from `node_modules/.pnpm/@vue+compiler-sfc@*/node_modules/@vue/compiler-sfc` report the same error vite would.

### A PrimeIcons glyph ignores the text size around it

PrimeVue's theme layer sets `.pi { font-size: var(--p-icon-size) }` (1rem, 15px at the 15px root), so a text class on a tile or button never reaches the glyph: `CIconTile`'s `md` tile carries `text-lg` and its glyph still measures 15px. Size a glyph with a class on the `<i>` itself, as `CIconTile`'s `xs` size does. `primeicons.css` has no font size, so searching the source finds nothing; in the browser, walk `document.styleSheets` into grouped rules (`@layer primevue`) to see it.

### Tailwind sizes are 15px rems

The root font is 15px (`styles.css`), so every rem-based utility is 15/16 of its Tailwind-docs size: `w-48` is 180px, `min-w-[12.5rem]` 187.5px. Size a box against measured content in rem at 15px, not px at 16.

### A companion flow's `rebase` is synchronous

`stores/companion.js` `apply` writes what `flow.rebase(draft, ctx, result)` returns straight into the draft without awaiting it, so an `async rebase` leaves a Promise as the draft after a failed apply. Rebase from what the apply result and the console store already hold; a flow with nothing to refetch leaves `rebase` out, and `runSteps` rolls back the steps that went through.

### Rich-text record values are sanitised on the server before they are stored

A String field with the rich-text editor goes through `server/pkg/xss/rich_text.go` (bluemonday UGC, plus `color`/`background-color` as hex or rgb and `text-align`) on write, so `<style>`, forms and a named colour like `color: red` never reach the database. A record field cannot reproduce a webapp sanitiser bug; use a value stored as written, such as a project policy `body` (rendered by `MarkdownText.vue`) or a notification description.

### Presence: the shell re-declares the tab's place

`App.vue` keeps the presence place (`screen` = `route.path`, `container`) in a `watchEffect`, which re-runs on store loads as well as navigation. A spec that forges a place through the store (`$pinia._s.get('presence').setPlace(...)`, to prove the server's read check) has it overwritten within a beat; replace `setPlace` with a no-op after the forged call (`e2e/sections/collab/same-page.spec.ts`).

### A plain text field made Markdown changes its stored text on the first edit

Opening a stored plain text in `MarkdownTextarea` writes nothing, but the first save re-serialises the whole value: `*`, `` ` ``, `~`, a `_` at a word's edge, a `[` that could open a task box or footnote and a `]` before `(`, `[` or `:` gain a backslash, `<tag>` becomes `&lt;tag>`, and `1) one` becomes a numbered list. The words shown stay the same, so every place that shows such a field must render it (`CMarkdownLine` in a row, `MarkdownText` with `:html="false"` where there is room), or the escapes show. Render text that was plain before with HTML off: a `<email>` in it otherwise vanishes as an unknown tag. `id` reaches the editing element, so `#description` locators and `fill()` keep working.

### lib/vue's console spies keep their calls from earlier tests

`lib/vue/src/test/setup.ts` re-spies `console.warn` and `console.error` before each test, and a second `vi.spyOn` on a spied method returns the same spy with its calls intact. A test asserting `not.toHaveBeenCalled()` then fails on a warning some earlier test in the file logged, and passes when run alone. Call `vi.mocked(console.warn).mockClear()` (and `error`) right before the code under test (`components/gallery.test.ts`).

### A lib block missing from `components` renders nothing when destructured

Some lib/vue blocks (`CFormSection`, `CFormGroup`) are registered globally in `plugins/primevue-components.ts` and are not in the `components` export. Adding one to `const { … } = components` in a `<script setup>` binds it to `undefined`, which shadows the global component and renders nothing, with no error; unit tests that stub or globally register it still pass. A whole form group vanished from Desk settings › Intake this way. Use a global block by its tag alone, and destructure only what another file already destructures from `components`. `client/web/unify/src/lib-components.test.js` fails on a destructured name `components` does not export.

### usePanelSave copies back only the keys named in `meta`

After a save, `usePanelSave` copies only its `meta` keys from the server's answer onto the draft; the rest of the draft stays as typed. Anything the server rewrites on save (a monitoring rule's new action IDs, which the server gives) must be listed there, or the next save sends the old values and the server rewrites them again (`MonitoringRuleRegister.vue` lists `actions`).

### A test that counts days in milliseconds fails across DST

A local-midnight range spans 30 calendar days but not 30 × 864e5 ms: a day across a DST change is 23 or 25 hours, so `(to - from) / 864e5` passes by day and fails after 23:00, and `at - 864e5` can land on the same local day. Build test dates with `setDate`/`setHours` and compare calendar days (`dayOf`, or the exact local midnight). To reproduce, prepend `vi.useFakeTimers({ toFake: ['Date'] }); vi.setSystemTime(…)` to a temporary copy of the test and run it with `TZ=Europe/Ljubljana` at a late hour within 30 days after a DST change.

### The Markdown editor is a contenteditable, and Tiptap's serializer rewrites plain text

`MarkdownTextarea` / `CMarkdownEditor` put `data-test-id` on the ProseMirror element: `fill()` works, but `toHaveValue`, `inputValue()` and `toBeDisabled()` fail with "Not an input element". Assert with `toHaveText`. The placeholder is `data-placeholder` on the empty `<p>` inside, and a disabled field renders `MarkdownText` under `<id>-preview` with no editor at all. To set Markdown from a check, run `document.querySelector(sel).editor.commands.setContent(md, { contentType: 'markdown' })`, because `fill()` types the syntax as literal text. Left alone, `@tiptap/markdown` stores `&`, `<` and `>` as entities, a line break as `"  \n"`, and a trailing `"\n\n"` after a list. `keepCharacters.ts` and the trim in `CMarkdownEditor` keep plain text byte-for-byte; the raw round trip in `CMarkdownEditor.test.ts` holds that, while the words-only round trip test does not catch it.

### TAQ and workflow lists hide disabled ones

`CResourceList` with `:states="['disabled', 'deleted']"` (the TAQ and workflow lists, admin and section alike) shows only enabled rows until the Filter popover adds Disabled. A check that makes a TAQ or workflow through the API and then looks for its row must create it `enabled: true`, or the row never appears and the wait times out with nothing on screen to say why. The agent list has only `deleted` among its states and shows an inactive agent.

### `<component :is="'button'">` renders PrimeVue's Button

A dynamic component given a string resolves it against registered components first, with the name capitalised, and `lib/vue/src/plugins/primevue-components.ts` registers PrimeVue's `Button` globally. So `:is="cond ? 'button' : 'span'"` draws a filled primary button, not a native `<button>`, and a clickable table row drawn that way comes out as a coral filled button. A literal `<button>` in a template is compiled as the native element and is safe. Pick between native elements with `v-if`/`v-else`, or use a `div` with `role="button"`, `tabindex="0"` and Enter/Space handlers. A test that only checks text misses this; assert there is no `[data-pc-name="button"]`, as `ChainTree.test.js` and `CInputExpression.test.ts` do. `CCard` builds its root with `h(tag)`, which is also safe.

### An overlay closes when its trigger's ancestors scroll, a Playwright click included

PrimeVue overlays (`Popover`, menus) hide on any scroll of an ancestor of their target, so a trigger scrolled into view by its own click closes what it opened and looks dead (`CFormList` overflows below ~1600 px); fix the container. Playwright scrolls an off-screen element into view and clicks it in the same frame, and the scroll event arrives a frame later, so the popover opens and closes about 20 ms after. Its options are then "not stable" or never found. Scroll first and let two frames pass: `await el.scrollIntoViewIfNeeded()`, then `page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))`, then click (`e2e/sections/admin/labels.spec.ts`). Focus a field inside a popover with `focus({ preventScroll: true })` for the same reason.

### The agent editor's Save does nothing for an agent without a model

The agent editor validates a provider and a model before saving. An agent made through the API without `execution.model` shows the editor normally, but Save only raises a form-errors toast and sends no request. A check that edits an agent must create it with `execution: { model: { llmProviderID, model } }` (`e2e/sections/collab/sweep-builders.spec.ts`).

### The project event log reads a resource's name out of the log's description

`nameOf` (`sections/project/config/changelog.js`) takes an entry's description after its first word as the resource's name, so a description that doesn't follow `<verb> <name>` shows as a made-up name ("Workflow run completed" read as `Workflow "run completed" run`). An entry whose resource has no ID (`automation:workflow`, `system:notification`) gets no name; any other new action-log description has to follow the convention, or the feed and the Cause and effect chain will misread it.

### `mountWithContext` leaves PrimeVue's globals unregistered

The unify test helper (`@planetcrust/human-test-utils`) provides the APIs, i18n and stores, but not the PrimeVue components `main.js` registers globally. A view that uses `InputText` or `Button` without importing them renders them as unknown elements: `<inputtext value="…">`, so `.element.value` is `undefined`. Read `.attributes('value')` instead. `Button` falls back to a native `<button>`, so clicks still work. A full editor mount also needs `primevue/useconfirm` mocked (`useDraftGuard` asks for it) and its role, user and date inputs stubbed (`AuthClient/Editor.test.js`).

### A CEditorSection's DOM id is `section-<id>`, not its `id` prop

`<CEditorSection id="theme">` renders `id="section-theme"` (`lib/vue/src/components/editor/CEditorSection.vue`), so `document.getElementById('theme')` finds nothing and a scroll to a `#theme` hash silently does nothing. Look sections up as `section-${id}`, or by `[data-editor-section="<id>"]` (`sections/admin/views/ui/Appearance/Index.vue`).

### The admin event log table has no spare width at 1280px

At the e2e viewport (1280×720) the Admin › Event log table is already at its narrowest, so anything that widens a column's minimum, such as an icon or an unbreakable word in a description, makes the table scroll sideways. `event-log-chain.spec.ts` fails with `scrollWidth - clientWidth` above 1, while a 1440px screenshot looks fine. Text in the Event cell wraps anywhere (`whitespace-normal [overflow-wrap:anywhere]`); keep it that way when adding to the cell. `CEntityTag` sets `break-words`, which does not lower a column's minimum, so the Project column's tag gets `[&_span]:[overflow-wrap:anywhere]` from outside; a long e2e project name overflowed the table by 50px without it.

### Full-page e2e shots of the desk can come back blank

`shot()` in `e2e/fixtures.ts` takes a `fullPage` screenshot. In `service-desk.spec.ts` several shots of desk lists (`service-desk-triage`, `-major`, `-overview`, `-approvals-every`) are the boot splash, 13 KB, even right after an assertion on the page passed, while ticket shots come out whole. For a demo picture of a desk list use `dev/agent/verify-ui.mjs` on the path instead.

### A notification's `config` is keyed by its kind on the wire

The API sends `config: { simple: { title, link } }` (keyed by `kind`), and `system.Notification` (`lib/js/src/system/types/notification.ts`) unwraps it to `config.title`. A mocked `/api/system/notification/` response written in the unwrapped shape renders rows with no title and no link, and nothing fails until a test reads the text.

### A section sidebar's content is unmounted while it is folded

`CSidebar` is a PrimeVue `Drawer`, which renders its content only while visible. A `<Teleport>` aimed at an element inside a section's sidebar therefore loses its target whenever the sidebar folds, or on a first visit to a section whose sidebar starts folded. The page then throws `Cannot read properties of null (reading 'emitsOptions')` and stops rendering half-way. Put the content in the sidebar component itself, sharing state through a store or a composable (the Assistant's conversation list is `CAgentConversations` over `useConversationList`), never a teleport from the page. For the same reason, data a view needs loads in the view, not in its sidebar.

### A DataTable's `row-class` is a function, never a string

PrimeVue's `DataTable` calls `rowClass(row)` for every row, so `row-class="cursor-pointer"` throws `this.rowClass is not a function` and the list renders nothing. Pass `:row-class="() => 'cursor-pointer'"`, or `:row-class="r => …"` when it depends on the row. A unit test that mounts the list with `DataTable` registered (`global: { components: { Column, DataTable } }`) catches it; one that stubs the table does not.

### A `width: 100%` column under `useGrowOnlyColumns` grows on every refetch

The composable measures natural widths with the table at `max-content`, where a percentage column reads wider than its content, and holds that as the column's min-width — RecordListBlock's stretched last column gained 60px per sort. Any column given a percentage width must be passed as `flexible`, so it is never held.

## An open custom app keeps the declaration it opened with

`AppView` reads an application's page and declaration once, when the route
opens it; saving the app's settings in an editor does not reach a tab that
already shows it. A report of an app that "still asks" after its ask setting
was set to never is, first, a page opened before the save: reload it before
debugging the consent gate (`host.js` `consentGate`, held by
`gotchas.spec.ts`'s ask-mode cases).

### FullCalendar 7 is styled through its theme's variables and content slots

The Calendar block runs FullCalendar 7 with the Forma theme. Its classes are
hashed atomics (`fc-forma-lNM`), so a selector aimed at one breaks on the next
release: colour it through the `--fc-forma-*` variables (mapped onto PrimeVue
tokens in `CalendarBlock.vue`, which is why dark mode follows the app) and
shape an event through the `eventContent` slot. The theme tints an event
itself from its `color`, so pass the plain feed colour. Names v6 code reaches
for are gone and fail silently: `slotLabelFormat` is `slotHeaderFormat`, event
`backgroundColor`/`borderColor`/`textColor` are `color`/`contrastColor`,
`classNames` is `className` and reads back as one joined string, and
`updateSize()` no longer exists (the calendar resizes itself). In a month grid
a timed event draws as a dot unless `eventDisplay: 'block'` is set at the top
level; set inside `views.dayGridMonth` it is ignored.

### An editor's rail item scrolls to a section; a view replaces the page

`CEditorSections` marks a section's rail item `[data-editor-sections-item="<id>"]` and a whole-pane view's (History, Inspect, Usage) `[data-editor-sections-view="<id>"]`. A spec that clicks `data-editor-sections-view="knowledgeBase"` waits for an element that never exists; the agent editor's Knowledge section is `data-editor-sections-item="knowledgeBase"` and its card `[data-editor-section="knowledgeBase"]`.

### A list sorted by a column the server cannot sort fails whole

The REST list of a resource refuses a `sort` naming anything its model does not mark sortable (`could not generate order expression for KnowledgeBase: invalid column name: title`) and returns no rows, and a picker that swallows the error shows an empty list. `CInputKnowledgeBase` asked for `title ASC` and so never showed an agent's topics. Sort a short list in the browser, or make the column sortable in its `.cue` model; and sync a picker's selection from its `modelValue` with `immediate`, so a failed list does not hide what is already chosen.

### A file fetched as a blob comes back as one even when refused

The API answers a refusal with HTTP 200 and an `{"error":…}` body, a file-returning endpoint such as a template render included, so `api().get(url, { responseType: 'blob' })` resolves with a Blob holding that JSON, and an `<img>` given its object URL just shows nothing. Check the Blob's `type` for `json` before using it, as `useChatStore`'s `fetchFile` does. Give the Blob a type of your own choosing as well (`safeFileType`): an object URL of an HTML or SVG file opened in a tab runs in the webapp's origin.

### A bell's link in a worktree points at the API's port

`weburl` builds absolute links from the server's own base, so in a worktree a bell or email link reads `http://localhost:<api port>/…`, which serves a blank page; the webapp is on vite's port. In production both share an origin and `useOpenNotification` routes the link in place. To check where a link goes in dev, compare its path, not its origin.

### An icon-only button in the top bar renders too tall

`CTopbar` makes every direct child of `#topbar-tools` a wrapping flex row (`.tools-wrapper > *`). A PrimeVue icon-only `Button` teleported there as a direct child wraps its hidden `::after` spacer onto a second line and grows from 33px to 46px, pushing the whole bar down. Teleport one wrapper (`<div class="flex items-center gap-2">` or a `ButtonGroup`) and put the buttons inside it.

The title side has the same trap from `#topbar-title`'s `whitespace-normal break-words`: an icon-only `Button` anywhere under it stacks that spacer into a 72px column. Give the button `whitespace-nowrap`.

### The namespace list has two script blocks and no unit test that mounts it

`compose/views/Namespace/List.vue` opens with a plain `<script>` (module-level state) before `<script setup>`. Code appended to the first block cannot see the setup bindings; the screen then renders blank under the top bar with no console error, and the unit suite stays green because nothing mounts the list. Add to the `<script setup>` block, and open `/compose/namespaces` in the browser after any change there.

### `CSegmented` puts its test ID on each button, not on its root

`:test-id="x"` gives every option button `data-test-id="x-<value>"`; the root gets nothing. A spec that waits for `[data-test-id="x"]` finds no element. Pass `data-test-id` as well when the whole control has to be found.

### A Markdown link already opens in a new tab; a click handler decides

`renderMarkdown` (`lib/js/src/markdown.ts`) gives every Markdown link `target="_blank"` and the purifier adds `rel="noopener noreferrer"`; a raw HTML `<a>` keeps no target. Where a link opens in place despite that, a click handler is cancelling it (`handleInternalAnchorClick` pushes the router for this app's routes). A test asserting `target="_blank"` on a Markdown link passes either way: assert the click is not cancelled and the router not pushed, or use a raw `<a>`.

### Playwright turns the back/forward cache off; Chrome names what blocks it

Playwright launches Chromium with `--disable-back-forward-cache`, so a page never comes back from the cache in a spec. To see whether it could, launch with `ignoreDefaultArgs: ['--disable-back-forward-cache']`, listen to `Page.backForwardCacheNotUsed` on a CDP session, leave for another origin and `goBack()`: `notRestoredExplanations` lists the reasons. `BackForwardCacheDisabledForDelegate` and `BrowsingInstanceNotSwapped` come from the harness. The webapp's open realtime `WebSocket` keeps every page out (backlog `bc880d758`).

### A `compose.Record` refuses a module with no fields

`new compose.Record(module, raw)` throws `invalid module used to initialize a record` unless the module has a non-empty `fields` array (`isModule` in `lib/js/src/compose/types/record.ts`). A store test that seeds the module store with `fields: []` sees every `recordStore.list()` fail; give the fixture module one field.

### `new URL('./x', import.meta.url)` is not a file URL in unify's unit suite

A unify test reading a source file with `readFileSync(new URL('./App.vue', import.meta.url))` fails to load with `The URL must be of scheme file` and reports "no tests". Resolve the path as `ui-ratchet.test.js` does: `join(dirname(fileURLToPath(import.meta.url)), 'App.vue')`.

### A heavy lib/vue widget is a `defineAsyncComponent`, so it is not there on the first render

`CChart`, `CCodeEditor`, `CRichTextInput`, `CMarkdownEditor`, `CInputLocation`, `CMap` and `CInputExpression` are exported as async wrappers, which keeps echarts, CodeMirror, tiptap and leaflet out of the entry chunk. `client/web/unify/entryBudget.js` fails `vite build` when one gets back in. Import a new heavy widget the same way, never statically from a file the shell reaches. A unit test that reads the widget right after `mount` finds an empty slot, and a name stub (`stubs: { CRichTextInput: … }`) only applies once the module has loaded. Await `(Widget as any).__asyncLoader()` in a `beforeAll` and it renders on the first pass (`CFieldStringEditor.test.ts`). A test that mocks `@planetcrust/human-vue` must list `CInputExpression` in its `components`, since it is no longer registered globally. A chunk's size in a Rollup hook is final only in `writeBundle`: Vite adds its preload map in `generateBundle`, about 15 kB on the entry. Inside lib/vue, `import CChart from '../chart/CChart.vue'` skips the exported wrapper and puts echarts back in the entry; declare `const CChart = defineAsyncComponent(() => import('../chart/CChart.vue'))` there too. An automatic stub of such a local wrapper (`stubs: { CChart: true }`) declares no props, so `props('chart')` reads `undefined`: stub it as `{ name: 'CChart', props: ['chart'], template: '<i />' }`. A test that reads the real child awaits `vi.dynamicImportSettled()` and then `flushPromises()`.

### `CMap` sizes from its parent, and a bare attribute on a `<slot>` is an empty string

`CMap`'s root is `relative`, so `class="absolute inset-0"` on it loses to its own class and the map draws as an empty box: put the height on a wrapper and give `CMap` `w-full h-full` (`chat-views/CRecordMap.vue`). A Leaflet map that fits its pins keeps its centre when its box is resized, so a fit made at one width cuts pins off at another until it is fitted again. A slot prop written bare (`<slot name="map" strip />`) reaches the slot's content as `""`, which is falsy: write `:strip="true"`.

### `temporal-polyfill` is imported nowhere in our source and still needed

FullCalendar 7's `@full-ui/headless-calendar` imports `temporal-polyfill/fns/*` at runtime, and `@fullcalendar/vue3` declares it a peer. A search of `src/` finds no importer, but dropping it from unify's `package.json` leaves the Calendar block on whatever pnpm auto-installs. It loads with the calendar's lazy chunk, not at boot.

### Moment loads on demand; a DateTime field formats as null until it has

`fmt.*` and the DateTime field read dates through `formatting/parse.ts`, which reads input as `moment(input)` did. Moment is fetched by `import()` only for a field with a stored `format`, `outputRelative`, or a value in none of the stored shapes: `field.needsMoment(value)` says which, `formatValue` returns null until `field.loadMoment()` resolves, and `CFieldDateTimeViewer` re-renders when it does. A new static `import moment` reachable from `lib/js/src/index.ts` fails `boot-imports.test.ts`.

## A test's click is lost when the system clock steps back

Vue ignores an event stamped earlier than its listener was attached, and `@vue/test-utils` stamps a triggered event with `Date.now() + 1`. Where the wall clock is corrected by stepping back (WSL2 does it by about 0.6 s every half minute), a `trigger('click')` right after `mount` does nothing: the handler never runs and the test fails on whatever the click should have changed. It shows as a different unit test failing in each full run and passing alone. Both test setups call `useSteadyClock()` from `lib/test-utils/src/clock`, which keeps `Date.now` from going back; a test that replaces `Date.now` itself (`vi.spyOn(Date, 'now')`) is outside it. To see whether a machine does this, compare `Date.now()` against `performance.now()` in a loop for a minute.

## Checking browser error reporting locally

The webapp reports errors only when config.js carries `window.SentryDSN` (the server writes it from `SENTRY_WEBAPP_DSN`), and the dev config.js never does. To see it work, set it from the browser before the app loads (`page.addInitScript(d => { window.SentryDSN = d }, 'https://key@sentry.example.com/1')` in a `drive.mjs` suite) and catch the requests with `page.route('https://sentry.example.com/**', …)`. The first load after `@sentry/browser` enters a checkout fails with "the app never mounted": vite is preparing the package and reloads; run it again. Sentry's `BrowserSession` integration is filtered out on purpose: left in, it sends a "session" message for every page view.

## A date-only test passes in any zone east of UTC

`new Date('2026-09-30')` is UTC midnight, so formatting it in local time shows the 30th everywhere east of Greenwich and the 29th west of it. A test that compares the rendered day passes on a CET machine whether or not the code pins `timeZone: 'UTC'`; run it with `TZ=America/Los_Angeles npx vitest run …`, or spy on `toLocaleDateString` and assert the options it got (`CFieldDateTimeViewer.test.ts`).

## Grammarly skips small fields and ProseMirror editors

The Grammarly extension attaches only to a textarea or contenteditable at least 35px tall and 250px wide (`MIN_INIT_REQUIRED_FIELD_HEIGHT` / `isMinSize` in its `Grammarly.js`), measured as `clientHeight`/`clientWidth` when the field is first seen, so a one-row borderless textarea (about 23px) never gets it. No attribute lifts that floor: make the field itself taller (padding counts; `CChatComposer` takes it back out with a negative margin). It also skips any `class="ProseMirror"` editor unless the editor carries `data-enable-grammarly="true"`; `data-gramm="false"` or `data-enable-grammarly="false"` turns it off. The rules are readable in the public extension package (Chrome Web Store id `kbfnbcaeplbcioakkpcpgfkobkghlhen`); look for `ruleName:` in `src/js/Grammarly.js`.

## A chat reply is as wide as what it holds

An assistant reply bubble (`.chat-reply`, `max-w-[92%]`) sizes to its content, so a view inside it has the width of its widest fixed thing: a chart (a canvas with no width of its own) shrinks to its header under a one-line reply and cuts its value labels, and a percentage `min-width` does not help, since a cyclic percentage counts as 0 while the bubble measures. A view that needs room carries a zero-height spacer with a fixed width and `max-w-full` (`h-0 w-[28rem] max-w-full` in the chart views); a view that should not stretch gets a fixed `width` with `maxWidth: 100%` (`tilesWidth` for metric tiles). ECharts' `containLabel` leaves bar value labels out, so the grid's `right` has to make room for the longest one.

A dot at the end of a sparkline drawn with `preserveAspectRatio="none"` turns into an ellipse as a `<circle>`; a zero-length `<line>` with `stroke-linecap="round"` and `vector-effect="non-scaling-stroke"` stays round (`CMetricTiles.vue`).

A tile grid of `repeat(auto-fit, minmax(…, 1fr))` with a least width leaves an empty cell whenever the count does not divide by the columns that fit (three tiles in a 400px reply, five as rows of three). The metric tiles are a wrapping flex row instead, each tile's `flex-basis` switching from `100% / n` to `100%` once the row is narrower than n least widths, `max(calc(100% / n - 1px), min(100%, calc((n × least − 100%) × 999)))` (`tileFlex`): no container query, and a short last row is shared by its tiles. To see a view at phone width, hold `[data-test-id="chat-views"]` at a fixed `width` in a stubbed conversation, as the `headline figures` test in `assistant-views.spec.ts` does.

## A link inside a PrimeVue table row does not click the row

PrimeVue's DataTable skips its `row-click` when the click lands on a link or button inside the row, so a chip that opens something else (`CLinkChip` in a chat table) never also opens the row's record, with or without `.stop`. A test that removes the `.stop` stays green for that reason; the e2e that counts popups (`assistant-views.spec.ts`) is what shows one opens, and the jsdom render test cannot. A new tab opened with `noopener` starts signed out and lands on `/auth/callback`: read the popup's URL on its `popup` event, not after it loads.

## A struck-through cell does not strike its chip

`text-decoration` set on a parent stops at an atomic inline box, so a `line-through` or a text colour on a table cell skips a `CLinkChip` (`inline-flex`, its own `color`) inside it. Style the chip's `.link-chip-label` through `:deep()` instead, as the change preview's Now and After columns do (`CRecordChangeView.vue`); a wrapper's `font-normal` (`CRecordValue`) also beats an inherited weight, so set it on the label too.

## A client ID before a password field autofills as a login

A text input followed by a `type="password"` one reads to the browser as a sign-in form, and it fills a saved email and password into a client ID and secret. The ID takes `autocomplete="off"` and the secret `autocomplete="new-password"`, the one value Chrome's password manager does not fill (it ignores `off` on a password field). PrimeVue's `Password` puts attributes it is given on its wrapper `div`, not the `<input>`: pass them as `:input-props="{ autocomplete: 'new-password' }"` (`OAuthApps.vue`). A jsdom test sees the real `<input>` only with `PrimeVue` installed and `InputText`/`Password` registered; otherwise it renders an `<inputtext>` tag that passes any attribute through.

## `userCreate` refuses a user without a group before it sends anything

The generated `$SystemAPI.userCreate` throws `field userGroupID is empty` when `userGroupID` is missing, so the request never reaches the server and a unit test that mocks `userCreate` stays green. Pass `userGroupID: '0'` for "no group": the server then places the user in the default group (`placeInDefaultGroup` in `server/system/service/user.go`), the way the admin user editor and the welcome wizard's team step do. Only a browser run without a mocked client, or a drive check that lets the client run, shows the refusal.

## A screen's bottom bar carries `data-bottom-toolbar`

The right sidebars (`.right-sidebar`, `useTheme.ts`) run to 0.75rem above the window's bottom edge, and stop the same gap above a bottom bar only while the page holds an element with `data-bottom-toolbar` (`:root:has(...)`, which reserves 64px for it). `CToolbar`, `CEditorActions` and the compose record toolbars carry it; a hand-built bar at the foot of a screen needs it too, or the sidebars cover it. Under 640px a sidebar is the whole screen whatever the page holds. The TAQ builder's reference panel sets `zIndex: 51` inline, so on a phone it opens over the config panel instead of under it.

## A link to another view is `CNewTabLink`; a button takes `target` and `c-new-tab`

`target="_blank"` on a router link (or a PrimeVue `Button as="router-link"`) is enough: the router leaves that click to the browser. `CNewTabLink` adds the `c-new-tab` class, whose `::after` draws the ↗; a labelled button takes the class itself, and one whose icon is already `pi-external-link` does not. A unit test without PrimeVue registered renders `<Button>` as a native `<button>` with every prop stringified (`to="[object Object]"`): stub `Button` with a `to` prop to assert the route. One link can lead in two directions: MCP History's Article 12 trace goes to Admin's event log from Admin (new tab) and to the project's own log from a project (same tab).

## `InputNumber` writes its value after its `@blur` listeners

PrimeVue's `InputNumber` emits `blur` first and only then writes the parsed text to the model, so a `@blur` handler that changes the value is overwritten by what was typed. A handler that corrects the value on leaving waits a tick first (`clampRefreshRate` in the page builder). A jsdom test sees the order only with `PrimeVue` installed and the real `InputNumber` and its inner `InputText` unstubbed; a stubbed field shows the handler's value and stays green.

## A native event dispatched under fake timers can miss a Vue listener

Vue's DOM listener skips an event whose `timeStamp` is earlier than the moment the listener was attached, and under `vi.useFakeTimers()` the attach time comes from the faked clock, which a test that advanced it has pushed ahead of the event's real timestamp. The listener silently does not run: `dispatchEvent` returns, `defaultPrevented` is set by a listener attached before the clock moved, and a counter in the handler stays 0. A test that dispatches clicks or submits and asserts a handler ran mounts on real timers (`vi.useRealTimers()` before `mount`), as the page builder's `BlockPreview.test.js` does.

## A toggle card's description is capped at 100 characters, mockups included

`toggle-descriptions.test.js` reads every `CInputToggleCard` `:description` key from the English bundle and fails one over 100 characters; anything longer goes in the card's `hint`, shown on hovering its question mark (`input.intent.md`). A mockup drawn with a paragraph on a toggle cannot be built as drawn: draw the toggle with one sentence and the rest as its hint.

## A sandboxed attachment PDF shows blank in a frame

The server serves compose, system and messaging attachments inline with `Content-Security-Policy: … sandbox`, and a browser will not show a sandboxed PDF in an `<iframe>` from its address: the frame stays white with no error. Fetch it into a blob first and frame the blob URL, as `useSignedFiles` (compose) and `useChatStore.fileURL` (messaging) do; pictures show fine from their signed address. Headless Chromium never draws a PDF at all, so a white frame in a `drive.mjs` or `dev_ui_verify` screenshot proves nothing either way: check the blob's type (`(await fetch(src)).blob()`).

## A computed over `useSlots()` keeps its first answer

Slots are not reactive, so `computed(() => !!slots.subtitle)` is evaluated once: a slot passed behind a `v-if` that turns true later (a caption that appears once a file's name loads) is never drawn. Read slot presence in the template or a plain function, as `CEntityLabel`'s `hasSubtitle()` does.
