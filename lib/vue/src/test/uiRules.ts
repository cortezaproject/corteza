import { classToken, pattern, tag, type Rule } from './ratchet'

// The UI ratchet's rules, shared by the lib/vue and webapp sweeps. Each bans
// something a lib block or a written convention already replaces.
export const UI_RULES: Rule[] = [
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
    use: 'CEmptyState for an empty list or block',
    find: classToken('italic', 'text-muted-color'),
  },
]
