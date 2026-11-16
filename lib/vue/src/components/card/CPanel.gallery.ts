import { h } from 'vue'
import Button from 'primevue/button'
import type { GalleryEntry } from '../gallery'
import CPanel from './CPanel.vue'

const body = (text: string) => h('p', { class: 'text-description' }, text)

export default {
  name: 'CPanel',
  family: 'card',
  summary:
    'A titled card of related content: header strip, hairline, body. Untitled it is just the card; flush runs a table edge to edge.',
  variants: [
    {
      name: 'Titled, with an action',
      render: () =>
        h(
          CPanel,
          {
            title: 'Policy content',
            description: 'What the policy says, as rich text or a PDF.',
            icon: 'pi pi-file',
            hue: 'violet',
          },
          {
            actions: () => h(Button, { label: 'Upload PDF', size: 'small', severity: 'secondary' }),
            default: () => body('Panel body; its children stack with a gap.'),
          },
        ),
    },
    {
      name: 'Untitled, and flush around a table',
      render: () =>
        h('div', { class: 'flex flex-col gap-4' }, [
          h(CPanel, null, () => body('An untitled panel is just the card.')),
          h(CPanel, { flush: true }, () =>
            h('table', { class: 'w-full text-sm' }, [
              h('tr', { class: 'border-b border-surface' }, [
                h('th', { class: 'text-start p-3' }, 'Name'),
                h('th', { class: 'text-start p-3' }, 'Status'),
              ]),
              h('tr', [
                h('td', { class: 'p-3' }, 'Human oversight of agents'),
                h('td', { class: 'p-3' }, 'Draft'),
              ]),
            ]),
          ),
        ]),
    },
    {
      name: 'Text roles',
      render: () =>
        h(CPanel, { title: 'The four text roles' }, () => [
          h('div', { class: 'flex flex-col gap-0.5' }, [
            h(
              'span',
              { class: 'text-item-title' },
              'text-item-title — a thing’s name in a row or card',
            ),
            h('span', { class: 'text-caption' }, 'text-caption — the small line under it'),
          ]),
          h('p', { class: 'text-body' }, 'text-body — running text at body size'),
          h('p', { class: 'text-description' }, 'text-description — a muted lead or explanation'),
        ]),
    },
  ],
} satisfies GalleryEntry
