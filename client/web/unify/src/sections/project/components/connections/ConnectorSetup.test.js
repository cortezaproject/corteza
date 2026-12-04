import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { PermissionsKey, useRBACStore } from '@planetcrust/human-vue'
import ConfirmationService from 'primevue/confirmationservice'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ConnectorSetup from './ConnectorSetup.vue'
import { auth, connector } from './fixtures'

const OAUTH = 'oauth2_authorization_code'

// The form, exposing what the header shows and runs.
const formCalls = { submit: vi.fn(), check: vi.fn(), remove: vi.fn(), signInAgain: vi.fn() }
const FormStub = {
  name: 'ConnectionForm',
  props: ['connection', 'cc', 'projectID', 'provider', 'oauthReady', 'suggestedName', 'canEdit'],
  emits: ['ready', 'changed', 'deleted'],
  setup(props, { expose }) {
    expose({
      ...formCalls,
      busy: '',
      dirty: true,
      oauth: false,
      signedIn: false,
      canSubmit: true,
      submitLabel: 'Save and connect',
      get editing() {
        return !!props.cc?.configurationID
      },
    })
  },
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
  let openPermissions

  const mountSetup = (entry, props = {}) =>
    mountWithContext(
      ConnectorSetup,
      { systemAPI: api, auth, additionalProvides: { [PermissionsKey]: { open: openPermissions } } },
      {
        props: { entry, projectID: '11', canEdit: true, ...props },
        global: {
          plugins: [ConfirmationService],
          stubs: {
            ConnectionForm: FormStub,
            ConnectionAuthSetup: true,
            ProgressSpinner: true,
            Button: {
              props: ['label', 'disabled'],
              emits: ['click'],
              template:
                '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
            },
          },
        },
      },
    )

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    mayRegister = false
    openPermissions = vi.fn()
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
    expect(w.find('[data-test-id="panel-subtitle"]').text()).toMatch(/^Gmail · google$/i)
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

    await w.find('[data-test-id="cs-back"]').trigger('click')
    await flushPromises()
    await w.find('[data-test-id="cs-new"]').trigger('click')
    expect(w.findComponent(FormStub).props()).toMatchObject({ cc: null, suggestedName: 'Gmail' })
  })

  it("puts the open connection's actions in the header, and back goes to the cards first", async () => {
    Object.values(formCalls).forEach(f => f.mockClear())
    api.configuredConnectionList = vi.fn().mockResolvedValue({
      set: [cc('7', 'Support box', 'active', { authMethod: 'service_account' })],
    })
    const w = mountSetup(gmail())
    await flushPromises()

    await w.find('[data-test-id="cs-connection-7"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test-id="panel-title"]').text()).toBe('Support box')
    expect(w.find('[data-test-id="panel-subtitle"]').text()).toMatch(/^Gmail · /)

    await w.find('[data-test-id="cs-save"]').trigger('click')
    expect(formCalls.submit).toHaveBeenCalled()
    await w.find('[data-test-id="cs-check"]').trigger('click')
    expect(formCalls.check).toHaveBeenCalled()
    await w.find('[data-test-id="panel-delete"]').trigger('click')
    expect(formCalls.remove).toHaveBeenCalled()

    await w.find('[data-test-id="cs-back"]').trigger('click')
    await flushPromises()
    expect(w.findComponent(FormStub).exists()).toBe(false)
    expect(w.emitted('back')).toBeUndefined()

    await w.find('[data-test-id="cs-back"]').trigger('click')
    expect(w.emitted('back')).toHaveLength(1)
  })

  it('names a new connection in the header and offers neither check nor delete', async () => {
    const w = mountSetup(gmail())
    await flushPromises()

    expect(w.find('[data-test-id="panel-title"]').text()).toBe(
      'project.console.connections.setup.newTitle',
    )
    expect(w.find('[data-test-id="cs-save"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cs-check"]').exists()).toBe(false)
    expect(w.find('[data-test-id="panel-delete"]').exists()).toBe(false)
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

  it('says when the library has a newer version, and nothing when it has not', async () => {
    const stale = gmail()
    stale.connection.updateAvailable = true
    const w = mountSetup(stale)
    await flushPromises()
    expect(w.find('[data-test-id="cc-update-notice"]').exists()).toBe(true)

    const current = mountSetup(gmail())
    await flushPromises()
    expect(current.find('[data-test-id="cc-update-notice"]').exists()).toBe(false)
  })

  it('says nothing of sign-in once it is set up', async () => {
    const w = mountSetup(gmail())
    await flushPromises()
    expect(w.find('[data-test-id="cs-sign-in-missing"]').exists()).toBe(false)
  })

  describe("a connection card's ⋮", () => {
    const menu = (w, id) =>
      w
        .findAllComponents({ name: 'CCard' })
        .find(c => c.attributes('data-test-id') === `cs-connection-${id}`)
        .props('items')

    it('sets its own permissions for whoever may grant, then deletes', async () => {
      api.configuredConnectionList = vi.fn().mockResolvedValue({
        set: [{ ...cc('7', 'Support box', 'active'), canGrant: true }],
      })
      const w = mountSetup(gmail())
      await flushPromises()

      const items = menu(w, '7')
      expect(items.map(i => i.key)).toEqual(['permissions', 'delete'])
      items[0].command()
      expect(openPermissions).toHaveBeenCalledWith(
        expect.objectContaining({
          resource: 'corteza::system:configured-connection/7',
          title: 'Support box',
        }),
      )
    })

    it('offers neither to someone who may not grant nor change the connections', async () => {
      api.configuredConnectionList = vi
        .fn()
        .mockResolvedValue({ set: [cc('7', 'Support box', 'active')] })
      const w = mountSetup(gmail(), { canEdit: false })
      await flushPromises()
      expect(menu(w, '7')).toEqual([])
    })
  })
})
