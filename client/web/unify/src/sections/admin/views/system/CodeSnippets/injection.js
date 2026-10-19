// The attributes the server copies onto each injected <script>, data-* aside
// (server/pkg/webapp/serve.go, traverseScriptsNode).
const KEPT_ATTRIBUTES = new Set([
  'src',
  'integrity',
  'crossorigin',
  'async',
  'defer',
  'type',
  'nomodule',
  'referrerpolicy',
  'nonce',
  'id',
])

function isKept(name) {
  return KEPT_ATTRIBUTES.has(name) || name.startsWith('data-')
}

// The host of an absolute or protocol-relative src; '' for one on the same site.
function hostOf(src) {
  if (!/^([a-z][a-z0-9+.-]*:)?\/\//i.test(src)) return ''
  try {
    return new URL(src, window.location.href).host
  } catch {
    return ''
  }
}

/**
 * What a snippet's code adds to a page: the server injects every <script>
 * element with an allow-list of its attributes and drops everything else.
 *
 * @returns {{
 *   scripts: Array<{ src: string, host: string, inline: boolean, lines: number,
 *     type: string, async: boolean, defer: boolean, dropped: string[] }>,
 *   ignored: Array<{ tag: string, count: number }>,
 * }}
 */
export function injectionPreview(code) {
  const doc = new DOMParser().parseFromString(code || '', 'text/html')

  const scripts = [...doc.querySelectorAll('script')].map(el => {
    const names = el.getAttributeNames()
    const src = el.getAttribute('src') || ''
    const content = el.textContent.trim()

    return {
      src,
      host: src ? hostOf(src) : '',
      inline: !src,
      lines: content ? content.split('\n').length : 0,
      type: el.getAttribute('type') || '',
      async: el.hasAttribute('async'),
      defer: el.hasAttribute('defer'),
      dropped: names.filter(n => !isKept(n)),
    }
  })

  const counts = new Map()
  const count = tag => counts.set(tag, (counts.get(tag) || 0) + 1)

  for (const el of [...doc.head.querySelectorAll('*'), ...doc.body.querySelectorAll('*')]) {
    if (el.tagName !== 'SCRIPT') count(el.tagName.toLowerCase())
  }

  const walker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT)
  while (walker.nextNode()) {
    const node = walker.currentNode
    if (node.textContent.trim() && !node.parentElement.closest('script')) count('#text')
  }

  return {
    scripts,
    ignored: [...counts].map(([tag, count]) => ({ tag, count })),
  }
}
