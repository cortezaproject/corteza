import { Extension, type JSONContent } from '@tiptap/vue-3'

type Manager = {
  codeTypes: Set<string>
  nodeTypeRegistry: Map<string, { renderMarkdown?: () => string }[]>
  encodeTextForMarkdown: (text: string, node: JSONContent, parent?: JSONContent) => string
}

const markName = (m: string | { type: string }) => (typeof m === 'string' ? m : m.type)

const wordChar = /[\p{L}\p{N}]/u

// Text as typed, made safe to read back as Markdown: a character is escaped
// only where it would otherwise turn into something else — `<` opening a tag,
// `&` spelling an entity, `>` opening a quote, `_` at a word's edge, a `[`
// that could open a task box, image or footnote, a `]` that could close a
// link, and the other inline syntax characters — so `a < b & c`, `snake_case`
// and `[draft]` are stored as written.
export function encodeText(text: string): string {
  return text
    .replace(/[\\`*~]/g, '\\$&')
    .replace(/_/g, (m, i: number, s: string) =>
      wordChar.test(s[i - 1] || '') && wordChar.test(s[i + 1] || '') ? m : '\\_',
    )
    .replace(/\[/g, (m, i: number, s: string) =>
      /(^|\n)[ \t]*$/.test(s.slice(0, i)) || s[i - 1] === '!' || s[i + 1] === '^' ? '\\[' : m,
    )
    .replace(/\](?=[([:]|$)/g, '\\]')
    .replace(/&(?=#?\w+;)/g, '&amp;')
    .replace(/<(?=[/!?]|[A-Za-z][\w-]*(?:[\s/>]|$)|[A-Za-z][\w+.-]*:)/g, '&lt;')
    .replace(/(^|\n)([ \t]*)>/g, '$1$2\\>')
}

// Writes text nodes with encodeText instead of the Markdown extension's own
// encoding, which turns every &, < and > into an entity, and a line break as
// the newline it was written as rather than two trailing spaces; the renderer
// keeps newlines as breaks. Text inside code is left alone, as the extension
// leaves it. The low priority runs it after the Markdown extension has made
// its manager.
export const KeepCharacters = Extension.create({
  name: 'keepCharacters',
  priority: 1,

  onBeforeCreate() {
    const manager = this.editor.storage.markdown?.manager as unknown as Manager | undefined
    if (!manager) return
    for (const spec of manager.nodeTypeRegistry.get('hardBreak') || []) {
      spec.renderMarkdown = () => '\n'
    }
    manager.encodeTextForMarkdown = (text, node, parent) => {
      const inCode =
        (parent?.type != null && manager.codeTypes.has(parent.type)) ||
        (node.marks || []).some(m => manager.codeTypes.has(markName(m)))
      return inCode ? text : encodeText(text)
    }
  },
})
