import { computed, reactive, ref } from 'vue'

/** A file picked for the next message: uploading, uploaded or failed. */
export interface PickedFile {
  key: string
  name: string
  size?: number
  mimetype?: string
  progress: number
  failed?: boolean
  error?: string
  previewURL?: string
  attachment?: any
}

interface PickedFilesOptions {
  /** Where files go now (a room, an agent); an upload finishing elsewhere is taken back. */
  scope: () => string
  max: number
  maxBytes: number
  upload: (_scope: string, _file: File, _progress: (_share: number) => void) => Promise<any>
  discard: (_scope: string, _attachment: any) => Promise<unknown>
  tooLarge: () => string
  failed: (_err: unknown) => string
  tooMany: (_max: number) => string
}

/**
 * The files picked for a message before it is sent: each uploads at once,
 * shows its progress or why it failed, and is taken back from the server when
 * removed or left unsent.
 */
export function usePickedFiles(o: PickedFilesOptions) {
  const files = ref<PickedFile[]>([])
  const notice = ref('')
  const ready = computed(() => files.value.every(f => f.attachment))
  let seq = 0

  function attach(picked: File[]) {
    const scope = o.scope()
    const room = Math.max(0, o.max - files.value.length)
    for (const file of picked.slice(0, room)) {
      const f = reactive<PickedFile>({
        key: `file-${++seq}`,
        name: file.name,
        size: file.size,
        mimetype: file.type,
        progress: 0,
        previewURL: file.type.startsWith('image/') ? URL.createObjectURL(file) : undefined,
      })
      files.value.push(f)
      if (file.size > o.maxBytes) {
        f.failed = true
        f.error = o.tooLarge()
        continue
      }
      o.upload(scope, file, share => (f.progress = share))
        .then(att => {
          f.progress = 1
          if (scope !== o.scope() || !files.value.includes(f)) {
            o.discard(scope, att).catch(() => {})
            return
          }
          f.attachment = att
        })
        .catch(err => {
          f.failed = true
          f.error = o.failed(err)
        })
    }
    if (picked.length > room) notice.value = o.tooMany(o.max)
  }

  function remove(key: string) {
    const i = files.value.findIndex(f => f.key === key)
    if (i < 0) return
    const [f] = files.value.splice(i, 1)
    if (f.previewURL) URL.revokeObjectURL(f.previewURL)
    if (f.attachment) o.discard(o.scope(), f.attachment).catch(() => {})
    notice.value = ''
  }

  /** Takes back every file not sent, uploaded to scope. */
  function drop(scope = o.scope()) {
    for (const f of files.value) {
      if (f.previewURL) URL.revokeObjectURL(f.previewURL)
      if (f.attachment) o.discard(scope, f.attachment).catch(() => {})
    }
    files.value = []
    notice.value = ''
  }

  /** The files as they go with the message, leaving none picked. */
  function take() {
    const out = files.value.map(f => ({ ...f.attachment, localURL: f.previewURL }))
    files.value = []
    notice.value = ''
    return out
  }

  return { files, ready, notice, attach, remove, drop, take }
}
