import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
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

const gmail = authOptions => ({
  connectionID: '1',
  handle: 'gmail',
  source: 'catalog',
  status: 'active',
  meta: { short: 'Gmail' },
  service: { authOptions },
})

const OAUTH = { method: 'oauth2_authorization_code', oauthApp: 'google' }
const KEY = { method: 'service_account' }

const mountConfigure = api =>
  mountWithContext(
    Configure,
    { systemAPI: api },
    {
      global: {
        stubs: {
          Button: ButtonStub,
          Card: { template: '<div><slot name="content" /></div>' },
          ConnectionAuthSetup: AuthSetupStub,
          ConfiguredConnectionsPanel: true,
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
})
