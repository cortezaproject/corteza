import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { cloneDeep } from 'lodash-es'

// The pairing link dialog emails the link to the node's contact, and a deleted
// node is restored from the editor instead of paired.

const perms = vi.hoisted(() => ({ email: true }))

vi.mock('@planetcrust/human-vue', async () => {
  const slot = name => ({ name, template: '<div><slot name="toolbar" /><slot /></div>' })
  return {
    useRBACStore: () => ({
      can: (res, op) => (op === 'email-notifications.send' ? perms.email : true),
    }),
    usePresence: () => {},
    useDraftGuard: () => ({ capture: () => {}, isDirty: () => false, markSaved: () => {} }),
    components: {
      CEditorSection: slot('CEditorSection'),
      CEditorSections: slot('CEditorSections'),
      CEditorToolbar: slot('CEditorToolbar'),
      CInputDelete: { name: 'CInputDelete', template: '<div data-test-id="node-delete" />' },
      CLoadingState: { name: 'CLoadingState', template: '<div />' },
      CNotice: slot('CNotice'),
      CPill: { name: 'CPill', template: '<span><slot /></span>' },
      CViewContainer: slot('CViewContainer'),
    },
  }
})
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k} ${JSON.stringify(p)}` : k) }),
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { nodeID: 'N1' } }),
  useRouter: () => ({ push: vi.fn() }),
}))

import Editor from './Editor.vue'

const passthrough = name => ({ name, template: '<div><slot /></div>' })
const URI = 'https://N1:tok@hub.example/api/federation?name=Hub+%26+Co'

const node = extra => ({
  nodeID: 'N1',
  name: 'Acme EU',
  baseURL: 'https://acme.example',
  contact: 'ops@acme.example',
  status: 'pending',
  canManageNode: true,
  ...extra,
})

async function mountEditor(n) {
  const api = {
    nodeRead: vi.fn(async () => cloneDeep(n)),
    nodeGenerateUri: vi.fn(async () => URI),
    nodeUndelete: vi.fn(async () => {}),
  }
  const compose = { notificationEmailSend: vi.fn(async () => true) }
  const toast = { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() }

  const wrapper = mount(Editor, {
    global: {
      provide: {
        $FederationAPI: api,
        $ComposeAPI: compose,
        $Auth: { user: { name: 'Ana <b>Admin</b>', email: 'ana@example.com' } },
        $toast: toast,
      },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        Teleport: true,
        Form: passthrough('Form'),
        CFormGroup: passthrough('CFormGroup'),
        CEditorActions: passthrough('CEditorActions'),
        CPermissionsButton: true,
        Textarea: { props: ['value'], template: '<textarea :value="value" />' },
        InputText: {
          props: ['modelValue'],
          emits: ['update:modelValue'],
          template:
            '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
        },
        CDialog: {
          props: ['visible'],
          template: '<div v-if="visible" data-dialog><slot /><slot name="footer" /></div>',
        },
        Button: {
          props: ['label', 'disabled'],
          emits: ['click'],
          template: '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
        },
      },
    },
  })
  await flushPromises()
  return { wrapper, api, compose, toast }
}

async function openDialog(wrapper) {
  await wrapper.find('[data-test-id="node-pairing-generate"]').trigger('click')
  await flushPromises()
}

const sendButton = w => w.find('[data-test-id="node-invite-send"]')

describe('node editor pairing link email', () => {
  it("starts with the node's contact and sends the invitation with the link", async () => {
    perms.email = true
    const { wrapper, compose } = await mountEditor(node())
    await openDialog(wrapper)

    expect(wrapper.find('[data-test-id="node-invite-to"]').element.value).toBe('ops@acme.example')
    expect(wrapper.find('[data-test-id="node-invite-preview"]').text()).toContain(URI)

    await sendButton(wrapper).trigger('click')
    await flushPromises()

    expect(compose.notificationEmailSend).toHaveBeenCalledTimes(1)
    const [payload] = compose.notificationEmailSend.mock.calls[0]
    expect(payload.to).toEqual(['ops@acme.example'])
    expect(payload.subject).toContain('Hub & Co')
    expect(payload.content.html).toContain(
      'https://N1:tok@hub.example/api/federation?name=Hub+%26+Co',
    )
    expect(payload.content.html).not.toContain('<b>Admin</b>')
    expect(wrapper.find('[data-dialog]').exists()).toBe(false)
  })

  it('sends to the address typed instead, and not to an invalid one', async () => {
    perms.email = true
    const { wrapper, compose } = await mountEditor(node({ contact: '' }))
    await openDialog(wrapper)

    expect(sendButton(wrapper).attributes('disabled')).toBeDefined()

    await wrapper.find('[data-test-id="node-invite-to"]').setValue('not-an-address')
    expect(sendButton(wrapper).attributes('disabled')).toBeDefined()

    await wrapper.find('[data-test-id="node-invite-to"]').setValue(' admin@hub.example ')
    await sendButton(wrapper).trigger('click')
    await flushPromises()

    expect(compose.notificationEmailSend.mock.calls[0][0].to).toEqual(['admin@hub.example'])
  })

  it('offers no email to someone who may not send it', async () => {
    perms.email = false
    const { wrapper } = await mountEditor(node())
    await openDialog(wrapper)

    expect(wrapper.find('[data-test-id="node-pairing-link"]').exists()).toBe(true)
    expect(wrapper.find('[data-test-id="node-invite-to"]').exists()).toBe(false)
    expect(sendButton(wrapper).exists()).toBe(false)
  })
})

describe('node editor restore', () => {
  it('restores a deleted node instead of offering delete or pairing', async () => {
    const { wrapper, api } = await mountEditor(node({ deletedAt: '2026-11-04T10:00:00Z' }))

    expect(wrapper.find('[data-test-id="node-delete"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="node-pairing-generate"]').exists()).toBe(false)

    api.nodeRead.mockResolvedValueOnce(node())
    await wrapper.find('[data-test-id="node-restore"]').trigger('click')
    await flushPromises()

    expect(api.nodeUndelete).toHaveBeenCalledWith({ nodeID: 'N1' })
    expect(wrapper.find('[data-test-id="node-restore"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="node-delete"]').exists()).toBe(true)
  })

  it('offers no restore for a node that is not deleted', async () => {
    const { wrapper } = await mountEditor(node())

    expect(wrapper.find('[data-test-id="node-restore"]').exists()).toBe(false)
  })
})
