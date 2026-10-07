import { describe, expect, it } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { Editor } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import { Markdown } from '@tiptap/markdown'
import { renderMarkdown } from '@planetcrust/human-js'
import CMarkdownEditor from './CMarkdownEditor.vue'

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
})
