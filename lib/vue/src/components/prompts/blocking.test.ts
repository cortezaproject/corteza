import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { reactive } from 'vue'

const store = vi.hoisted(() => ({ value: null as any }))

vi.mock('../../stores/useWorkflowPromptsStore', () => ({
  useWorkflowPromptsStore: () => store.value,
}))

import CPromptModal from './CPromptModal.vue'
import CPromptToast from './CPromptToast.vue'
import { prompts as definitions } from './definitions'

const DialogStub = {
  props: ['visible', 'title', 'closable', 'closeOnEscape'],
  template: `<div v-if="visible" role="dialog" :data-closable="String(closable)" :data-esc="String(closeOnEscape)">
    <h2>{{ title }}</h2><slot /><footer><slot name="footer" /></footer></div>`,
}
const ButtonStub = {
  props: { label: String },
  template: '<button @click="$emit(\'click\')">{{ label }}<slot /></button>',
}
const global = {
  stubs: { CDialog: DialogStub, Button: ButtonStub },
  mocks: { $t: (k: string) => k },
}

const v = (value: unknown, type = 'String') => ({ '@value': value, '@type': type })
const alert = (stateID: string, title: string, blocking: unknown, createdAt: string) => ({
  stateID,
  ref: 'alert',
  createdAt,
  payload: { title: v(title), message: v(`${title} message`), blocking: v(blocking, 'Boolean') },
})

beforeEach(() => {
  store.value = reactive({
    prompts: [] as any[],
    isActive: false,
    current: undefined,
    isLoading: false,
    activate: vi.fn(),
    deactivate: vi.fn(),
    resume: vi.fn(),
    clear: vi.fn(),
  })
})

describe('a blocking workflow prompt', () => {
  it('opens the dialog by itself, with no way out but an answer', () => {
    store.value.prompts = [alert('1', 'Approve the import', true, '2026-11-03T10:00:00Z')]
    const dialog = mount(CPromptModal, { global }).find('[role=dialog]')

    expect(dialog.exists()).toBe(true)
    expect(dialog.find('h2').text()).toBe('Approve the import')
    expect(dialog.attributes('data-closable')).toBe('false')
    expect(dialog.attributes('data-esc')).toBe('false')
    expect(dialog.find('footer').text()).toBe('')
  })

  it('takes the flag as text too, and shows the oldest first', () => {
    store.value.prompts = [
      alert('2', 'Second', 'true', '2026-11-03T11:00:00Z'),
      alert('1', 'First', true, '2026-11-03T10:00:00Z'),
    ]
    expect(mount(CPromptModal, { global }).find('h2').text()).toBe('First')
  })

  it('answers the workflow through the prompt itself', async () => {
    const prompt = alert('1', 'Approve the import', true, '2026-11-03T10:00:00Z')
    store.value.prompts = [prompt]
    await mount(CPromptModal, { global }).find('[role=dialog] button').trigger('click')
    expect(store.value.resume).toHaveBeenCalledWith(prompt, expect.anything())
  })

  it('leaves a prompt that is not blocking to the toasts', () => {
    store.value.prompts = [alert('1', 'Just so you know', false, '2026-11-03T10:00:00Z')]
    expect(mount(CPromptModal, { global }).find('[role=dialog]').exists()).toBe(false)
  })

  it('is never a toast', () => {
    vi.spyOn(document, 'hasFocus').mockReturnValue(true)
    store.value.prompts = [
      alert('1', 'Approve the import', true, '2026-11-03T10:00:00Z'),
      alert('2', 'Just so you know', false, '2026-11-03T10:00:00Z'),
    ]
    const text = mount(CPromptToast, { global }).text()
    expect(text).toContain('Just so you know')
    expect(text).not.toContain('Approve the import')
  })

  it('can be set on the five prompts Corteza offers it on', () => {
    const withBlocking = definitions
      .filter(d => d.parameters?.some((p: any) => p.name === 'blocking'))
      .map(d => d.ref)
      .sort()
    expect(withBlocking).toEqual(['alert', 'choice', 'composeRecordPicker', 'input', 'options'])
  })
})
