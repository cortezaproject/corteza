import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { PermissionsKey, useRBACStore } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import List from './List.vue'

const confirmRequire = vi.fn()
const openPermissions = vi.fn()
const toast = { toastSuccess: vi.fn(), toastDanger: vi.fn(), toastErrorHandler: () => () => {} }
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: confirmRequire }) }))

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\', $event)">{{ label }}</button>',
}

const CardStub = { template: '<div><slot name="header" /><slot name="content" /></div>' }

const SelectStub = {
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template: '<div />',
}

const ResourceListStub = {
  name: 'CResourceList',
  props: ['items', 'actionItems'],
  template:
    '<div><slot name="header" /><div v-for="item in items" :key="item.connectionID"><slot name="body-state" :data="item" /></div></div>',
}

const UpdateDialogStub = {
  name: 'ConnectorUpdateDialog',
  props: ['connector', 'busy'],
  emits: ['accept', 'cancel'],
  template: '<div />',
}

const catalogue = (id, short, extra = {}) => ({
  connectionID: id,
  catalogID: `cat-${id}`,
  handle: short.toLowerCase(),
  source: 'catalog',
  status: 'draft',
  meta: { short, description: `${short} connector`, tags: ['email', 'google'] },
  ...extra,
})

const mountList = api =>
  mountWithContext(
    List,
    {
      systemAPI: api,
      additionalProvides: { $toast: toast, [PermissionsKey]: { open: openPermissions } },
    },
    {
      global: {
        stubs: {
          Button: ButtonStub,
          Card: CardStub,
          Popover: { template: '<div><slot /></div>', methods: { toggle() {}, hide() {} } },
          Select: { ...SelectStub, name: 'Select' },
          MultiSelect: { ...SelectStub, name: 'MultiSelect' },
          ProgressSpinner: true,
          CResourceList: ResourceListStub,
          Teleport: true,
          CPermissionsButton: true,
          CRouterLinkButton: true,
          RouterLink: { template: '<a><slot /></a>' },
          ConnectorUpdateDialog: UpdateDialogStub,
        },
      },
    },
  )

