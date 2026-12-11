import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CChatComposer from './CChatComposer.vue'
import { forgetDrafts, readDraft, writeDraft } from '../../utils/chatDrafts'

const TextareaStub = {
  props: ['modelValue'],
  emits: ['update:modelValue', 'keydown'],
  template:
    '<textarea :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" @keydown="$emit(\'keydown\', $event)" />',
}
const ButtonStub = {
  props: ['disabled'],
  emits: ['click'],
  template: '<button :disabled="disabled" @click="$emit(\'click\')" />',
}

const PopoverStub = {
  template: '<div><slot /></div>',
  methods: { toggle() {}, hide() {} },
}
const PickerStub = {
  emits: ['select'],
  template: '<button data-testid="pick-party" @click="$emit(\'select\', { emoji: \'🎉\' })" />',
}

const render = (props = {}) =>
  mount(CChatComposer, {
    props,
    global: {
      stubs: {
        Textarea: TextareaStub,
        Button: ButtonStub,
        CUserAvatar: true,
        Popover: PopoverStub,
        CEmojiPicker: PickerStub,
      },
      directives: { tooltip: {} },
    },
  })

describe('CChatComposer', () => {
  it('holds the text and the send button in one box', () => {
    const box = render().find('[data-testid="chat-composer-box"]')
    expect(box.find('textarea').exists()).toBe(true)
    expect(box.find('[data-testid="chat-composer-send"]').exists()).toBe(true)
  })

  it('sends on Enter and empties the box; an empty box sends nothing', async () => {
    const w = render()
    const ta = w.find('textarea')
    await ta.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('send')).toBeUndefined()
    await ta.setValue('Hello')
    await ta.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('send')?.[0]).toEqual(['Hello'])
    expect((ta.element as HTMLTextAreaElement).value).toBe('')
  })

  it('tells the host about ↑ in an empty box only', async () => {
    const w = render()
    const ta = w.find('textarea')
    await ta.trigger('keydown', { key: 'ArrowUp' })
    expect(w.emitted('up')).toHaveLength(1)
    await ta.setValue('Hello')
    await ta.trigger('keydown', { key: 'ArrowUp' })
    expect(w.emitted('up')).toHaveLength(1)
  })

  it('offers Stop in place of send while a stoppable reply runs', () => {
    const w = render({ stoppable: true, loading: true })
    expect(w.find('[data-testid="chat-composer-stop"]').exists()).toBe(true)
    expect(w.find('[data-testid="chat-composer-send"]').exists()).toBe(false)
  })

  describe('with files', () => {
    const file = (name: string) => new File(['x'], name, { type: 'text/plain' })

    it('offers no paperclip unless attachable', () => {
      expect(render().find('[data-testid="chat-composer-attach"]').exists()).toBe(false)
      expect(
        render({ attachable: true }).find('[data-testid="chat-composer-attach"]').exists(),
      ).toBe(true)
    })

    it('hands over the files picked through the device picker, any type', async () => {
      const w = render({ attachable: true })
      const input = w.find('[data-testid="chat-composer-file-input"]')
      expect(input.attributes('multiple')).toBeDefined()
      // no accept or capture: a phone offers its camera, photos and files
      expect(input.attributes('accept')).toBeUndefined()
      expect(input.attributes('capture')).toBeUndefined()
      Object.defineProperty(input.element, 'files', { value: [file('a.pdf'), file('b.png')] })
      await input.trigger('change')
      expect((w.emitted('attach')?.[0]?.[0] as File[]).map(f => f.name)).toEqual(['a.pdf', 'b.png'])
    })

    it('takes files pasted into the box', async () => {
      const w = render({ attachable: true })
      const paste = new Event('paste', { cancelable: true }) as any
      paste.clipboardData = { files: [file('shot.png')] }
      w.find('textarea').element.dispatchEvent(paste)
      expect((w.emitted('attach')?.[0]?.[0] as File[]).map(f => f.name)).toEqual(['shot.png'])
      expect(paste.defaultPrevented).toBe(true)
    })

    it('sends files alone once they have uploaded, and never a failed one', async () => {
      const files = [{ key: 'k1', name: 'a.pdf', progress: 0.4 }]
      const w = render({ attachable: true, files, filesReady: false })
      const send = w.find('[data-testid="chat-composer-send"]')
      expect(send.attributes('disabled')).toBeDefined()

      await w.setProps({ files: [{ ...files[0], progress: 1 }], filesReady: true })
      expect(send.attributes('disabled')).toBeUndefined()
      await w.find('textarea').trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')?.[0]).toEqual([''])

      await w.setProps({ files: [{ ...files[0], failed: true, error: 'no' }], filesReady: true })
      expect(send.attributes('disabled')).toBeDefined()
    })

    it('lists the picked files, each with its remove control', async () => {
      const w = render({
        attachable: true,
        files: [{ key: 'k1', name: 'release-notes.pdf', progress: 1 }],
      })
      const row = w.find('[data-testid="chat-composer-file"]')
      expect(row.text()).toContain('release-notes.pdf')
      await row.find('[data-testid="chat-composer-file-remove"]').trigger('click')
      expect(w.emitted('remove')?.[0]).toEqual(['k1'])
    })
  })

  describe('with people to mention', () => {
    const people = [
      { userID: '11', label: 'Ana Novak', handle: 'ana' },
      { userID: '12', label: 'Bor Kos', handle: 'bor' },
      { userID: '0', label: 'room', hint: 'Everyone here' },
    ]
    const type = async (w: ReturnType<typeof render>, value: string) => {
      const ta = w.find('textarea')
      await ta.setValue(value)
      await ta.trigger('input')
    }
    const options = (w: ReturnType<typeof render>) =>
      w.findAll('[data-testid="chat-mention-option"]').map(o => o.attributes('data-user-id'))

    it('opens the list on @ and narrows it as letters are typed', async () => {
      const w = render({ mentionable: people })
      await type(w, 'hi @')
      expect(options(w)).toEqual(['11', '12', '0'])
      await type(w, 'hi @bo')
      expect(options(w)).toEqual(['12'])
      await type(w, 'hi @zz')
      expect(w.find('[data-testid="chat-mention-list"]').exists()).toBe(false)
    })

    it('picks with Enter instead of sending, and sends the picks still named', async () => {
      const w = render({ mentionable: people })
      await type(w, 'hi @a')
      await w.find('textarea').trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')).toBeUndefined()
      expect((w.find('textarea').element as HTMLTextAreaElement).value).toBe('hi @Ana Novak ')

      await type(w, 'hi @Ana Novak and @')
      await w.find('textarea').trigger('keydown', { key: 'ArrowDown' })
      await w.find('textarea').trigger('keydown', { key: 'Tab' })
      expect((w.find('textarea').element as HTMLTextAreaElement).value).toBe(
        'hi @Ana Novak and @Bor Kos ',
      )

      await w.find('textarea').trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')?.[0]).toEqual([
        'hi @Ana Novak and @Bor Kos ',
        [
          { userID: '11', label: 'Ana Novak' },
          { userID: '12', label: 'Bor Kos' },
        ],
      ])
    })

    it('draws the pick as a chip in a chip box, and sends it on Enter', async () => {
      const w = mount(CChatComposer, {
        props: { mentionable: people, mentionChips: true },
        global: {
          stubs: {
            Button: ButtonStub,
            CUserAvatar: true,
            Popover: PopoverStub,
            CEmojiPicker: PickerStub,
          },
          directives: { tooltip: {} },
        },
        attachTo: document.body,
      })
      await vi.dynamicImportSettled()
      await flushPromises()
      const box = w.findComponent({ name: 'CMentionBox' }).vm as any
      box.editor.commands.insertContent('hi @a')
      await flushPromises()
      const input = w.find('[data-testid="mention-box-input"]')
      await input.trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')).toBeUndefined()
      expect(input.findAll('.mention').map(c => c.attributes('data-id'))).toEqual(['11'])

      await input.trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')?.[0]).toEqual([
        'hi @Ana Novak ',
        [{ userID: '11', label: 'Ana Novak' }],
      ])
      w.unmount()
    })

    it('closes on Esc, and a click picks', async () => {
      const w = render({ mentionable: people })
      await type(w, '@r')
      await w.find('textarea').trigger('keydown', { key: 'Escape' })
      expect(w.find('[data-testid="chat-mention-list"]').exists()).toBe(false)
      await w.find('textarea').trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')?.[0]).toEqual(['@r', []])

      await type(w, '@r')
      await w.find('[data-testid="chat-mention-option"]').trigger('mousedown')
      expect((w.find('textarea').element as HTMLTextAreaElement).value).toBe('@room ')
    })

    it('offers nothing without people, and sends the text alone', async () => {
      const w = render()
      await type(w, 'hi @a')
      expect(w.find('[data-testid="chat-mention-list"]').exists()).toBe(false)
      await w.find('textarea').trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')?.[0]).toEqual(['hi @a'])
    })
  })

  describe('with emoji', () => {
    const type = async (w: ReturnType<typeof render>, value: string, caret = value.length) => {
      const ta = w.find('textarea')
      await ta.setValue(value)
      ;(ta.element as HTMLTextAreaElement).setSelectionRange(caret, caret)
      await ta.trigger('input')
    }
    const value = (w: ReturnType<typeof render>) =>
      (w.find('textarea').element as HTMLTextAreaElement).value
    // the emoji list arrives by a dynamic import
    const loaded = () => import('@tiptap/extension-emoji').then(() => flushPromises())
    const list = (w: ReturnType<typeof render>) =>
      w.findAll('[data-testid="chat-emoji-option"]').map(o => o.attributes('data-emoji'))

    it('puts a picked emoji in at the caret, over a selection', async () => {
      const w = render({ emojiPicker: true })
      await type(w, 'see you soon', 7)
      ;(w.find('textarea').element as HTMLTextAreaElement).setSelectionRange(4, 8)
      await w.find('[data-testid="chat-composer-emoji"]').trigger('click')
      await w.find('[data-testid="pick-party"]').trigger('click')
      expect(value(w)).toBe('see 🎉soon')
    })

    it('has no emoji button unless asked', () => {
      expect(render().find('[data-testid="chat-composer-emoji"]').exists()).toBe(false)
    })

    it('suggests emoji for a :word of two letters or more and picks with Enter', async () => {
      const w = render({ emojiShortcodes: true })
      await loaded()
      await type(w, 'great :t')
      expect(list(w)).toEqual([])
      await type(w, 'great :thumbsu')
      expect(list(w)[0]).toBe('👍')
      await w.find('textarea').trigger('keydown', { key: 'Enter' })
      expect(w.emitted('send')).toBeUndefined()
      expect(value(w)).toBe('great 👍 ')
    })

    it('leaves a colon inside a word alone, and closes on Esc', async () => {
      const w = render({ emojiShortcodes: true })
      await loaded()
      await type(w, 'at 10:30 or a:thumbs')
      expect(list(w)).toEqual([])
      await type(w, ':smile')
      expect(list(w).length).toBeGreaterThan(0)
      await w.find('textarea').trigger('keydown', { key: 'Escape' })
      expect(list(w)).toEqual([])
    })

    it('offers no list unless asked', async () => {
      const w = render()
      await type(w, ':smile')
      expect(w.find('[data-testid="chat-emoji-list"]').exists()).toBe(false)
    })
  })
})

