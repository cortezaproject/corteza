import { describe, it, expect } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useUserStore } from '../../stores/useUserStore'
import { mount, flushPromises } from '@vue/test-utils'
import CRichTextInput from './CRichTextInput.vue'

// Every toolbar action goes through a tiptap extension. The extensions were
// regrouped in tiptap 3 (underline and link in the starter kit, tables and
// task lists in one package each), so make sure each command still exists
// and round-trips through the HTML the editor emits.

const content = [
  '<h2>Title</h2>',
  '<p><strong>bold</strong> <em>italic</em> <u>under</u> <s>strike</s> ',
  '<a href="https://example.tld">link</a> <mark data-color="#ff0">hl</mark> ',
  '<span style="color: #ff0000">red</span></p>',
  '<ul data-type="taskList"><li data-type="taskItem" data-checked="true"><label><input type="checkbox" checked="checked"><span></span></label><div><p>done</p></div></li></ul>',
  '<table><tbody><tr><th><p>h</p></th></tr><tr><td><p>c</p></td></tr></tbody></table>',
  '<p style="text-align: center">centered</p>',
  '<p>:smile:</p>',
].join('')

const mountEditor = async (modelValue = '') => {
  const w = mount(CRichTextInput, { props: { modelValue }, attachTo: document.body })
  await flushPromises()
  const editor = (w.vm as any).editor
  expect(editor, 'editor instance').toBeTruthy()
  return { w, editor }
}

