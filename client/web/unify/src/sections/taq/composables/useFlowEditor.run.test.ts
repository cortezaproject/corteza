import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// A run the server refuses says why: its message is what the toast shows.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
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
})