describe('CChatComposer drafts', () => {
  const people = [{ userID: '11', label: 'Ana Novak', handle: 'ana' }]
  const box = (w: ReturnType<typeof render>) =>
    (w.find('textarea').element as HTMLTextAreaElement).value

  beforeEach(() => localStorage.clear())

  it('keeps each conversation its own draft, picks included, and drops it once sent', async () => {
    const w = render({ draftKey: 'room.1', mentionable: people })
    const ta = w.find('textarea')
    await ta.setValue('hi @a')
    await ta.trigger('input')
    await ta.trigger('keydown', { key: 'Enter' })
    expect(box(w)).toBe('hi @Ana Novak ')

    await w.setProps({ draftKey: 'room.2' })
    expect(box(w)).toBe('')
    await ta.setValue('other room')
    await flushPromises()

    await w.setProps({ draftKey: 'room.1' })
    expect(box(w)).toBe('hi @Ana Novak ')
    await ta.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('send')?.[0]).toEqual([
      'hi @Ana Novak ',
      [{ userID: '11', label: 'Ana Novak' }],
    ])
    await flushPromises()
    expect(readDraft('room.1')).toBeNull()
    expect(readDraft('room.2')?.text).toBe('other room')
  })

  it('keeps the last keystroke when the conversation changes in the same moment', async () => {
    const w = render({ draftKey: 'room.1' })
    const ta = w.find('textarea').element as HTMLTextAreaElement
    ta.value = 'typed just before the switch'
    ta.dispatchEvent(new Event('input'))
    await w.setProps({ draftKey: 'room.2' })
    expect(readDraft('room.1')?.text).toBe('typed just before the switch')
    expect(readDraft('room.2')).toBeNull()
  })

  it('finds a kept draft again after a reload', async () => {
    writeDraft('room.3', { text: 'left over', picks: [] })
    const w = render({ draftKey: 'room.3' })
    expect(box(w)).toBe('left over')
  })

  it('keeps nothing without a key', async () => {
    const w = render()
    await w.find('textarea').setValue('passing thought')
    await flushPromises()
    expect(localStorage.length).toBe(0)
  })

  it('lets every draft go on sign-out', () => {
    writeDraft('a', { text: 'one', picks: [] })
    writeDraft('b', { text: 'two', picks: [] })
    localStorage.setItem('rightSidebar.width', '600')
    forgetDrafts()
    expect(readDraft('a')).toBeNull()
    expect(readDraft('b')).toBeNull()
    expect(localStorage.getItem('rightSidebar.width')).toBe('600')
  })
})
