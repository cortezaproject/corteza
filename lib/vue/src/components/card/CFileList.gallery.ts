import { h } from 'vue'
import Button from 'primevue/button'
import type { GalleryEntry } from '../gallery'
import CFileList from './CFileList.vue'

const files = [
  { key: 1, name: 'Support Portal_Developer Requirements & User Journeys.pdf', size: 961000 },
  { key: 2, name: 'Release checklist.docx', size: 48000 },
  { key: 3, name: 'Q4 support volumes.xlsx', size: 1200000 },
  { key: 4, name: 'Kick-off deck.pptx', size: 3100000 },
  { key: 5, name: 'portal-build.zip', size: 14000000 },
  { key: 6, name: 'notes', mimetype: 'application/octet-stream', size: 820 },
]

const download = () =>
  h(Button, {
    icon: 'pi pi-download',
    severity: 'secondary',
    variant: 'text',
    size: 'small',
    class: '!h-8 !w-8',
    'aria-label': 'Download',
  })

export default {
  name: 'CFileList',
  family: 'card',
  summary: 'Files as one list: a soft tile by file family, the whole name, type and size.',
  variants: [
    {
      name: 'With downloads',
      render: () => h(CFileList, { files, openable: () => true }, { actions: () => download() }),
    },
    {
      name: 'Being sent, with progress and ✕',
      render: () =>
        h(
          CFileList,
          { files: files.slice(0, 2) },
          {
            caption: ({ text }: { text: string }) => `${text} · uploading`,
            actions: () =>
              h(Button, {
                icon: 'pi pi-times',
                severity: 'secondary',
                variant: 'text',
                size: 'small',
                class: '!h-8 !w-8',
                'aria-label': 'Remove',
              }),
          },
        ),
    },
  ],
} satisfies GalleryEntry
