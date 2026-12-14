import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

// The instance's Messaging settings: a page that failed to load offers Try
// again and nothing to save; one that loaded opens clean, and Save writes only
// what changed, keeping what the assistant's setting held.

vi.mock('@planetcrust/human-vue', () => {
  const slot = name => ({ name, template: '<div><slot /></div>' })
  return {
    useRBACStore: () => ({ can: () => true }),
    components: {
      CEditorSection: slot('CEditorSection'),
      CEditorSections: slot('CEditorSections'),
      CErrorState: {
        name: 'CErrorState',
        props: ['message', 'detail', 'retry'],
        emits: ['retry'],
        template:
          '<div>{{ message }} {{ detail }}<button data-testid="retry" @click="$emit(\'retry\')" /></div>',
      },
      CInputSelect: {
        name: 'CInputSelect',
        props: ['modelValue', 'options'],
        emits: ['update:modelValue'],
        template: '<div />',
      },
      CInputUser: {
        name: 'CInputUser',
        props: ['modelValue'],
        emits: ['update:modelValue'],
        template: '<div />',
      },
      CLoadingState: { name: 'CLoadingState', template: '<div data-testid="loading" />' },
      CNotice: slot('CNotice'),
      CViewContainer: slot('CViewContainer'),
    },
  }
})
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import Index from './Index.vue'

const toggle = {
  name: 'CInputToggleCard',
  props: ['modelValue', 'disabled', 'hint'],
  emits: ['update:modelValue'],
  template: '<div />',
}

const stored = (assistant = { agentID: '77', runAs: '5' }) => [
  { name: 'messaging.disabled', value: false },
  { name: 'messaging.assistant', value: assistant },
]

