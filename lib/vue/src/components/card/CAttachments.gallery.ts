import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CAttachments from './CAttachments.vue'

// A picture drawn in place, so the gallery needs no server.
const picture = (fill: string) =>
  `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" width="480" height="320"><rect width="480" height="320" fill="${fill}"/><circle cx="380" cy="80" r="40" fill="#fbe28c"/></svg>`,
  )}`

const files = [
  { attachmentID: '1', name: 'North wall.png', mimetype: 'image/png', width: 480, height: 320 },
  { attachmentID: '2', name: 'Floor plan.png', mimetype: 'image/png', width: 480, height: 320 },
  { attachmentID: '3', name: 'Inspection report.pdf', mimetype: 'application/pdf', size: 402000 },
  { attachmentID: '4', name: 'Supplier quote Q4.xlsx', size: 40000 },
]

const url = (a: any) => picture(a.attachmentID === '1' ? '#5a96dc' : '#7fb48a')

export default {
  name: 'CAttachments',
  family: 'card',
  summary:
    'Attached files as messaging shows them: pictures in their own shape, the rest as the file list, a picture or PDF opened in the viewer.',
  variants: [
    {
      name: 'Pictures and files',
      render: () =>
        h(CAttachments, { attachments: files, pictureURL: url, fileURL: url, download: () => {} }),
    },
    {
      name: 'One picture',
      render: () =>
        h(CAttachments, { attachments: files.slice(0, 1), pictureURL: url, fileURL: url }),
    },
  ],
} satisfies GalleryEntry
