import { h } from 'vue'
import Button from 'primevue/button'
import type { GalleryEntry } from '../gallery'
import CPageHeader from './CPageHeader.vue'
import CInputSearch from '../input/CInputSearch.vue'

const toolbar = () =>
  h(
    'div',
    {
      class:
        'flex flex-wrap items-center justify-between gap-3 px-3 py-3 lg:px-5 border-t border-surface',
    },
    [
      h(Button, { label: 'New policy', icon: 'pi pi-plus', size: 'small' }),
      h(CInputSearch, { placeholder: 'Search policies', size: 'small', class: 'max-w-xl' }),
    ],
  )

export default {
  name: 'CPageHeader',
  family: 'page',
  summary:
    'The card a screen opens with: tile, title and description, actions at its right, the toolbar under a hairline.',
  variants: [
    {
      name: 'A list: tinted tile, count and toolbar',
      render: () =>
        h(
          CPageHeader,
          {
            title: 'Policies',
            description: 'The written policies this project is governed by.',
            icon: 'pi pi-file',
            hue: 'blue',
          },
          {
            actions: () => h('span', { class: 'text-caption' }, '4 policies'),
            toolbar,
          },
        ),
    },
    {
      name: "A resource's glyph on a neutral tile",
      render: () =>
        h(CPageHeader, {
          title: 'Users',
          description: 'Everyone who can sign in.',
          resource: 'corteza::system:user',
        }),
    },
  ],
} satisfies GalleryEntry
