import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CKeys from './CKeys.vue'

const row = (keys: string, what: string, mac = false) =>
  h('div', { class: 'flex items-center gap-2 text-xs text-muted-color' }, [
    h(CKeys, { keys, mac }),
    what,
  ])

export default {
  name: 'CKeys',
  family: 'keys',
  summary:
    'One keyboard combination as keycaps: a key whose keycap prints a symbol shows it beside its name, and a Mac gets Cmd and Option.',
  variants: [
    {
      name: 'Named keys',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          row('Enter', 'to save'),
          row('Esc', 'to cancel'),
          row('Shift+Enter', 'for a new line'),
          row('Tab', 'next kind'),
          row('Delete', 'or Backspace'),
        ]),
    },
    {
      name: 'Arrows and letters',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          row('↑', 'previous'),
          row('Ctrl+Shift+Z', 'redo'),
        ]),
    },
    {
      name: 'On a Mac',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          row('Ctrl+K', 'open the search', true),
          row('Alt', 'hide the guides', true),
        ]),
    },
  ],
} satisfies GalleryEntry
