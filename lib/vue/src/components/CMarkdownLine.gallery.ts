import { h } from 'vue'
import type { GalleryEntry } from './gallery'
import CMarkdownLine from './CMarkdownLine.vue'

const row = (name: string, description: string) =>
  h('div', { class: 'flex flex-col' }, [
    h('span', null, name),
    h(CMarkdownLine, {
      class: 'text-xs text-muted-color whitespace-normal break-words',
      source: description,
    }),
  ])

export default {
  name: 'CMarkdownLine',
  family: 'components',
  summary: 'A Markdown description as one line under a name: inline formatting, no blocks.',
  variants: [
    {
      name: 'Under a name in a list',
      render: () =>
        h('div', { class: 'flex flex-col gap-3 text-sm' }, [
          row(
            'Auditor',
            "Reads **every** project's `audit log`; see [Policy](https://example.test).",
          ),
          row('Editor', '## Edits records\n\n- cannot publish\n- cannot delete'),
          row('Legacy', 'Plain text with <email> as typed'),
        ]),
    },
  ],
} satisfies GalleryEntry