describe('Connection List', () => {
  let api

  beforeEach(() => {
    toast.toastSuccess.mockClear()
    toast.toastDanger.mockClear()
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.connectionListCancellable = vi.fn().mockReturnValue({
      response: () =>
        Promise.resolve({
          set: [
            catalogue('1', 'Gmail', {
              status: 'active',
              updateAvailable: true,
              updateChanges: [{ change: 'added', part: 'operations', names: ['Get Email'] }],
              canDeleteConnection: true,
            }),
            catalogue('2', 'Drive', { status: 'active' }),
            catalogue('3', 'Tasks', { meta: { short: 'Tasks', tags: ['tasks', 'microsoft'] } }),
            {
              connectionID: '9',
              handle: 'mine',
              source: 'local',
              status: 'active',
              meta: {},
              canUpdateConnection: true,
              canDeleteConnection: true,
            },
          ],
          filter: {},
        }),
      cancel: () => {},
    })
  })

  it('opens every card by clicking it and keeps install and update at the bottom of its body', async () => {
    const w = mountList(api)
    await flushPromises()

    const card = id => w.find(`[data-test-id="connection-card-${id}"]`)
    const actions = id =>
      card(id)
        .findAll('[data-card-part="buttons"] button')
        .map(b => b.text())
    const chevron = id => card(id).find('[data-card-part="chevron"]').exists()

    expect(actions('1')).toEqual(['system.connections.list.update'])
    expect(actions('2')).toEqual([])
    expect(actions('3')).toEqual(['system.connections.list.install'])
    expect([chevron('1'), chevron('2'), chevron('3')]).toEqual([true, true, true])
    const meta = id => card(id).find('[data-test-id="connection-meta"]').text()
    expect(meta('2')).toContain('system.connections.list.meta.operations')
    expect(meta('3')).toBe('system.connections.list.meta.available')
    expect(card('1').find('[data-card-part="actions"]').exists()).toBe(false)
    expect(card('1').find('[data-test-id="connection-state"]').text()).toBe(
      'system.connections.list.updateAvailable',
    )
    expect(card('2').find('[data-test-id="connection-state"]').text()).toBe(
      'system.connections.list.installed',
    )
    expect(card('3').find('[data-test-id="connection-state"]').exists()).toBe(false)
  })

  it("keeps Install and Update as buttons and puts the rest in each card's ⋮", async () => {
    vi.spyOn(useRBACStore(), 'can').mockImplementation((_, op) => op === 'grant')
    const w = mountList(api)
    await flushPromises()

    const { cardMenuOf, rowActions, listItems } = w.vm.$.setupState
    const byID = id => listItems.find(c => c.connectionID === id)
    const keys = id => cardMenuOf(byID(id)).map(i => i.key)
    expect(keys('1')).toEqual(['permissions', 'uninstall'])
    expect(keys('2')).toEqual(['permissions'])
    expect(keys('3')).toEqual([])
    expect(keys('9')).toEqual(['edit', 'permissions', 'delete'])
    expect(w.find('[data-test-id="connection-menu-1"]').exists()).toBe(true)
    expect(w.find('[data-test-id="connection-menu-3"]').exists()).toBe(false)
    expect(w.find('[data-test-id="connection-custom-9"] [data-card-part="buttons"]').exists()).toBe(
      false,
    )

    const labels = id => rowActions(byID(id)).map(i => i.label)
    expect(labels('1')).toEqual([
      'system.connections.list.update',
      'system.connections.list.configure',
      'general.label.permissions',
      'system.connections.list.uninstall',
    ])
    expect(labels('3')).toEqual([
      'system.connections.list.install',
      'system.connections.list.configure',
    ])
  })

  it('uninstalls a library connector from its ⋮ only once confirmed', async () => {
    api.connectionDelete = vi.fn().mockResolvedValue({})
    const w = mountList(api)
    await flushPromises()

    const gmail = w.vm.$.setupState.listItems.find(c => c.connectionID === '1')
    confirmRequire.mockClear()
    w.vm.$.setupState
      .cardMenuOf(gmail)
      .find(i => i.key === 'uninstall')
      .command()
    expect(confirmRequire).toHaveBeenCalledTimes(1)
    expect(confirmRequire.mock.calls[0][0].message).toBe('system.connections.list.uninstallConfirm')
    expect(api.connectionDelete).not.toHaveBeenCalled()
    confirmRequire.mock.calls[0][0].accept()
    await flushPromises()
    expect(api.connectionDelete).toHaveBeenCalledWith({ connectionID: '1' })
  })

  it('names the provider under the connector and leaves it out of the type chips', async () => {
    const w = mountList(api)
    await flushPromises()

    const card = w.find('[data-test-id="connection-card-2"]')
    expect(card.find('[data-entity-part="subtitle"]').text()).toMatch(
      /^(Google|system\.connections\.tags\.google)$/,
    )
    const chips = card.findAllComponents({ name: 'CTypeChip' }).map(c => c.text())
    expect(chips).toHaveLength(1)
    expect(chips[0]).toMatch(/^(Email|system\.connections\.tags\.email)$/)
  })

  it('updates a connector only once its Update dialog is accepted', async () => {
    api.api = vi.fn().mockReturnValue({ post: vi.fn().mockResolvedValue({}) })
    const w = mountList(api)
    await flushPromises()

    const dialog = w.findComponent(UpdateDialogStub)
    expect(dialog.props('connector')).toBeNull()
    await w.find('[data-test-id="connection-update"]').trigger('click')
    expect(dialog.props('connector')).toMatchObject({
      connectionID: '1',
      updateChanges: [{ change: 'added', part: 'operations', names: ['Get Email'] }],
    })
    expect(api.api).not.toHaveBeenCalled()

    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(dialog.props('connector')).toBeNull()
    expect(api.api).not.toHaveBeenCalled()

    await w.find('[data-test-id="connection-update"]').trigger('click')
    dialog.vm.$emit('accept')
    await flushPromises()
    expect(dialog.props('connector')).toBeNull()
    expect(api.api().post).toHaveBeenCalledWith('/connections/1/resync')
    expect(toast.toastDanger).not.toHaveBeenCalled()
    expect(toast.toastSuccess).toHaveBeenCalledTimes(1)
  })

  it('filters the cards by state, provider and category', async () => {
    const w = mountList(api)
    await flushPromises()

    const shown = () =>
      w
        .findAll('[data-test-id^="connection-card-"], [data-test-id^="connection-custom-"]')
        .map(n => n.attributes('data-test-id').replace(/^connection-(card|custom)-/, ''))
    const set = async (name, value) => {
      w.findComponent({ name }).vm.$emit('update:modelValue', value)
      await flushPromises()
    }
    const multi = i => w.findAllComponents({ name: 'MultiSelect' })[i]

    expect(shown()).toEqual(['1', '2', '3', '9'])
    expect(multi(0).props('options')).toHaveLength(2)

    await set('Select', 'updateAvailable')
    expect(shown()).toEqual(['1'])
    expect(w.find('[data-test-id="connection-filter"]').text()).toBe(
      'system.connections.list.filter.labelCount',
    )

    await set('Select', 'notInstalled')
    expect(shown()).toEqual(['3'])

    await set('Select', 'custom')
    expect(shown()).toEqual(['9'])

    await set('Select', 'all')
    multi(1).vm.$emit('update:modelValue', ['tasks'])
    await flushPromises()
    expect(shown()).toEqual(['3'])

    multi(1).vm.$emit('update:modelValue', [])
    multi(0).vm.$emit('update:modelValue', [multi(0).props('options')[0]])
    await flushPromises()
    expect(shown()).toEqual(['1', '2'])
  })

  it('lists the same connectors as rows, with their state and card actions in the menu', async () => {
    api.connectionDelete = vi.fn().mockResolvedValue({})
    const w = mountList(api)
    await flushPromises()

    expect(w.findComponent({ name: 'CResourceList' }).exists()).toBe(false)
    await w.find('[data-test-id="connection-view-list"]').trigger('click')
    await flushPromises()

    const list = w.findComponent({ name: 'CResourceList' })
    expect(w.find('[data-test-id="connection-catalogue"]').exists()).toBe(false)
    expect(list.props('items').map(c => c.connectionID)).toEqual(['1', '2', '3', '9'])
    expect(list.findComponent({ name: 'ConnectorListToolbar' }).exists()).toBe(true)

    const states = w.findAll('[data-test-id="connection-row-state"]').map(n => n.text())
    expect(states).toEqual([
      'system.connections.list.updateAvailable',
      'system.connections.list.installed',
      'system.connections.list.filter.states.notInstalled',
      'system.connections.editor.statusValues.active',
    ])

    const actions = i => list.props('actionItems')(list.props('items')[i])
    const labels = i => actions(i).map(a => a.label)
    expect(labels(0)).toEqual([
      'system.connections.list.update',
      'system.connections.list.configure',
      'system.connections.list.uninstall',
    ])
    expect(labels(1)).toEqual(['system.connections.list.configure'])
    expect(labels(2)).toEqual([
      'system.connections.list.install',
      'system.connections.list.configure',
    ])
    expect(labels(3)).toEqual(['general.label.edit', 'general.label.delete'])

    confirmRequire.mockClear()
    actions(3)[1].command()
    expect(confirmRequire).toHaveBeenCalledTimes(1)
    expect(api.connectionDelete).not.toHaveBeenCalled()
    confirmRequire.mock.calls[0][0].accept()
    await flushPromises()
    expect(api.connectionDelete).toHaveBeenCalledWith({ connectionID: '9' })
  })
})
