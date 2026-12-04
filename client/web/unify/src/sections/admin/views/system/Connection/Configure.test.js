import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import Configure from './Configure.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\', $event)">{{ label }}</button>',
}

const AuthSetupStub = {
  name: 'ConnectionAuthSetup',
  props: ['visible', 'provider', 'alreadyConfigured'],
  template: '<div />',
}

const gmail = (authOptions, extra = {}) => ({
  connectionID: '1',
  catalogID: 'planetcrust:gmail',
  handle: 'gmail',
  source: 'catalog',
  status: 'active',
  ...extra,
  meta: { short: 'Gmail' },
  service: { authOptions },
})

const PanelStub = {
  name: 'ConfiguredConnectionsPanel',
  emits: ['count'],
  template: '<div data-test-id="panel-stub" />',
}

const OAUTH = { method: 'oauth2_authorization_code', oauthApp: 'google' }
const KEY = { method: 'service_account' }

const mountConfigure = api =>
  mountWithContext(
    Configure,
    {
      systemAPI: api,
      additionalProvides: {
        $toast: { toastSuccess: vi.fn(), toastDanger: vi.fn(), toastErrorHandler: () => () => {} },
      },
    },
    {
      global: {
        components: { CInputChoices },
        stubs: {
          Button: ButtonStub,
          Card: { template: '<div><slot name="content" /></div>' },
          ConnectionAuthSetup: AuthSetupStub,
          ConfiguredConnectionsPanel: PanelStub,
          CPermissionsButton: true,
          CEditorActions: true,
        },
        directives: { tooltip: {} },
      },
    },
  )

describe('Connection Configure', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.settingsCurrent = vi.fn().mockResolvedValue({ connection: { oauth: { apps: [] } } })
  })

  it('asks for the sign-in in a banner instead of opening the dialog on arrival', async () => {
    api.connectionRead = vi.fn().mockResolvedValue(gmail([OAUTH, KEY]))
    const w = mountConfigure(api)
    await flushPromises()

    const banner = w.find('[data-test-id="configure-sign-in-missing"]')
    expect(banner.exists()).toBe(true)
    expect(banner.text()).toContain('system.connections.signIn.serviceAccount')
    expect(w.findComponent(AuthSetupStub).props('visible')).toBe(false)

    await w.find('[data-test-id="configure-register-sign-in"]').trigger('click')
    expect(w.findComponent(AuthSetupStub).props('visible')).toBe(true)
  })

  it('offers the service account only when the connector has one', async () => {
    api.connectionRead = vi.fn().mockResolvedValue(gmail([OAUTH]))
    const w = mountConfigure(api)
    await flushPromises()

    expect(w.find('[data-test-id="configure-sign-in-missing"]').text()).not.toContain(
      'system.connections.signIn.serviceAccount',
    )
  })

  it('shows no banner once the provider is registered', async () => {
    api.connectionRead = vi.fn().mockResolvedValue(gmail([OAUTH]))
    api.settingsCurrent = vi
      .fn()
      .mockResolvedValue({ connection: { oauth: { apps: [{ handle: 'google' }] } } })
    const w = mountConfigure(api)
    await flushPromises()

    expect(w.find('[data-test-id="configure-sign-in-missing"]').exists()).toBe(false)
  })

  it('offers only the install, with its steps, while the connector is not installed', async () => {
    api.connectionRead = vi.fn().mockResolvedValue(gmail([OAUTH], { status: 'draft' }))
    api.connectionImport = vi.fn().mockResolvedValue({ connectionID: '1' })
    const w = mountConfigure(api)
    await flushPromises()

    expect(w.find('[data-test-id="configure-install"]').exists()).toBe(true)
    expect(w.find('[data-test-id="panel-stub"]').exists()).toBe(false)
    expect(w.find('[data-test-id="configure-sign-in-missing"]').exists()).toBe(false)
    expect(w.find('[data-test-id="configure-resync"]').exists()).toBe(false)
    const states = () =>
      w.findAll('[data-test-id^="connector-step-"]').map(n => n.attributes('data-state'))
    expect(states()).toEqual(['current', 'todo', 'todo'])

    api.connectionRead = vi.fn().mockResolvedValue(gmail([OAUTH]))
    await w.find('[data-test-id="configure-install-button"]').trigger('click')
    await flushPromises()

    expect(api.connectionImport).toHaveBeenCalledWith({ catalogID: 'planetcrust:gmail' })
    expect(w.find('[data-test-id="configure-install"]').exists()).toBe(false)
    w.findComponent(PanelStub).vm.$emit('count', 0)
    await flushPromises()
    expect(states()).toEqual(['done', 'current', 'todo'])
  })

  it('drops the steps once the first connection exists', async () => {
    api.connectionRead = vi.fn().mockResolvedValue(gmail([OAUTH]))
    const w = mountConfigure(api)
    await flushPromises()

    w.findComponent(PanelStub).vm.$emit('count', 0)
    await flushPromises()
    expect(w.find('[data-test-id="connector-steps"]').exists()).toBe(true)

    w.findComponent(PanelStub).vm.$emit('count', 1)
    await flushPromises()
    expect(w.find('[data-test-id="connector-steps"]').exists()).toBe(false)
  })

  it("heads the page with the connector's name and description, its own buttons beside them", async () => {
    api.connectionRead = vi.fn().mockResolvedValue({
      ...gmail([OAUTH], { canDeleteConnection: true, updateAvailable: true }),
      meta: { short: 'Gmail', description: 'Send and read email.' },
    })
    const w = mountConfigure(api)
    await flushPromises()

    const header = w.find('[data-test-id="configure-header"]')
    expect(header.find('[data-page-part="title"]').text()).toBe('Gmail')
    expect(header.find('[data-page-part="description"]').text()).toContain('Send and read email.')
    expect(
      header
        .find('[data-page-part="actions"] [data-test-id="configure-update-available"]')
        .exists(),
    ).toBe(true)
    const actions = header.find('[data-page-part="actions"]')
    expect(actions.find('[data-test-id="configure-resync"]').exists()).toBe(true)
    expect(header.find('[data-page-part="toolbar"]').exists()).toBe(false)
    expect(actions.find('[data-test-id="editor-menu"]').exists()).toBe(true)
  })
})
