import type { HueName } from './hues'
import { RESOURCE_KINDS } from './resourceKinds'

// What a file is, as a short tag: its extension, its type's own short name,
// or `unknown` (the reader's word for a file).
export function fileType(name: string, mimetype = '', unknown = ''): string {
  const ext = /\.([a-z0-9]{1,5})$/i.exec(String(name || ''))?.[1]
  if (ext) return ext.toUpperCase()
  const sub = String(mimetype)
    .split('/')[1]
    ?.split(/[;+.-]/)[0]
  return sub && sub.length <= 5 && sub !== 'octet' ? sub.toUpperCase() : unknown
}

// A file's size in the reader's notation: 40 B, 840 kB, 1.2 MB.
export function fileSize(bytes: number, locale = 'en'): string {
  const n = Math.max(0, Number(bytes) || 0)
  if (n < 1e3) return `${new Intl.NumberFormat(locale).format(n)} B`
  const [value, unit] = n >= 1e6 ? [n / 1e6, 'megabyte'] : [n / 1e3, 'kilobyte']
  return new Intl.NumberFormat(locale, {
    style: 'unit',
    unit,
    unitDisplay: 'short',
    maximumFractionDigits: value < 10 ? 1 : 0,
  }).format(value)
}

// A PDF, by its type or its name.
export function isPDFFile(f: { name?: string; mimetype?: string } | null | undefined): boolean {
  return /\/pdf$/i.test(f?.mimetype || '') || /\.pdf$/i.test(f?.name || '')
}

// A picture a browser draws, by its type, or by its name when the type is
// not known.
export function isPictureFile(f: { name?: string; mimetype?: string } | null | undefined): boolean {
  if (f?.mimetype) return /^image\/(png|jpe?g|gif|webp|bmp|avif|svg\+xml)$/i.test(f.mimetype)
  return /\.(png|jpe?g|gif|webp|bmp|avif|svg)$/i.test(f?.name || '')
}

// A file as a list draws it.
export interface FileListItem {
  key: string | number
  name: string
  mimetype?: string
  size?: number
  // A picture of the file, drawn in place of its tile.
  thumbnail?: string
}

export interface FileLook {
  icon: string
  hue: HueName
}

// A file's family by its extension or type: PDF red, documents blue, sheets
// green, slides orange, archives amber, videos and pictures gray, anything
// else the attachment kind.
const FAMILIES: { look: FileLook; ext: string[]; mime: RegExp }[] = [
  { look: { icon: 'pi pi-file-pdf', hue: 'red' }, ext: ['pdf'], mime: /\/pdf$/ },
  {
    look: { icon: 'pi pi-file-word', hue: 'blue' },
    ext: ['doc', 'docx', 'odt', 'rtf', 'pages'],
    mime: /msword|wordprocessing|opendocument\.text|rtf/,
  },
  {
    look: { icon: 'pi pi-align-left', hue: 'blue' },
    ext: ['txt', 'md', 'markdown'],
    mime: /^text\/(plain|markdown)/,
  },
  {
    look: { icon: 'pi pi-file-excel', hue: 'green' },
    ext: ['xls', 'xlsx', 'ods', 'csv', 'tsv', 'numbers'],
    mime: /excel|spreadsheet|csv|tab-separated/,
  },
  {
    look: { icon: 'pi pi-chart-pie', hue: 'orange' },
    ext: ['ppt', 'pptx', 'odp', 'key'],
    mime: /powerpoint|presentation/,
  },
  {
    look: { icon: 'pi pi-briefcase', hue: 'amber' },
    ext: ['zip', 'rar', '7z', 'tar', 'gz', 'tgz', 'bz2', 'xz'],
    mime: /zip|compressed|x-tar|x-rar|x-7z|gzip/,
  },
  {
    look: { icon: 'pi pi-video', hue: 'gray' },
    ext: ['mp4', 'mov', 'webm', 'avi', 'mkv'],
    mime: /^video\//,
  },
  { look: { icon: 'pi pi-image', hue: 'gray' }, ext: [], mime: /^image\// },
]

// Any other file is drawn as the attachment kind.
const OTHER: FileLook = {
  icon: RESOURCE_KINDS['system:attachment'].icon,
  hue: RESOURCE_KINDS['system:attachment'].hue,
}
const PICTURE_EXT = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'bmp', 'heic', 'avif']

// The glyph and hue a file is drawn with, from its name first, then its type.
export function fileLook(name: string, mimetype = ''): FileLook {
  const ext = /\.([a-z0-9]{1,8})$/i.exec(String(name || ''))?.[1]?.toLowerCase()
  if (ext) {
    if (PICTURE_EXT.includes(ext)) return FAMILIES[FAMILIES.length - 1].look
    const byExt = FAMILIES.find(f => f.ext.includes(ext))
    if (byExt) return byExt.look
  }
  const mime = String(mimetype || '').toLowerCase()
  return (mime && FAMILIES.find(f => f.mime.test(mime))?.look) || OTHER
}
