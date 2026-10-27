import { h } from 'vue'
import type { GalleryEntry } from './gallery'
import CErrorState from './CErrorState.vue'

export default {
  name: 'CErrorState',
  family: 'components',
  summary: 'In place of content that failed to load, so a failure never looks like "nothing here".',
  variants: [
    { name: 'Default message', render: () => h(CErrorState) },
    {
      name: 'With the reason and Try again',
      render: () =>
        h(CErrorState, {
          message: 'The modules of this project version could not be loaded',
          detail: 'The namespace does not exist.',
          retry: true,
        }),
    },
  ],
} satisfies GalleryEntry
