---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useNamespaceStore.js
  - lib/vue/src/stores/useModuleStore.js
  - lib/vue/src/stores/useRecordStore.js
  - lib/vue/src/stores/useChartStore.js
  - lib/js/src/compose
touched-by:
  - client/web/unify/src/sections/taq/components/builder/form/inputs/registry.ts
  - client/web/unify/src/sections/admin
  - client/web/unify/src/sections/compose
  - lib/vue/src/components/field/editors
tests:
  - lib/vue/src/components/input/CInputCorredorScript.test.ts
  - lib/vue/src/components/input/CInputModuleField.test.ts
  - lib/vue/src/components/input/CInputPickers.descriptions.test.ts
  - lib/vue/src/components/input/CRichTextInput.extensions.test.ts
  - lib/vue/src/components/input/CMarkdownEditor.test.ts
---

# Shared input components

## Intention

App-agnostic form controls shared by every section: entity selectors that own
their own fetching, and generic primitives. All are v-model components
(`modelValue` in, `update:modelValue` out) unless noted. None declares a
`value` prop or an `input` emit, so `:value` + `@input` compiles and renders but
is inert both ways: the value never displays and the handler never fires. Only a
round-trip (set, save, reload, read back) proves a picker is wired. `index.ts`
is the public surface; the CForm\*/CEditorActions scaffolding is imported by
path.

## Map

