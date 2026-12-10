import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// A run the server refuses says why: its message is what the toast shows.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, p?: Record<string, unknown>) => (p ? `${k} ${JSON.stringify(p)}` : k),
  }),
}))
vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: vi.fn(), currentRoute: { value: { params: { id: '7' } } } }),
}))

const store = {
  functions: [],
  triggers: [],
  updateInList: () => {},
  ensureCatalog: vi.fn(async () => {}),
}
vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({
  ...(await importOriginal()),
  withMinDuration: (p: Promise<unknown>) => p,
  useAutomationStore: () => store,
}))

import { useFlowEditor } from './useFlowEditor'

describe('useFlowEditor run', () => {
  it("shows the server's reason when a run is refused", async () => {
    const toast = { toastDanger: vi.fn(), toastSuccess: vi.fn() }
    const automationAPI = {
      ngAutomationRead: vi.fn(async () => ({ automationID: '7', enabled: false, meta: {} })),
      ngAutomationExec: vi.fn(async () => {
        throw new Error('You are not allowed to run this TAQ')
      }),
    }
    let editor!: ReturnType<typeof useFlowEditor>
    mount(
      defineComponent({
        setup() {
          editor = useFlowEditor()
          return () => null
        },
      }),
      { global: { provide: { $AutomationAPI: automationAPI, $SystemAPI: {}, $toast: toast } } },
    )
    await editor.load('7')
    await flushPromises()

    await editor.exec()

    expect(editor.traceStatus.value).toBe('failed')
    expect(toast.toastDanger).toHaveBeenCalledWith(
      'You are not allowed to run this TAQ',
      'builder.toast.runError.summary',
    )
  })
  // A failed run's toast names the step it stopped on, by its label, with the
  // step's own error rather than the run's whole error chain
  async function failedRun(frames: unknown[]) {
    const toast = { toastDanger: vi.fn(), toastSuccess: vi.fn() }
    const automationAPI = {
      ngAutomationRead: vi.fn(async () => ({
        automationID: '7',
        enabled: true,
        meta: {},
        triggers: [{ triggerID: '1001', eventType: 'onManual', resourceType: 'compose:record' }],
        steps: [
          {
            stepID: '1',
            kind: 'function',
            ref: 'notificationSend',
            meta: { short: 'Notify the owner' },
            arguments: [],
          },
        ],
        paths: [{ parentID: '1001', childID: '1' }],
      })),
      ngAutomationExec: vi.fn(async () => ({
        executionID: '9',
        status: 'failed',
        error: 'runtime: step failed: "1": user not found',
      })),
      ngAutomationExecutionTrace: vi.fn(async () => frames),
    }
    let editor!: ReturnType<typeof useFlowEditor>
    mount(
      defineComponent({
        setup() {
          editor = useFlowEditor()
          return () => null
        },
      }),
      { global: { provide: { $AutomationAPI: automationAPI, $SystemAPI: {}, $toast: toast } } },
    )
    await editor.load('7')
    await flushPromises()
    await editor.exec()
    return toast.toastDanger.mock.calls[0]
  }

  it('names the failed step by its label, with its own error', async () => {
    const [detail, summary] = await failedRun([
      { id: 'a', stepID: '1', error: { message: 'user not found' } },
    ])
    expect(summary).toBe('builder.toast.runError.summary')
    expect(detail).toBe(
      'builder.toast.runError.step {"step":"Notify the owner","message":"user not found"}',
    )
  })

  it("shows the run's error when no step frame failed", async () => {
    const [detail] = await failedRun([])
    expect(detail).toBe('runtime: step failed: "1": user not found')
  })
})
