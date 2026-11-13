import { createMockAutomationAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import Editor from './Editor.vue'

const WORKFLOW_ID = '510000000000000001'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRoute: () => ({ params: { workflowID: WORKFLOW_ID }, name: 'automation.workflows.edit' }),
  useRouter: () => ({ push: vi.fn(), resolve: () => ({ href: '' }) }),
}))

const empty = { template: '<div />' }
const mountEditor = (api, toast) =>
  mountWithContext(
    Editor,
    { automationAPI: api, additionalProvides: { $toast: toast } },
    {
      global: {
        stubs: {
          Teleport: true,
          WorkflowTriggers: empty,
          MarkdownTextarea: empty,
          CEditorToolbar: empty,
          CInputDelete: empty,
          CInputLabel: empty,
          CSaveConflictDialog: empty,
        },
      },
    },
  )

describe('Workflow editor save', () => {
  let api, toast

  beforeEach(() => {
    const stored = {
      workflowID: WORKFLOW_ID,
      handle: 'nightly',
      enabled: true,
      meta: { name: 'Nightly' },
      labels: {},
      runAs: '491776669749411841',
      ownedBy: '491776669749411842',
      keepSessions: 7,
      updatedAt: '2026-11-01T10:00:00Z',
      canUpdateWorkflow: true,
    }
    api = createMockAutomationAPI()
    api.workflowRead = vi.fn().mockResolvedValue(stored)
    api.triggerList = vi.fn().mockResolvedValue({ set: [], filter: {} })
    // Refuses as the generated client does before it sends anything.
    api.workflowUpdate = vi.fn(async a => {
      for (const f of ['workflowID', 'runAs', 'ownedBy'])
        if (!a[f]) throw Error(`field ${f} is empty`)
      return { ...stored, ...a }
    })
    toast = {
      toastSuccess: vi.fn(),
      toastWarning: vi.fn(),
      toastErrorHandler: vi.fn(() => () => {}),
    }
  })

  it('sends the workflow with its run-as user, owner and kept sessions', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    await w.vm.$.setupState.handleSubmit({ valid: true })
    await flushPromises()

    expect(toast.toastErrorHandler).not.toHaveBeenCalled()
    expect(api.workflowUpdate).toHaveBeenCalledWith(
      expect.objectContaining({
        workflowID: WORKFLOW_ID,
        runAs: '491776669749411841',
        ownedBy: '491776669749411842',
        keepSessions: 7,
      }),
    )
  })
})
