import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Editor from './Editor.vue'

const CLIENT_ID = '518302746915209217'

const route = vi.hoisted(() => ({ params: {}, name: 'system.authClients.edit' }))

const confirmRequire = vi.fn()
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: confirmRequire }) }))

vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRoute: () => route,
  useRouter: () => ({ push: vi.fn(), resolve: () => ({ href: '' }) }),
}))

// Only the info section is under test; the rest of the editor renders as empty stubs.
const empty = { template: '<div />' }
const groupInput = {
  props: ['modelValue'],
  template: '<div data-test-id="auth-client-user-group" :data-value="modelValue" />',
}
const mountEditor = (api, toast) =>
  mountWithContext(
    Editor,
    {
      systemAPI: api,
      additionalProvides: { $toast: toast, $Auth: { user: { userID: '1' } } },
    },
    {
      global: {
        stubs: {
          Teleport: true,
          CFormItemList: empty,
          CInputRole: empty,
          CInputUser: empty,
          CInputUserGroup: groupInput,
          CInputDateTime: empty,
          CEditorToolbar: empty,
          CEditorActions: empty,
          CInputDelete: empty,
          CSaveConflictDialog: empty,
        },
      },
    },
  )

const field = (w, id) => w.find(`[data-test-id="${id}"]`)

describe('AuthClient editor', () => {
  let api, toast, writeText

  beforeEach(() => {
    route.params = { authClientID: CLIENT_ID }
    api = createMockSystemAPI()
    api.authClientRead = vi.fn().mockResolvedValue({
      authClientID: CLIENT_ID,
      handle: 'claude',
      meta: { name: 'Claude' },
      validGrant: 'authorization_code',
      scope: 'profile api',
      redirectURI: 'https://claude.ai/api/mcp/auth_callback',
      enabled: true,
      security: {},
      canUpdateAuthClient: true,
    })
    api.authClientExposeSecret = vi.fn().mockResolvedValue('s3cr3t-value')
    toast = { toastSuccess: vi.fn(), toastErrorHandler: () => () => {} }
    writeText = vi.fn().mockResolvedValue()
    vi.stubGlobal('navigator', { ...globalThis.navigator, clipboard: { writeText } })
  })

  afterEach(() => vi.unstubAllGlobals())

  it('starts a new client on the group the server places new users in', async () => {
    route.params = {}
    api.userGroupList = vi.fn().mockResolvedValue({
      set: [
        {
          userGroupID: '11',
          handle: 'default-root',
          isRoot: true,
          meta: { short: 'Default User Group' },
        },
        {
          userGroupID: '12',
          handle: 'default-sub-root',
          isDefault: true,
          meta: { short: 'Default Sub-User Group' },
        },
      ],
    })

    const w = mountEditor(api, toast)
    await flushPromises()

    expect(field(w, 'auth-client-user-group').attributes('data-value')).toBe('12')
  })

  it('shows the client ID and copies it', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    expect(field(w, 'auth-client-id').attributes('value')).toBe(CLIENT_ID)

    await field(w, 'auth-client-id-copy').trigger('click')
    await flushPromises()

    expect(writeText).toHaveBeenCalledWith(CLIENT_ID)
    expect(toast.toastSuccess).toHaveBeenCalledTimes(1)
  })

  it('shows the client ID and the secret as read-only fields', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    for (const id of ['auth-client-id', 'auth-client-secret']) {
      expect(field(w, id).attributes('readonly')).toBeDefined()
      expect(field(w, id).classes()).toContain('!bg-emphasis')
    }
  })

  it('keeps the browser from filling name, handle and secret as a saved login', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    expect(w.find('#name').attributes('autocomplete')).toBe('off')
    expect(w.find('#handle').attributes('autocomplete')).toBe('off')
    expect(field(w, 'auth-client-id').attributes('autocomplete')).toBe('off')
    expect(field(w, 'auth-client-secret').attributes('autocomplete')).toBe('new-password')
  })

  it('labels every button of the client ID and the secret', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    const tip = 'system.authclients.editor.info.tooltip.'
    expect(field(w, 'auth-client-id-copy').attributes('aria-label')).toBe(tip + 'copy-client-id')
    expect(field(w, 'auth-client-secret-toggle').attributes('aria-label')).toBe(
      tip + 'show-client-secret',
    )
    expect(field(w, 'auth-client-secret-copy').attributes('aria-label')).toBe(
      tip + 'copy-client-secret',
    )
    expect(field(w, 'auth-client-secret-regenerate').attributes('aria-label')).toBe(
      tip + 'regenerate-secret',
    )

    await field(w, 'auth-client-secret-toggle').trigger('click')
    await flushPromises()

    expect(field(w, 'auth-client-secret-toggle').attributes('aria-label')).toBe(
      tip + 'hide-client-secret',
    )
  })

  it('regenerates the secret only once the confirm is accepted', async () => {
    api.authClientRegenerateSecret = vi.fn().mockResolvedValue('n3w-s3cr3t')
    confirmRequire.mockClear()
    const w = mountEditor(api, toast)
    await flushPromises()

    await field(w, 'auth-client-secret-regenerate').trigger('click')
    await flushPromises()

    expect(confirmRequire).toHaveBeenCalledTimes(1)
    const options = confirmRequire.mock.calls[0][0]
    expect(options.message).toBe('system.authclients.editor.info.regenerateConfirm')
    expect(api.authClientRegenerateSecret).not.toHaveBeenCalled()

    await options.accept()
    await flushPromises()

    expect(api.authClientRegenerateSecret).toHaveBeenCalledWith({ clientID: CLIENT_ID })
  })

  it('fetches the secret to copy it, without revealing it', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    expect(api.authClientExposeSecret).not.toHaveBeenCalled()

    await field(w, 'auth-client-secret-copy').trigger('click')
    await flushPromises()

    expect(api.authClientExposeSecret).toHaveBeenCalledWith({ clientID: CLIENT_ID })
    expect(writeText).toHaveBeenCalledWith('s3cr3t-value')
    expect(w.html()).not.toContain('s3cr3t-value')
  })
})
