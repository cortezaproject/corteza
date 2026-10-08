import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ConnectionCatalogue from './ConnectionCatalogue.vue'
import { auth, connector, rolesWith } from './fixtures'

const PanelStub = {
  name: 'ConfiguredConnectionsPanel',
  props: ['connection', 'projectID', 'readOnly'],
  emits: ['changed'],
  template: '<div data-test-id="panel-stub" />',
}

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\', $event)">{{ label }}</button>',
}

const DialogStub = {
  props: ['visible', 'header'],
  template: '<div v-if="visible" data-test-id="dialog-stub"><slot /><slot name="footer" /></div>',
}

const RouterLinkStub = {
  props: ['to'],
  template: '<a :data-to="JSON.stringify(to)"><slot /></a>',
}

const mountCatalogue = (api, props = {}) =>
  mountWithContext(
    ConnectionCatalogue,
    { systemAPI: api, auth },
    {
      props: { project: { projectID: '11', rootProjectID: '10' }, editable: true, ...props },
      global: {
        stubs: {
          ConfiguredConnectionsPanel: PanelStub,
          Button: ButtonStub,
          Dialog: DialogStub,
          RouterLink: RouterLinkStub,
        },
      },
    },
  )

describe('ConnectionCatalogue', () => {
  let api

  const useRoles = builder => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(builder) })
  }

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    useRoles({ build: ['read', 'edit'] })
    api.userList = vi.fn().mockResolvedValue({ set: [] })
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [
        connector('1', 'Asana'),
        connector('2', 'GitHub', { permitted: true }),
        connector('3', 'Gmail', { permitted: true, configured: 2 }),
      ],
    })
  })

  it('shows the permitted connectors only, each with its connection count', async () => {
    const w = mountCatalogue(api)
    await flushPromises()

    expect(w.findAll('[data-test-id="cc-card-name"]').map(n => n.text())).toEqual([
      'GitHub',
      'Gmail',
    ])
    expect(w.find('[data-test-id="cc-card-1"]').exists()).toBe(false)
    expect(w.find('[data-test-id="cc-card-configured-3"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cc-card-open-2"]').text()).toBe(
      'project.console.connections.catalogue.setUp',
    )
    expect(w.find('[data-test-id="cc-card-open-3"]').text()).toBe(
      'project.console.connections.catalogue.add',
    )
  })

  it("opens the connector's connections of this project and recounts after a change", async () => {
    const w = mountCatalogue(api)
    await flushPromises()

    await w.find('[data-test-id="cc-card-open-2"]').trigger('click')
    const panel = w.findComponent(PanelStub)
    expect(panel.props()).toMatchObject({ projectID: '11', readOnly: false })
    expect(panel.props('connection').connectionID).toBe('2')

    panel.vm.$emit('changed')
    await flushPromises()
    expect(api.projectListConnections).toHaveBeenCalledTimes(2)
  })

  it('points to Setup › Connections while nothing is permitted', async () => {
    api.projectListConnections = vi.fn().mockResolvedValue({ set: [connector('1', 'Asana')] })
    const w = mountCatalogue(api)
    await flushPromises()

    expect(w.find('[data-test-id="cc-empty"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cc-grid"]').exists()).toBe(false)
    expect(JSON.parse(w.find('[data-test-id="cc-empty"] a').attributes('data-to'))).toEqual({
      name: 'project.stage',
      params: { projectId: '11', stage: 'setup', section: 'connections' },
    })
  })

  it('warns of a permitted connector that is no longer installed and offers only its existing connections', async () => {
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [connector('9', 'Old', { permitted: true, missing: true, configured: 1 })],
    })
    const w = mountCatalogue(api)
    await flushPromises()

    expect(w.find('[data-test-id="cc-card-missing-9"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cc-card-open-9"]').text()).toContain('catalogue.view')
  })

  it.each([
    ['a version that is not a draft', { editable: false }, { build: ['read', 'edit'] }],
    ['a role without Edit on Build › Connections', {}, { build: ['read'] }],
  ])('opens the connections read-only on %s', async (_, props, builder) => {
    useRoles(builder)
    const w = mountCatalogue(api, props)
    await flushPromises()

    expect(w.find('[data-test-id="cc-read-only"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cc-card-open-2"]').exists()).toBe(false)
    await w.find('[data-test-id="cc-card-open-3"]').trigger('click')
    expect(w.findComponent(PanelStub).props('readOnly')).toBe(true)
  })
})
