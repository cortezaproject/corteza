import { classOrStyle, classToken, pattern, tag, type Rule } from './ratchet'
import { RESOURCE_KINDS } from '../utils/resourceKinds'

// The UI ratchet's rules, shared by the lib/vue and webapp sweeps. Each bans
// something a lib block or a written convention already replaces.
// The four text roles and the hand-written bundles each one names.
const TEXT_ROLES = [
  ['text-sm', 'font-semibold', 'text-color', 'whitespace-normal', 'break-words'],
  ['text-sm', 'text-color', 'whitespace-normal', 'break-words'],
  ['text-sm', 'text-muted-color', 'whitespace-normal', 'break-words'],
  ['text-xs', 'text-muted-color', 'whitespace-normal', 'break-words'],
]

// Utilities and properties fixed to the left or right edge, which stay put
// when the page runs right to left. Centring on `left-1/2` is the same either
// way and is not one.
const PHYSICAL_CLASS =
  /-?(?:m[lr]|p[lr]|scroll-[mp][lr])-.+|-?(?:left|right)-(?!1\/2$)(?:[\d[].*|auto|full|px)|border-[lr](?:-.+)?|rounded-(?:[lr]|[tb][lr])(?:-.+)?|(?:text|float|clear)-(?:left|right)|-?(?:space|divide)-x(?:-.+)?/
const PHYSICAL_CSS =
  /(?<![\w-])(?:(?:margin|padding|border|scroll-margin|scroll-padding)-(?:left|right)(?:-[a-z]+)?|left|right|border-(?:top|bottom)-(?:left|right)-radius)\s*:(?!\s*50%)|(?<![\w-])(?:text-align|float|clear)\s*:\s*(?:left|right)\b/

// Every resource kind's glyph, as `pi-<name>` not part of a longer name.
const GLYPH = `pi-(?:${Object.values(RESOURCE_KINDS)
  .map(k => k.icon.replace(/^pi pi-/, ''))
  .sort((a, b) => b.length - a.length)
  .join('|')})(?![\\w-])`

// The components that draw a thing's tile: a glyph on a hue.
const TILES = 'CIconTile|CPageHeader|CPanel|CEntityLabel|CEntityTag|CCard|CTypeChip|PaneHeader'

const lineOf = (text: string, idx: number) => text.slice(0, idx).split('\n').length

// A kind's glyph drawn as a tile by hand: a tile component given it as a
// literal `icon`, or an object holding it as `icon` beside a `hue` or `tint`.
function kindTile(text: string): number[] {
  const lines = new Set<number>()
  const tag = new RegExp(`<(?:${TILES})(?=[\\s/>])[^>]*?\\sicon="pi ${GLYPH}`, 'g')
  for (const m of text.matchAll(tag)) lines.add(lineOf(text, m.index! + m[0].lastIndexOf('icon=')))
  const icon = new RegExp(`icon: ['\`]pi ${GLYPH}`, 'g')
  for (const m of text.matchAll(icon)) {
    const around = text.slice(Math.max(0, m.index! - 120), m.index! + 160)
    if (/\b(?:hue|tint):/.test(around)) lines.add(lineOf(text, m.index!))
  }
  return [...lines].sort((x, y) => x - y)
}

export const UI_RULES: Rule[] = [
  {
    id: 'physical-direction',
    what: 'left or right utility or property',
    use: 'its start/end form: ms-/me-, ps-/pe-, start-/end-, border-s/e, rounded-s/e, text-start/end, gap for space-x, [&>*+*]:border-s for divide-x; margin-inline-start and the like in CSS',
    find: classOrStyle(PHYSICAL_CLASS, PHYSICAL_CSS),
  },
  {
    id: 'tag',
    what: 'PrimeVue Tag',
    use: 'CPill for a status, CTypeChip for a kind',
    find: tag('Tag'),
    // A select field's value badges, drawn in the colours its options are
    // configured with.
    wrappers: ['field/editors/CFieldSelectEditor.vue', 'field/viewers/CFieldSelectViewer.vue'],
  },
  {
    id: 'date-picker',
    what: 'raw PrimeVue DatePicker',
    use: 'CInputDateTime',
    find: tag('DatePicker', 'Calendar'),
    wrappers: ['components/input/CInputDateTime.vue'],
  },
  {
    id: 'paginator',
    what: 'PrimeVue Paginator',
    use: 'CPager',
    find: tag('Paginator'),
  },
  {
    id: 'fieldset',
    what: 'PrimeVue Fieldset',
    use: 'CFormSection, or CListDetail for a list of item editors',
    find: tag('Fieldset'),
  },
  {
    id: 'truncate',
    what: 'truncate class',
    use: 'whitespace-normal break-words inside a bounded width',
    find: classToken('truncate'),
  },
  {
    id: 'progress-spinner',
    what: 'raw ProgressSpinner',
    use: 'CLoadingState',
    find: tag('ProgressSpinner'),
    wrappers: ['components/CLoadingState.vue'],
  },
  {
    id: 'window-confirm',
    what: 'window.confirm',
    use: 'useLeaveConfirm, or useConfirmDelete for a delete',
    find: pattern(/window\.confirm\(/),
    exts: ['.vue', '.ts', '.js'],
  },
  {
    id: 'italic-muted',
    what: 'italic muted text',
    use: 'CEmptyState for an empty list or block, CValueUnset for a missing value',
    find: classToken('italic', 'text-muted-color'),
  },
  {
    id: 'message',
    what: 'PrimeVue Message',
    use: 'CNotice, toned by meaning, or CFieldMessage under a control',
    find: tag('Message'),
  },
  {
    id: 'icon-tile',
    what: 'hand-built icon tile',
    use: 'CIconTile, CEntityLabel with a title, or CCard for a card',
    find: classToken('grid', 'place-items-center', 'rounded-lg'),
    // The icon picker's swatches are buttons, not a name; a panel's tile takes
    // an editor rail's current colour, and a page header's is muted without a
    // hue.
    wrappers: [
      'card/CIconTile.vue',
      'input/CInputIconColor.vue',
      'card/CPanel.vue',
      'page/CPageHeader.vue',
    ],
  },
  {
    id: 'step-number',
    what: 'hand-built step number',
    use: 'CStepNumber',
    find: classToken('w-6', 'h-6', 'rounded-full', 'place-items-center'),
    wrappers: ['chip/CStepNumber.vue'],
  },
  {
    id: 'kbd',
    what: 'hand-written <kbd> key',
    use: 'CKeys for a combination, CKeysText for a sentence that names keys',
    find: tag('kbd'),
    wrappers: ['keys/CKeys.vue'],
  },
  {
    id: 'count-pill',
    what: 'hand-built count pill',
    use: 'CCount',
    find: classToken('rounded-full', 'py-0.5', 'text-xs', 'font-semibold'),
  },
  {
    id: 'two-column-grid',
    what: 'hand-written two-column grid',
    use: 'CFormSection columns="2" for controls, CCardGrid for cards',
    find: classToken('grid', 'grid-cols-1', 'md', 'grid-cols-2'),
    wrappers: ['input/CFormSection.vue'],
  },
  {
    id: 'panel',
    what: 'hand-written surface card',
    use: 'CPanel (flush around a table), CCard for a card that names one thing',
    find: classToken('bg-surface', 'border', 'rounded-xl'),
    // An editor's section rail and toolbar are chrome around the panels; a
    // card grid's loading skeletons stand in for its cards.
    wrappers: [
      'card/CPanel.vue',
      'card/CCard.vue',
      'card/CCardGrid.vue',
      'page/CPageHeader.vue',
      'editor/CEditorSections.vue',
      'editor/CEditorToolbar.vue',
    ],
  },
  {
    id: 'text-roles',
    what: 'text bundle spelled out by hand',
    use: 'text-item-title, text-body, text-description or text-caption',
    find: text => [...new Set(TEXT_ROLES.flatMap(tokens => classToken(...tokens)(text)))],
  },
  {
    id: 'checkbox',
    what: 'raw PrimeVue Checkbox',
    use: 'CCheckbox for one option, CInputChoices for several of one thing, CInputToggleCard for a setting that changes behaviour, CChoiceCard for a choice drawn as a card; a table row selection stays allowlisted',
    find: tag('Checkbox'),
    // A record's bool and select fields, drawn the way their field is configured.
    wrappers: [
      'input/CCheckbox.vue',
      'input/CChoiceCard.vue',
      'field/editors/CFieldBoolEditor.vue',
      'field/editors/CFieldSelectEditor.vue',
    ],
  },
  {
    id: 'radio-button',
    what: 'raw PrimeVue RadioButton',
    use: 'CInputChoices (cards for choices drawn as cards), CChoiceCard for a single card',
    find: tag('RadioButton'),
    // A record's select field drawn as radios, the way the field is configured.
    wrappers: [
      'input/CInputChoices.vue',
      'input/CChoiceCard.vue',
      'field/editors/CFieldSelectEditor.vue',
    ],
  },
  {
    id: 'toggle-switch',
    what: 'raw PrimeVue ToggleSwitch',
    use: 'CInputToggleCard for a setting that changes behaviour; a switch inline in a list row stays allowlisted',
    find: tag('ToggleSwitch'),
    // A record's bool field drawn as a switch, the way the field is configured.
    wrappers: [
      'input/CInputSwitch.vue',
      'input/CInputSwitchInline.vue',
      'input/CInputToggleCard.vue',
      'field/editors/CFieldBoolEditor.vue',
    ],
  },
  {
    id: 'select',
    what: 'raw PrimeVue Select or MultiSelect',
    use: 'CInputSelect, `multiple` for several',
    find: tag('Select', 'MultiSelect'),
    wrappers: ['input/CInputSelect.vue'],
  },
  {
    id: 'segmented',
    what: 'PrimeVue SelectButton',
    use: 'CSegmented',
    find: tag('SelectButton'),
  },
  {
    id: 'dialog',
    what: 'raw PrimeVue Dialog',
    use: 'CDialog, with a title and a size',
    find: tag('Dialog'),
    wrappers: ['dialog/CDialog.vue'],
  },
  {
    id: 'kind-tile',
    what: "resource kind's tile drawn by hand",
    use: 'resourceKind(type) for its icon and hue (resourceKinds.ts), or a glyph no kind owns',
    find: kindTile,
    exts: ['.vue', '.ts', '.js'],
    wrappers: ['utils/resourceKinds.ts'],
    skip: /\.gallery\.ts$/,
  },
  {
    id: 'concern-hue',
    what: 'concern hue picked by hand',
    use: 'resourceKind(type).hue; CONCERN_HUES colours only a heading or what is no resource kind',
    find: pattern(/CONCERN_HUES\[|CONCERN_HUES\.[a-z]/),
    exts: ['.vue', '.ts', '.js'],
    wrappers: ['utils/resourceKinds.ts', 'utils/hues.ts'],
    skip: /\.gallery\.ts$/,
  },
]
