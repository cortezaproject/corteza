// A reply's knowledge sources, as the run keeps them: numbered as the
// reply's [n] markers, `cited` when the reply marks them.
export interface ChatSource {
  n: number
  kind: 'file' | 'url' | 'record' | string
  title: string
  ref?: string
  heading?: string
  text: string
  url?: string
  cited?: boolean
  attachmentID?: string
  namespaceID?: string
  moduleID?: string
  recordID?: string
}

const MARKER = /\[(\d+(?:\s*,\s*\d+)*)\]/g

// citeMarkers turns a rendered reply's [n] and [n, m] markers into buttons
// that open source n; markers naming no source, and text in code, stay as
// written.
export function citeMarkers(html: string, sources: ChatSource[] | undefined): string {
  if (!html || !sources?.length) return html
  const known = new Set(sources.map(s => s.n))
  let inCode = 0

  return html
    .split(/(<[^>]+>)/)
    .map(part => {
      if (part.startsWith('<')) {
        if (/^<(code|pre)\b/i.test(part)) inCode++
        else if (/^<\/(code|pre)>/i.test(part)) inCode = Math.max(0, inCode - 1)
        return part
      }
      if (inCode) return part
      return part.replace(MARKER, (whole, list: string) => {
        const ns = list.split(',').map(x => Number(x.trim()))
        if (!ns.every(n => known.has(n))) return whole
        return ns
          .map(n => `<button type="button" class="chat-cite" data-cite="${n}">${n}</button>`)
          .join('')
      })
    })
    .join('')
}

// sourcePlace is where a source's passage sits: its page or heading, or the
// module of a record.
export function sourcePlace(s: ChatSource): string {
  return [...new Set([s.ref, s.heading].filter(Boolean))].join(' · ')
}
