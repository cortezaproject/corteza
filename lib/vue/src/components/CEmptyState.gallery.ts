import { h, resolveComponent } from 'vue'
import type { GalleryEntry } from './gallery'
import CEmptyState from './CEmptyState.vue'

const button = (label: string, primary = false) =>
  h(resolveComponent('Button'), {
    label,
    size: 'small',
    ...(primary ? { icon: 'pi pi-plus' } : { severity: 'secondary', outlined: true }),
  })

export default {
  name: 'CEmptyState',
  family: 'components',
  summary: 'In place of a list, table or block with nothing in it: the message and the next step.',
  variants: [
    {
      name: 'Standing alone',
      render: () => h(CEmptyState, null, () => 'No policies on this version.'),
    },
    {
      name: 'Bare, with a second line and an action',
      render: () =>
        h(
          'div',
          { class: 'rounded-xl border border-surface bg-surface' },
          h(
            CEmptyState,
            { bare: true },
            {
              default: () => 'No policies yet',
              detail: () => 'Policies set the rules this project version is held to.',
              action: () => button('New policy', true),
            },
          ),
        ),
    },
    {
      name: 'Bare in a table, after a search',
      render: () =>
        h(
          CEmptyState,
          { bare: true },
          { default: () => 'No records match.', action: () => button('Clear filters') },
        ),
    },
    {
      name: 'Small, in a form list',
      render: () => h(CEmptyState, { size: 'sm' }, () => 'No redirect URIs yet.'),
    },
  ],
} satisfies GalleryEntry
