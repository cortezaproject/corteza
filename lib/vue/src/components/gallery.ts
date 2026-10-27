/// <reference types="vite/client" />
import type { VNode } from 'vue'

// The block gallery's entries: each lib block may have a <Name>.gallery.ts
// beside it, listing the variants that show what it can look like. Loaded
// lazily and kept out of the components barrel, so no bundle carries them
// unless the dev-only gallery section imports this file.

export interface GalleryVariant {
  name: string
  render: () => VNode
}

export interface GalleryEntry {
  /** The exported component's name; the file is named after it. */
  name: string
  /** The components/ folder it lives in. */
  family: string
  /** One line on what the block is for. */
  summary: string
  variants: GalleryVariant[]
}

export const galleryEntries = import.meta.glob<GalleryEntry>('./**/*.gallery.ts', {
  import: 'default',
})

export async function loadGallery(): Promise<GalleryEntry[]> {
  const entries = await Promise.all(Object.values(galleryEntries).map(load => load()))
  return entries.sort((a, b) => a.family.localeCompare(b.family) || a.name.localeCompare(b.name))
}
