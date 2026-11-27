---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/plugins/primevue-components.ts
touched-by:
  - lib/vue/vitest.config.ts
tests: []
---

# Test setup

## Intention

Vitest global setup for this package's component/composable tests. Every test
mounts inside the same plugin environment lib components assume at runtime,
so individual specs never wire i18n or component registration themselves.
Beside it, the source scanners the lib/vue and webapp sweeps share.

## Map

- setup.ts — registers on `@vue/test-utils` global config: vue-i18n (Composition mode, empty `en` messages), unstyled PrimeVue, and the shared `PrimeVueComponentsPlugin` registry; spies away `console.error`/`console.warn` before each test; gives `Range` the empty geometry, and `window.matchMedia` the never-matching stub, that jsdom does not implement; keeps `Date.now` from going back (`useSteadyClock`, from the shared test utilities), since Vue drops an event stamped earlier than its listener.
- steadyClock.test.ts — the never-backwards clock, and the click it keeps.
- declaredPackages.test.ts — fails when a file under `src` imports a package `package.json` does not declare: `dependencies` and `peerDependencies` for source, `devDependencies` too for tests.
- dialogFooters.ts — `sources()`, the walker every sweep reads the tree through, and the dialog footer scanner, which reads a `CDialog`'s footer as it reads a `Dialog`'s.
- ratchet.ts — finders `tag()`, `classToken()` (every listed class on one element) and `pattern()` (the whole file); a rule names what the UI no longer builds by hand and the block to use instead; `check()` compares a tree's offences, per file, against an allowlist that may only shrink: an offence beyond it fails, and so does a count the file no longer reaches. A rule's `wrappers` are the files sanctioned to use what it bans.
- uiRules.ts — the UI ratchet's rules, run by `components/ui-ratchet.test.ts` and the webapp's `ui-ratchet.test.js`: no PrimeVue `Tag` (CPill or CTypeChip; a select field's configured value badges excepted), `DatePicker` outside CInputDateTime, `Paginator` (CPager), `Fieldset` (CFormSection), `truncate` class, raw `ProgressSpinner` (CLoadingState), `window.confirm` (useLeaveConfirm; scripts are read too), italic muted text (CEmptyState, or CValueUnset for a missing value), PrimeVue `Message` (CNotice, or CFieldMessage under a control), a hand-built icon tile (CIconTile, CEntityLabel, or CPanel's or CPageHeader's `icon`), a hand-written surface card — `bg-surface border rounded-xl` on one element (CPanel, `flush` around a table; CCard for a card naming one thing; CCardGrid's loading skeletons and CPageHeader excepted; chrome such as a pane header, a nav or a toast allowlisted) — or one of the four text bundles spelled out (its text role class: `text-item-title`, `text-body`, `text-description`, `text-caption`), step number (CStepNumber) or count pill (CCount), a hand-written `grid-cols-1 md:grid-cols-2` grid (CFormSection `columns`), a raw `Checkbox` (CCheckbox, CInputChoices, CChoiceCard or CInputToggleCard; CChoiceCard and a record's bool and select field editors excepted, table row selection allowlisted), `RadioButton` (CInputChoices, `cards` for choices drawn as cards, or CChoiceCard; CChoiceCard and a record's select field editor excepted), `ToggleSwitch` (CInputToggleCard; CInputSwitch, CInputSwitchInline, CInputToggleCard and a record's bool field editor excepted, a switch inline in a list row allowlisted) `Dialog` (CDialog), `SelectButton` (CSegmented) or `Select`/`MultiSelect` (CInputSelect, `multiple` for several; the lib's own typed pickers allowlisted). A rule's `exts` names the file kinds it reads.

## When changing this

- Tests rely on globally registered PrimeVue/C\* components — removing the
  registry breaks mounted SFC tests package-wide.
- i18n messages are intentionally empty: specs assert on translation KEYS,
  not translated strings; seeding real messages would silently change what
  existing assertions mean.
- Console error/warn are mocked per test — assertions about warnings must go
  through the vi spies, never through captured output.
