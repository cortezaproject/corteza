import { inject, ref } from 'vue'
import type { LinkPreview } from '../utils/links'

// The links into @Human the assistant's replies hold, as the server named
// them for this reader (POST /system/ai-conversations/links): asked once a
// session, in batches, and shared by every chat on the page.

const LINK_BATCH = 50

const named = ref<Record<string, LinkPreview>>({})
const asked = new Set<string>()
const queued = new Set<string>()
let timer: ReturnType<typeof setTimeout> | null = null
let api: any = null

async function ask() {
  timer = null
  const batch = [...queued].slice(0, LINK_BATCH)
  batch.forEach(href => queued.delete(href))
  if (queued.size) timer = setTimeout(ask, 0)
  try {
    const { set = [] } = await api.aiConversationLinks({ links: batch })
    const next = { ...named.value }
    for (const p of set) if (p?.url) next[p.url] = p
    named.value = next
  } catch {
    batch.forEach(href => asked.delete(href))
  }
}

export function useLinkPreviews() {
  const systemAPI = inject<any>('$SystemAPI', null)

  // Asks for the links not asked for yet; a chat without the API names none.
  function nameLinks(hrefs: string[]) {
    if (!systemAPI?.aiConversationLinks) return
    api = systemAPI
    for (const href of hrefs) {
      if (!href || asked.has(href)) continue
      asked.add(href)
      queued.add(href)
    }
    if (queued.size && !timer) timer = setTimeout(ask, 0)
  }

  function linkPreview(href: string): LinkPreview | undefined {
    return named.value[href]
  }

  return { nameLinks, linkPreview }
}