- Selector contract: v-model holds the entity ID (string), or an array of them where the selector offers `multiple`; props `placeholder`, `disabled`; options are self-fetched with search.
- A dropdown option is two lines wherever the resource carries a description: the name, then the description muted beneath it, guarded so an option without one stays a single line. Agent, Chart, KnowledgeBase, LLM, Module, Namespace, Role, UserGroup and Workflow read it from `meta.description`; CorredorScript from a top-level `description`; TAQ (NgAutomation) from a top-level `description`. `CInputPickers.descriptions.test.ts` is the sweep that holds the set together.
- `CInputUser`, `CInputRole`, `CInputUserGroup`, `CInputAgent`, `CInputLLM`, `CInputLabel`, `CInputKnowledgeBase` — SystemAPI-backed selectors (User/Role/UserGroup support exclusion lists; Role offers bypass roles unless `excludeBypass`; User/Role support a `multiple` mode rendering picked entities as chips; User draws every option, the picked user and each chip as avatar + name (`CUserAvatar with-name`; `showAvatar` turns it off), and hands an `option` slot to its dropdown so a caller can render the option its own way without replacing the selector; User's `users` offers exactly those IDs, each read on its own (`userRead`) and filtered as typed in the browser, since a project member may read the people they work with but not search everyone, and an empty list offers nobody; Label/KnowledgeBase can create inline).
- `CInputLLM` offers the active LLM providers an agent can run on: a dedicated guard provider (`isGuard`) is left out. It emits `loaded` with how many it offers once the list has come back, and nothing when the list fails, so a host can tell "none exist" from "cannot see them".
- `CInputModel` — model selector scoped to an LLM provider (SystemAPI).
- `CCodeEditor` — CodeMirror over whatever a view keeps as code: `language` is `html`, `json` or plain text, and `read-only` both refuses the change and stops the element taking the keystroke, so what is shown is what the document holds. Language and read-only are fixed when the editor is built, so changing either rebuilds it. Syntax colours follow the app's theme (`currentTheme`) as it switches, and a dark theme marks the editor dark for its cursor, selection and brackets; `dark` instead forces One Dark whatever the app shows. Used by the template editor and by the application editor's custom app page. `assist`, an array of CodeMirror extensions fixed when the editor is built, turns on suggestions — the language's own and whatever the extensions add — with their tooltips placed in the body, and Escape that closes the suggestions or leaves a written call's fields stops there rather than reaching a dialog; without it the editor suggests nothing, as the template editor does. `insert(text)` writes at the cursor, indenting later lines like the line it lands on.
- `CInputTAQ`, `CInputWorkflow` — AutomationAPI-backed selectors.
- `CInputCorredorScript` — manual `system` Corredor server scripts the caller may run (SystemAPI automation list); the value is the script name, and the Select is editable so a name that is not listed (a script deployed later, or one the caller cannot list) can still be typed. It declares no `options` prop: step forms pass `options=[]` to every input, which would otherwise replace the fetched list.
- `CInputNamespace`, `CInputModule`, `CInputChart` — store-backed compose selectors (module/chart scoped by `namespaceID` prop). `CInputModule` treats `NoID` (`'0'`) as unselected, so a fresh block never fetches module `'0'`.
- `CInputRecord` — record selector; needs `namespaceID` + `moduleID`, label via `labelField`/`recordLabelField`, narrows with `prefilter`/`queryFields` (ComposeAPI + record/module stores).
- `CInputSelect` — the PrimeVue Select wrapper, and with `multiple` the MultiSelect one (the value an array, chosen values shown as chips unless `display` says otherwise): `options` (objects, or plain values that are their own label), `optionLabel`, `optionValue` (unset, the value is the whole option), `loading`, `showClear` (off unless asked), `hideSearch`. Other attributes reach the PrimeVue select; a caller's `pt` is merged over the label and option wrapping, and `#value`, `#header`, `#footer` and `#empty` pass through. An option and the chosen value are drawn the way the item looks elsewhere, by `optionLook`: `plain` a glyph before the label, `tile` a soft `CIconTile` in the option's hue with its label (`CEntityLabel` `sm`), `chip` a `CTypeChip` for a type or kind, `pill` a `CPill` in its tone for a status. Icon, hue, tone and a muted list-only count are read through `optionIcon` / `optionHue` / `optionTone` / `optionCount`, each a key or a function; the placeholder stays plain and labels wrap. In a multiple select each chosen value is drawn in the look with a remove button, the `plain` look keeping PrimeVue's chip and `tile` a rounded chip with the glyph.
- `CInputSearch` — search text box used by CResourceList; plain v-model.
- `CInputSwitch` / `CInputToggleCard` — boolean toggles (inline label with yes/no words vs. a setting's toggle: a card when it has a description, one row the height of an input when it has none; as tall as its content, never stretched to a neighbour in a grid row).
- `CInputSwitchInline` — a switch with its label beside it, for a layer or filter shown or not in a toolbar or row; `testId` lands on the label, which toggles it.
- `CCheckbox.vue` — one option to tick: the box, its label at body size (clickable, wrapping) and an optional `hint`; bound to a boolean, or to an array when given `value`. The id is generated unless `inputId` is given. Layout classes go on the row, every other attribute (test id, `true-value`, `aria-label`) on the box, so a table cell can carry a label-less box named by its column.
- `CInputChoices.vue` — several options of one thing under one `CFormGroup` label: a radio list by default, `multiple` ticks values into an array, `flags` ticks the boolean keys of one object, each option naming a key, written in place (bound with `:model-value`, since the object is not replaced). Options are objects read through `optionLabel` / `optionValue` / `optionHint` / `optionDisabled` / `optionTestId`, or plain values that are their own label; an option's input id is the group id and its value when the value is a plain word. The `#option` slot draws a label its own way; `cards` draws each option as a `CChoiceCard`; `buttons` draws each as a bordered answer button in a wrapping row (`layout="column"` stacks them, `layout="grid"` lays them in columns at least 16rem wide, or with `columns` (2–4) that many side by side from md up and one on a phone, for a short scale read across; a grid's buttons stretch to their row's tallest and read from the top), the chosen one in the primary border and `bg-highlight` as a chosen `CChoiceCard` is, with an icon (`optionIcon`) and a muted hint, for answering a question in a form. Pick-one buttons are a radio group, arrow keys moving the choice, and nothing is chosen while the value matches no option; `clearable` lets a second press on the chosen one clear it to null. With `multiple` or `flags` each button toggles as a checkbox.
- `CChoiceCard.vue` — one choice as a bordered card: a checkbox (bound to a boolean, or to an array when given `value`) or a radio (`type="radio"`, chosen when its model equals its `value`), its name (default slot or `label`), a `hint` line and a `#note`, wrapping, never truncated. The box and text are one `label`, so the card ticks from anywhere but `#end`, which sits beside the label (a pill, a button) and stays out of its accessible name. Chosen is the primary border and `bg-highlight`, theme-aware; disabled dims the whole card. Single cards serve rows that save on each tick or carry an action; a list picking from one set is `CInputChoices` `cards`.
- `CSegmented.vue` — a segmented switch: one value out of a short row of options on a grey track, the chosen one a raised white tab; a view or scope switch (Cards / List, a time range, a mode). Options are objects read through `optionLabel` / `optionValue`, each with an optional `icon`, `count` and `disabled`; the value may be any type, picking never clears it, and arrow keys move the choice. Each option is tested as `<testId>-<value>`, `''` or null as `<testId>-all`. A radio group to assistive tech; `fluid` fills its width and wraps long labels; the `#option` slot draws an option its own way. Segments are 32px tall; `size` `medium` makes them 28px (a chat report's Chart / Table switch) and `small` 20px, as tall as a type chip, in smaller letters, for a card's header row.
- `CItemTileInput.vue` — the one picker for a resource's tile: an icon from `ITEM_ICONS` and a palette colour, both optional, over `CInputIconColor`, which sets the icon grid and the colours side by side only where the picker itself is at least 34rem wide and stacks them otherwise, so a narrow pane or panel never squeezes them into two columns. `colorNeedsIcon` greys the colour until an icon is picked; `noneIconLabel` / `noneColorLabel` name what picking none draws where that is not the kind's own (a room's initials); each "none" choice is shaped like its neighbours and marked by a crossed circle (`pi pi-ban`): a solid-bordered box among the icons, the circle itself filling its swatch among the colours; muted, or in the selection's colour while picked; icons and swatches rise 2px with a soft shadow on hover only (the rise under `motion-safe`), never scaled, and their rows keep 2px of inner room so the risen ones are not clipped, titled with `noneColorLabel` (by default "No colour: icon only"), never a filled dark circle. The app's `ItemTileInput` forwards to it, so every editor offers the same list.
- `CInputTags.vue` — short free-text values as removable chips inside an input field (PrimeVue `AutoComplete` `multiple`, no typeahead), so it looks like the inputs beside it, grey when disabled included: Enter, comma or leaving the field adds the trimmed entry once; Backspace in an empty input removes the last; disabled drops the remove buttons and the placeholder. Tested as `<testId>`, its input as `<testId>-input`.
- `CFilterChips.vue` — a row of pill filters narrowing a set of items: options `{ key, label, icon?, dot?, count? }`, the chosen ones filled primary, wrapping; one key, or an array with `multiple` toggling each. Each pill is `aria-pressed` and tested as `<testId>-<key>`, the empty key as `<testId>-all`.
- Which yes/no control: a `CInputToggleCard` for one setting that changes how the thing behaves, with a description only when the label does not say what changes — one sentence of at most 100 characters, any further detail in its `hint`; a `CCheckbox` row under a group label, or `CInputChoices` `flags`/`multiple`, for several options of one thing; a `CInputChoices` radio list to pick one of a few; a bare switch only inline in a list row or toolbar. A boolean value typed into a form (a run argument, a parameter) is a `CCheckbox`.
- `CInputDateTime` — date/time picker (`showTime`, `timeOnly`, `onlyDate`, min/max), and the only place a PrimeVue `DatePicker` is bound. The picker understands `Date` values only: a string shows no time until the first pick and, with `show-time`, throws `Invalid arguments` on mount. So this component converts once, and `value-type="string"|"date"` sets what it emits. A compose DateTime field's `options.format` is display-only (viewers honour it, the editor keeps PrimeVue's one format).
- `CInputDuration` — a length of time picked, not typed: a dropdown of the field's `presets` (Go durations, shown in words in the viewer's language through `Intl.NumberFormat`), an optional empty choice under `emptyLabel` ("No limit", "Default (10 minutes)"), and Custom…, which puts an amount and a unit (seconds, minutes, hours, days) in a row under it. It stores and emits Go duration strings, a day as `24h`; a stored value matching a preset in length shows as that preset, any other opens as Custom in its largest whole unit, and one it cannot read is named under the field. Nothing is emitted on load. Tested as `<testId>-choice`, `-amount`, `-unit`, `-unreadable`. The parsing and wording live in `duration.ts`.
- `CInputSchedule` — a repeating schedule built rather than typed: Minutes / Hourly / Daily / Weekly / Monthly on a `CSegmented` that fills the field's width and wraps in a narrow panel, then every-N, the days of the week (Monday first, named in the viewer's language) or the day of the month, and a time. It stores and emits a five-field cron expression in the server's time zone (`pkg/scheduler`), and reads one out of the `{ label, value }` option a form host such as the TAQ builder hands over; one the builder cannot show (a yearly date, hour ranges) opens as the expression itself, and "Edit as cron expression" switches any other there and back without changing it. Under it, the expression in words through `cronstrue` (loaded on first use, in the viewer's language where cronstrue has it) and "server time", or why the server would refuse it. The last day of a weekly schedule cannot be unpressed. Nothing is emitted on load. Tested as `<testId>-mode-<mode>`, `-every`, `-minute`, `-day-<0..6>`, `-day`, `-time`, `-expression`, `-reading`, `-toggle`. The parsing and writing live in `schedule.ts`.
- `CInputColorPicker`, `CInputLocation` (map dialog geometry), `CInputFile` + `CFileDropZone` (attachment upload, its files a `CFileList`; `webcam` adds a Take photo tile beside the drop zone that opens `../webcam/CWebcamDialog`, whose photos are checked and staged like any dropped file; `previewStyle` sets the surface the preview sits on, e.g. the theme's sidebar colour), `CRichTextInput` (tiptap editor + emoji, `submitOnEnter`; carries `data-enable-grammarly="true"`, as `CMarkdownEditor` does, since Grammarly leaves a ProseMirror editor alone without it; `mentionSource(query)` turns on `@` mentions, stored as `span[data-type="mention"][data-id]`, the shape the server's sanitiser keeps and reads; Enter picks from an open list instead of submitting; the list (`mention/MentionList`) and the chip in the editor (`mention/MentionNode`, a node view) show each person as their avatar beside their name, the avatar read from `useUserStore`; the node view is how the chip is drawn while writing, never what is stored; `borderless` drops the outer border and toolbar divider for an editor sitting flush in a card).
- `CEmojiShortcodeList.vue` — the ":" list over a plain-text box, driven by `useEmojiShortcodes`: each emoji beside the shortcode it matched, the active one highlighted; a click picks without taking focus from the box. A `listbox` the box points at with `aria-activedescendant`.
- `CMentionList.vue` — the @ list over a plain-text box, driven by `useMentionPicker`: each person their avatar and name (everyone, `EVERYONE`, as "@room" with the conversation's own tile, `CMessagingRoomTile` from the item's `room` (a room's a 24 px square, a private conversation's people stacked at their own width), else a round "@"; the assistant, `ASSISTANT`, as "@Human" with the face of the agent that answers, a round `CAgentFace` from the item's `face`), a hint after it, which wraps while the name keeps its width, the active one highlighted; a click picks without taking focus from the box. A `listbox` the box points at with `aria-activedescendant`.
- `CInputDelete` — confirm-guarded delete button (emits confirmation, no v-model).
- `CFieldPicker` — dual-list picker of module fields (`allFields` ⇄ v-model selection).
- `CInputModuleField` — single/`multiple` select of one module's fields; takes `module` or a store-resolved `moduleID`, narrows with `kinds`/`excludeMulti`/`queryableOnly` plus a `filter` predicate for anything those cannot express, appends the record's system fields under `includeSystem`, and offers `extraOptions` (an aggregate like `count`, which is picked here but is not a field) above them. v-model holds `valueKey` (`name`, or `fieldID` for the record block). Labels fall back to the field name, system labels come from `field.system.<name>`, `showName` appends the technical name, and system fields sort last — a caller that builds its own option list drifts from all of it.
- `CFormGroup`, `CFormItemContent`, `CFormItemList`, `CFormList`, `CEditorActions` — form/list layout scaffolding for editor screens. A stacked label over a control is a `CFormGroup` (label, `#actions` slot beside it, the control, `description` below; globally registered, no import), and its `name` opts into the PrimeVue resolver and renders the error as a `CFieldMessage`. A hand-written `<label>` is right only as a repeated row's column header, as a horizontal label-beside-control pair, or as a floating label. `CEditorActions` carries `data-testid` `editor-actions` and `editor-back`: its Back button is the same control on every editor, so it is addressable as one rather than by each screen's label.
- `CFormSection.vue` — one titled group of controls, divided from a sibling group by a hairline; `columns` 2 lays its controls out two to a row from the md width, the one two-column form grid.
- `CFieldMessage.vue` — one line under a control about its value: `tone` negative (the default, an alert), attention, info or positive, in the pill hues with the tone's icon and no box.
- `CCheckbox.gallery.ts`, `CChoiceCard.gallery.ts`, `CFieldMessage.gallery.ts`, `CFormGroup.gallery.ts`, `CFormSection.gallery.ts`, `CInputChoices.gallery.ts`, `CInputToggleCard.gallery.ts` — their block gallery entries (`components/gallery.ts`).
- `CCheckbox.test.ts`, `CChoiceCard.test.ts`, `CInputChoices.test.ts` — label/id wiring, hint, array and flags models, per-option test ids, the chosen state, cards, and `#end` kept out of the label.

## Cross-cutting

- Selectors resolve their APIs via inject (`$SystemAPI`, `$ComposeAPI`, `$AutomationAPI`) — host app must provide them.
- A fetch replaces a selector's options wholesale, so `CInputUser`/`CInputRole` put an already-picked entity back in afterwards; without it a value past the page or filtered out renders as a bare ID. Pinning runs from the model watcher and from every fetch, so the append de-duplicates after its await.
- `CInputRecord` interpolates its `prefilter` prop through `compose.interpolateTemplate`
  before querying, using `inject('$recordContext', null)` (the record currently being
  edited; only present under compose's RecordBlock → CFieldEditor → CFieldRecordEditor
  chain, so record variables fall back to `'0'` for other hosts, e.g. workflow prompt
  inputs) and `inject('$Auth', null)` (app-wide auth plugin) for the `user`/`userID`
  variables. Falls back to the raw prefilter string on any interpolation failure.
- The TAQ builder input registry maps automation input types onto these components; renaming an export or changing a v-model shape breaks TAQ step config forms.
- `CInputLLM` / `CInputModel` mark their inner Select `formControl: { novalidate: true }`: hosts may wrap them in a named `FormField`/`CFormGroup` for resolver error display without PrimeVue form state hijacking the select value — v-model stays the only value channel.

## When changing this

- `CFormList` and `CFormItemList` carry their own controls — a remove button and
  a drag handle — so an editor cannot make them read-only by disabling its own
  fields. Both take `disabled`: rows still render, reordering and remove go.
  `CFormList`'s remove button is icon-only; `removeLabel` gives it its
  accessible name.
  `confirmRemove` asks before removing: a string asks on every row, a
  function of the row asks only where it returns a message.
- `CFormList` sizes its grid to its content and scrolls sideways under it. That
  is wrong for a row of inputs, whose content width is the browser's default
  `<input>` size rather than anything a caller chose: such a list is wider than
  its container from the first row and hides its right-hand columns. `fitWidth`
  makes the tracks share the width the list is given instead. It is opt-in
  because a flexible column can only share a width if it declares a `minmax()`
  floor: a bare `1fr` collapses to nothing once the fixed columns are paid for,
  and content sizing is the only thing holding such a list up. Opt in a list
  whose columns carry floors and whose grid is measurably wider than its box;
  leave the rest sized to content.

Keep the selector contract (ID-valued v-model, self-fetching) uniform — the TAQ
registry and field editors instantiate these interchangeably by type.
