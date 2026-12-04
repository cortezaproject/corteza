import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { cloneDeep } from 'lodash-es'

// The pairing link dialog previews the invitation email the server would send
// and has the server send it to the node's contact; a deleted node is
// restored from the editor instead of paired.

vi.mock('@planetcrust/human-vue', async () => {
  const slot = name => ({ name, template: '<div><slot name="toolbar" /><slot /></div>' })
  return {
    useRBACStore: () => ({ can: () => true }),
    usePresence: () => {},
    useDraftGuard: () => ({ capture: () => {}, isDirty: () => false, markSaved: () => {} }),
    components: {
      CEditorSection: slot('CEditorSection'),
      CEditorSections: slot('CEditorSections'),
      // The header, with its ⋮'s Delete standing as `node-delete` when offered.
      CEditorToolbar: {
        name: 'CEditorToolbar',
        props: ['remove'],
        template:
          '<div><i v-if="remove" data-test-id="node-delete" /><slot /><slot name="end" /><slot name="save" /></div>',
      },
      CInputDelete: { name: 'CInputDelete', template: '<div />' },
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
    nodeInvitation: vi.fn(async () => ({
      subject: 'Invitation to pair with Hub & Co',
      html: `<p>Pair with us: ${URI}</p>`,
    })),
    nodeInvite: vi.fn(async () => ({})),
  }
  const toast = { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() }

  const wrapper = mount(Editor, {
    global: {
      provide: {
        $FederationAPI: api,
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
  return { wrapper, api, toast }
}

async function openDialog(wrapper) {
  await wrapper.find('[data-test-id="node-pairing-generate"]').trigger('click')
  await flushPromises()
}

const sendButton = w => w.find('[data-test-id="node-invite-send"]')

describe('node editor pairing link email', () => {
  it("previews the server's email and sends it to the node's contact", async () => {
    const { wrapper, api } = await mountEditor(node())
    await openDialog(wrapper)

    expect(api.nodeInvitation).toHaveBeenCalledWith({ nodeID: 'N1' })
    expect(wrapper.find('[data-test-id="node-invite-to"]').element.value).toBe('ops@acme.example')
    expect(wrapper.find('[data-test-id="node-invite-preview"]').text()).toContain(
      'Invitation to pair with Hub & Co',
    )
    const frame = wrapper.find('[data-test-id="node-invite-frame"]')
    expect(frame.attributes('srcdoc')).toBe(`<p>Pair with us: ${URI}</p>`)
    expect(frame.attributes('sandbox')).toBe('')

    await sendButton(wrapper).trigger('click')
    await flushPromises()

    expect(api.nodeInvite).toHaveBeenCalledWith({ nodeID: 'N1', email: 'ops@acme.example' })
    expect(wrapper.find('[data-dialog]').exists()).toBe(false)
  })

  it('sends to the address typed instead, and not to an invalid one', async () => {
    const { wrapper, api } = await mountEditor(node({ contact: '' }))
    await openDialog(wrapper)

    expect(sendButton(wrapper).attributes('disabled')).toBeDefined()

    await wrapper.find('[data-test-id="node-invite-to"]').setValue('not-an-address')
    expect(sendButton(wrapper).attributes('disabled')).toBeDefined()

    await wrapper.find('[data-test-id="node-invite-to"]').setValue(' admin@hub.example ')
    await sendButton(wrapper).trigger('click')
    await flushPromises()

    expect(api.nodeInvite).toHaveBeenCalledWith({ nodeID: 'N1', email: 'admin@hub.example' })
  })

  it('still sends when the preview cannot be loaded', async () => {
    const { wrapper, api } = await mountEditor(node())
    api.nodeInvitation.mockRejectedValueOnce(new Error('no template'))
    await openDialog(wrapper)

    expect(wrapper.find('[data-test-id="node-invite-frame"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="node-invite-preview"]').text()).toContain(
      'federation.nodes.editor.invite.previewError',
    )
    expect(sendButton(wrapper).attributes('disabled')).toBeUndefined()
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
