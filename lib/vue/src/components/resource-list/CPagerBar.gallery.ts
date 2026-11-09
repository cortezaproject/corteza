import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CPagerBar from './CPagerBar.vue'

const translations = {
  showingRange: 'general.resourceList.pagination.range',
  showingPagination: 'general.resourceList.pagination.showing',
  recordsPerPage: 'Per page',
}

export default {
  name: 'CPagerBar',
  family: 'resource-list',
  summary:
    "A list's paging row: what the page shows, the per-page select and First / Previous / Next.",
  variants: [
    {
      name: 'A cursor list on its second page, no total',
      render: () =>
        h(CPagerBar, {
          pagination: { page: 2, limit: 20, prevPage: 'prev', nextPage: 'next' },
          rows: 20,
          translations,
        }),
    },
    {
      name: 'A counted list on its last page',
      render: () =>
        h(CPagerBar, {
          pagination: { page: 3, limit: 10, total: 27, prevPage: 'prev', nextPage: '' },
          rows: 7,
          translations: { ...translations, resourcePlural: 'roles' },
        }),
    },
  ],
} satisfies GalleryEntry
