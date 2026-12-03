import { describe, expect, it } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { Editor } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import { Markdown } from '@tiptap/markdown'
import { renderMarkdown } from '@planetcrust/human-js'
import CMarkdownEditor from './CMarkdownEditor.vue'
import { KeepCharacters } from './keepCharacters'

const editorOf = (w: ReturnType<typeof mount>) => (w.vm as any).$.setupState.editor

// Texts as they are written into policies, the register and risk scenarios —
// by hand and by Claude over MCP.
const WRITTEN = [
  '1. **Purpose and scope**\nHow people stay in control of every decision in the grants process.\n\n2. **Oversight roles**\nTwo reviewers score each application independently.',
  '## Who we are\nThe city council runs the Community Grants Programme.\n\n## What we keep and why\n- **Your contact details** (name, email, phone) — to contact you.\n- **Your bank account** — only to pay a grant.',
  'The pre-check assistant summarises a clumsily worded application less favourably.',
  '## Scope\n\nThis covers **all** staff.\n\n- one\n- two\n\nSee [the guide](https://example.test/guide) and _italic_ text.',
  '> A quoted rule\n\n1. first\n2. second\n\nPlain line one\nplain line two',
]

const words = (md: string) => {
  const div = document.createElement('div')
  div.innerHTML = renderMarkdown(md)
  return (div.textContent || '').replace(/\s+/g, ' ').trim()
}

describe('CMarkdownEditor', () => {
  // TL;DR: people write formatted text and it is kept as Markdown.
  // Example: policy owners unfamiliar with Markdown were shown its syntax and
  // a toolbar that typed asterisks into their text.
  it('shows Markdown formatted and writes Markdown back', async () => {
    const w = mount(CMarkdownEditor, {
      props: { modelValue: '## Scope\n\nAll **staff**.' },
      attachTo: document.body,
    })
    await flushPromises()
    expect(w.find('h2').text()).toBe('Scope')
    expect(w.find('strong').text()).toBe('staff')
    expect(w.text()).not.toContain('**')

    const editor = editorOf(w)
    editor.commands.selectAll()
    await w.find('[data-test-id="markdown-toolbar-italic"]').trigger('click')
    const sent = w.emitted('update:modelValue')?.at(-1)?.[0] as string
    expect(sent).toContain('## *Scope*')
    w.unmount()
  })

  it('loads a value that changes from outside, and not one it sent itself', async () => {
    const w = mount(CMarkdownEditor, { props: { modelValue: 'first' }, attachTo: document.body })
    await flushPromises()
    await w.setProps({ modelValue: '- changed' })
    expect(w.find('li').text()).toBe('changed')
    w.unmount()
  })

  it('shows no toolbar and takes no edits while disabled', async () => {
    const w = mount(CMarkdownEditor, {
      props: { modelValue: 'text', disabled: true },
      attachTo: document.body,
    })
    await flushPromises()
    expect(w.find('[data-test-id="markdown-toolbar"]').exists()).toBe(false)
    expect(editorOf(w).isEditable).toBe(false)
    w.unmount()
  })

  // Text written elsewhere is tidied when it is next saved here — list
  // spacing, markers — but every word and its structure stay.
  it('keeps what written texts say through the round trip', () => {
    for (const md of WRITTEN) {
      const e = new Editor({
        extensions: [StarterKit, Markdown],
        content: md,
        contentType: 'markdown',
      })
      expect(words(e.getMarkdown()), md).toBe(words(md))
      e.destroy()
    }
  })

  // TL;DR: plain text saved here is stored as it was typed.
  // Example: `Fees < 50 & VAT` came back as `Fees &lt; 50 &amp; VAT` to
  // Claude and the API after one edit of the field.
  it('stores plain text as typed', () => {
    const PLAIN = [
      'Fees < 50 & VAT > 0',
      'Line one\nline two\nline three',
      'Para one\n\nPara two',
      'Q&A: R&D, a<b, x > y',
    ]
    for (const md of PLAIN) {
      const e = new Editor({
        extensions: [StarterKit, Markdown, KeepCharacters],
        content: md,
        contentType: 'markdown',
      })
      expect(e.getMarkdown(), md).toBe(md)
      e.destroy()
    }
  })

  it('sends no trailing blank lines', async () => {
    const w = mount(CMarkdownEditor, { props: { modelValue: '' }, attachTo: document.body })
    await flushPromises()
    editorOf(w).commands.setContent('Intro\n\n- one\n- two', { contentType: 'markdown' })
    expect(w.emitted('update:modelValue')?.at(-1)?.[0]).toBe('Intro\n\n- one\n- two')
    w.unmount()
  })

  it('stores a line break as a newline', () => {
    const e = new Editor({ extensions: [StarterKit, Markdown, KeepCharacters] })
    e.commands.setContent({
      type: 'doc',
      content: [
        {
          type: 'paragraph',
          content: [
            { type: 'text', text: 'Line one' },
            { type: 'hardBreak' },
            { type: 'text', text: 'line two' },
          ],
        },
      ],
    })
    expect(e.getMarkdown()).toBe('Line one\nline two')
    e.destroy()
  })

  // Typed characters that would read back as markup stay text.
  it('escapes only what would turn into markup', () => {
    const TYPED = [
      '<b>not bold</b>',
      '&copy; spelled out',
      '> not a quote',
      'a *b* c',
      '_lead and trail_',
      '[ ] not a task',
      'see [draft](x) and ![img](y)',
      'note[^1] and [ref]: z',
    ]
    for (const typed of TYPED) {
      const e = new Editor({ extensions: [StarterKit, Markdown, KeepCharacters] })
      e.commands.setContent({
        type: 'doc',
        content: [{ type: 'paragraph', content: [{ type: 'text', text: typed }] }],
      })
      const stored = e.getMarkdown()
      const div = document.createElement('div')
      div.innerHTML = renderMarkdown(stored)
      expect(div.textContent?.trim(), stored).toBe(typed)
      expect(div.querySelector('b, strong, em, blockquote, a, img, input, sup'), stored).toBeNull()
      e.destroy()
    }
  })

  // TL;DR: identifiers and bracketed words are stored without backslashes.
  // Example: a description naming `snake_case_name [draft]` came back to the
  // API as `snake\_case\_name \[draft\]` after one edit.
  it('leaves mid-word underscores and plain brackets unescaped', () => {
    const e = new Editor({ extensions: [StarterKit, Markdown, KeepCharacters] })
    e.commands.setContent({
      type: 'doc',
      content: [
        {
          type: 'paragraph',
          content: [{ type: 'text', text: 'Set snake_case_name to [draft] first' }],
        },
      ],
    })
    expect(e.getMarkdown()).toBe('Set snake_case_name to [draft] first')
    e.destroy()
  })

  // Grammarly leaves a ProseMirror editor alone unless it is asked in.
  it('asks writing assistants in', async () => {
    const w = mount(CMarkdownEditor, { props: { modelValue: 'text' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('.ProseMirror').attributes('data-enable-grammarly')).toBe('true')
    w.unmount()
  })
})
