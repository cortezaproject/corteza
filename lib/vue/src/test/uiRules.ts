import { classToken, tag, type Rule } from './ratchet'

// The UI ratchet's rules, shared by the lib/vue and webapp sweeps. Each bans
// something a lib block or a written convention already replaces.
export const UI_RULES: Rule[] = [
  {
    id: 'tag',
    what: 'PrimeVue Tag',
    use: 'CPill for a status, CTypeChip for a kind',
    find: tag('Tag'),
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
]
