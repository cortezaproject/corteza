import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import CChoiceCard from '@planetcrust/human-vue/src/components/input/CChoiceCard.vue'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AiProviderPermits from './AiProviderPermits.vue'
import { auth, rolesWith } from '../connections/fixtures'

const CheckboxStub = {
  props: ['modelValue', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}

const RadioStub = {
  props: ['modelValue', 'value', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="radio" :checked="modelValue === value" :disabled="disabled" @change="$emit(\'update:modelValue\', value)" />',
}

const EDIT_SETUP = { setup: ['read', 'edit'] }

const provider = (id, name, extra = {}) => ({
  llmProviderID: id,
  name,
  handle: name.toLowerCase(),
  provider: 'anthropic',
  model: 'm',
  permitted: false,
  default: false,
  agents: 0,
  ...extra,
})

describe('AiProviderPermits', () => {
  let api

  const mountPermits = (props = {}) =>
    mountWithContext(
      AiProviderPermits,
      { systemAPI: api, auth },
      {
        props: {
          project: { projectID: '11', rootProjectID: '10', status: 'draft' },
          editable: true,
          ...props,
        },
        global: {
          components: { CChoiceCard, CInputChoices },
          stubs: { Checkbox: CheckboxStub, RadioButton: RadioStub, ProgressSpinner: true },
        },
      },
    )

  const checked = (w, id) => w.find(`[data-test-id="ap-row-${id}"] input`).element.checked

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(EDIT_SETUP) })
    api.userList = vi.fn().mockResolvedValue({ set: [] })
    api.projectListAiProviders = vi.fn().mockResolvedValue({
      set: [
        provider('2', 'Mistral', { permitted: true, agents: 1 }),
        provider('1', 'Claude', { permitted: true, default: true }),
        provider('3', 'Gemini'),
      ],
    })
    api.projectSetAiProviders = vi.fn(async ({ providers, defaultProvider }) => ({
      set: ['1', '2', '3'].map(id =>
        provider(id, { 1: 'Claude', 2: 'Mistral', 3: 'Gemini' }[id], {
          permitted: providers.includes(id),
          default: id === defaultProvider,
        }),
      ),
    }))
  })

  it('lists the providers by name with the Project AI marked', async () => {
    const w = mountPermits()
    await flushPromises()

    expect(api.projectListAiProviders).toHaveBeenCalledWith({ projectID: '11' })
    expect(w.findAll('[data-test-id="ap-name"]').map(n => n.text())).toEqual([
      'Claude',
      'Gemini',
      'Mistral',
    ])
    expect(checked(w, '1')).toBe(true)
    expect(checked(w, '3')).toBe(false)
    expect(w.find('[data-test-id="ap-default-tag-1"]').exists()).toBe(true)
    expect(w.find('[data-test-id="ap-default-note"]').text()).toBe(
      'project.console.aiProviders.defaultNote',
    )
  })

  it('ticking saves the whole list and keeps the default', async () => {
    const w = mountPermits()
    await flushPromises()

    await w.find('[data-test-id="ap-row-3"] input').setValue(true)
    await flushPromises()

    expect(api.projectSetAiProviders).toHaveBeenCalledWith({
      projectID: '11',
      providers: ['2', '1', '3'],
      defaultProvider: '1',
    })
  })

  it('unticking the default leaves the sole remaining provider as the default', async () => {
    const w = mountPermits()
    await flushPromises()

    await w.find('[data-test-id="ap-row-1"] input').setValue(false)
    await flushPromises()

    expect(api.projectSetAiProviders).toHaveBeenCalledWith({
      projectID: '11',
      providers: ['2'],
      defaultProvider: '2',
    })
  })

  it('a provider an agent runs on stays ticked', async () => {
    const w = mountPermits()
    await flushPromises()

    expect(w.find('[data-test-id="ap-row-2"] input').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test-id="ap-in-use-2"]').exists()).toBe(true)
  })

  it('picking the Project AI saves it as the default', async () => {
    const w = mountPermits()
    await flushPromises()

    await w.find('[data-test-id="ap-default-option-2"] input').trigger('change')
    await flushPromises()

    expect(api.projectSetAiProviders).toHaveBeenCalledWith({
      projectID: '11',
      providers: ['1', '2'],
      defaultProvider: '2',
    })
  })

  it.each([
    ['a version that is not a draft', { editable: false }, EDIT_SETUP, false],
    [
      'a role without Edit on Setup › AI Providers',
      {},
      { setup: ['read', 'edit'], 'setup.aiProviders': ['read'] },
      true,
    ],
  ])('is read-only on %s', async (_, props, builder, notice) => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(builder) })
    const w = mountPermits(props)
    await flushPromises()

    expect(w.find('[data-test-id="ap-read-only"]').exists()).toBe(notice)
    expect(w.find('[data-test-id="ap-row-3"] input').attributes('disabled')).toBeDefined()
  })
})
