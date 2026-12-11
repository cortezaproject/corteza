import { describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import CMentionBox from './CMentionBox.vue'
import { textToNodes } from './CMentionBox/content'

const ana = { userID: '42', label: 'Ana Novak' }
const at = { userID: '9', label: '@Human Test' }

// The box over a text and its picks, with the value it writes back.
async function boxWith(start: string, picks = [ana], faceOf: any = () => null) {
  const value = ref(start)
  const Host = defineComponent({
    setup: () => () =>
      h(CMentionBox, {
        modelValue: value.value,
        'onUpdate:modelValue': (v: string) => (value.value = v),
        picks,
        faceOf,
      }),
  })
  const w = mount(Host, { attachTo: document.body })
  await flushPromises()
  const box = w.findComponent(CMentionBox).vm as any
  return { w, value, box, editor: box.editor, field: box.field }
}

const chips = (w: any) => w.findAll('.mention').map((c: any) => c.element.textContent)

// TL;DR: the box's value is the text a textarea would hold; a picked "@Name"
// in it is drawn as a chip, and the chip stands for that "@Name" in the value.
// Example: "hi @Ana Novak and Bo" with Ana picked shows one chip, Ana Novak,
// and still reads "hi @Ana Novak and Bo".
describe('CMentionBox', () => {
  it('draws a picked name as a chip and keeps it as "@Name" in its value', async () => {
    const { w, value, editor } = await boxWith('hi @Ana Novak and Bo')
    expect(chips(w)).toEqual(['@Ana Novak'])
    expect(editor.state.doc.firstChild.childCount).toBe(3)
    expect(value.value).toBe('hi @Ana Novak and Bo')
  })

  it('draws the chip with its face and the name when there is a face', async () => {
    const { w } = await boxWith('@Ana Novak', [ana], (id: string) =>
      id === '42' ? { initials: 'AN' } : null,
    )
    expect(chips(w)).toEqual(['ANAna Novak'])
    expect(w.find('.mention .mention-avatar').text()).toBe('AN')
  })

  it('keeps a name that starts with @ to its one @', async () => {
    const { w, value } = await boxWith('ask @Human Test', [at])
    expect(chips(w)).toEqual(['@Human Test'])
    expect(value.value).toBe('ask @Human Test')
  })

  it('writes typed text, line breaks and a removed chip back into its value', async () => {
    const { value, editor } = await boxWith('@Ana Novak hi')
    editor.commands.setTextSelection(editor.state.doc.content.size - 1)
    editor.commands.insertContent('!')
    expect(value.value).toBe('@Ana Novak hi!')
    editor.commands.setHardBreak()
    editor.commands.insertContent('two')
    expect(value.value).toBe('@Ana Novak hi!\ntwo')
    editor.commands.deleteRange({ from: 1, to: 2 })
    expect(value.value).toBe(' hi!\ntwo')
  })

  it('takes a chip whole on Backspace, its @ included', async () => {
    const { value, editor, field } = await boxWith('x @Ana Novak')
    field.setSelectionRange(12, 12)
    editor.view.someProp('handleKeyDown', (f: any) =>
      f(editor.view, new KeyboardEvent('keydown', { key: 'Backspace' })),
    )
    expect(value.value).toBe('x ')
  })

  it('reads and sets the caret in text offsets, a chip counted as its "@Name"', async () => {
    const { field } = await boxWith('a @Ana Novak b')
    field.setSelectionRange(13, 13)
    expect(field.selectionStart).toBe(13)
    field.setSelectionRange(5, 5)
    // inside the chip's text: after the chip
    expect(field.selectionStart).toBe(12)
    field.setSelectionRange(0, 14)
    expect([field.selectionStart, field.selectionEnd]).toEqual([0, 14])
  })

  it('draws a chip once the text is set from outside and the pick follows', async () => {
    const value = ref('')
    const picks = ref<any[]>([])
    const Host = defineComponent({
      setup: () => () =>
        h(CMentionBox, {
          modelValue: value.value,
          'onUpdate:modelValue': (v: string) => (value.value = v),
          picks: picks.value,
        }),
    })
    const w = mount(Host, { attachTo: document.body })
    await flushPromises()
    value.value = 'hey @Ana Novak '
    picks.value = [ana]
    await nextTick()
    expect(chips(w)).toEqual(['@Ana Novak'])
    expect(value.value).toBe('hey @Ana Novak ')
  })
})

describe('textToNodes', () => {
  it('makes picked names chips at a word end, line breaks hard breaks', () => {
    expect(textToNodes('@Ana Novak\n@Ana Novakx', [ana])).toEqual([
      { type: 'mention', attrs: { id: '42', label: 'Ana Novak', mentionSuggestionChar: '@' } },
      { type: 'hardBreak' },
      { type: 'text', text: '@Ana Novakx' },
    ])
    expect(textToNodes('', [ana])).toEqual([])
  })
})
