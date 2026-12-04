import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

// The instance's assistant settings: the page opens clean, lists for each
// place only the agents offered there, and Save writes only what changed.

vi.mock('@planetcrust/human-vue', async importOriginal => {
  const { offeredIn } = await importOriginal()
  const slot = name => ({ name, template: '<div><slot /></div>' })
  return {
    offeredIn,
    useRBACStore: () => ({ can: () => true }),
    components: {
      CEditorSection: slot('CEditorSection'),
      CEditorSections: { template: '<div><slot name="toolbar" /><slot /></div>' },
      CPageHeader: { template: '<div><slot name="actions" /></div>' },
      CSavedAt: { template: '<span />' },
      CErrorState: { name: 'CErrorState', props: ['message'], template: '<div />' },
      CInputSelect: {
        name: 'CInputSelect',
        props: ['modelValue', 'options', 'inputId'],
        emits: ['update:modelValue'],
        template: '<div />',
      },
      CLoadingState: { name: 'CLoadingState', template: '<div data-testid="loading" />' },
      CViewContainer: slot('CViewContainer'),
    },
  }
})
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import Index from './Index.vue'

const toggle = {
  name: 'CInputToggleCard',
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template: '<div />',
}

const agents = [
  {
    agentID: '1',
    status: 'active',
    meta: { system: 'human_assistant', offer: { everyone: true } },
  },
  { agentID: '2', status: 'active', meta: { short: 'Guide', offer: { everyone: true } } },
  {
    agentID: '3',
    status: 'active',
    meta: { short: 'Home helper', offer: { roles: ['5'], notIn: ['assistant'] } },
  },
  { agentID: '4', status: 'active', meta: { short: 'Block only', offer: {} } },
]

async function mountPage(settings = []) {
  const api = {
    settingsList: vi.fn(async () => settings),
    agentList: vi.fn(async () => ({ set: agents })),
    applicationList: vi.fn(async () => ({
      set: [{ applicationID: '9', unify: { url: 'assistant/' } }],
    })),
    settingsUpdate: vi.fn(async () => ({})),
  }
  const wrapper = mount(Index, {
    global: {
      provide: {
        $SystemAPI: api,
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() },
      },
      mocks: { $t: k => k },
      stubs: {
        Teleport: true,
        RouterLink: { template: '<a><slot /></a>' },
        CInputToggleCard: toggle,
        CFormGroup: { template: '<div><slot /></div>' },
        CEditorActions: { template: '<div><slot /></div>' },
        Button: {
          props: ['disabled'],
          emits: ['click'],
          template: '<button :disabled="disabled" @click="$emit(\'click\')"><slot /></button>',
        },
      },
    },
  })
  await flushPromises()
  return { wrapper, api }
}

const select = (w, key) =>
  w
    .findAllComponents({ name: 'CInputSelect' })
    .find(c => c.props('inputId') === `admin-assistant-${key}-agent`)
const save = w => w.find('[data-testid="admin-assistant-save"]')

describe('Admin › Assistant', () => {
  it('opens clean on the shipped assistant with picking on', async () => {
    const { wrapper } = await mountPage()
    expect(select(wrapper, 'home').props('modelValue')).toBe('shipped')
    expect(save(wrapper).attributes('disabled')).toBeDefined()
  })

  it("offers the switch for picking another agent in the Assistant only, in its agent's row", async () => {
    const { wrapper } = await mountPage()
    expect(wrapper.find('[data-testid="admin-assistant-home-pick"]').exists()).toBe(false)
    const pick = wrapper.find('[data-testid="admin-assistant-chat-pick"]')
    expect(pick.exists()).toBe(true)
    // The agent picker sits in a form group; the switch beside it in the same row.
    expect(pick.element.parentElement).toBe(
      select(wrapper, 'chat').element.parentElement.parentElement,
    )
  })

  it('lists for each place only the agents offered there and to someone', async () => {
    const { wrapper } = await mountPage()
    const ids = key =>
      select(wrapper, key)
        .props('options')
        .map(o => o.value)
    expect(ids('home')).toEqual(['shipped', '2', '3'])
    expect(ids('chat')).toEqual(['shipped', '2'])
  })

  it('saves only the place that changed, and the switch as it is', async () => {
    const { wrapper, api } = await mountPage([
      { name: 'assistant.chat', value: { agentID: '2', pickDisabled: true } },
    ])
    expect(select(wrapper, 'chat').props('modelValue')).toBe('2')
    expect(save(wrapper).attributes('disabled')).toBeDefined()

    select(wrapper, 'home').vm.$emit('update:modelValue', '3')
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenCalledWith({
      values: [{ name: 'assistant.home', value: { agentID: '3' } }],
    })
  })

  it('turns the assistant off', async () => {
    const { wrapper, api } = await mountPage()
    wrapper
      .findAllComponents({ name: 'CInputToggleCard' })
      .find(c => c.attributes('data-testid') === 'admin-assistant-enabled')
      .vm.$emit('update:modelValue', false)
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenCalledWith({
      values: [{ name: 'assistant.disabled', value: true }],
    })
  })
})
