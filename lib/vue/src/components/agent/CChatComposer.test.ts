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
      stubs: { Textarea: TextareaStub, Button: ButtonStub },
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
})
