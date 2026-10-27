import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { cloneDeep, isEqual } from 'lodash-es'

// The node editor's Pairing section shows only the action due for the node's
// status, and opens without writing anything into the draft.

const draftGuard = vi.hoisted(() => ({ baseline: null, draft: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { toValue } = await import('vue')
  const { cloneDeep, isEqual } = await import('lodash-es')
  const slot = name => ({ name, template: '<div><slot name="toolbar" /><slot /></div>' })

  return {
    useRBACStore: () => ({ can: () => true }),
    usePresence: () => {},
    useDraftGuard: ({ draft }) => {
      draftGuard.draft = draft
      return {
        capture: () => (draftGuard.baseline = cloneDeep(toValue(draft))),
        isDirty: () => !isEqual(toValue(draft), draftGuard.baseline),
        markSaved: () => {},
      }
    },
    components: {
      CEditorSection: slot('CEditorSection'),
      CEditorSections: slot('CEditorSections'),
      CEditorToolbar: slot('CEditorToolbar'),
      CInputDelete: { name: 'CInputDelete', template: '<div />' },
      CLoadingState: { name: 'CLoadingState', template: '<div />' },
      CPill: { name: 'CPill', template: '<span data-test-id="pill"><slot /></span>' },
      CViewContainer: slot('CViewContainer'),
    },
  }
})
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { nodeID: 'N1' } }),
  useRouter: () => ({ push: vi.fn() }),
}))

import Editor from './Editor.vue'

const passthrough = name => ({ name, template: '<div><slot /></div>' })

async function mountEditor(node) {
  const api = {
    nodeRead: vi.fn(async () => cloneDeep(node)),
    nodeHandshakeConfirm: vi.fn(async () => {}),
    nodeGenerateUri: vi.fn(async () => 'https://other/pair'),
  }

  const wrapper = mount(Editor, {
    global: {
      provide: {
        $FederationAPI: api,
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() },
      },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        Teleport: true,
        Form: passthrough('Form'),
        CFormGroup: passthrough('CFormGroup'),
        CEditorActions: passthrough('CEditorActions'),
        CPermissionsButton: true,
        InputText: true,
        Message: true,
        Dialog: true,
        Textarea: true,
        ProgressSpinner: true,
        Button: {
          name: 'Button',
          props: ['label'],
          emits: ['click'],
          template: '<button @click="$emit(\'click\')">{{ label }}</button>',
        },
      },
    },
  })
  await flushPromises()
  return { wrapper, api }
}

const pairing = wrapper => wrapper.find('[data-test-id="node-pairing"]')

const node = status => ({
  nodeID: 'N1',
  name: 'Acme EU',
  baseURL: 'https://acme.example',
  contact: '',
  status,
  canManageNode: true,
})

describe('node editor pairing section', () => {
  it.each(['pending', 'failed'])('offers a pairing link for a %s node', async status => {
    const { wrapper } = await mountEditor(node(status))

    expect(pairing(wrapper).find('[data-test-id="node-pairing-generate"]').exists()).toBe(true)
    expect(pairing(wrapper).find('[data-test-id="node-pairing-confirm"]').exists()).toBe(false)
    expect(pairing(wrapper).text()).toContain(`federation.nodes.editor.pairing.next.${status}`)
  })

  it('offers confirmation when the other server asked to pair', async () => {
    const { wrapper } = await mountEditor(node('pair_requested'))

    expect(pairing(wrapper).find('[data-test-id="node-pairing-confirm"]').exists()).toBe(true)
    expect(pairing(wrapper).find('[data-test-id="node-pairing-generate"]').exists()).toBe(false)
  })

  it('offers no action for a paired node', async () => {
    const { wrapper } = await mountEditor(node('paired'))

    expect(pairing(wrapper).findAll('button')).toHaveLength(0)
    expect(pairing(wrapper).text()).toContain('federation.nodes.editor.pairing.next.paired')
  })

  it('offers no action to someone who cannot manage the node', async () => {
    const { wrapper } = await mountEditor({ ...node('pending'), canManageNode: false })

    expect(pairing(wrapper).findAll('button')).toHaveLength(0)
  })

  it('does not offer generating a link from the footer', async () => {
    const { wrapper } = await mountEditor(node('pending'))

    const labels = wrapper.findAll('button').map(b => b.text())
    expect(labels.filter(l => l === 'federation.nodes.editor.generateURI.label')).toHaveLength(0)
  })

  it('confirms the pair and shows the node as re-read', async () => {
    const { wrapper, api } = await mountEditor(node('pair_requested'))
    api.nodeRead.mockResolvedValueOnce(node('paired'))

    await pairing(wrapper).find('[data-test-id="node-pairing-confirm"]').trigger('click')
    await flushPromises()

    expect(api.nodeHandshakeConfirm).toHaveBeenCalledWith({ nodeID: 'N1' })
    expect(api.nodeRead).toHaveBeenCalledTimes(2)
    expect(pairing(wrapper).text()).toContain('federation.nodes.editor.pairing.next.paired')
    expect(isEqual(draftGuard.draft.value, draftGuard.baseline)).toBe(true)
  })

  it('opens clean', async () => {
    await mountEditor(node('pending'))

    expect(isEqual(draftGuard.draft.value, draftGuard.baseline)).toBe(true)
  })
})
