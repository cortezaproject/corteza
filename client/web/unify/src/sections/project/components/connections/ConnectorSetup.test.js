import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { useRBACStore } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ConnectorSetup from './ConnectorSetup.vue'
import { auth, connector } from './fixtures'

const OAUTH = 'oauth2_authorization_code'

const FormStub = {
  name: 'ConnectionForm',
  props: ['connection', 'cc', 'projectID', 'provider', 'oauthReady', 'suggestedName', 'canEdit'],
  emits: ['back', 'ready', 'changed', 'deleted'],
  template: '<div data-test-id="form-stub" />',
}

const gmail = (extra = {}) => {
  const e = connector('3', 'Gmail', {
    permitted: true,
    oauthApp: 'google',
    oauthReady: true,
    ...extra,
  })
  e.connection.meta.tags = ['email', 'google']
  e.connection.service = { authOptions: [{ method: OAUTH, oauthApp: 'google' }] }
  return e
}

const cc = (id, name, status, config = {}) => ({ configurationID: id, name, status, config })

describe('ConnectorSetup', () => {
  let api
  let mayRegister

  const mountSetup = (entry, props = {}) =>
    mountWithContext(
      ConnectorSetup,
      { systemAPI: api, auth },
      {
        props: { entry, projectID: '11', canEdit: true, ...props },
        global: {
          stubs: { ConnectionForm: FormStub, ConnectionAuthSetup: true, ProgressSpinner: true },
        },
      },
    )

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    mayRegister = false
    vi.spyOn(useRBACStore(), 'can').mockImplementation(
      (res, op) => res === 'system/' && op === 'settings.manage' && mayRegister,
    )
    api.configuredConnectionList = vi.fn().mockResolvedValue({ set: [] })
  })

  it("names the connector and its provider, and opens on the first connection's form", async () => {
    const w = mountSetup(gmail())
    await flushPromises()

    expect(api.configuredConnectionList).toHaveBeenCalledWith({
      connectionID: '3',
      projectID: '11',
      limit: 200,
    })
    expect(w.find('[data-test-id="record-title"]').text()).toBe('Gmail')
    expect(w.find('[data-test-id="record-subtitle"]').text()).toMatch(/google/i)
    const form = w.findComponent(FormStub)
    expect(form.exists()).toBe(true)
    expect(form.props()).toMatchObject({ cc: null, suggestedName: 'Gmail', oauthReady: true })
  })

  it('lists the connections it has, each with where it stands, and opens one', async () => {
    api.configuredConnectionList = vi.fn().mockResolvedValue({
      set: [
        cc('7', 'Support box', 'active', { authMethod: OAUTH, credentialID: '1' }),
        cc('8', 'Sales', 'draft', { authMethod: OAUTH }),
      ],
    })
    const w = mountSetup(gmail())
    await flushPromises()

    expect(w.findComponent(FormStub).exists()).toBe(false)
    expect(w.find('[data-test-id="cs-state-7"]').text()).toBe(
      'project.console.connections.setup.states.connected',
    )
    expect(w.find('[data-test-id="cs-state-8"]').text()).toBe(
      'project.console.connections.setup.states.signIn',
    )

    await w.find('[data-test-id="cs-connection-8"]').trigger('click')
    expect(w.findComponent(FormStub).props('cc').configurationID).toBe('8')

    await w.findComponent(FormStub).vm.$emit('back')
    await w.find('[data-test-id="cs-new"]').trigger('click')
    expect(w.findComponent(FormStub).props()).toMatchObject({ cc: null, suggestedName: 'Gmail' })
  })

  it('opens on the cards, with nothing to add, when it may not be changed', async () => {
    const w = mountSetup(gmail(), { canEdit: false })
    await flushPromises()

    expect(w.findComponent(FormStub).exists()).toBe(false)
    expect(w.find('[data-test-id="cs-new"]').exists()).toBe(false)
  })

  it.each([
    ['someone who may change instance settings registers it', true, true],
    ['anyone else is told an administrator does', false, false],
  ])('when sign-in is not set up on the instance, %s', async (_, may, button) => {
    mayRegister = may
    const w = mountSetup(gmail({ oauthReady: false }))
    await flushPromises()

    expect(w.find('[data-test-id="cs-sign-in-missing"]').text()).toContain(
      may ? 'signInMissing.admin' : 'signInMissing.others',
    )
    expect(w.find('[data-test-id="cs-register-sign-in"]').exists()).toBe(button)
    expect(w.findComponent(FormStub).props('oauthReady')).toBe(false)
  })

  it('says nothing of sign-in once it is set up', async () => {
    const w = mountSetup(gmail())
    await flushPromises()
    expect(w.find('[data-test-id="cs-sign-in-missing"]').exists()).toBe(false)
  })
})
