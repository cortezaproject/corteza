import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick, reactive } from 'vue'
import { useToastStackStore } from '../../stores/useToastStackStore'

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
    cancel: vi.fn(),
    clear: vi.fn(),
  })
  setActivePinia(createPinia())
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
    mount(CPromptToast, { global })
    expect(useToastStackStore().items.map(it => it.title)).toEqual(['Just so you know'])
  })

  it('can be set on the five prompts Corteza offers it on', () => {
    const withBlocking = definitions
      .filter(d => d.parameters?.some((p: any) => p.name === 'blocking'))
      .map(d => d.ref)
      .sort()
    expect(withBlocking).toEqual(['alert', 'choice', 'composeRecordPicker', 'input', 'options'])
  })
})

describe('a toast workflow prompt', () => {
  beforeEach(() => {
    vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  })

  it('is a prompt card ahead of the messages, with the prompt inside', () => {
    store.value.prompts = [alert('1', 'Approve the import', false, '2026-11-03T10:00:00Z')]
    mount(CPromptToast, { global })
    const stack = useToastStackStore()
    stack.push({ kind: 'success', title: 'Saved' })

    const [first] = stack.ordered
    expect(first).toMatchObject({
      id: 'prompt:1',
      kind: 'info',
      title: 'Approve the import',
      leads: true,
    })
    expect(first.bind?.()).toMatchObject({ payload: store.value.prompts[0].payload, size: 'small' })
  })

  it('shows the severity of its variant, else of its button, else info', () => {
    const withVars = (stateID: string, vars: Record<string, unknown>) => ({
      ...alert(stateID, `Prompt ${stateID}`, false, '2026-11-03T10:00:00Z'),
      payload: {
        title: v(`Prompt ${stateID}`),
        message: v('m'),
        ...Object.fromEntries(Object.entries(vars).map(([k, x]) => [k, v(x)])),
      },
    })
    store.value.prompts = [
      withVars('1', { buttonVariant: 'danger' }),
      withVars('2', { variant: 'success', buttonVariant: 'danger' }),
      withVars('3', { buttonVariant: 'warning' }),
      withVars('4', {}),
      withVars('5', { buttonVariant: 'dark' }),
    ]
    mount(CPromptToast, { global })
    const kinds = Object.fromEntries(useToastStackStore().items.map(it => [it.id, it.kind]))
    expect(kinds).toEqual({
      'prompt:1': 'error',
      'prompt:2': 'success',
      'prompt:3': 'warn',
      'prompt:4': 'info',
      'prompt:5': 'info',
    })
  })

  it('cancels the workflow when its card is closed', () => {
    const prompt = alert('1', 'Approve the import', false, '2026-11-03T10:00:00Z')
    store.value.prompts = [prompt]
    mount(CPromptToast, { global })

    useToastStackStore().close('prompt:1')
    expect(store.value.cancel).toHaveBeenCalledWith(prompt)
  })

  it('answers the workflow from the card, and leaves the stack once it is gone', async () => {
    const prompt = alert('1', 'Approve the import', false, '2026-11-03T10:00:00Z')
    store.value.prompts = [prompt]
    mount(CPromptToast, { global })
    const stack = useToastStackStore()

    await stack.items[0].on?.submit({ confirmed: true })
    expect(store.value.resume).toHaveBeenCalledWith(prompt, { confirmed: true })

    store.value.prompts = []
    await nextTick()
    expect(stack.items).toHaveLength(0)
    expect(store.value.cancel).not.toHaveBeenCalled()
  })

  it('shows nothing when the host hides toasts', () => {
    store.value.prompts = [alert('1', 'Approve the import', false, '2026-11-03T10:00:00Z')]
    mount(CPromptToast, { global, props: { hideToasts: true } })
    expect(useToastStackStore().items).toHaveLength(0)
  })
})
