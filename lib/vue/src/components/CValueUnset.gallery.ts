import { h, type VNodeChild } from 'vue'
import type { GalleryEntry } from './gallery'
import CValueUnset from './CValueUnset.vue'

const row = (label: string, value: VNodeChild) =>
  h('div', { class: 'flex flex-col gap-0.5 text-sm' }, [
    h('span', { class: 'text-xs font-semibold uppercase tracking-wide text-muted-color' }, label),
    value,
  ])

export default {
  name: 'CValueUnset',
  family: 'components',
  summary: 'Where a value would be when there is none to show: not set, not permitted.',
  variants: [
    {
      name: 'Beside set values',
      render: () =>
        h('div', { class: 'flex flex-col gap-3' }, [
          row('Module', h('span', { class: 'text-color' }, 'Case')),
          row(
            'Run as',
            h(CValueUnset, null, () => 'Not set'),
          ),
          row(
            'Salary',
            h(CValueUnset, null, () => 'No permission'),
          ),
        ]),
    },
  ],
} satisfies GalleryEntry
