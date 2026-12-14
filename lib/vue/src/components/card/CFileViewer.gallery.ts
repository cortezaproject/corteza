import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CFileViewer from './CFileViewer.vue'

export default {
  name: 'CFileViewer',
  family: 'card',
  summary:
    'One file opened in place: a picture fitted to the screen (click for 100%), a PDF in the browser viewer, with Open in new tab and Download.',
  variants: [
    {
      name: 'Closed (opens when given a file)',
      render: () => h(CFileViewer, { file: null, url: () => '' }),
    },
  ],
} satisfies GalleryEntry
