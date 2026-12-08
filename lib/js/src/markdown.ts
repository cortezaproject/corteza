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

// A renderer that reads raw HTML in the source as markup (html) or shows it as
// the text it is.
function markdownIt(html: boolean): MarkdownIt {
  const md = new MarkdownIt({
    html,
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

  return md
}

const md = markdownIt(true)
const mdText = markdownIt(false)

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

export type MarkdownOptions = {
  // Raw HTML in the source renders as markup; false shows it as written, for
  // texts that were typed as plain text before they were Markdown.
  html?: boolean
}

export function renderMarkdown(source: string, { html = true }: MarkdownOptions = {}): string {
  if (!source) return ''
  return purify((html ? md : mdText).render(source))
}

// The chat set of Markdown, for a message: bold, italic, strikethrough,
// inline code, fenced code, quotes, lists and links. Headings, tables, rules,
// pictures and indented code stay the text that was typed, raw HTML shows as
// written, and bare web addresses are left for the caller to link.
const mdChat = new MarkdownIt({
  html: false,
  breaks: true,
  linkify: false,
  typographer: false,
}).disable(['heading', 'lheading', 'table', 'hr', 'image', 'reference', 'code'])

export function renderChatMarkdown(source: string): string {
  if (!source) return ''
  return purify(mdChat.render(source))
}

type Token = ReturnType<MarkdownIt['parse']>[number]

const asText = (token: Token, content: string) => ({ ...token, type: 'text', content }) as Token

// A Markdown text as one line of inline markup, for a row or a caption: bold,
// italics, code and links render; headings, lists, quotes and paragraphs run
// together as text, images leave their alt text, and raw HTML shows as written.
export function renderMarkdownInline(source: string): string {
  if (!source) return ''
  const env = {}
  const parts: string[] = []
  for (const token of mdText.parse(source, env)) {
    if (token.type === 'fence' || token.type === 'code_block') {
      const code = token.content.trim().replace(/\s+/g, ' ')
      if (code) parts.push(`<code>${mdText.utils.escapeHtml(code)}</code>`)
      continue
    }
    if (token.type !== 'inline' || !token.children) continue
    const children = token.children.flatMap((child): Token[] => {
      if (child.type === 'softbreak' || child.type === 'hardbreak') {
        return [asText(child, ' ')]
      }
      if (child.type === 'image') return [asText(child, child.content)]
      // Plugin markup such as a task-list checkbox; typed HTML arrives as text.
      if (child.type === 'html_inline') return []
      return [child]
    })
    const line = mdText.renderer.renderInline(children, mdText.options, env).trim()
    if (line) parts.push(line)
  }
  return purify(parts.join(' '))
}

// The first line of a Markdown text as the words it shows, for a title: no
// heading marks, emphasis, list markers or link targets, and `<` or `&` as
// written.
export function markdownLine(source: string): string {
  if (!source) return ''
  for (const token of mdText.parse(source, {})) {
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