describe('CRichTextInput extensions', () => {
  it('keeps every mark, node and style when loading content', async () => {
    const { editor } = await mountEditor(content)
    const html = editor.getHTML()

    for (const needle of [
      '<h2>',
      '<strong>',
      '<em>',
      '<u>',
      '<s>',
      'href="https://example.tld"',
      '<mark',
      'color: rgb(255, 0, 0)',
      'data-type="taskList"',
      'data-checked="true"',
      '<table',
      '<th',
      '<td',
      'text-align: center',
    ]) {
      expect(html, needle).toContain(needle)
    }
  })

  it('offers every command the toolbar uses', async () => {
    const { editor } = await mountEditor('<p>text</p>')
    const c = editor.commands

    for (const cmd of [
      'toggleBold',
      'toggleItalic',
      'toggleUnderline',
      'toggleStrike',
      'toggleHeading',
      'setParagraph',
      'toggleBulletList',
      'toggleOrderedList',
      'toggleTaskList',
      'toggleBlockquote',
      'toggleCodeBlock',
      'setHorizontalRule',
      'setLink',
      'unsetLink',
      'setColor',
      'setHighlight',
      'unsetHighlight',
      'setTextAlign',
      'unsetAllMarks',
      'insertTable',
      'deleteTable',
      'addRowAfter',
      'addColumnAfter',
    ]) {
      expect(typeof c[cmd], cmd).toBe('function')
    }

    editor.commands.selectAll()
    expect(editor.chain().focus().toggleBold().run()).toBe(true)
    expect(editor.isActive('bold')).toBe(true)
    expect(editor.chain().focus().toggleUnderline().run()).toBe(true)
    expect(editor.isActive('underline')).toBe(true)
    expect(editor.chain().focus().setLink({ href: 'https://x.tld' }).run()).toBe(true)
    expect(editor.isActive('link')).toBe(true)
    expect(editor.chain().focus().setColor('#00ff00').run()).toBe(true)
    expect(editor.getHTML()).toContain('color: rgb(0, 255, 0)')
    editor.commands.setTextSelection(2)
    expect(editor.chain().focus().toggleTaskList().run()).toBe(true)
    expect(editor.isActive('taskList')).toBe(true)
    expect(editor.getHTML()).toContain('data-type="taskList"')
  })

  it('highlights what is typed after a colour is picked, however often the picker reports it', async () => {
    const { w, editor } = await mountEditor('<p>hi </p>')
    editor.commands.setTextSelection(4)
    // The highlight picker is the second CInputColorPicker in the toolbar.
    const picker = w.findAllComponents({ name: 'CInputColorPicker' })[1]
    expect(picker, 'highlight picker').toBeTruthy()
    picker.vm.$emit('update:modelValue', '#FFFF00FF')
    picker.vm.$emit('update:modelValue', '#FFFF00FF')
    await flushPromises()
    // Typing goes through insertText, which carries the stored marks a pick leaves.
    editor.view.dispatch(editor.state.tr.insertText('yellow'))
    expect(editor.getHTML()).toMatch(/<mark[^>]*#ffff00[^>]*>yellow<\/mark>/i)
  })

  it('inserts emoji', async () => {
    const { editor } = await mountEditor('<p></p>')
    expect(editor.commands.setEmoji('smile')).toBe(true)
    expect(editor.getHTML()).toContain('data-type="emoji"')
    expect(editor.getHTML()).toContain('data-name="smile"')
  })
})

describe('CRichTextInput mentions', () => {
  // The shape server/pkg/xss/rich_text.go lets through and the mention
  // notifier reads back.
  const mentionHTML =
    '<span data-type="mention" class="mention" data-id="123" data-label="Ann Lee" data-mention-suggestion-char="@">@Ann Lee</span>'

  const mountWith = async (props: Record<string, unknown>) => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(CRichTextInput, {
      props,
      attachTo: document.body,
      global: { plugins: [pinia] },
    })
    await flushPromises()
    const editor = (w.vm as any).editor
    return { w, editor }
  }

  // Every attribute of every mention span, in a stable order.
  const mentionsIn = (html: string) =>
    [...new DOMParser().parseFromString(html, 'text/html').querySelectorAll('span')].map(el => ({
      attrs: Object.fromEntries([...el.attributes].map(a => [a.name, a.value]).sort()),
      text: el.textContent,
    }))

  const expected = {
    attrs: {
      class: 'mention',
      'data-id': '123',
      'data-label': 'Ann Lee',
      'data-mention-suggestion-char': '@',
      'data-type': 'mention',
    },
    text: '@Ann Lee',
  }

  const hasMention = (editor: any) =>
    editor.extensionManager.extensions.some((e: any) => e.name === 'mention')

  it('registers no mention extension without a source', async () => {
    const { editor } = await mountWith({ modelValue: `<p>${mentionHTML}</p>` })

    expect(hasMention(editor)).toBe(false)
    expect(editor.getHTML()).not.toContain('data-type="mention"')
  })

  it('serialises a mention in the shape the sanitiser allows', async () => {
    const { editor } = await mountWith({ modelValue: '', mentionSource: async () => [] })

    expect(hasMention(editor)).toBe(true)
    editor.commands.insertContent({
      type: 'mention',
      attrs: { id: '123', label: 'Ann Lee', mentionSuggestionChar: '@' },
    })
    expect(mentionsIn(editor.getHTML())).toEqual([expected])
  })

  it('keeps a stored mention when loading content', async () => {
    const { editor } = await mountWith({
      modelValue: `<p>hi ${mentionHTML}</p>`,
      mentionSource: async () => [],
    })

    expect(mentionsIn(editor.getHTML())).toEqual([expected])
    expect(editor.getText()).toBe('hi @Ann Lee')
  })

  it('stores a name that starts with @ with that one @', async () => {
    const { editor } = await mountWith({ modelValue: '', mentionSource: async () => [] })

    editor.commands.insertContent({
      type: 'mention',
      attrs: { id: '9', label: '@Human Test', mentionSuggestionChar: '@' },
    })
    expect(mentionsIn(editor.getHTML())[0].text).toBe('@Human Test')
    expect(editor.getText()).toBe('@Human Test')
  })

  it("shows the mentioned user's avatar and name on the chip in the editor, and never in what it stores", async () => {
    const { w, editor } = await mountWith({
      modelValue: `<p>hi ${mentionHTML}</p>`,
      mentionSource: async () => [],
    })
    useUserStore().storeUsers([{ userID: '123', name: 'Ann Lee' }])
    await flushPromises()

    expect(w.find('.mention .mention-avatar').text()).toBe('AL')
    expect(w.find('.mention').element.textContent).toBe('ALAnn Lee')
    expect(mentionsIn(editor.getHTML())).toEqual([expected])
  })

  it('suggests people for `@` and inserts the one picked with Enter, without submitting', async () => {
    const queries: string[] = []
    const source = async (q: string) => {
      queries.push(q)
      return [
        { id: '123', label: 'Ann Lee' },
        { id: '456', label: 'Bo Kim' },
      ]
    }
    const { w, editor } = await mountWith({
      modelValue: '',
      mentionSource: source,
      submitOnEnter: true,
    })

    editor.commands.focus()
    editor.commands.insertContent('@an')
    await new Promise(r => setTimeout(r, 350))
    await flushPromises()

    expect(queries).toContain('an')
    const options = document.body.querySelectorAll('.mention-option')
    expect(options.length).toBe(2)
    expect(document.body.querySelectorAll('.mention-option [data-user-avatar]').length).toBe(2)

    const press = (key: string) =>
      editor.view.someProp('handleKeyDown', (f: any) =>
        f(editor.view, new KeyboardEvent('keydown', { key })),
      )

    press('ArrowDown')
    press('ArrowUp')
    press('Enter')
    await flushPromises()

    expect(mentionsIn(editor.getHTML())).toEqual([expected])
    expect(w.emitted('submit')).toBeUndefined()
    expect(document.body.querySelector('.mention-dropdown')).toBeNull()
  })

  // Grammarly leaves a ProseMirror editor alone unless it is asked in.
  it('asks writing assistants in', async () => {
    const { w } = await mountEditor('<p>text</p>')
    expect(w.find('.ProseMirror').attributes('data-enable-grammarly')).toBe('true')
    w.unmount()
  })
})
