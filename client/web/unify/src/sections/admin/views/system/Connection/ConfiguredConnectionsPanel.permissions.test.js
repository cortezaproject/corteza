import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { PermissionsKey } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import ConfiguredConnectionsPanel from './ConfiguredConnectionsPanel.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

// The list draws each row's actions cell; the popup menu keeps what it is given.
const ListStub = {
  name: 'CResourceList',
  props: ['items'],
  template:
    '<div><div v-for="d in items" :key="d.configurationID" :data-row="d.configurationID"><slot name="body-actions" :data="d" /></div></div>',
}
const MenuStub = { name: 'Menu', props: ['model'], methods: { show() {} }, template: '<div />' }
const ButtonStub = { emits: ['click'], template: '<button @click="$emit(\'click\', $event)" />' }

const mountPanel = (rows, open = vi.fn()) => {
  const api = createMockSystemAPI()
  api.configuredConnectionListCancellable = vi.fn(() => ({
    response: () => Promise.resolve({ set: rows, filter: {} }),
    cancel: () => {},
  }))
  createTestPinia({ $SystemAPI: api })
  return mountWithContext(
    ConfiguredConnectionsPanel,
    { systemAPI: api, additionalProvides: { [PermissionsKey]: { open } } },
    {
      props: { connection: { connectionID: '3', handle: 'gmail', meta: { short: 'Gmail' } } },
      global: {
        stubs: {
          CResourceList: ListStub,
          Menu: MenuStub,
          Button: ButtonStub,
          CPermissionsButton: true,
        },
        directives: { tooltip: {}, ripple: {} },
      },
    },
  )
}

const row = extra => ({
  configurationID: '9',
  name: 'Recruiting inbox',
  canDeleteConfiguredConnection: true,
  ...extra,
})

describe("Admin › Connections, a configured connection's ⋮", () => {
  it('opens its own permissions for whoever may grant, before Delete', async () => {
    const open = vi.fn()
    const w = mountPanel([row({ canGrant: true })], open)
    await flushPromises()

    await w.find('[data-row="9"] button').trigger('click')
    const items = w.findComponent(MenuStub).props('model')
    expect(items.map(i => i.icon)).toEqual(['pi pi-lock', 'pi pi-trash'])
    items[0].command()
    expect(open).toHaveBeenCalledWith(
      expect.objectContaining({
        resource: 'corteza::system:configured-connection/9',
        title: 'Recruiting inbox',
      }),
    )
  })

  it('shows the ⋮ for Permissions alone, and nothing to someone who may do neither', async () => {
    const w = mountPanel([
      row({ configurationID: '1', canGrant: true, canDeleteConfiguredConnection: false }),
      row({ configurationID: '2', canGrant: false, canDeleteConfiguredConnection: false }),
    ])
    await flushPromises()

    await w.find('[data-row="1"] button').trigger('click')
    expect(
      w
        .findComponent(MenuStub)
        .props('model')
        .map(i => i.icon),
    ).toEqual(['pi pi-lock'])
    expect(w.find('[data-row="2"] button').exists()).toBe(false)
  })
})
