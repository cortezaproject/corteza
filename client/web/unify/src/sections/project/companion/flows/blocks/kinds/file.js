import { pickedFiles } from '../deps'
import { choiceField, textField, titleText } from '../engine'

// Flow 6.10, File: files uploaded to the page, listed or shown as a gallery.
// Without a file the block is an empty panel, so the files are picked on the
// dependency step and uploaded to the page when the block is put on it.

const K = 'project.console.companion.blocks.kinds.File'

export const MODES = ['grid', 'list']

export const isImage = f => String(f?.type || '').startsWith('image/')

// One file's identity across picks: the same file picked twice is one.
export const fileKey = f => [f.name, f.size, f.lastModified || 0].join(':')

// The files `list` adds to `files`, each once.
export const withFiles = (files, list) => {
  const keys = new Set(files.map(f => f.key))
  const added = (list || [])
    .map(file => ({
      key: fileKey(file),
      name: String(file.name || ''),
      size: Number(file.size) || 0,
      type: String(file.type || ''),
      file,
    }))
    .filter(f => !keys.has(f.key) && keys.add(f.key))
  return [...files, ...added]
}

export const sizeText = bytes => {
  const n = Number(bytes) || 0
  if (n < 1000) return `${n} B`
  const units = ['KB', 'MB', 'GB']
  let v = n / 1000
  let i = 0
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000
    i++
  }
  return `${Number(v.toFixed(1))} ${units[i]}`
}

const mode = r => (MODES.includes(r.a.mode) ? r.a.mode : 'list')

// The attachments the block lists: those uploaded before, then those the
// apply's upload steps made, in the order the files were picked.
export const attachmentIDs = (r, made = {}) =>
  pickedFiles(r)
    .map(f => String(f.attachmentID || made[`file:${f.key}`]?.attachmentID || ''))
    .filter(Boolean)

export default {
  kind: 'File',
  key: '6.10',
  intents: [
    { key: 'document', tag: 'common' },
    { key: 'image', seeds: { mode: 'grid' } },
    { key: 'reference' },
  ],
  switches: [
    { key: 'download', on: true },
    { key: 'names', on: true },
  ],
  deps: ['files'],
  // Read before the answers are resolved: the files as picked.
  defaults: r => {
    const files = Array.isArray(r.draft.answers?.files) ? r.draft.answers.files : []
    return {
      title: r.t(`${K}.defaultTitle`),
      mode: files.length && files.every(isImage) ? 'grid' : 'list',
    }
  },
  needs: (r, change) => ({
    title: r.t(`${K}.files.title`, { page: r.page.title }),
    blurb: r.t(`${K}.files.blurb`),
    kind: 'files',
    props: {
      rows: pickedFiles(r).map(f => ({
        key: f.key,
        name: f.name,
        image: isImage(f),
        uploaded: !!f.attachmentID,
        note: r.t(`${K}.files.note`, {
          kind: r.t(`${K}.files.${isImage(f) ? 'image' : 'document'}`),
          size: sizeText(f.size),
        }),
        state: r.t(`${K}.files.${f.attachmentID ? 'uploaded' : 'waiting'}`),
      })),
      dropLabel: r.t(`${K}.files.drop`),
      removeLabel: r.t(`${K}.files.remove`),
    },
    on: {
      add: list => change({ files: withFiles(pickedFiles(r), list) }),
      remove: key => change({ files: pickedFiles(r).filter(f => f.key !== key) }),
    },
  }),
  fields: r => [choiceField(r, 'mode', MODES, { value: mode(r) }), textField(r, 'title')],
  notes: r =>
    mode(r) === 'grid' && !pickedFiles(r).some(isImage) ? [r.t(`${K}.galleryNoImages`)] : [],
  options: (r, made = {}) => ({
    mode: mode(r) === 'grid' ? 'gallery' : 'list',
    attachments: attachmentIDs(r, made),
    hideFileName: !r.a.names,
    height: '',
    width: '',
    maxHeight: '',
    maxWidth: '',
    borderRadius: '',
    margin: 'auto',
    backgroundColor: '#FFFFFF00',
    magnifyOption: '',
    clickToView: true,
    enableDownload: !!r.a.download,
    refreshRate: 0,
    showRefresh: false,
  }),
  summary: r => {
    const n = pickedFiles(r).length
    return r.t(
      `${K}.summary`,
      { count: n, mode: r.t(`${K}.modes.${mode(r)}`), title: titleText(r) },
      n,
    )
  },
}
