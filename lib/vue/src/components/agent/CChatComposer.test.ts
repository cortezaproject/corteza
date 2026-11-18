import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CChatComposer from './CChatComposer.vue'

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

const render = (props = {}) =>
  mount(CChatComposer, {
    props,
    global: {
      stubs: { Textarea: TextareaStub, Button: ButtonStub, CUserAvatar: true },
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
})
