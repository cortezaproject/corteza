import { onBeforeUnmount } from 'vue'
import { isPDFFile } from '../utils/files'

// A file reached by a signed address, as compose attachments are.
export interface SignedFile {
  attachmentID: string
  name: string
  mimetype?: string
  // The file itself, its small copy, and the address that saves it.
  originalUrl: string
  previewUrl?: string
  downloadUrl?: string
}

// Opening and saving files by their signed addresses. A picture is shown
// from its address; a PDF is fetched first, since the server serves files
// sandboxed and a browser will not show a sandboxed PDF in a frame. What
// was fetched is let go when the component goes.
export function useSignedFiles() {
  const fetched = new Map<string, Promise<string>>()

  function fileURL(f: SignedFile): Promise<string> | string {
    if (!isPDFFile(f)) return f.originalUrl
    let url = fetched.get(f.originalUrl)
    if (!url) {
      url = fetch(f.originalUrl).then(async res => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        return URL.createObjectURL(await res.blob())
      })
      url.catch(() => fetched.delete(f.originalUrl))
      fetched.set(f.originalUrl, url)
    }
    return url
  }

  function pictureURL(f: SignedFile): string {
    return f.previewUrl || f.originalUrl
  }

  function download(f: SignedFile) {
    if (!f.downloadUrl) return
    const a = document.createElement('a')
    a.href = f.downloadUrl
    a.download = f.name || 'file'
    document.body.appendChild(a)
    a.click()
    a.remove()
  }

  onBeforeUnmount(() => {
    for (const url of fetched.values()) url.then(u => URL.revokeObjectURL(u)).catch(() => {})
    fetched.clear()
  })

  return { fileURL, pictureURL, download }
}