async function mountPage(settingsList) {
  const api = {
    settingsList,
    agentList: vi.fn(async () => ({
      set: [{ agentID: '88', status: 'active', handle: 'helper', meta: { short: 'Helper' } }],
    })),
    templateList: vi.fn(async () => ({
      set: [
        { templateID: '500', handle: 'notification_mention_content' },
        { templateID: '501', handle: 'ours', meta: { short: 'Ours' } },
      ],
    })),
    settingsUpdate: vi.fn(async () => ({})),
  }
  const toast = { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() }
  const wrapper = mount(Index, {
    global: {
      provide: { $SystemAPI: api, $toast: toast },
      mocks: { $t: k => k },
      stubs: {
        Teleport: true,
        MessagingHeader: { template: '<div><slot name="actions" /></div>' },
        CInputToggleCard: toggle,
        CFormSection: { template: '<div><slot /></div>' },
        CFormGroup: { template: '<div><slot /></div>' },
        CEditorActions: { template: '<div><slot /></div>' },
        RouterLink: {
          name: 'RouterLink',
          props: ['to'],
          template: '<a><slot /></a>',
        },
        InputNumber: {
          name: 'InputNumber',
          props: ['modelValue'],
          emits: ['update:modelValue'],
          template: '<div />',
        },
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

const save = w => w.find('[data-testid="admin-messaging-save"]')
const byTestID = (w, name, id) =>
  w.findAllComponents({ name }).find(c => c.attributes('data-testid') === id)
const switchOf = (w, id) =>
  w.findAllComponents(toggle).find(c => c.attributes('data-testid') === id)

describe('Messaging settings', () => {
  // TL;DR: a failed load says so with Try again, and offers no form to save
  // over the real settings.
  it('offers Try again and no Save when the settings could not be loaded', async () => {
    const settingsList = vi
      .fn()
      .mockRejectedValueOnce(new Error('Network Error'))
      .mockResolvedValueOnce(stored())
    const { wrapper } = await mountPage(settingsList)

    expect(wrapper.find('[data-testid="admin-messaging-load-failed"]').text()).toContain(
      'system.messaging.editor.loadFailed',
    )
    expect(save(wrapper).exists()).toBe(false)
    expect(wrapper.find('[data-testid="admin-messaging"]').exists()).toBe(false)

    await wrapper.find('[data-testid="retry"]').trigger('click')
    await flushPromises()
    expect(settingsList).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-testid="admin-messaging-load-failed"]').exists()).toBe(false)
    expect(save(wrapper).exists()).toBe(true)
  })

  // TL;DR: a loaded page opens clean, defaults shown and not written; an
  // assistant the setting holds that is not listed stays, as its own choice.
  it('opens clean, showing the defaults without writing them', async () => {
    const { wrapper } = await mountPage(vi.fn(async () => stored({})))
    expect(save(wrapper).attributes('disabled')).toBeDefined()
    expect(byTestID(wrapper, 'CInputSelect', 'admin-messaging-agent').props('modelValue')).toBe(
      'shipped',
    )
    expect(byTestID(wrapper, 'InputNumber', 'admin-messaging-context').props('modelValue')).toBe(20)
  })

  it('keeps an assistant the setting holds that is not among those listed', async () => {
    const { wrapper } = await mountPage(vi.fn(async () => stored()))
    const select = byTestID(wrapper, 'CInputSelect', 'admin-messaging-agent')
    expect(select.props('modelValue')).toBe('77')
    expect(select.props('options').map(o => o.value)).toEqual(['shipped', '88', '77'])
    expect(save(wrapper).attributes('disabled')).toBeDefined()
  })

  // TL;DR: what rooms may change shows as stored, the assistant off until
  // allowed, and each switch writes its own setting.
  // Example: nothing stored shows names and people on and the assistant off;
  // turning people off and the assistant on writes those two settings.
  it('shows and saves what rooms may change', async () => {
    const { wrapper, api } = await mountPage(vi.fn(async () => stored()))
    const value = id => switchOf(wrapper, id).props('modelValue')
    expect(value('admin-messaging-room-name')).toBe(true)
    expect(value('admin-messaging-room-people')).toBe(true)
    expect(value('admin-messaging-room-assistant')).toBe(false)

    switchOf(wrapper, 'admin-messaging-room-people').vm.$emit('update:modelValue', false)
    switchOf(wrapper, 'admin-messaging-room-assistant').vm.$emit('update:modelValue', true)
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenLastCalledWith({
      values: [
        { name: 'messaging.room-people-fixed', value: true },
        { name: 'messaging.room-assistant', value: true },
      ],
    })
    expect(save(wrapper).attributes('disabled')).toBeDefined()

    const fixed = await mountPage(
      vi.fn(async () => [
        ...stored(),
        { name: 'messaging.room-name-fixed', value: true },
        { name: 'messaging.room-assistant', value: true },
      ]),
    )
    expect(switchOf(fixed.wrapper, 'admin-messaging-room-name').props('modelValue')).toBe(false)
    expect(switchOf(fixed.wrapper, 'admin-messaging-room-assistant').props('modelValue')).toBe(true)
    expect(save(fixed.wrapper).attributes('disabled')).toBeDefined()
  })

  it('shows read receipts on until hidden, and saves hiding them', async () => {
    const { wrapper, api } = await mountPage(vi.fn(async () => stored()))
    expect(switchOf(wrapper, 'admin-messaging-read-receipts').props('modelValue')).toBe(true)

    switchOf(wrapper, 'admin-messaging-read-receipts').vm.$emit('update:modelValue', false)
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenLastCalledWith({
      values: [{ name: 'messaging.read-receipts-hidden', value: true }],
    })

    const hidden = await mountPage(
      vi.fn(async () => [...stored(), { name: 'messaging.read-receipts-hidden', value: true }]),
    )
    expect(switchOf(hidden.wrapper, 'admin-messaging-read-receipts').props('modelValue')).toBe(
      false,
    )
  })

  // TL;DR: Save is offered once something changed, and writes only that.
  // Example: turning @room off writes that one setting; turning the
  // assistant off keeps its agent and run-as, and leaves the count unset.
  it('saves only what changed, keeping what the assistant held', async () => {
    const { wrapper, api } = await mountPage(vi.fn(async () => stored()))

    switchOf(wrapper, 'admin-messaging-room-mentions').vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(save(wrapper).attributes('disabled')).toBeUndefined()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenLastCalledWith({
      values: [{ name: 'messaging.room-mentions-disabled', value: true }],
    })
    expect(save(wrapper).attributes('disabled')).toBeDefined()

    switchOf(wrapper, 'admin-messaging-assistant-enabled').vm.$emit('update:modelValue', false)
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenLastCalledWith({
      values: [
        {
          name: 'messaging.assistant',
          value: { agentID: '77', runAs: '5', disabled: true },
        },
      ],
    })
  })

  // TL;DR: @room comes first in Mentions, and while unread mentions are
  // emailed Messaging shows its own delay and template, unset meaning 10
  // minutes and the built-in template, and saves them under messaging.
  it('puts @room first and saves its own mention email delay and template', async () => {
    const { wrapper, api } = await mountPage(vi.fn(async () => stored()))
    const ids = wrapper.findAllComponents(toggle).map(c => c.attributes('data-testid'))
    expect(ids.indexOf('admin-messaging-room-mentions')).toBeLessThan(
      ids.indexOf('admin-messaging-mention-bells'),
    )

    const delay = () => byTestID(wrapper, 'InputNumber', 'admin-messaging-mention-delay')
    const template = () => byTestID(wrapper, 'CInputSelect', 'admin-messaging-mention-template')
    expect(delay().props('modelValue')).toBe(10)
    expect(template().props('modelValue')).toBe('500')
    expect(save(wrapper).attributes('disabled')).toBeDefined()

    delay().vm.$emit('update:modelValue', 25)
    template().vm.$emit('update:modelValue', '501')
    await flushPromises()
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenLastCalledWith({
      values: [
        { name: 'messaging.mention-email-delay', value: 25 },
        { name: 'messaging.mention-email-template-id', value: '501' },
      ],
    })

    switchOf(wrapper, 'admin-messaging-mention-emails').vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(delay()).toBeUndefined()
    expect(template()).toBeUndefined()
  })

  // TL;DR: the bell switch says in its hint that off silences every bell
  // entry, desktop notification and email.
  it('carries the bell switch hint', async () => {
    const { wrapper } = await mountPage(vi.fn(async () => stored()))
    expect(switchOf(wrapper, 'admin-messaging-mention-bells').props('hint')).toBe(
      'system.messaging.editor.mentions.bells.hint',
    )
  })

  // TL;DR: Rooms choose their own assistant is held while @Human is off,
  // still showing what is stored, and says in a hint who may pick a room's
  // assistant only while answers use one person's access.
  // Example: assistant off with the switch stored on shows it on and held;
  // with no run-as person the switch has no hint.
  it('holds the rooms assistant switch while @Human is off, with a hint under a run-as person', async () => {
    const { wrapper } = await mountPage(
      vi.fn(async () => [
        ...stored({ agentID: '77', runAs: '5', disabled: true }),
        { name: 'messaging.room-assistant', value: true },
      ]),
    )
    const rooms = () => switchOf(wrapper, 'admin-messaging-room-assistant')
    expect(rooms().props('disabled')).toBe(true)
    expect(rooms().props('modelValue')).toBe(true)
    expect(rooms().props('hint')).toBe('system.messaging.editor.rooms.assistant.hint')

    switchOf(wrapper, 'admin-messaging-assistant-enabled').vm.$emit('update:modelValue', true)
    await flushPromises()
    expect(rooms().props('disabled')).toBe(false)

    byTestID(wrapper, 'CInputUser', 'admin-messaging-run-as').vm.$emit('update:modelValue', null)
    await flushPromises()
    expect(rooms().props('hint')).toBeFalsy()

    const asker = await mountPage(vi.fn(async () => stored({ agentID: '77' })))
    const room = switchOf(asker.wrapper, 'admin-messaging-room-assistant')
    expect(room.props('disabled')).toBe(false)
    expect(room.props('hint')).toBeFalsy()
  })

  // TL;DR: while Appearance hides the top bar's Messaging button, the
  // Messaging section says so and links to Appearance; shown, no note.
  it('notes a hidden top bar button with a link to Appearance', async () => {
    const note = w => w.find('[data-testid="admin-messaging-topbar-hidden"]')

    const shown = await mountPage(vi.fn(async () => stored()))
    expect(note(shown.wrapper).exists()).toBe(false)

    const shownStored = await mountPage(
      vi.fn(async () => [
        ...stored(),
        { name: 'ui.topbar', value: { hideMessagingSidebar: false } },
      ]),
    )
    expect(note(shownStored.wrapper).exists()).toBe(false)

    const hidden = await mountPage(
      vi.fn(async () => [
        ...stored(),
        { name: 'ui.topbar', value: { hideAgentSidebar: false, hideMessagingSidebar: true } },
      ]),
    )
    expect(note(hidden.wrapper).text()).toContain('system.messaging.editor.messaging.topBar.hidden')
    const link = note(hidden.wrapper).findComponent({ name: 'RouterLink' })
    expect(link.props('to')).toEqual({ name: 'ui.appearance', hash: '#top-bar' })
    expect(link.text()).toBe('system.messaging.editor.messaging.topBar.link')
  })

  it('offers Save again only once the form differs from what was loaded', async () => {
    const { wrapper } = await mountPage(vi.fn(async () => stored()))
    const on = switchOf(wrapper, 'admin-messaging-enabled')
    on.vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(save(wrapper).attributes('disabled')).toBeUndefined()
    on.vm.$emit('update:modelValue', true)
    await flushPromises()
    expect(save(wrapper).attributes('disabled')).toBeDefined()
  })
})
