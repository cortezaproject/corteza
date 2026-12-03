import { hue } from './hues'
import { resourceKind } from './resourceKinds'

// A link as the server named it for the reader (POST /system/chat/links): a
// kind for a link into @Human, and a label and context only when the reader
// may read what it points at.
export interface LinkPreview {
  url: string
  kind?: string
  readable?: boolean
  label?: string
  context?: string
  // The state the thing is in (a record's status field), for kinds that have
  // one, and the colours its option sets, when it sets any.
  status?: string
  statusStyle?: { backgroundColor?: string; textColor?: string }
}

// A web address in text, without the punctuation that ends a sentence
// around it.
const URL_RE = /\bhttps?:\/\/[^\s<>"']+/g
const TRAILING = /[.,;:!?)\]}]+$/

function splitURLs(text: string): Array<{ text: string; url?: boolean }> {
  const out: Array<{ text: string; url?: boolean }> = []
  let at = 0
  for (const m of text.matchAll(URL_RE)) {
    const url = m[0].replace(TRAILING, '')
    const start = m.index || 0
    if (start > at) out.push({ text: text.slice(at, start) })
    out.push({ text: url, url: true })
    at = start + url.length
  }
  if (at < text.length) out.push({ text: text.slice(at) })
  return out
}

// Escaped text with each web address in it made a link. The text is already
// HTML-escaped, so the address is too, and goes into href as it stands.
// An address ends where an escaped angle bracket or quote starts.
export function linkifyEscaped(escaped: string): string {
  return splitURLs(escaped)
    .map(p => {
      if (!p.url) return p.text
      const end = p.text.search(/&(lt|gt|quot|#39);?/)
      const url = end < 0 ? p.text : p.text.slice(0, end)
      return `<a href="${url.replace(/"/g, '&quot;')}">${url}</a>${p.text.slice(url.length)}`
    })
    .join('')
}

// The webapp origin a link must share to be one into @Human.
export function internalPath(href: string, origin: string): string | null {
  try {
    const u = new URL(href, origin)
    if (u.origin !== origin || !/^https?:$/.test(u.protocol)) return null
    return u.pathname + u.search
  } catch {
    return null
  }
}

function linkifyNodes(doc: Document) {
  const walker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT)
  const texts: Text[] = []
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (!(n.parentElement && n.parentElement.closest('a')) && URL_RE.test(n.nodeValue || '')) {
      texts.push(n as Text)
    }
    URL_RE.lastIndex = 0
  }
  for (const node of texts) {
    const frag = doc.createDocumentFragment()
    for (const p of splitURLs(node.nodeValue || '')) {
      if (!p.url) {
        frag.append(doc.createTextNode(p.text))
        continue
      }
      const a = doc.createElement('a')
      a.setAttribute('href', p.text)
      a.textContent = p.text
      frag.append(a)
    }
    node.replaceWith(frag)
  }
}

// The links into @Human a message holds, each once: its links, and the web
// addresses written in its text.
export function internalLinks(html: string, origin: string): string[] {
  if (!html || typeof DOMParser === 'undefined') return []
  if (!html.includes('href') && !html.includes('http')) return []
  const doc = new DOMParser().parseFromString(html, 'text/html')
  linkifyNodes(doc)
  const out = new Set<string>()
  for (const a of doc.querySelectorAll('a[href]')) {
    const href = a.getAttribute('href') || ''
    if (internalPath(href, origin)) out.add(href)
  }
  return [...out]
}

// The message key naming a kind of link target, under messaging.links.kinds.
export function linkKindKey(kind: string): string {
  return `messaging.links.kinds.${kind.replace(/[:-](\w)/g, (_, c) => c.toUpperCase())}`
}

// What a chip says: the thing's name and where it lives, or, for something
// the reader may not read, only what kind of thing it is.
export function linkWords(
  p: LinkPreview,
  kindWord: (_kind: string) => string,
): { label: string; context: string } {
  if (!p.readable) return { label: kindWord(p.kind || ''), context: '' }
  if (p.label) return { label: p.label, context: p.context || '' }
  return { label: p.context || kindWord(p.kind || ''), context: '' }
}

// A chip's tile: its kind's icon, tinted in the kind's hue only for something
// the reader may read.
export function chipTile(kind: string, readable: boolean): { tile: string; icon: string } {
  const k = resourceKind(kind)
  return {
    tile: `link-chip-tile ${readable && k ? hue(k.hue).tint : ''}`.trim(),
    icon: k?.icon || 'pi pi-link',
  }
}

// The status a chip draws: only for something the reader may read, and only
// in the colours its option sets.
export function chipStatus(
  p: LinkPreview,
): { text: string; background: string; color: string } | undefined {
  const style = p.statusStyle
  if (!p.readable || !p.status || !(style?.backgroundColor || style?.textColor)) return undefined
  return { text: p.status, background: style.backgroundColor || '', color: style.textColor || '' }
}

// A message's text with every web address a link, links to other sites
// opening in a new tab, and each link into @Human the reader's preview names
// drawn as a chip: the kind's tile, the name, where it lives and its status. A link not yet
// named stays a plain link. Text goes in through the DOM, which escapes it,
// and classes come from the kind table, never from the preview.
export function decorateLinks(
  html: string,
  origin: string,
  previewOf: (_href: string) => LinkPreview | undefined,
  kindWord: (_kind: string) => string,
): string {
  if (!html || typeof DOMParser === 'undefined') return html
  if (!html.includes('<a') && !URL_RE.test(html)) return html
  URL_RE.lastIndex = 0
  const doc = new DOMParser().parseFromString(html, 'text/html')
  linkifyNodes(doc)

  for (const a of doc.querySelectorAll('a[href]')) {
    const href = a.getAttribute('href') || ''
    const path = internalPath(href, origin)
    if (!path) {
      a.setAttribute('target', '_blank')
      a.setAttribute('rel', 'noopener noreferrer nofollow')
      continue
    }
    a.removeAttribute('target')
    const p = previewOf(href)
    if (!p?.kind) continue

    const { label, context } = linkWords(p, kindWord)
    a.className = p.readable ? 'link-chip' : 'link-chip link-chip-muted'
    a.setAttribute('data-kind', p.kind)
    a.setAttribute('data-testid', 'messaging-link-chip')
    a.textContent = ''

    const look = chipTile(p.kind, !!p.readable)
    const tile = doc.createElement('span')
    tile.className = look.tile
    const icon = doc.createElement('i')
    icon.className = look.icon
    icon.setAttribute('aria-hidden', 'true')
    tile.append(icon)

    const name = doc.createElement('span')
    name.className = 'link-chip-label'
    name.textContent = label
    a.append(tile, name)

    if (context) {
      const where = doc.createElement('span')
      where.className = 'link-chip-context'
      where.textContent = `· ${context}`
      a.append(where)
    }

    const pill = chipStatus(p)
    if (pill) {
      const status = doc.createElement('span')
      status.className = 'link-chip-status'
      status.setAttribute('data-testid', 'link-chip-status')
      status.style.backgroundColor = pill.background
      status.style.color = pill.color
      status.textContent = pill.text
      a.append(status)
    }
  }
  return doc.body.innerHTML
}
