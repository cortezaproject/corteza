import MarkdownIt from 'markdown-it'
import DOMPurify, { type Config, type DOMPurify as Purifier, type WindowLike } from 'dompurify'
// @ts-expect-error — no type defs published
import { full as emoji } from 'markdown-it-emoji'
// @ts-expect-error — no type defs published
import footnote from 'markdown-it-footnote'
// @ts-expect-error — no type defs published
import mark from 'markdown-it-mark'
// @ts-expect-error — no type defs published
import deflist from 'markdown-it-deflist'
// @ts-expect-error — no type defs published
import sub from 'markdown-it-sub'
// @ts-expect-error — no type defs published
import sup from 'markdown-it-sup'
// @ts-expect-error — no type defs published
import abbr from 'markdown-it-abbr'
// @ts-expect-error — no type defs published
import taskLists from 'markdown-it-task-lists'

const md = new MarkdownIt({
  html: true,
  breaks: true,
  linkify: true,
  typographer: false,
})
  .use(emoji)
  .use(footnote)
  .use(mark)
  .use(deflist)
  .use(sub)
  .use(sup)
  .use(abbr)
  .use(taskLists, { enabled: true, label: false })

const defaultLinkRender =
  md.renderer.rules.link_open ||
  function (tokens, idx, options, _env, self) {
    return self.renderToken(tokens, idx, options)
  }

md.renderer.rules.link_open = function (tokens, idx, options, env, self) {
  const token = tokens[idx]
  const targetIdx = token.attrIndex('target')
  if (targetIdx < 0) token.attrPush(['target', '_blank'])
  else token.attrs![targetIdx][1] = '_blank'

  const relIdx = token.attrIndex('rel')
  if (relIdx < 0) token.attrPush(['rel', 'noopener noreferrer'])
  else token.attrs![relIdx][1] = 'noopener noreferrer'

  return defaultLinkRender(tokens, idx, options, env, self)
}

// Tags that restyle or overlay the page or collect input, wherever the HTML came from.
const purifyConfig: Config = {
  ADD_ATTR: ['target', 'rel'],
  FORBID_TAGS: ['style', 'form', 'button', 'textarea', 'select', 'option', 'optgroup'],
}

let purifier: Purifier | undefined

// The purifier both entry points share, bound on first use to the window
// present then: the browser's, or a test's jsdom.
function purify(html: string): string {
  if (!purifier) {
    purifier = DOMPurify(globalThis.window as unknown as WindowLike)

    // A checkbox is the one input kept: task lists render as checkboxes.
    purifier.addHook('uponSanitizeElement', (node, data) => {
      if (data.tagName !== 'input') return
      if ((node as Element).getAttribute('type')?.toLowerCase() !== 'checkbox') {
        node.parentNode?.removeChild(node)
      }
    })

    // A link opens in place or in a new tab with no opener, never in another
    // frame; nothing positions itself over the page.
    purifier.addHook('afterSanitizeAttributes', node => {
      const el = node as HTMLElement
      if (el.hasAttribute?.('target')) {
        if (el.getAttribute('target')?.toLowerCase() === '_blank') {
          const rel = new Set((el.getAttribute('rel') || '').split(/\s+/).filter(Boolean))
          rel.delete('opener')
          rel.add('noopener').add('noreferrer')
          el.setAttribute('rel', [...rel].join(' '))
        } else {
          el.removeAttribute('target')
        }
      }
      if (el.style?.position) el.style.removeProperty('position')
    })
  }

  return purifier.sanitize(html, purifyConfig) as string
}

// Author-written HTML, made safe to render as it is.
//
// Where renderMarkdown turns source into HTML, this one only takes HTML apart:
// a value someone typed into a workflow prompt or a notification is shown the
// way it was written, minus anything that would run.
export function sanitizeHtml(html: string): string {
  if (!html) return ''
  return purify(html)
}

export function renderMarkdown(source: string): string {
  if (!source) return ''
  return purify(md.render(source))
}

// The first line of a Markdown text as the words it shows, for a title: no
// heading marks, emphasis, list markers or link targets, and `<` or `&` as
// written.
export function markdownLine(source: string): string {
  if (!source) return ''
  for (const token of md.parse(source, {})) {
    if (token.type === 'fence' || token.type === 'code_block') {
      const line = token.content.split('\n').find(l => l.trim())
      if (line) return line.trim()
      continue
    }
    if (token.type !== 'inline') continue
    let line = ''
    for (const child of token.children || []) {
      if (child.type === 'softbreak' || child.type === 'hardbreak') break
      if (child.type === 'text' || child.type === 'code_inline' || child.type === 'emoji') {
        line += child.content
      }
    }
    if (line.trim()) return line.trim()
  }
  return ''
}
