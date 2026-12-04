import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ConnectionCatalogue from './ConnectionCatalogue.vue'
import { auth, connector, rolesWith } from './fixtures'

const SetupStub = {
  name: 'ConnectorSetup',
  props: ['entry', 'projectID', 'canEdit'],
  emits: ['back', 'refresh'],
  template: '<div data-test-id="setup-stub" />',
}

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\', $event)">{{ label }}</button>',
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
        components: { Column, DataTable },
        stubs: {
          ConnectorSetup: SetupStub,
          Button: ButtonStub,
          ProgressSpinner: true,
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
    expect(w.find('[data-test-id="cc-card-available-2"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cc-card-open-2"]').text()).toBe(
      'project.console.connections.catalogue.setUp',
    )
    expect(w.find('[data-test-id="cc-card-open-3"]').text()).toBe(
      'project.console.connections.catalogue.view',
    )
  })

  it('opens a connector in the pane, recounts after a change and goes back to the cards', async () => {
    const w = mountCatalogue(api)
    await flushPromises()

    await w.find('[data-test-id="cc-card-open-2"]').trigger('click')
    await flushPromises()
    expect(w.vm.$router.currentRoute.value.query).toEqual({ panel: '2' })
    const setup = w.findComponent(SetupStub)
    expect(setup.props()).toMatchObject({ projectID: '11', canEdit: true })
    expect(setup.props('entry').connection.connectionID).toBe('2')
    expect(w.find('[data-test-id="cc-grid"]').exists()).toBe(false)

    setup.vm.$emit('refresh')
    await flushPromises()
    expect(api.projectListConnections).toHaveBeenCalledTimes(2)

    setup.vm.$emit('back')
    await flushPromises()
    expect(w.vm.$router.currentRoute.value.query).toEqual({})
    expect(w.find('[data-test-id="cc-grid"]').exists()).toBe(true)
  })

  it('opens straight on a connector named in the URL, without the cards in between', async () => {
    let resolve
    api.projectListConnections = vi.fn(() => new Promise(r => (resolve = r)))
    const w = mountCatalogue(api)
    await w.vm.$router.push({ query: { panel: '2' } })
    await flushPromises()

    expect(w.find('[data-test-id="cc-register"]').exists()).toBe(false)
    expect(w.find('[data-test-id="cs-loading"]').exists()).toBe(true)

    resolve({ set: [connector('2', 'GitHub', { permitted: true })] })
    await flushPromises()
    expect(w.findComponent(SetupStub).props('entry').connection.connectionID).toBe('2')
  })

  it('says so when the connector named in the URL is not one this project may use', async () => {
    const w = mountCatalogue(api)
    await w.vm.$router.push({ query: { panel: '1' } })
    await flushPromises()

    expect(w.findComponent(SetupStub).exists()).toBe(false)
    expect(w.find('[data-test-id="cc-register"]').exists()).toBe(false)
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
    expect(w.find('[data-test-id="cc-card-available-9"]').exists()).toBe(false)
    expect(w.find('[data-test-id="cc-card-open-9"]').text()).toContain('catalogue.view')
  })

  it.each([
    ['a version that is not a draft', { editable: false }, { build: ['read', 'edit'] }, false],
    ['a role without Edit on Build › Connections', {}, { build: ['read'] }, true],
  ])('opens the connections read-only on %s', async (_, props, builder, notice) => {
    useRoles(builder)
    const w = mountCatalogue(api, props)
    await flushPromises()

    expect(w.find('[data-test-id="cc-read-only"]').exists()).toBe(notice)
    expect(w.find('[data-test-id="cc-card-open-2"]').exists()).toBe(false)
    await w.find('[data-test-id="cc-card-open-3"]').trigger('click')
    await flushPromises()
    expect(w.findComponent(SetupStub).props('canEdit')).toBe(false)
  })

  describe('as a list', () => {
    const row = (w, id) => w.find(`[data-test-id="cc-row-${id}"]`).element.closest('tr')

    it('shows a row per permitted connector with its connection count and its action', async () => {
      const w = mountCatalogue(api, { view: 'list' })
      await flushPromises()

      expect(w.find('[data-test-id="cc-grid"]').exists()).toBe(false)
      expect(w.find('[data-test-id="cc-table"]').exists()).toBe(true)
      expect(w.find('[data-test-id="cc-row-1"]').exists()).toBe(false)
      expect(w.find('[data-test-id="cc-row-2"]').text()).toContain('GitHub')
      expect(w.find('[data-test-id="cc-row-configured-3"]').exists()).toBe(true)
      expect(w.find('[data-test-id="cc-row-open-2"]').text()).toBe(
        'project.console.connections.catalogue.setUp',
      )
    })

    it('opens a connector from its row', async () => {
      const w = mountCatalogue(api, { view: 'list' })
      await flushPromises()

      row(w, '3').click()
      await flushPromises()
      expect(w.vm.$router.currentRoute.value.query).toEqual({ panel: '3' })
    })

    it('leaves a row with nothing to open where it is', async () => {
      useRoles({ build: ['read'] })
      const w = mountCatalogue(api, { view: 'list' })
      await flushPromises()

      expect(w.find('[data-test-id="cc-row-open-2"]').exists()).toBe(false)
      row(w, '2').click()
      await flushPromises()
      expect(w.vm.$router.currentRoute.value.query).toEqual({})
    })
  })

  describe('a connector with a newer version in the library', () => {
    const stale = (extra = {}) => {
      const e = connector('3', 'Gmail', { permitted: true, configured: 1, ...extra })
      e.connection.updateAvailable = true
      return e
    }

    it('says so on its card, and who updates it', async () => {
      api.projectListConnections = vi
        .fn()
        .mockResolvedValue({ set: [connector('2', 'GitHub', { permitted: true }), stale()] })
      const w = mountCatalogue(api)
      await flushPromises()

      expect(w.find('[data-test-id="cc-card-update-3"]').text()).toBe(
        'project.console.connections.catalogue.updateTag',
      )
      expect(w.find('[data-test-id="cc-card-available-3"]').exists()).toBe(false)
      expect(w.find('[data-test-id="cc-card-update-2"]').exists()).toBe(false)
      expect(w.find('[data-test-id="cc-card-available-2"]').exists()).toBe(true)

      const notices = w.findAll('[data-test-id="cc-update-notice"]')
      expect(notices).toHaveLength(1)
      expect(notices[0].text()).toContain('project.console.connections.catalogue.update.others')
      expect(w.find('[data-test-id="cc-update-link"]').exists()).toBe(false)
    })

    it('links whoever may update it to the connector in Admin', async () => {
      api.projectListConnections = vi.fn().mockResolvedValue({ set: [stale({ canUpdate: true })] })
      const w = mountCatalogue(api)
      await flushPromises()

      const link = w.find('[data-test-id="cc-update-link"]')
      expect(JSON.parse(link.attributes('data-to'))).toEqual({
        name: 'system.connections.configure',
        params: { connectionID: '3' },
      })
      expect(w.find('[data-test-id="cc-update-notice"]').text()).not.toContain(
        'project.console.connections.catalogue.update.others',
      )
    })

    it('shows the pill beside the count in the list', async () => {
      api.projectListConnections = vi.fn().mockResolvedValue({ set: [stale()] })
      const w = mountCatalogue(api, { view: 'list' })
      await flushPromises()

      expect(w.find('[data-test-id="cc-row-update-3"]').exists()).toBe(true)
      expect(w.find('[data-test-id="cc-row-configured-3"]').exists()).toBe(true)
    })
  })
})
